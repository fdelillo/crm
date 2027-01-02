package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/web"
)

// safeBuffer is a bytes.Buffer safe for concurrent use: the server logs from its own goroutines.
type safeBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *safeBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *safeBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func mapEnv(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func validEnv() map[string]string {
	return map[string]string{
		"DATABASE_URL":    "postgres://crm_app:x@localhost:5432/crm",
		"AUTH_HMAC_KEY":   "a2tra2tra2tra2tra2tra2tra2tra2tra2tra2tra2s=",    // 32 bytes of 'k'
		"QUOTE_LINK_KEYS": "v1:cXFxcXFxcXFxcXFxcXFxcXFxcXFxcXFxcXFxcXFxcXE=", // 32 bytes of 'q'
		"APP_BASE_URL":    "https://localhost:8443",
		"HTTP_ADDR":       "127.0.0.1:0",
		"METRICS_ADDR":    "127.0.0.1:0",
	}
}

func TestRun_Usage(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"no command", nil},
		{"unknown command", []string{"frobnicate"}},
		{"migrate without direction", []string{"migrate"}},
		{"migrate unknown direction", []string{"migrate", "sideways"}},
		{"tenants without subcommand", []string{"tenants"}},
		{"tenants unknown subcommand", []string{"tenants", "nope"}},
		{"licenses with stray arguments", []string{"licenses", "extra"}},
		{"serve with stray arguments", []string{"serve", "extra"}},
		{"serve with unknown flag", []string{"serve", "-nope"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stderr bytes.Buffer
			err := run(context.Background(), tt.args, mapEnv(validEnv()), io.Discard, &stderr)
			var ue *usageError
			if !errors.As(err, &ue) {
				t.Fatalf("run(%v) = %v, want a *usageError", tt.args, err)
			}
		})
	}
}

// T-005-B402 (ADR-040): whoever receives only the binary gets from it the notices of what it carries to write PDFs: the license of the
// fonts and the one of each library, with the versions of go.mod. It needs no configuration.
func TestRun_LicensesPrintsTheNotices(t *testing.T) {
	var out bytes.Buffer
	if err := run(context.Background(), []string{"licenses"}, mapEnv(nil), &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"SIL OPEN FONT LICENSE Version 1.1", "The Noto Project Authors",
		"The MIT License (MIT)\n\nCopyright (c) 2015 signintech",
		"## github.com/phpdave11/gofpdi", "## github.com/pkg/errors", "Dave Cheney",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the notices do not say %q", want)
		}
	}
	mod, err := os.ReadFile("../../go.mod")
	if err != nil {
		t.Fatal(err)
	}
	for _, module := range []string{"github.com/signintech/gopdf", "github.com/phpdave11/gofpdi", "github.com/pkg/errors"} {
		_, after, found := strings.Cut(string(mod), module+" ")
		version, _, _ := strings.Cut(after, "\n")
		version, _, _ = strings.Cut(version, " ")
		if !found || !strings.Contains(out.String(), "| `"+module+"` | "+version+" |") {
			t.Errorf("the notices do not name %s %q, the version of go.mod", module, version)
		}
	}
}

func TestRun_ServeRequiresConfiguration(t *testing.T) {
	env := validEnv()
	delete(env, "DATABASE_URL")
	err := run(context.Background(), []string{"serve"}, mapEnv(env), io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("run(serve) = %v, want an error naming DATABASE_URL", err)
	}
}

func TestRun_MigrateRequiresMigrationURL(t *testing.T) {
	err := run(context.Background(), []string{"migrate", "status"}, mapEnv(validEnv()), io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "DATABASE_MIGRATION_URL") {
		t.Fatalf("run(migrate status) = %v, want an error naming DATABASE_MIGRATION_URL", err)
	}
}

func TestRun_ReprovisionRolesRejectsExtraArguments(t *testing.T) {
	err := run(context.Background(), []string{"tenants", "reprovision-roles", "extra"}, mapEnv(validEnv()), io.Discard, io.Discard)
	var ue *usageError
	if !errors.As(err, &ue) {
		t.Fatalf("expected usage error, got %v", err)
	}
}

