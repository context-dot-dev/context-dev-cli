package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/mod/semver"
)

const repo = "context-dot-dev/context-dev-cli"
const latestRelease = "https://api.github.com/repos/" + repo + "/releases/latest"

type binaryPlan struct {
	source, target, marker, message, prior string
	managed                                bool
	legacyLink                             string
}

func nativePath() (string, error) {
	home, e := os.UserHomeDir()
	if e != nil {
		return "", e
	}
	if runtime.GOOS == "windows" {
		return filepath.Join(home, ".local", "bin", "context-dev.exe"), nil
	}
	return filepath.Join(home, ".local", "bin", "context-dev"), nil
}

func fileHash(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	stat, e := f.Stat()
	if e != nil {
		return "", e
	}
	if !stat.Mode().IsRegular() || stat.Size() > 128<<20 {
		return "", fmt.Errorf("expected a regular CLI binary")
	}
	h := sha256.New()
	if _, e := io.Copy(h, f); e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
func sameBinary(a, b string) bool {
	left, e := os.Stat(a)
	if e != nil {
		return false
	}
	right, e := os.Stat(b)
	if e != nil {
		return false
	}
	if os.SameFile(left, right) {
		return true
	}
	if left.Size() != right.Size() {
		return false
	}
	lh, e := fileHash(a)
	if e != nil {
		return false
	}
	rh, e := fileHash(b)
	return e == nil && lh == rh
}

// Only the exact managed v1 link can be replaced, after an explicit migration.
// No command provided by a previous installation is ever run.
func legacyTarget(path string) (string, bool) {
	link, err := os.Readlink(path)
	if err != nil || !filepath.IsAbs(link) || filepath.Clean(link) != link {
		return "", false
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", false
	}
	version := filepath.Dir(link)
	if filepath.Base(link) != "context-dev" || filepath.Dir(version) != filepath.Join(home, ".local", "share", "okibi", "clis", "context-dev", "versions") || !regexp.MustCompile(`^[0-9]+$`).MatchString(filepath.Base(version)) {
		return "", false
	}
	for _, file := range []string{link, filepath.Join(version, ".okibi-update")} {
		if info, err := os.Lstat(file); err != nil || !info.Mode().IsRegular() {
			return "", false
		}
	}
	return link, true
}

func planInstall(migrate bool) (*binaryPlan, error) {
	target, e := nativePath()
	if e != nil {
		return nil, e
	}
	source, e := os.Executable()
	if e != nil {
		return nil, e
	}
	marker, e := statePath("binary.sha256")
	if e != nil {
		return nil, e
	}
	plan := &binaryPlan{target: target, source: source, marker: marker, message: "Install context-dev at " + target}
	if !exists(target) {
		return plan, nil
	}
	st, e := os.Lstat(target)
	if e != nil {
		return nil, e
	}
	if link, ok := legacyTarget(target); ok {
		if !migrate {
			return nil, invalid("Older local-search installation at %s. Audit scripts before using init --migrate to replace its link and allow online search.", target)
		}
		plan.legacyLink = link
		plan.message = "Replace old CLI link at " + target + " with the native executable"
		return plan, nil
	}
	if st.Mode().IsRegular() {
		hash, e := fileHash(target)
		if e != nil {
			return nil, e
		}
		expected, err := os.ReadFile(marker)
		plan.prior = hash
		if err == nil && string(expected) == hash {
			plan.managed = true
			plan.message = "Update managed binary at " + target
		}
	}
	if sameBinary(source, target) {
		plan.message = "Already installed at " + target
		plan.source = ""
		return plan, nil
	}
	if !plan.managed {
		return nil, fmt.Errorf("refusing to replace unmanaged file %s. Check context-dev doctor, remove the old install with its owner or use --skip-install", target)
	}
	return plan, nil
}
func (p binaryPlan) apply() error {
	if p.source == "" {
		return nil
	}
	b, e := os.ReadFile(p.source)
	if e != nil {
		return e
	}
	return p.install(b)
}
func (p binaryPlan) install(b []byte) error {
	var old []byte
	if p.legacyLink != "" {
		if link, ok := legacyTarget(p.target); !ok || link != p.legacyLink {
			return fmt.Errorf("legacy link changed during installation")
		}
	} else if p.prior == "" {
		if exists(p.target) {
			return fmt.Errorf("installation path is no longer empty")
		}
	} else {
		st, e := os.Lstat(p.target)
		if e != nil || !st.Mode().IsRegular() {
			return fmt.Errorf("installation path changed")
		}
		old, e = os.ReadFile(p.target)
		if e != nil || digest(old) != p.prior {
			return fmt.Errorf("installed binary changed during setup")
		}
	}
	if e := replaceExecutable(p.target, p.prior, b); e != nil {
		return e
	}
	if e := atomicWrite(p.marker, []byte(digest(b)), 0600); e != nil {
		if p.legacyLink != "" {
			if err := os.Remove(p.target); err == nil {
				if err := os.Symlink(p.legacyLink, p.target); err != nil {
					return fmt.Errorf("could not restore legacy link: %w", err)
				}
			}
		} else if old != nil {
			_ = atomicWrite(p.target, old, 0755)
		} else {
			_ = os.Remove(p.target)
		}
		return e
	}
	return nil
}
func (p binaryPlan) pathHelp() string {
	if runtime.GOOS == "windows" {
		return "Add " + filepath.Dir(p.target) + " to your user PATH and reopen the terminal."
	}
	return "Add this to your shell profile and reopen the terminal:\n  export PATH=\"$HOME/.local/bin:$PATH\""
}

type release struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Name   string `json:"name"`
		Digest string `json:"digest"`
		URL    string `json:"browser_download_url"`
	} `json:"assets"`
}

