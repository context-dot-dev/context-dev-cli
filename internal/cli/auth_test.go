package cli

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/zalando/go-keyring"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeVault struct {
	mu       sync.Mutex
	values   map[string]session
	failSave bool
}

func (v *fakeVault) read(name string) (session, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	s, ok := v.values[name]
	if !ok {
		return session{}, keyring.ErrNotFound
	}
	return s, nil
}
func (v *fakeVault) save(name string, s session) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.failSave {
		return fmt.Errorf("locked")
	}
	if v.values == nil {
		v.values = map[string]session{}
	}
	v.values[name] = s
	return nil
}
func (v *fakeVault) remove(name string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	delete(v.values, name)
	return nil
}

func TestBrowserOAuth(t *testing.T) {
	dir := isolate(t)
	var authorize url.Values
	var sequence []string
	var mu sync.Mutex
	var revoked atomic.Bool
	var issuer string
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		sequence = append(sequence, r.URL.Path)
		switch r.URL.Path {
		case "/.well-known/oauth-authorization-server":
			json.NewEncoder(w).Encode(object{"issuer": issuer, "authorization_endpoint": issuer + "/oauth2/authorize", "token_endpoint": issuer + "/oauth2/token", "revocation_endpoint": issuer + "/oauth2/revoke"})
		case "/oauth2/token":
			if r.Method != "POST" || r.FormValue("client_secret") != "" || r.FormValue("client_id") != "ctxt_app_test" {
				t.Error("invalid public client request")
			}
			if r.FormValue("grant_type") != "authorization_code" || r.FormValue("code") != "test-code" || r.FormValue("redirect_uri") != authorize.Get("redirect_uri") {
				t.Error("code/redirect not bound to request")
			}
			verifier := r.FormValue("code_verifier")
			hash := sha256.Sum256([]byte(verifier))
			if len(verifier) < 43 || base64.RawURLEncoding.EncodeToString(hash[:]) != authorize.Get("code_challenge") {
				t.Error("PKCE mismatch")
			}
			fmt.Fprint(w, `{"token_type":"Bearer","access_token":"opaque-access","refresh_token":"opaque-refresh","expires_in":3600,"scope":"data:execute profile logs:read batches:write monitors:read","organization_id":"org-id","user":{"email":"test@example.com","email_verified":true}}`)
		case "/v1/org/usage":
			if r.Header.Get("Authorization") != "Bearer opaque-access" {
				t.Error("missing OAuth bearer")
			}
			fmt.Fprint(w, `{"credits_remaining":42}`)
		case "/oauth2/revoke":
			if r.FormValue("token") != "opaque-refresh" {
				t.Error("wrong token revoked")
			}
			revoked.Store(true)
		default:
			t.Errorf("unexpected endpoint %s", r.URL.Path)
		}
	})
	a := testApp(t, handler)
	issuer = a.issuer
	a.auth = &fakeVault{}
	a.openBrowser = func(target string) error {
		u, e := url.Parse(target)
		if e != nil {
			return e
		}
		mu.Lock()
		authorize = u.Query()
		mu.Unlock()
		if u.Path != "/oauth2/authorize" || authorize.Get("code_challenge_method") != "S256" || len(authorize.Get("state")) < 32 || authorize.Get("audience") != "https://api.context.dev/" || authorize.Get("scope") != "data:execute profile logs:read batches:write monitors:read" {
			t.Fatal("incorrect authorization request")
		}
		redirect := authorize.Get("redirect_uri")
		if !strings.HasPrefix(redirect, "http://127.0.0.1:") || !strings.HasSuffix(redirect, "/callback") {
			t.Fatal("unsafe redirect", redirect)
		}
		for _, q := range []string{"?state=wrong&code=attacker", "?state=" + authorize.Get("state") + "&state=evil&code=test-code", "?state=" + authorize.Get("state") + "&code=test-code"} {
			res, err := http.Get(redirect + q)
			if err != nil {
				return err
			}
			res.Body.Close()
			if (res.StatusCode == 200) != (q == "?state="+authorize.Get("state")+"&code=test-code") {
				t.Fatal("state validation failed", q)
			}
		}
		return nil
	}
	raw, stderr := invoke(t, a, 0, "login", "--usage", "--profile", "work", "--batches", "write", "--monitors", "read")
	if !strings.Contains(stderr, "logs") || !strings.Contains(raw, "org-id") {
		t.Fatal(raw, stderr)
	}
	t.Setenv("CONTEXT_DEV_API_KEY", "other-key")
	me, _ := invoke(t, a, 0, "whoami", "--profile", "work", "--json")
	if decode(t, me)["email"] != "test@example.com" {
		t.Error(me)
	}
	if who, _ := invoke(t, a, 0, "whoami", "--json"); decode(t, who)["source"] != "environment" {
		t.Error(who)
	}
	usage, _ := invoke(t, a, 0, "usage", "--profile", "work", "--json")
	if !strings.Contains(usage, "42") {
		t.Fatal(usage)
	}
	for _, s := range []string{raw, stderr, me, usage} {
		if strings.Contains(s, "opaque-") {
			t.Fatal("leaked credential")
		}
	}
	filepath.WalkDir(dir, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() {
			b, _ := os.ReadFile(path)
			if strings.Contains(string(b), "opaque-") {
				t.Error("token stored on disk")
			}
		}
		return nil
	})
	invoke(t, a, 0, "logout", "--all")
	if !revoked.Load() {
		t.Fatal("no revoke")
	}
	invoke(t, a, 3, "whoami", "--profile", "work")
	mu.Lock()
	defer mu.Unlock()
	if strings.Join(sequence, " ") != "/.well-known/oauth-authorization-server /oauth2/token /v1/org/usage /oauth2/revoke" {
		t.Error(sequence)
	}
}

