package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/gofrs/flock"
	"github.com/spf13/cobra"
	"github.com/zalando/go-keyring"
)

const service = "dev.context.cli.v2"

var profileName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)

type session struct {
	Token        string    `json:"access_token"`
	Refresh      string    `json:"refresh_token"`
	Type         string    `json:"token_type"`
	Lifetime     int       `json:"expires_in"`
	Expires      time.Time `json:"expires_at"`
	ClientID     string    `json:"client_id"`
	Scope        string    `json:"scope"`
	Organization string    `json:"organization_id"`
	User         struct {
		Email    string `json:"email"`
		Verified bool   `json:"email_verified"`
	} `json:"user"`
	Source string `json:"-"`
}

type vault interface {
	read(string) (session, error)
	save(string, session) error
	remove(string) error
}
type systemVault struct{}

func (systemVault) read(name string) (session, error) {
	var token session
	raw, e := keyring.Get(service, name)
	if e != nil {
		return token, e
	}
	if json.Unmarshal([]byte(raw), &token) != nil || token.Token == "" || token.Refresh == "" || token.ClientID == "" {
		return session{}, errors.New("invalid saved login")
	}
	token.Source = "oauth"
	return token, nil
}
func (systemVault) save(name string, s session) error {
	data, e := json.Marshal(s)
	if e != nil {
		return e
	}
	return keyring.Set(service, name, string(data))
}
func (systemVault) remove(name string) error {
	err := keyring.Delete(service, name)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}

func statePath(parts ...string) (string, error) {
	dir, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(append([]string{dir, "context-dev-v2"}, parts...)...), nil
}
func exists(path string) bool { _, e := os.Lstat(path); return e == nil }

func legacySearch() bool {
	home, e := os.UserHomeDir()
	if e != nil {
		return true
	}
	marker, e := statePath("online-search")
	if e != nil {
		return true
	}
	if exists(marker) {
		return false
	}
	oldConfig := filepath.Join(home, ".config", "context-dev", "config.json")
	if cfg, e := os.UserConfigDir(); e == nil && exists(filepath.Join(cfg, "context-dev", "config.json")) {
		return true
	}
	return exists(oldConfig) || exists(filepath.Join(home, ".local", "share", "okibi", "clis", "context-dev"))
}
func lock(ctx context.Context, name string) (func(), error) {
	file, e := statePath("locks", name+".lock")
	if e != nil {
		return nil, e
	}
	if e = os.MkdirAll(filepath.Dir(file), 0700); e != nil {
		return nil, e
	}
	l := flock.New(file)
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	ok, e := l.TryLockContext(ctx, 100*time.Millisecond)
	if e != nil || !ok {
		return nil, fmt.Errorf("could not lock %s. Retry when the other command finishes", name)
	}
	return func() { _ = l.Unlock() }, nil
}