func (a *application) update() *cobra.Command {
	var check, yes bool
	c := command("update", "Check for and install the latest managed binary", 0, 0, func(c *cobra.Command, _ []string) error {
		ctx, cancel := context.WithTimeout(c.Context(), a.opts.timeout)
		defer cancel()
		req, e := http.NewRequestWithContext(ctx, "GET", latestRelease, nil)
		if e != nil {
			return e
		}
		res, e := a.http.Do(req)
		if e != nil {
			return e
		}
		defer res.Body.Close()
		var r release
		if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&r) != nil || !semver.IsValid(r.Tag) {
			return fmt.Errorf("could not verify the latest release")
		}
		current := "v" + strings.TrimPrefix(a.version, "v")
		available := semver.IsValid(current) && semver.Compare(current, r.Tag) < 0
		msg := fmt.Sprintf("Installed %s · latest %s", a.version, r.Tag)
		if check || !available {
			return a.report(object{"version": a.version, "latest": r.Tag, "update_available": available}, msg)
		}
		releaseLock, e := lock(ctx, "setup")
		if e != nil {
			return e
		}
		defer releaseLock()
		p, e := planInstall(false)
		if e != nil {
			return e
		}
		if !p.managed || p.source != "" {
			return fmt.Errorf("use your original package manager to update this installation")
		}
		if !yes && !a.confirm(msg+". Update?") {
			return invalid("Update cancelled. Use --yes to confirm.")
		}
		name := "context-dev-" + runtime.GOOS + "-" + runtime.GOARCH
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		for _, asset := range r.Assets {
			if asset.Name != name || asset.URL != "https://github.com/"+repo+"/releases/download/"+r.Tag+"/"+name || !strings.HasPrefix(asset.Digest, "sha256:") {
				continue
			}
			dl, e := http.NewRequestWithContext(ctx, "GET", asset.URL, nil)
			if e != nil {
				return e
			}
			// This request carries no Context.dev token. Follow GitHub's release CDN redirect only over TLS.
			client := *a.http
			client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
				if req.URL.Scheme != "https" || len(via) > 4 {
					return fmt.Errorf("unsafe download redirect")
				}
				return nil
			}
			resp, e := client.Do(dl)
			if e != nil {
				return e
			}
			defer resp.Body.Close()
			if resp.StatusCode != 200 {
				return fmt.Errorf("download failed (HTTP %d)", resp.StatusCode)
			}
			b, e := readBounded(resp.Body, 128<<20)
			if e != nil {
				return e
			}
			if len(b) == 0 || "sha256:"+digest(b) != asset.Digest {
				return fmt.Errorf("release digest mismatch. Installation unchanged")
			}
			if e = p.install(b); e != nil {
				return e
			}
			return a.report(object{"installed": r.Tag}, "Updated to "+r.Tag)
		}
		return fmt.Errorf("no verified release for this platform")
	})
	c.Flags().BoolVar(&check, "check", false, "Check only")
	c.Flags().BoolVarP(&yes, "yes", "y", false, "Approve update")
	return c
}

