package cli

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

func openBrowser(target string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("/usr/bin/open", target)
	case "windows":
		cmd = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func (a *application) discover(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, e := http.NewRequestWithContext(ctx, "GET", a.issuer+"/.well-known/oauth-authorization-server", nil)
	if e != nil {
		return e
	}
	res, e := a.http.Do(req)
	if e != nil {
		return fmt.Errorf("cannot reach the Context sign-in service")
	}
	defer res.Body.Close()
	var meta struct {
		Issuer    string `json:"issuer"`
		Authorize string `json:"authorization_endpoint"`
		Token     string `json:"token_endpoint"`
		Revoke    string `json:"revocation_endpoint"`
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&meta) != nil ||
		meta.Issuer != a.issuer || meta.Authorize != a.issuer+"/oauth2/authorize" || meta.Token != a.issuer+"/oauth2/token" || meta.Revoke != a.issuer+"/oauth2/revoke" {
		return fmt.Errorf("unexpected Context OAuth metadata. Update the CLI and retry")
	}
	return nil
}

func (a *application) authorize(ctx context.Context, scope string, noOpen bool) (session, error) {
	if e := a.discover(ctx); e != nil {
		return session{}, e
	}
	listener, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return session{}, e
	}
	defer listener.Close()
	host := listener.Addr().String()
	redirect := "http://" + host + "/callback"
	verifier := base64.RawURLEncoding.EncodeToString(randomBytes())
	challenge := sha256.Sum256([]byte(verifier))
	state := base64.RawURLEncoding.EncodeToString(randomBytes())
	params := url.Values{
		"response_type": {"code"}, "client_id": {a.clientID}, "scope": {scope}, "state": {state},
		"audience": {"https://api.context.dev/"}, "redirect_uri": {redirect},
		"code_challenge_method": {"S256"}, "code_challenge": {base64.RawURLEncoding.EncodeToString(challenge[:])},
	}
	result := make(chan string, 1)
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, MaxHeaderBytes: 16384}
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'")
		q := r.URL.Query()
		if r.Host != host || r.Method != "GET" || r.URL.Path != "/callback" || len(q["state"]) != 1 || subtle.ConstantTimeCompare([]byte(q.Get("state")), []byte(state)) != 1 || len(q["code"]) > 1 {
			http.Error(w, "Invalid sign-in response.", 400)
			return
		}
		code := q.Get("code")
		if q.Has("error") {
			code = ""
		}
		select {
		case result <- code:
			fmt.Fprintln(w, "Return to your terminal to finish signing in to Context.dev. You can close this tab.")
		default:
			http.Error(w, "Already handled.", 409)
		}
	})
	stopped := make(chan error, 1)
	go func() { stopped <- server.Serve(listener) }()
	defer server.Close()
	target := a.issuer + "/oauth2/authorize?" + params.Encode()
	if noOpen || a.openBrowser(target) != nil {
		fmt.Fprintln(a.stderr, "Open this link on this computer to sign in:\n"+target)
	} else {
		fmt.Fprintln(a.stderr, "Approve Context.dev in your browser. If it did not open, use login --no-open.")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	select {
	case <-ctx.Done():
		return session{}, problem(3, "LOGIN_TIMEOUT", "Sign-in cancelled or timed out. Run context-dev login again.")
	case err := <-stopped:
		return session{}, err
	case code := <-result:
		stop, done := context.WithTimeout(ctx, 2*time.Second)
		defer done()
		_ = server.Shutdown(stop)
		if code == "" {
			return session{}, problem(3, "LOGIN_DENIED", "Sign-in was declined or cancelled.")
		}
		return a.exchange(ctx, url.Values{"client_id": {a.clientID}, "code": {code}, "grant_type": {"authorization_code"}, "redirect_uri": {redirect}, "code_verifier": {verifier}})
	}
}
func randomBytes() []byte { b := make([]byte, 32); rand.Read(b); return b }

func (a *application) oauthPost(ctx context.Context, path string, v url.Values, dst any) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, e := http.NewRequestWithContext(ctx, "POST", a.issuer+"/oauth2/"+path, strings.NewReader(v.Encode()))
	if e != nil {
		return e
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, e := a.http.Do(req)
	if e != nil {
		return fmt.Errorf("could not reach Context.dev OAuth")
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return problem(3, "OAUTH_REJECTED", fmt.Sprintf("OAuth %s failed (HTTP %d). Check your connection or sign in again.", path, res.StatusCode))
	}
	if dst != nil && json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(dst) != nil {
		return problem(3, "OAUTH_RESPONSE", "Invalid OAuth response. Please sign in again.")
	}
	return nil
}
func (a *application) exchange(ctx context.Context, v url.Values) (session, error) {
	var s session
	if e := a.oauthPost(ctx, "token", v, &s); e != nil {
		return session{}, e
	}
	if s.Token == "" || s.Refresh == "" || !strings.EqualFold(s.Type, "Bearer") || s.Lifetime <= 0 || !containsScope(s.Scope, "data:execute") {
		return session{}, problem(3, "OAUTH_RESPONSE", "Missing or incomplete OAuth grant. Please sign in again.")
	}
	s.ClientID = v.Get("client_id")
	s.Source = "oauth"
	s.Expires = a.now().Add(time.Duration(s.Lifetime) * time.Second)
	return s, nil
}
func (a *application) revoke(ctx context.Context, s session) error {
	if e := a.oauthPost(ctx, "revoke", url.Values{"token": {s.Refresh}, "token_type_hint": {"refresh_token"}, "client_id": {s.ClientID}}, nil); e != nil {
		return problem(3, "REVOKE_FAILED", "Could not confirm revocation. Remove the connection in your Context.dev account.")
	}
	return nil
}
