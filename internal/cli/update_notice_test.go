package cli

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestUpdateNoticeDailyInteractiveOnly(t *testing.T) {
	_ = isolate(t)
	a := testApp(t, nil)
	a.version = "2.0.0"
	a.interactive, a.terminal = true, true
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	a.now = func() time.Time { return now }
	calls := 0
	a.http.Transport = updateTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"tag_name":"v2.1.0"}`)), Header: make(http.Header)}, nil
	})
	var stderr bytes.Buffer
	a.stderr = &stderr
	a.checkForUpdate(context.Background(), command("version", "", 0, 0, nil))
	if calls != 1 || !strings.Contains(stderr.String(), "Update available: v2.0.0 → v2.1.0") {
		t.Fatalf("unexpected first check: calls=%d output=%q", calls, stderr.String())
	}
	stderr.Reset()
	a.checkForUpdate(context.Background(), command("version", "", 0, 0, nil))
	if calls != 1 || stderr.Len() != 0 {
		t.Fatalf("repeated check was not cached: calls=%d output=%q", calls, stderr.String())
	}
	now = now.Add(24 * time.Hour)
	a.checkForUpdate(context.Background(), command("version", "", 0, 0, nil))
	if calls != 2 {
		t.Fatalf("next-day check did not run: %d", calls)
	}
}

func TestUpdateNoticeSkipsMachineAndFailures(t *testing.T) {
	_ = isolate(t)
	a := testApp(t, nil)
	a.version = "2.0.0"
	a.interactive, a.terminal = false, false
	calls := 0
	a.http.Transport = updateTransport(func(*http.Request) (*http.Response, error) { calls++; return nil, context.DeadlineExceeded })
	a.checkForUpdate(context.Background(), command("version", "", 0, 0, nil))
	if calls != 0 {
		t.Fatal("machine output checked for updates")
	}
	a.interactive, a.terminal = true, true
	a.checkForUpdate(context.Background(), command("version", "", 0, 0, nil))
	if calls != 1 {
		t.Fatal("interactive check did not run")
	}
}

func TestUpdateNoticeSkipsCI(t *testing.T) {
	isolate(t)
	t.Setenv("CI", "true")
	a := testApp(t, nil)
	a.version = "2.0.0"
	a.interactive, a.terminal = true, true
	calls := 0
	a.http.Transport = updateTransport(func(*http.Request) (*http.Response, error) { calls++; return nil, nil })
	a.checkForUpdate(context.Background(), command("version", "", 0, 0, nil))
	if calls != 0 {
		t.Fatal("CI checked for updates")
	}
}
