package cli

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestUpdatePrompt(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		status      int
		good        bool
		install     bool
	}{{"enter", "\n", 200, true, true}, {"yes", "y\n", 200, true, true}, {"no", "n\n", 200, true, false}, {"invalid", "wat\n", 200, true, false}, {"eof", "", 200, true, false}, {"bad digest", "\n", 200, false, false}, {"http failure", "\n", 500, true, false}} {
		t.Run(tc.name, func(t *testing.T) {
			home := isolate(t)
			target := filepath.Join(home, ".local", "bin", "context-dev")
			old := []byte("old")
			writeTestFile(t, target, string(old))
			marker, _ := statePath("binary.sha256")
			writeTestFile(t, marker, digest(old))
			p := &binaryPlan{target: target, marker: marker, prior: digest(old), managed: true}
			a := testApp(t, nil)
			a.interactive = true
			a.opts.timeout = time.Second
			a.in = strings.NewReader(tc.input)
			var err bytes.Buffer
			a.stderr = &err
			name := "context-dev-" + runtime.GOOS + "-" + runtime.GOARCH
			if runtime.GOOS == "windows" {
				name += ".exe"
			}
			body := []byte("new")
			sum := digest(body)
			if !tc.good {
				sum = "bad"
			}
			r := release{Tag: "v2.1.0"}
			r.Assets = []struct {
				Name   string `json:"name"`
				Digest string `json:"digest"`
				URL    string `json:"browser_download_url"`
			}{{Name: name, Digest: "sha256:" + sum, URL: "https://github.com/" + repo + "/releases/download/v2.1.0/" + name}}
			requests := 0
			a.http.Transport = updateTransport(func(*http.Request) (*http.Response, error) {
				requests++
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(bytes.NewReader(body)), Header: make(http.Header)}, nil
			})
			a.offerUpgrade(context.Background(), "v2.0.0", r, p)
			got := textFile(t, target)
			if tc.install && got != "new" {
				t.Fatalf("got=%q stderr=%q requests=%d", got, err.String(), requests)
			}
			if !tc.install && got != "old" {
				t.Fatalf("got=%q stderr=%q requests=%d", got, err.String(), requests)
			}
			if !strings.Contains(err.String(), "[Y/n]") {
				t.Fatal(err.String())
			}
			if tc.install && !strings.Contains(err.String(), "Updated to v2.1.0") {
				t.Fatal(err.String())
			}
			if (tc.status != 200 || !tc.good) && !strings.Contains(err.String(), "Update failed:") {
				t.Fatal(err.String())
			}
		})
	}
}

func TestUpdatePromptSafety(t *testing.T) {
	t.Run("partial and canceled do not download", func(t *testing.T) {
		home := isolate(t)
		target := filepath.Join(home, ".local", "bin", "context-dev")
		writeTestFile(t, target, "old")
		marker, _ := statePath("binary.sha256")
		writeTestFile(t, marker, digest([]byte("old")))
		p := &binaryPlan{target: target, marker: marker, prior: digest([]byte("old")), managed: true}
		a := testApp(t, nil)
		a.interactive = true
		a.opts.timeout = time.Second
		calls := 0
		a.http.Transport = updateTransport(func(*http.Request) (*http.Response, error) { calls++; return nil, nil })
		a.in = strings.NewReader("y")
		a.offerUpgrade(context.Background(), "v2.0.0", release{Tag: "v2.1.0"}, p)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		a.in = strings.NewReader("\n")
		a.offerUpgrade(ctx, "v2.0.0", release{Tag: "v2.1.0"}, p)
		if calls != 0 || textFile(t, target) != "old" {
			t.Fatal("unsafe prompt installed")
		}
	})
}