func TestConcurrentRefreshAndRejectedAccess(t *testing.T) {
	isolate(t)
	var calls atomic.Int32
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth2/token":
			n := calls.Add(1)
			if r.FormValue("grant_type") != "refresh_token" || r.FormValue("refresh_token") != fmt.Sprintf("refresh%d", n-1) {
				t.Errorf("refresh token reuse at %d", n)
			}
			fmt.Fprintf(w, `{"access_token":"access%d","refresh_token":"refresh%d","scope":"data:execute","token_type":"Bearer","expires_in":3600}`, n, n)
		case "/v1/search":
			if r.Header.Get("Authorization") == "Bearer access1" {
				w.WriteHeader(401)
				return
			}
			if r.Header.Get("Authorization") != "Bearer access2" {
				t.Error("unexpected credentials")
			}
			fmt.Fprint(w, `{"results":[]}`)
		default:
			t.Error("unexpected request", r.URL.Path)
		}
	})
	a.opts.timeout = 5 * time.Second
	a.auth = &fakeVault{}
	a.auth.save("default", session{Token: "access0", Refresh: "refresh0", ClientID: "ctxt_app_test", Source: "oauth"})
	path, _ := statePath("profiles", "default")
	if err := atomicWrite(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, e := a.request(context.Background(), "search", object{"query": "test", "limit": 1, "index": object{"id": "web"}}); e != nil {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	if calls.Load() != 2 {
		t.Fatalf("expected one expiry and one 401 refresh, got %d", calls.Load())
	}
	_, stderr := invoke(t, a, 3, "usage", "--agent")
	if obj(decode(t, stderr)["error"])["code"] != "INSUFFICIENT_SCOPE" {
		t.Fatal(stderr)
	}
}

func TestAccountGuidance(t *testing.T) {
	isolate(t)
	a := testApp(t, nil)
	for _, tc := range []struct {
		args []string
		hint string
	}{
		{[]string{"usage"}, "context-dev login --usage"},
		{[]string{"usage", "history", "--profile", "work"}, "context-dev login --usage --profile work"},
		{[]string{"whoami", "--profile", "work"}, "context-dev login --profile work"},
		{[]string{"usage", "history", "--anonymous"}, "Remove --anonymous"},
		{[]string{"search", "test", "--index", "news", "--anonymous"}, "Remove --anonymous"},
	} {
		stdout, stderr := invoke(t, a, 3, append(tc.args, "--agent")...)
		f := obj(decode(t, stderr)["error"])
		if stdout != "" || f["code"] != "AUTH_REQUIRED" || !strings.Contains(stringVal(f["message"]), tc.hint) {
			t.Fatalf("%v: %s %s", tc.args, stdout, stderr)
		}
	}
}

func TestOAuthRefusesUnexpectedMetadataAndAutomation(t *testing.T) {
	isolate(t)
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"issuer":"https://unexpected.example","authorization_endpoint":"https://unexpected.example/authorize"}`)
	})
	a.auth = &fakeVault{}
	a.openBrowser = func(string) error { t.Fatal("unexpected browser"); return nil }
	invoke(t, a, 1, "login")
	invoke(t, a, 2, "login", "--agent")
	invoke(t, a, 2, "login", "--anonymous")
	invoke(t, a, 2, "init", "--no-input", "--browser")
	a.clientID = ""
	invoke(t, a, 3, "login")
}

func TestNoKeyFallbackOnMissingOrBrokenProfile(t *testing.T) {
	isolate(t)
	a := testApp(t, nil)
	a.auth = &fakeVault{}
	path, _ := statePath("profiles", "default")
	if e := atomicWrite(path, nil, 0600); e != nil {
		t.Fatal(e)
	}
	invoke(t, a, 3, "search", "example")
	t.Setenv("CONTEXT_DEV_API_KEY", "environment")
	invoke(t, a, 3, "search", "test", "--profile", "absent")
	if s, _ := invoke(t, a, 0, "whoami", "--json", "--anonymous"); decode(t, s)["source"] != "anonymous" {
		t.Error(s)
	}
}