func (a *application) profile() string {
	if a.opts.profile != "" {
		return a.opts.profile
	}
	return "default"
}
func containsScope(scope, expected string) bool {
	return slices.Contains(strings.Fields(scope), expected)
}
func keyringError() error {
	return problem(3, "KEYRING_UNAVAILABLE", "Cannot access the OS credential store. Unlock the keyring or use CONTEXT_DEV_API_KEY.")
}
func (a *application) credential(ctx context.Context, force bool, previous string) (session, error) {
	if a.opts.anonymous {
		return session{Source: "anonymous"}, nil
	}
	if key := strings.TrimSpace(os.Getenv("CONTEXT_DEV_API_KEY")); key != "" && a.opts.profile == "" {
		return session{Token: key, Source: "environment"}, nil
	}
	name := a.profile()
	marker, e := statePath("profiles", name)
	if e != nil {
		return session{}, e
	}
	if _, e = os.Stat(marker); errors.Is(e, fs.ErrNotExist) {
		if a.opts.profile != "" {
			return session{}, problem(3, "AUTH_REQUIRED", "Profile not found. Run context-dev login --profile "+name+".")
		}
		return session{Source: "anonymous"}, nil
	} else if e != nil {
		return session{}, e
	}
	release, e := lock(ctx, "oauth-"+name)
	if e != nil {
		return session{}, e
	}
	defer release()
	s, e := a.auth.read(name)
	if e != nil {
		return session{}, keyringError()
	}
	if (!force || previous != s.Token) && s.Expires.After(a.now().Add(time.Minute)) {
		return s, nil
	}
	next, e := a.exchange(ctx, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {s.Refresh}, "client_id": {s.ClientID}})
	if e != nil {
		return session{}, e
	}
	if s.Organization != "" && next.Organization != s.Organization {
		return session{}, signIn("Account changed.")
	}
	if e = a.auth.save(name, next); e != nil {
		return session{}, keyringError()
	}
	return next, nil
}
func (a *application) login() *cobra.Command {
	var noOpen bool
	var grants requestedAccess
	c := command("login", "Connect your Context.dev account in a browser", 0, 0, func(c *cobra.Command, _ []string) error {
		for _, v := range []string{grants.batches, grants.monitors} {
			if v != "" && v != "read" && v != "write" {
				return invalid("Choose read or write for --batches and --monitors")
			}
		}
		return a.signIn(c.Context(), noOpen, grants)
	})
	c.Flags().BoolVar(&noOpen, "no-open", false, "Show the link without opening a browser (requires loopback access)")
	c.Flags().StringVar(&grants.batches, "batches", "", "Add batch and batch webhook access (read or write)")
	c.Flags().StringVar(&grants.monitors, "monitors", "", "Add monitor and monitor webhook access (read or write)")
	c.Flags().BoolVar(&grants.usage, "usage", false, "Also grant logs:read for usage and request logs")
	c.Example = "  context-dev login\n  context-dev login --usage --profile work\n  context-dev login --monitors read --batches write"
	return c
}

func oauthUnavailable() error {
	return problem(3, "OAUTH_UNCONFIGURED", "This build has no OAuth app ID. Use an official release or set CONTEXT_DEV_OAUTH_CLIENT_ID to a registered public client.")
}