func TestRun_ServeAnswersHealthzAndStopsOnCancel(t *testing.T) {
	stdout := &safeBuffer{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- run(ctx, []string{"serve"}, mapEnv(validEnv()), stdout, io.Discard) }()

	addr := waitForListenAddr(t, stdout, done)
	// No keep-alive: an idle or half-opened pooled connection would delay the graceful shutdown
	// (net/http waits up to 5 s for a connection that never sent a request).
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	resp, err := client.Get("http://" + addr + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || strings.TrimSpace(string(body)) != `{"status":"ok"}` {
		t.Errorf("/healthz: status %d body %q", resp.StatusCode, body)
	}

	resp, err = client.Get("http://" + addr + "/api/v1/no-existe")
	if err != nil {
		t.Fatalf("GET /api/v1/no-existe: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound || resp.Header.Get("Content-Type") != "application/problem+json" {
		t.Errorf("/api/v1/no-existe: status %d content-type %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}

	resp, err = client.Get("http://" + addr + "/login")
	if err != nil {
		t.Fatalf("GET /login: %v", err)
	}
	body, err = io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read /login: %v", err)
	}
	// T-F008 (H-15): serve must use the SPA embedded at Go compile time, with or without a build.
	index, err := fs.ReadFile(web.DistFS(), "index.html")
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if resp.StatusCode != http.StatusServiceUnavailable || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/plain") || string(body) != "La interfaz no está compilada (correr `make web-build`)" {
			t.Errorf("/login without a built SPA: status %d headers %v body %q", resp.StatusCode, resp.Header, body)
		}
	case err != nil:
		t.Fatalf("read embedded index.html: %v", err)
	default:
		if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") || !bytes.Equal(body, index) {
			t.Errorf("/login with a built SPA: status %d headers %v body %q", resp.StatusCode, resp.Header, body)
		}
	}

	// Only web.NewHandler answers a POST on an SPA route with 405 + Allow, built or not: the
	// unavailable stub would answer 503, so this also fails in CI where dist is not built.
	resp, err = client.Post("http://"+addr+"/login", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatalf("POST /login: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed || resp.Header.Get("Allow") != "GET, HEAD" {
		t.Errorf("POST /login: status %d Allow %q, want 405 and GET, HEAD", resp.StatusCode, resp.Header.Get("Allow"))
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("run(serve) = %v after cancel, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("serve did not stop after its context was cancelled")
	}
}

// waitForListenAddr reads the "server listening" log line to learn the ephemeral port.
func waitForListenAddr(t *testing.T, out *safeBuffer, done <-chan error) string {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		for _, l := range strings.Split(out.String(), "\n") {
			var m map[string]any
			if json.Unmarshal([]byte(l), &m) == nil && m["msg"] == "server listening" && m["interface"] != "metrics" {
				if m["listen"] != "http" {
					t.Fatalf("listen = %v, want http (no TLS_* configured)", m["listen"])
				}
				return m["addr"].(string)
			}
		}
		select {
		case err := <-done:
			t.Fatalf("serve exited early: %v\nlogs: %s", err, out.String())
		case <-deadline:
			t.Fatalf("serve never logged its address:\n%s", out.String())
		case <-time.After(10 * time.Millisecond):
		}
	}
}

// The startup log records which proxies are trusted, so a deployment behind a proxy that forgot
// TRUSTED_PROXIES is visible in the first line (plan runbook §12.3, DD-32).
func TestRun_ServeLogsTheTrustedProxies(t *testing.T) {
	for _, tt := range []struct {
		name, value string
		want        []any
	}{
		{"none", "", []any{}},
		{"two", "10.0.0.0/8, 2001:db8::/32", []any{"10.0.0.0/8", "2001:db8::/32"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			env := validEnv()
			env["TRUSTED_PROXIES"] = tt.value
			stdout := &safeBuffer{}
			ctx, cancel := context.WithCancel(context.Background())
			done := make(chan error, 1)
			go func() { done <- run(ctx, []string{"serve"}, mapEnv(env), stdout, io.Discard) }()
			waitForListenAddr(t, stdout, done)
			cancel()
			<-done

			for _, l := range strings.Split(stdout.String(), "\n") {
				var m map[string]any
				if json.Unmarshal([]byte(l), &m) == nil && m["msg"] == "starting" {
					got, ok := m["trusted_proxies"].([]any)
					if !ok || len(got) != len(tt.want) {
						t.Fatalf("trusted_proxies = %v, want %v", m["trusted_proxies"], tt.want)
					}
					for i := range got {
						if got[i] != tt.want[i] {
							t.Errorf("trusted_proxies = %v, want %v", got, tt.want)
						}
					}
					return
				}
			}
			t.Errorf("no \"starting\" log line in:\n%s", stdout.String())
		})
	}
}

func TestRun_ServeRejectsInvalidTrustedProxies(t *testing.T) {
	env := validEnv()
	env["TRUSTED_PROXIES"] = "0.0.0.0/0"
	err := run(context.Background(), []string{"serve"}, mapEnv(env), io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "TRUSTED_PROXIES") {
		t.Fatalf("run(serve) = %v, want an error naming TRUSTED_PROXIES", err)
	}
}
