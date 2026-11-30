package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// withVersion runs a test as if this build were the given version
func withVersion(t *testing.T, value string) {
	saved := version
	version = value

	t.Cleanup(func() { version = saved })
}

func TestIsNewerVersion(t *testing.T) {
	cases := []struct {
		running, tag string
		newer        bool
	}{
		{"v0.2.0", "v0.3.0", true},
		{"v0.2.0", "v0.10.0", true},
		{"v0.3.0", "v0.3.0", false},
		{"v0.3.0", "v0.2.9", false},
		{"v0.3.0-rc.1", "v0.3.0", true},
		{"v0.3.0", "", false},
		{"v0.3.0", "latest", false},
		{"dev", "v9.0.0", false},
	}

	for _, c := range cases {
		withVersion(t, c.running)

		if isNewerVersion(c.tag) != c.newer {
			t.Errorf("running %s, %q newer is %v", c.running, c.tag, !c.newer)
		}
	}
}

func TestLatestRelease(t *testing.T) {
	withVersion(t, "v0.3.0")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/owner/name/releases/latest" || r.Header.Get("User-Agent") != "Mailstead/v0.3.0" {
			http.Error(w, "unexpected request", http.StatusBadRequest)

			return
		}

		w.Write([]byte(`{"tag_name": "v0.4.0", "html_url": "https://example.com/v0.4.0", "assets": [{"name": "install.sh", "size": 3, "digest": "sha256:abc"}]}`))
	}))

	defer server.Close()

	savedURL, savedRepository := releaseURL, repository
	releaseURL, repository = server.URL+"/repos/%s/releases/latest", "owner/name"

	t.Cleanup(func() { releaseURL, repository = savedURL, savedRepository })

	latest, err := latestRelease(context.Background())

	if err != nil {
		t.Fatal(err)
	}

	if latest.Tag != "v0.4.0" || latest.URL != "https://example.com/v0.4.0" || len(latest.Assets) != 1 || latest.Assets[0].Digest != "sha256:abc" {
		t.Fatalf("the release is %+v", latest)
	}
}

func TestDownloadAsset(t *testing.T) {
	payload := []byte("#!/bin/sh\necho installed\n")
	sum := sha256.Sum256(payload)
	checksum := "sha256:" + hex.EncodeToString(sum[:])

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(payload)
	}))

	defer server.Close()

	cases := map[string]struct {
		asset releaseAsset
		ok    bool
	}{
		"matching":          {releaseAsset{Name: "install.sh", URL: server.URL, Size: int64(len(payload)), Digest: checksum}, true},
		"another checksum":  {releaseAsset{Name: "install.sh", URL: server.URL, Size: int64(len(payload)), Digest: "sha256:" + hex.EncodeToString(make([]byte, 32))}, false},
		"no checksum":       {releaseAsset{Name: "install.sh", URL: server.URL, Size: int64(len(payload))}, false},
		"longer than said":  {releaseAsset{Name: "install.sh", URL: server.URL, Size: int64(len(payload)) - 1, Digest: checksum}, false},
		"shorter than said": {releaseAsset{Name: "install.sh", URL: server.URL, Size: int64(len(payload)) + 1, Digest: checksum}, false},
		"another name":      {releaseAsset{Name: "other.sh", URL: server.URL, Size: int64(len(payload)), Digest: checksum}, false},
	}

	for name, c := range cases {
		path := filepath.Join(t.TempDir(), "install.sh")
		err := downloadAsset(context.Background(), &release{Tag: "v0.4.0", Assets: []releaseAsset{c.asset}}, "install.sh", path)

		if (err == nil) != c.ok {
			t.Errorf("%s: ok is %v, got error %v", name, c.ok, err)
		}

		if data, _ := os.ReadFile(path); c.ok && string(data) != string(payload) {
			t.Errorf("%s: downloaded %q", name, data)
		}
	}
}

// withDataDir runs a test with an empty data directory of its own
func withDataDir(t *testing.T) {
	saved := dataDir
	dataDir = t.TempDir()

	t.Cleanup(func() { dataDir = saved })
}

func TestCurrentUpgrade(t *testing.T) {
	withVersion(t, "v0.3.0")

	now := time.Now()
	old := now.Add(-time.Hour)

	cases := map[string]struct {
		status  *upgradeStatus
		request *time.Time
		state   string
	}{
		"nothing asked for":           {nil, nil, upgradeStateIdle},
		"just requested":              {nil, &now, upgradeStateRequested},
		"requested but never started": {nil, &old, upgradeStateFailed},
		"running":                     {&upgradeStatus{State: upgradeStateRunning, Version: "v0.4.0", UpdatedAt: now}, nil, upgradeStateRunning},
		"running for too long":        {&upgradeStatus{State: upgradeStateRunning, Version: "v0.4.0", UpdatedAt: old}, nil, upgradeStateFailed},
		"failed":                      {&upgradeStatus{State: upgradeStateFailed, Version: "v0.4.0", Error: "no network", UpdatedAt: old}, nil, upgradeStateFailed},
		"failed before the version":   {&upgradeStatus{State: upgradeStateFailed, Error: "no network", UpdatedAt: old}, nil, upgradeStateFailed},
		"about this version already":  {&upgradeStatus{State: upgradeStateFailed, Version: "v0.3.0", Error: "no network", UpdatedAt: old}, nil, upgradeStateIdle},
	}

	for name, c := range cases {
		withDataDir(t)

		if c.status != nil {
			data, _ := json.Marshal(c.status)
			os.WriteFile(upgradeStatusFile(), data, 0o644)
		}

		if c.request != nil {
			os.WriteFile(upgradeRequestFile(), []byte("v0.4.0\n"), 0o600)
			os.Chtimes(upgradeRequestFile(), *c.request, *c.request)
		}

		if state := currentUpgrade().State; state != c.state {
			t.Errorf("%s: the state is %s, not %s", name, state, c.state)
		}
	}
}

// The upgrade process runs as root in a directory the unprivileged service owns, so a link the service leaves at the
// status file's name must be replaced, not written through
func TestWriteUpgradeStatusReplacesLinks(t *testing.T) {
	withDataDir(t)

	victim := filepath.Join(t.TempDir(), "victim")
	os.WriteFile(victim, []byte("keep"), 0o600)

	if err := os.Symlink(victim, upgradeStatusFile()); err != nil {
		t.Fatal(err)
	}

	writeUpgradeStatus(upgradeStatus{State: upgradeStateRunning, Version: "v0.4.0"})

	if data, _ := os.ReadFile(victim); string(data) != "keep" {
		t.Fatalf("the link's target was written: %q", data)
	}

	info, err := os.Lstat(upgradeStatusFile())

	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0o644 {
		t.Fatalf("the status file is %v, %v", info, err)
	}

	var status upgradeStatus

	if data, _ := os.ReadFile(upgradeStatusFile()); json.Unmarshal(data, &status) != nil || status.State != upgradeStateRunning || status.UpdatedAt.IsZero() {
		t.Fatalf("the status is %+v", status)
	}

	if matches, _ := filepath.Glob(filepath.Join(dataDir, "upgrade-status-*")); len(matches) > 0 {
		t.Fatalf("temporary files were left behind: %v", matches)
	}
}