func (a *application) signIn(ctx context.Context, noOpen bool, grants requestedAccess) error {
	if a.opts.noInput || a.opts.anonymous || a.opts.json || a.opts.lines {
		return invalid("Browser sign-in requires user interaction. Use CONTEXT_DEV_API_KEY in automation.")
	}
	if a.clientID == "" {
		return oauthUnavailable()
	}
	name := a.profile()
	marker, e := statePath("profiles", name)
	if e != nil {
		return e
	}
	release, e := lock(ctx, "oauth-"+name)
	if e != nil {
		return e
	}
	defer release()
	if e = os.MkdirAll(filepath.Dir(marker), 0700); e != nil {
		return e
	}
	previous, e := a.auth.read(name)
	if e != nil && !errors.Is(e, keyring.ErrNotFound) {
		return keyringError()
	}
	if previous.ClientID != a.clientID || !exists(marker) {
		previous = session{}
	}
	scope := grants.scopes(previous.Scope)
	if containsScope(scope, "logs:read") {
		fmt.Fprintln(a.stderr, "Usage access also allows reading organization request logs.")
	}
	token, e := a.authorize(ctx, scope, noOpen)
	if e != nil {
		return e
	}
	for _, want := range strings.Fields(scope) {
		if want != "profile" && !hasAccess(token.Scope, want) {
			_ = a.revoke(ctx, token)
			return problem(3, "INCOMPLETE_GRANT", "The sign-in did not grant "+want+". Your saved login is unchanged.")
		}
	}
	if e = a.auth.save(name, token); e != nil {
		_ = a.revoke(ctx, token)
		return keyringError()
	}
	if e = atomicWrite(marker, nil, 0600); e != nil {
		_ = a.revoke(ctx, token)
		_ = a.auth.remove(name)
		return e
	}
	msg := "Signed in to Context.dev · " + name
	if token.Organization != "" {
		msg += " · " + token.Organization
	}
	if os.Getenv("CONTEXT_DEV_API_KEY") != "" {
		msg += "\nCONTEXT_DEV_API_KEY remains active unless you pass --profile " + name
	}
	return a.report(identity(token, name), msg)
}
func (a *application) logout() *cobra.Command {
	var all bool
	c := command("logout", "Revoke a browser session and clear its saved credentials", 0, 0, func(c *cobra.Command, _ []string) error {
		if all && a.opts.profile != "" || a.opts.anonymous {
			return invalid("Choose a profile or --all to log out")
		}
		if e := a.clearSessions(c.Context(), all); e != nil {
			return e
		}
		msg := "Saved login cleared."
		if os.Getenv("CONTEXT_DEV_API_KEY") != "" {
			msg += " CONTEXT_DEV_API_KEY is still set in your shell."
		}
		return a.report(object{"signed_out": true, "environment_key": os.Getenv("CONTEXT_DEV_API_KEY") != ""}, msg)
	})
	c.Flags().BoolVar(&all, "all", false, "Sign out of all saved profiles")
	return c
}
func (a *application) clearSessions(ctx context.Context, all bool) error {
	dir, e := statePath("profiles")
	if e != nil {
		return e
	}
	entries, e := os.ReadDir(dir)
	if errors.Is(e, fs.ErrNotExist) {
		return nil
	}
	if e != nil {
		return e
	}
	var errs []error
	for _, f := range entries {
		name := f.Name()
		if !profileName.MatchString(name) || !all && a.profile() != name {
			continue
		}
		release, e := lock(ctx, "oauth-"+name)
		if e != nil {
			return e
		}
		s, readErr := a.auth.read(name)
		if readErr == nil {
			if e := a.revoke(ctx, s); e != nil {
				errs = append(errs, e)
			}
		} else if !errors.Is(readErr, keyring.ErrNotFound) {
			errs = append(errs, keyringError())
		}
		if e := a.auth.remove(name); e != nil {
			errs = append(errs, keyringError())
		} else if e := os.Remove(filepath.Join(dir, name)); e != nil && !errors.Is(e, fs.ErrNotExist) {
			errs = append(errs, e)
		}
		release()
	}
	return errors.Join(errs...)
}
func identity(s session, name string) object {
	result := object{"source": s.Source, "authenticated": s.Token != ""}
	if s.Source == "oauth" {
		result["profile"] = name
		result["organization_id"] = s.Organization
		result["scopes"] = strings.Fields(s.Scope)
		if s.User.Verified {
			result["email"] = s.User.Email
		}
	}
	return result
}
func (a *application) status(who bool) *cobra.Command {
	use, summary := "status", "Show version, login, usage and agent setup"
	if who {
		use = "whoami"
		summary = "Show active credential source and account"
	}
	return command(use, summary, 0, 0, func(c *cobra.Command, _ []string) error {
		cred, e := a.credential(c.Context(), false, "")
		if e != nil {
			return e
		}
		result := identity(cred, a.profile())
		text := "Credentials  " + cred.Source
		if cred.Source == "anonymous" {
			text += "\nBasic web search and HTML or Markdown scraping are available."
		}
		if cred.Source == "oauth" {
			text += " · " + a.profile() + " · " + cred.Organization
			if cred.User.Verified {
				text += " · " + cred.User.Email
			}
		}
		if !who {
			result["version"] = a.version
			text = "context-dev " + a.version + "\n" + text
			state, e := a.integrationStatus()
			if e != nil {
				return e
			}
			result["integrations"] = state
			text += fmt.Sprintf("\nAgent integrations  %d managed entries", len(state))
			if cred.Token != "" {
				usage, e := a.request(c.Context(), "usage", object{})
				if e == nil {
					result["usage"] = usage
					text += fmt.Sprintf("\nCredits remaining  %v", usage["credits_remaining"])
				} else {
					result["usage_error"] = e.Error()
					text += "\n" + e.Error()
				}
			}
		}
		return a.report(result, text)
	})
}
