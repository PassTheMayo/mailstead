package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

const (
	// upgradeTimeout is how long an upgrade can take, downloads included
	upgradeTimeout = 15 * time.Minute

	// maxAssetSize is the largest release file an upgrade downloads
	maxAssetSize = 256 * 1024 * 1024
)

// runUpgrade is `mailstead -upgrade`, which mailstead-upgrade.service runs as root once the web interface asks for an
// upgrade, and returns its exit code. It installs the latest release with that release's own install script, which
// also updates the systemd units and restarts Mailstead. What to install is never read from the request, which the
// unprivileged service writes, so the service can only ask for the latest release.
func runUpgrade() int {
	// The request goes first, or systemd would start another upgrade as soon as this one ends
	if err := os.Remove(upgradeRequestFile()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.Error("Could not remove the upgrade request", slog.String("error", err.Error()))

		return 1
	}

	tag, err := upgrade()

	if err != nil {
		slog.Error("The upgrade failed", slog.String("version", tag), slog.String("error", err.Error()))
		writeUpgradeStatus(upgradeStatus{State: upgradeStateFailed, Version: tag, Error: err.Error()})

		return 1
	}

	if err = os.Remove(upgradeStatusFile()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.Error("Could not remove the upgrade status", slog.String("error", err.Error()))
	}

	if len(tag) < 1 {
		slog.Info("Mailstead is already up to date", slog.String("version", version))
	} else {
		slog.Info("Mailstead was upgraded", slog.String("from", version), slog.String("to", tag))
	}

	return 0
}

// upgrade installs the latest release when it is newer than this version, and returns its version, or "" when there
// was nothing to install. The release's binary and install script are checked against the SHA-256 checksums GitHub
// lists for them, and the binary must run here and report the release's version before the script installs it.
func upgrade() (string, error) {
	if os.Geteuid() != 0 {
		return "", errors.New("upgrades run as root, from mailstead-upgrade.service")
	}

	ctx, cancel := context.WithTimeout(context.Background(), upgradeTimeout)

	defer cancel()

	latest, err := latestRelease(ctx)

	if err != nil {
		return "", fmt.Errorf("could not look up the latest release: %w", err)
	}

	if !isNewerVersion(latest.Tag) {
		return "", nil
	}

	slog.Info("Upgrading Mailstead", slog.String("from", version), slog.String("to", latest.Tag))
	writeUpgradeStatus(upgradeStatus{State: upgradeStateRunning, Version: latest.Tag})

	directory, err := os.MkdirTemp("", "mailstead-upgrade-")

	if err != nil {
		return latest.Tag, err
	}

	defer os.RemoveAll(directory)

	binary := filepath.Join(directory, "mailstead")
	script := filepath.Join(directory, "install.sh")

	if err = downloadAsset(ctx, latest, "mailstead-linux-"+runtime.GOARCH, binary); err != nil {
		return latest.Tag, err
	}

	if err = downloadAsset(ctx, latest, "install.sh", script); err != nil {
		return latest.Tag, err
	}

	if err = os.Chmod(binary, 0o755); err != nil {
		return latest.Tag, err
	}

	output, err := exec.CommandContext(ctx, binary, "-version").Output()

	if reported := strings.TrimSpace(string(output)); err != nil || reported != latest.Tag {
		return latest.Tag, fmt.Errorf("the downloaded binary does not run here as version %s (it reported %q, %v)", latest.Tag, reported, err)
	}

	command := exec.CommandContext(ctx, "sh", script)
	command.Env = append(os.Environ(), "MAILSTEAD_BINARY="+binary)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr

	if err = command.Run(); err != nil {
		return latest.Tag, fmt.Errorf("the install script failed: %w", err)
	}

	return latest.Tag, nil
}

// downloadAsset downloads a release's file to path, which must not exist yet, and checks its size and SHA-256 checksum
// against those GitHub lists for it
func downloadAsset(ctx context.Context, r *release, name, path string) error {
	index := slices.IndexFunc(r.Assets, func(asset releaseAsset) bool { return asset.Name == name })

	if index < 0 {
		return fmt.Errorf("release %s has no %s", r.Tag, name)
	}

	asset := r.Assets[index]
	checksum, ok := strings.CutPrefix(asset.Digest, "sha256:")

	if !ok {
		return fmt.Errorf("GitHub lists no SHA-256 checksum for %s", name)
	}

	if asset.Size < 1 || asset.Size > maxAssetSize {
		return fmt.Errorf("%s has an unexpected size of %d bytes", name, asset.Size)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.URL, nil)

	if err != nil {
		return err
	}

	request.Header.Set("User-Agent", "Mailstead/"+version)

	response, err := http.DefaultClient.Do(request)

	if err != nil {
		return err
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("could not download %s: %s", name, response.Status)
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)

	if err != nil {
		return err
	}

	hash := sha256.New()
	written, err := io.Copy(io.MultiWriter(file, hash), io.LimitReader(response.Body, asset.Size+1))

	if closeErr := file.Close(); err == nil {
		err = closeErr
	}

	if err != nil {
		return fmt.Errorf("could not download %s: %w", name, err)
	}

	if written != asset.Size || hex.EncodeToString(hash.Sum(nil)) != strings.ToLower(checksum) {
		return fmt.Errorf("%s does not match the size and checksum GitHub lists for it", name)
	}

	return nil
}

// writeUpgradeStatus reports how the upgrade is going, for the web interface. The unprivileged service owns the data
// directory, so the report is written to a new file and renamed into place, which replaces a link left at its name
// rather than writing through it.
func writeUpgradeStatus(status upgradeStatus) {
	status.UpdatedAt = time.Now()

	data, err := json.Marshal(status)

	if err != nil {
		slog.Error("Could not write the upgrade status", slog.String("error", err.Error()))

		return
	}

	file, err := os.CreateTemp(dataDir, "upgrade-status-*")

	if err != nil {
		slog.Error("Could not write the upgrade status", slog.String("error", err.Error()))

		return
	}

	_, err = file.Write(data)

	// The service reads the report, so it must be readable by others; changing it through the open file can't be
	// redirected elsewhere by a link
	if err == nil {
		err = file.Chmod(0o644)
	}

	if closeErr := file.Close(); err == nil {
		err = closeErr
	}

	if err == nil {
		err = os.Rename(file.Name(), upgradeStatusFile())
	}

	if err != nil {
		os.Remove(file.Name())
		slog.Error("Could not write the upgrade status", slog.String("error", err.Error()))
	}
}
