package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/gofrs/flock"
	"github.com/spf13/cobra"
	"golang.org/x/mod/semver"
)

const updateCheckInterval = 24 * time.Hour

type updateNoticeCache struct {
	CheckedAt time.Time `json:"checked_at"`
}

// checkForUpdate is best-effort. It never runs for machine output and gives the
// request a tiny grace period; a slow network is silently deferred to tomorrow.
func (a *application) checkForUpdate(ctx context.Context, cmd *cobra.Command) {
	if !a.interactive || !a.terminal || cmd == nil || a.version == "dev" {
		return
	}
	if runtime.GOOS != "windows" && !a.foreground() {
		return
	}
	if a.opts.json || a.opts.lines || a.opts.agent || a.opts.dryRun || a.opts.noInput {
		return
	}
	if machineCommand(cmd) {
		return
	}
	if os.Getenv("CI") != "" || os.Getenv("CONTEXT_DEV_NO_UPDATE_NOTIFIER") != "" {
		return
	}
	current := "v" + strings.TrimPrefix(a.version, "v")
	if !stableVersion(current) {
		return
	}
	if !a.claimUpdateCheck() {
		return
	}
	requestCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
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
	if res.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&release) != nil || !stableVersion(release.Tag) {
		return
	}
	if semver.Compare(current, release.Tag) >= 0 {
		return
	}
	// Install detection can hash the binary, so do it only after a newer release
	// has been confirmed and immediately before rendering a notice.
	hint := "Use the package manager you installed with to upgrade."
	if managedRunningBinary() {
		p, e := planInstall(false)
		if e == nil && p.managed && p.source == "" {
			if !hasReleaseAsset(release) {
				return
			}
			a.offerUpgrade(ctx, current, release, p)
			return
		}
	}
	fmt.Fprintf(a.stderr, "\nUpdate available: %s → %s · %s\n", current, release.Tag, hint)
}

func (a *application) claimUpdateCheck() bool {
	path, err := statePath("update-check.json")
	if err != nil {
		return false
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return false
	}
	l := flock.New(path + ".lock")
	ok, err := l.TryLock()
	if err != nil || !ok {
		return false
	}
	defer l.Unlock()
	cache, _ := readUpdateNoticeCache(path)
	now := a.now()
	if !cache.CheckedAt.IsZero() && now.Sub(cache.CheckedAt) >= 0 && now.Sub(cache.CheckedAt) < updateCheckInterval {
		return false
	}
	return writeUpdateNoticeCache(path, updateNoticeCache{CheckedAt: now}) == nil
}
func stableVersion(v string) bool { return semver.IsValid(v) && semver.Prerelease(v) == "" }
func readUpdateNoticeCache(path string) (updateNoticeCache, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return updateNoticeCache{}, err
	}
	var c updateNoticeCache
	err = json.Unmarshal(b, &c)
	return c, err
}
func writeUpdateNoticeCache(path string, cache updateNoticeCache) error {
	b, err := json.Marshal(cache)
	if err != nil {
		return err
	}
	return atomicWrite(path, b, 0600)
}

func machineCommand(cmd *cobra.Command) bool {
	top := cmd
	for top.Parent() != nil && top.Parent().Parent() != nil {
		top = top.Parent()
	}
	switch top.Name() {
	case "update", "uninstall", "instructions", "schema", "completion", "__complete", "mcp":
		return true
	}
	return false
}
func managedRunningBinary() bool {
	target, err := nativePath()
	if err != nil {
		return false
	}
	source, err := os.Executable()
	if err != nil {
		return false
	}
	marker, err := statePath("binary.sha256")
	if err != nil {
		return false
	}
	return managedExecutable(source, target, marker)
}

func managedExecutable(source, target, marker string) bool {
	info, err := os.Lstat(target)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	target, err = filepath.EvalSymlinks(target)
	if err != nil {
		return false
	}
	source, err = filepath.EvalSymlinks(source)
	if err != nil || source != target {
		return false
	}
	expected, err := os.ReadFile(marker)
	if err != nil {
		return false
	}
	actual, err := fileHash(target)
	return err == nil && string(expected) == actual
}

func hasReleaseAsset(r release) bool {
	name := "context-dev-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	for _, a := range r.Assets {
		if a.Name == name && a.URL == "https://github.com/"+repo+"/releases/download/"+r.Tag+"/"+name && strings.HasPrefix(a.Digest, "sha256:") {
			return true
		}
	}
	return false
}

func (a *application) offerUpgrade(ctx context.Context, current string, r release, p *binaryPlan) {
	if !a.foreground() {
		fmt.Fprintf(a.stderr, "\nUpdate available: %s → %s · Run context-dev update\n", current, r.Tag)
		return
	}
	fmt.Fprintf(a.stderr, "\nUpdate available: %s → %s. Update now? [Y/n] ", current, r.Tag)
	if !a.foreground() || !a.askUpdate(ctx) {
		return
	}
	installCtx, cancel := context.WithTimeout(ctx, a.opts.timeout)
	defer cancel()
	unlock, err := lock(installCtx, "setup")
	if err == nil {
		defer unlock()
		actual, e := fileHash(p.target)
		marker, e2 := os.ReadFile(p.marker)
		if e != nil || e2 != nil || actual != p.prior || string(marker) != p.prior {
			err = fmt.Errorf("installation changed before update")
		} else {
			err = a.installRelease(installCtx, r, p)
		}
	}
	if err == nil {
		fmt.Fprintln(a.stderr, "Updated to "+r.Tag)
	} else {
		fmt.Fprintln(a.stderr, "Update failed:", err)
	}
}
func (a *application) askUpdate(ctx context.Context) bool {
	type result struct {
		line string
		err  error
	}
	ch := make(chan result, 1)
	in := a.in
	go func() { line, err := bufio.NewReader(in).ReadString('\n'); ch <- result{line, err} }()
	select {
	case <-ctx.Done():
		return false
	case r := <-ch:
		if r.err != nil || !strings.HasSuffix(r.line, "\n") {
			return false
		}
		switch strings.ToLower(strings.TrimSpace(r.line)) {
		case "", "y", "yes":
			return true
		}
		return false
	}
}
