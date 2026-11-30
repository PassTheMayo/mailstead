package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	"golang.org/x/mod/semver"
)

const (
	// updateCheckInterval is how often Mailstead looks for a new release
	updateCheckInterval = 12 * time.Hour

	// upgradePathUnit is the systemd unit install.sh sets up to start mailstead-upgrade.service, as root, once the web
	// interface has asked for an upgrade
	upgradePathUnit = "/etc/systemd/system/mailstead-upgrade.path"

	// upgradeStartTimeout is how soon an upgrade request is picked up, and upgradeRunTimeout how long an upgrade can
	// take, before the web interface says it went wrong
	upgradeStartTimeout = 2 * time.Minute
	upgradeRunTimeout   = 20 * time.Minute
)

// The states of an upgrade asked for from the web interface
const (
	upgradeStateIdle      = "idle"
	upgradeStateRequested = "requested"
	upgradeStateRunning   = "running"
	upgradeStateFailed    = "failed"
)

var (
	// repository is the GitHub repository new releases are looked for and downloaded from. Forks set their own at build
	// time with -ldflags "-X main.repository=owner/name", as the release workflow does.
	repository = "PassTheMayo/mailstead"

	// releaseURL is where GitHub's REST API describes a repository's latest release
	releaseURL = "https://api.github.com/repos/%s/releases/latest"

	// updates holds the latest release the last check found
	updates struct {
		sync.Mutex
		latest *release
	}
)

// release is a published release of Mailstead, as GitHub's REST API describes it
type release struct {
	Tag    string         `json:"tag_name"`
	URL    string         `json:"html_url"`
	Assets []releaseAsset `json:"assets"`
}

// releaseAsset is a file of a release. Digest is its checksum, such as sha256:<hex>.
type releaseAsset struct {
	Name   string `json:"name"`
	URL    string `json:"browser_download_url"`
	Size   int64  `json:"size"`
	Digest string `json:"digest"`
}

// upgradeStatus is the state of an upgrade. The upgrade process keeps it in the upgrade-status file while it runs and
// after it failed, and removes the file once it succeeds.
type upgradeStatus struct {
	State     string    `json:"state"`
	Version   string    `json:"version,omitempty"`
	Error     string    `json:"error,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`
}

// latestRelease looks up the repository's latest release on GitHub
func latestRelease(ctx context.Context) (*release, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf(releaseURL, repository), nil)

	if err != nil {
		return nil, err
	}

	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "Mailstead/"+version)

	response, err := http.DefaultClient.Do(request)

	if err != nil {
		return nil, err
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub answered %s", response.Status)
	}

	var result release

	if err = json.NewDecoder(io.LimitReader(response.Body, 1024*1024)).Decode(&result); err != nil {
		return nil, err
	}

	if !semver.IsValid(result.Tag) {
		return nil, fmt.Errorf("the latest release's tag %q is not a version", result.Tag)
	}

	return &result, nil
}

// isNewerVersion tells whether a release tag is a later version than this one. A development build, whose version is
// not a release's, is never older than a release.
func isNewerVersion(tag string) bool {
	return semver.IsValid(version) && semver.IsValid(tag) && semver.Compare(tag, version) > 0
}

// runUpdateChecks looks for a new release when Mailstead starts and every updateCheckInterval after, unless the
// configuration turns it off or this is a development build
func runUpdateChecks() {
	if !currentConfig().CheckForUpdates || !semver.IsValid(version) {
		return
	}

	for {
		checkForUpdate()
		time.Sleep(updateCheckInterval)
	}
}

// checkForUpdate looks up the latest release, logging it the first time it is found to be newer than this version
func checkForUpdate() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

	defer cancel()

	latest, err := latestRelease(ctx)

	if err != nil {
		slog.Warn("Could not check for a new version of Mailstead", slog.String("error", err.Error()))

		return
	}

	updates.Lock()

	defer updates.Unlock()

	if isNewerVersion(latest.Tag) && (updates.latest == nil || updates.latest.Tag != latest.Tag) {
		slog.Info("A new version of Mailstead is available: upgrade from the dashboard, or run the install script again", slog.String("version", latest.Tag), slog.String("current", version), slog.String("release", latest.URL))
	}

	updates.latest = latest
}

// availableRelease is the latest release when it is newer than this version, or nil
func availableRelease() *release {
	updates.Lock()

	defer updates.Unlock()

	if updates.latest == nil || !isNewerVersion(updates.latest.Tag) {
		return nil
	}

	return updates.latest
}

// canUpgrade tells whether the web interface can start an upgrade: Mailstead runs under systemd, which has the unit
// install.sh sets up to run upgrades as root
func canUpgrade() bool {
	if len(os.Getenv("INVOCATION_ID")) < 1 {
		return false
	}

	_, err := os.Stat(upgradePathUnit)

	return err == nil
}

// currentUpgrade is the state of the last upgrade asked for from the web interface: requested until the upgrade process
// starts, then running, and failed once it reports an error or takes too long to start or finish. A successful upgrade
// leaves nothing behind, and a report about a version that is no longer newer is out of date, so both are idle.
func currentUpgrade() upgradeStatus {
	now := time.Now()

	if data, err := os.ReadFile(upgradeStatusFile()); err == nil {
		var status upgradeStatus

		if json.Unmarshal(data, &status) == nil && (len(status.Version) < 1 || isNewerVersion(status.Version)) {
			if status.State == upgradeStateRunning && now.Sub(status.UpdatedAt) > upgradeRunTimeout {
				status.State = upgradeStateFailed
				status.Error = "The upgrade did not finish. See what happened with: journalctl -u mailstead-upgrade"
			}

			return status
		}
	}

	if info, err := os.Stat(upgradeRequestFile()); err == nil {
		if now.Sub(info.ModTime()) > upgradeStartTimeout {
			return upgradeStatus{State: upgradeStateFailed, Error: "The upgrade did not start. Run the install script again, which sets up upgrades from the dashboard."}
		}

		return upgradeStatus{State: upgradeStateRequested}
	}

	return upgradeStatus{State: upgradeStateIdle}
}