// splitManualPaths sets aside PATH lines that uninstall can't remove safely, so
// a profile that was linked or edited after setup never blocks the rest.
func splitManualPaths(m manifest, items []entry) (rest []entry, manual []string) {
	for _, item := range items {
		if item.Kind == "path" {
			if _, err := prepare(maps.Clone(m), []entry{item}, true); err != nil {
				delete(m, item.key())
				// Look through a link, but never read a pipe or a huge file.
				var b []byte
				target, err := filepath.EvalSymlinks(item.Path)
				if err == nil {
					b, _, _, err = inspectFile(target)
				}
				if err != nil || bytes.Contains(b, []byte(shellMarker)) {
					manual = append(manual, item.Path)
				}
				continue
			}
		}
		rest = append(rest, item)
	}
	return rest, manual
}

func (a *application) uninstall() *cobra.Command {
	var purge, yes bool
	c := command("uninstall", "Remove this managed binary and undo personal agent setup", 0, 0, func(c *cobra.Command, _ []string) error {
		releaseLock, e := lock(c.Context(), "setup")
		if e != nil {
			return e
		}
		defer releaseLock()
		p, e := planInstall(false)
		if e != nil {
			return e
		}
		if !p.managed || p.source != "" {
			return invalid("This installation is not managed. Use setup undo, then remove it with the original package manager.")
		}
		m, e := readState()
		if e != nil {
			return e
		}
		targets, _, e := targets("uninstall", setupFlags{scope: "user"}, m)
		if e != nil {
			return e
		}
		targets, manual := splitManualPaths(m, targets)
		changes, e := prepare(m, targets, true)
		if e != nil {
			return e
		}
		msg := fmt.Sprintf("Remove %s and undo %d personal integration changes", p.target, len(changes))
		var profiles []string
		for _, ch := range changes {
			if ch.Kind == "path" {
				profiles = append(profiles, ch.Path)
			}
		}
		if len(profiles) > 0 {
			msg += " (including the PATH line in " + strings.Join(profiles, " and ") + ", which other tools in " + filepath.Dir(p.target) + " may use)"
		}
		if purge {
			msg += " and revoke all saved OAuth sessions"
		}
		result, note := object{"removed": true}, ""
		if len(manual) > 0 {
			note = "\nLeft " + strings.Join(manual, " and ") + " alone because it changed after setup. Remove the lines from " + shellMarker + "start to " + shellMarker + "end yourself."
			result["manual_cleanup"] = manual
		}
		if a.opts.dryRun {
			return a.report(object{"plan": msg + note}, msg+note)
		}
		if !yes && !a.confirm(msg+"?") {
			return invalid("Uninstall cancelled. Use --yes to confirm.")
		}
		if purge {
			if e = a.clearSessions(c.Context(), true); e != nil {
				return e
			}
		}
		if e = applyChanges(changes, m); e != nil {
			return e
		}
		if current, e := fileHash(p.target); e != nil || current != p.prior {
			return fmt.Errorf("binary changed during uninstall")
		}
		if e = removeExecutable(p.target, p.prior); e != nil {
			return e
		}
		if e = os.Remove(p.marker); e != nil {
			return e
		}
		return a.report(result, "Removed the managed CLI. Project rules are unchanged."+note)
	})
	c.Annotations = map[string]string{"preview": "yes"}
	c.Flags().BoolVar(&purge, "purge", false, "Also revoke and remove all saved OAuth sessions")
	c.Flags().BoolVarP(&yes, "yes", "y", false, "Approve uninstall")
	return c
}

func (a *application) installRelease(ctx context.Context, r release, quiet bool) error {
	releaseLock, e := lock(ctx, "setup")
	if e != nil {
		return e
	}
	defer releaseLock()
	p, e := planInstall(false)
	if e != nil || !p.managed || p.source != "" {
		return e
	}
	name := "context-dev-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	for _, asset := range r.Assets {
		if asset.Name != name || asset.URL != "https://github.com/"+repo+"/releases/download/"+r.Tag+"/"+name || !strings.HasPrefix(asset.Digest, "sha256:") {
			continue
		}
		req, e := http.NewRequestWithContext(ctx, "GET", asset.URL, nil)
		if e != nil {
			return e
		}
		resp, e := a.http.Do(req)
		if e != nil {
			return e
		}
		b, e := readBounded(resp.Body, 128<<20)
		resp.Body.Close()
		if e != nil {
			return e
		}
		if len(b) == 0 || "sha256:"+digest(b) != asset.Digest {
			return fmt.Errorf("release digest mismatch. Installation unchanged")
		}
		return p.install(b)
	}
	return fmt.Errorf("no verified release for this platform")
}
