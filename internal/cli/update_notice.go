package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

const updateCheckInterval = 24 * time.Hour

type updateNoticeCache struct {
	CheckedAt time.Time `json:"checked_at"`
	Latest    string    `json:"latest,omitempty"`
}

// checkForUpdate is deliberately best-effort: an update lookup must never make
// a command slower or less reliable. It only runs for an interactive terminal,
// never writes to stdout, and caches both successful and failed attempts daily.
func (a *application) checkForUpdate(ctx context.Context) {
	if !a.interactive || !a.terminal || a.version == "dev" || os.Getenv("CONTEXT_DEV_NO_UPDATE_NOTIFIER") != "" {
		return
	}
	current := "v" + strings.TrimPrefix(a.version, "v")
	if !semver.IsValid(current) {
		return
	}
	path, err := statePath("update-check.json")
	if err != nil {
		return
	}
	cache, _ := readUpdateNoticeCache(path)
	if !cache.CheckedAt.IsZero() && a.now().Sub(cache.CheckedAt) < updateCheckInterval {
		return
	}
	// Record the attempt before the network request so offline users get at most
	// one timeout per day too.
	cache.CheckedAt = a.now()
	_ = writeUpdateNoticeCache(path, cache)

	requestCtx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(requestCtx, http.MethodGet, latestRelease, nil)
	if err != nil {
		return
	}
	res, err := a.http.Do(req)
	if err != nil {
		return
	}
	defer res.Body.Close()
	var release release
	if res.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&release) != nil || !semver.IsValid(release.Tag) {
		return
	}
	cache.Latest = release.Tag
	_ = writeUpdateNoticeCache(path, cache)
	if semver.Compare(current, release.Tag) > 0 || semver.Compare(current, release.Tag) == 0 {
		return
	}
	fmt.Fprintf(a.stderr, "\nUpdate available: %s → %s\nRun `context-dev update` to check your install, or set CONTEXT_DEV_NO_UPDATE_NOTIFIER=1 to disable this notice.\n\n", a.version, release.Tag)
}

func readUpdateNoticeCache(path string) (updateNoticeCache, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return updateNoticeCache{}, err
	}
	var cache updateNoticeCache
	if err := json.Unmarshal(b, &cache); err != nil {
		return updateNoticeCache{}, err
	}
	return cache, nil
}

func writeUpdateNoticeCache(path string, cache updateNoticeCache) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	b, err := json.Marshal(cache)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0600)
}
