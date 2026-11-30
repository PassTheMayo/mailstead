package main

import (
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"

	"main/src/database"
)

// updatesResponse is what the dashboard shows about new versions: the latest release when it is newer, whether it can
// be installed from the dashboard, and how the last upgrade asked for from there is going
type updatesResponse struct {
	Current    string        `json:"current"`
	Latest     string        `json:"latest,omitempty"`
	ReleaseURL string        `json:"release_url,omitempty"`
	CanUpgrade bool          `json:"can_upgrade"`
	Upgrade    upgradeStatus `json:"upgrade"`
}

func currentUpdates() updatesResponse {
	response := updatesResponse{Current: version, CanUpgrade: canUpgrade(), Upgrade: currentUpgrade()}

	if latest := availableRelease(); latest != nil {
		response.Latest = latest.Tag
		response.ReleaseURL = latest.URL
	}

	return response
}

func handleGetUpdates(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	writeJSON(w, http.StatusOK, currentUpdates())
}

// handlePostUpgrade asks for the latest release to be installed, which systemd does by starting mailstead-upgrade.service
// as root once the request file exists
func handlePostUpgrade(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	if !canUpgrade() {
		writeError(w, http.StatusConflict, "This server can't be upgraded from the dashboard. Run the install script again, which upgrades it and sets up upgrades from here.")

		return
	}

	latest := availableRelease()

	if latest == nil {
		writeError(w, http.StatusConflict, "Mailstead is already up to date")

		return
	}

	if state := currentUpgrade().State; state == upgradeStateRequested || state == upgradeStateRunning {
		writeError(w, http.StatusConflict, "An upgrade is already under way")

		return
	}

	// A failed attempt's report and request are cleared, so this attempt's show instead
	for _, file := range []string{upgradeStatusFile(), upgradeRequestFile()} {
		if err := os.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
			writeInternalServerError(w, err)

			return
		}
	}

	if err := os.WriteFile(upgradeRequestFile(), []byte(latest.Tag+"\n"), 0o600); err != nil {
		writeInternalServerError(w, err)

		return
	}

	slog.Info("An upgrade was requested from the dashboard", slog.String("version", latest.Tag), slog.String("user", user.Username))

	writeJSON(w, http.StatusAccepted, currentUpdates())
}
