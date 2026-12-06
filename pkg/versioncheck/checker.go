package versioncheck

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	cacheFileName = "version_cache"
	cacheInterval = 24 * time.Hour
	httpTimeout   = 5 * time.Second
	githubAPI     = "https://api.github.com/repos/zhaojunlucky/nadleeh/releases/latest"
)

var (
	mu     sync.Mutex
	cached *cachedVersion
)

type cachedVersion struct {
	Latest string `json:"latest"`
	TS     string `json:"ts"`
}

type githubRelease struct {
	TagName string `json:"tag_name"`
}

// cacheDir returns ~/.nadleeh/
func cacheDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".nadleeh")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	return dir, nil
}

func cachePath() (string, error) {
	d, err := cacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, cacheFileName), nil
}

// ReadCache reads the cached latest version. Returns "" if stale or missing.
func ReadCache() string {
	mu.Lock()
	defer mu.Unlock()

	if cached != nil {
		ts, err := time.Parse(time.RFC3339, cached.TS)
		if err == nil && time.Since(ts) < cacheInterval {
			return cached.Latest
		}
	}

	path, err := cachePath()
	if err != nil {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var cv cachedVersion
	if err := json.Unmarshal(data, &cv); err != nil {
		return ""
	}
	ts, err := time.Parse(time.RFC3339, cv.TS)
	if err != nil || time.Since(ts) >= cacheInterval {
		return ""
	}
	cached = &cv
	return cached.Latest
}

// writeCache writes the version to cache file
func writeCache(version string) {
	mu.Lock()
	defer mu.Unlock()

	cv := cachedVersion{
		Latest: version,
		TS:     time.Now().UTC().Format(time.RFC3339),
	}
	cached = &cv

	path, err := cachePath()
	if err != nil {
		return
	}
	data, err := json.Marshal(&cv)
	if err != nil {
		return
	}
	//nolint:errcheck
	os.WriteFile(path, data, 0600)
}

// FetchLatest fetches the latest version from GitHub. Returns "" on failure.
func FetchLatest() string {
	client := &http.Client{Timeout: httpTimeout}
	resp, err := client.Get(githubAPI)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ""
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return ""
	}
	var release githubRelease
	if err := json.Unmarshal(body, &release); err != nil {
		return ""
	}
	return strings.TrimPrefix(release.TagName, "v")
}

// greaterVersion returns true if v1 > v2 using semver-like numeric comparison.
func greaterVersion(v1, v2 string) bool {
	parts1 := strings.Split(v1, ".")
	parts2 := strings.Split(v2, ".")
	maxLen := len(parts1)
	if len(parts2) > maxLen {
		maxLen = len(parts2)
	}
	for i := 0; i < maxLen; i++ {
		var n1, n2 int
		if i < len(parts1) {
			//nolint:errcheck
			fmt.Sscanf(parts1[i], "%d", &n1)
		}
		if i < len(parts2) {
			//nolint:errcheck
			fmt.Sscanf(parts2[i], "%d", &n2)
		}
		if n1 > n2 {
			return true
		}
		if n2 > n1 {
			return false
		}
	}
	return false
}

// ClearCache clears the cached version so next startup fetches fresh.
func ClearCache() {
	mu.Lock()
	cached = nil
	mu.Unlock()

	path, err := cachePath()
	if err != nil {
		return
	}
	//nolint:errcheck
	os.Remove(path)
}

// CheckAndWarn checks for a newer version and prints a warning if one exists.
// It never blocks startup: reads cache first, fetches async if stale.
func CheckAndWarn(currentVersion string) {
	latest := ReadCache()
	if latest != "" {
		if greaterVersion(latest, currentVersion) {
			fmt.Fprintf(os.Stderr, "⚠️  A newer version is available (%s). Run 'nadleeh upgrade' to update.\n", latest)
		}
		return
	}

	// Cache stale — fetch in background, print only if newer
	go func() {
		latest := FetchLatest()
		if latest == "" {
			return
		}
		writeCache(latest)
		if greaterVersion(latest, currentVersion) {
			fmt.Fprintf(os.Stderr, "⚠️  A newer version is available (%s). Run 'nadleeh upgrade' to update.\n", latest)
		}
	}()
}
