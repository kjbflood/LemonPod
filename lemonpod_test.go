package main

import (
	"context"
	"encoding/pem"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func load(t *testing.T, env map[string]string, args ...string) Config {
	t.Helper()
	cfg, err := LoadConfig(args, func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func newApp(cfg Config) *App { return NewApp(cfg, slog.New(slog.DiscardHandler)) }

func status(a *App, path string) int {
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w.Code
}

func TestConfig(t *testing.T) {
	cfg := load(t, nil)
	if len(cfg.Faults) != 0 || cfg.Port != 8080 || cfg.RequiredEnv[0] != "DATABASE_URL" {
		t.Errorf("unexpected defaults: %+v", cfg)
	}
	cfg = load(t, map[string]string{"LEMONPOD_FAULTS": "crash"}, "oom", "cpu,oom")
	if strings.Join(cfg.Faults, ",") != "oom,cpu" {
		t.Errorf("args should replace LEMONPOD_FAULTS without duplicates, got %v", cfg.Faults)
	}

	// Kubernetes adds this for a Service named lemonpod.
	if cfg = load(t, map[string]string{"LEMONPOD_PORT": "tcp://10.0.0.1:8080"}); cfg.Port != 8080 {
		t.Errorf("service link changed the port to %d", cfg.Port)
	}

	for name, value := range map[string]string{
		"FAULTS": "nope", "LISTEN_PORT": "0", "DELAY": "5", "DURATION": "-1s", "REPEAT": "true",
		"EXIT_CODE": "256", "HTTP_STATUS": "200", "ERROR_RATE": "101", "DEPENDENCY": "db",
	} {
		_, err := LoadConfig(nil, func(k string) string {
			if k == "LEMONPOD_"+name {
				return value
			}
			return ""
		})
		if err == nil {
			t.Errorf("LEMONPOD_%s=%s should be rejected", name, value)
		}
	}
}

// Each fault must break its own endpoint only.
func TestEndpointFaults(t *testing.T) {
	paths := []string{"/", "/startupz", "/healthz", "/readyz"}
	for fault, broken := range map[string]string{
		"": "", Startup: "/startupz", Liveness: "/healthz", Readiness: "/readyz", HTTPError: "/",
	} {
		synctest.Test(t, func(t *testing.T) {
			a := newApp(load(t, nil, fault))
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			go a.RunFaults(ctx)
			synctest.Wait()
			for _, path := range paths {
				if got := status(a, path) >= 500; got != (path == broken) {
					t.Errorf("fault %q: %s failing = %v", fault, path, got)
				}
			}
		})
	}
}

func TestSchedule(t *testing.T) {
	for _, tc := range []struct {
		repeat string
		want   []bool // active at 5s, 15s, 35s, 45s
	}{
		{"false", []bool{false, true, false, false}},
		{"true", []bool{false, true, false, true}},
	} {
		synctest.Test(t, func(t *testing.T) {
			a := newApp(load(t, map[string]string{
				"LEMONPOD_DELAY": "10s", "LEMONPOD_DURATION": "20s", "LEMONPOD_REPEAT": tc.repeat,
			}, Readiness))
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			go a.RunFaults(ctx)
			start := time.Now()
			for i, at := range []time.Duration{5, 15, 35, 45} {
				time.Sleep(time.Until(start.Add(at * time.Second)))
				if got := a.Active(Readiness); got != tc.want[i] {
					t.Errorf("repeat=%s at %ds: active = %v", tc.repeat, at, got)
				}
			}
		})
	}
}

func TestHangAndLatencyEndWithWindow(t *testing.T) {
	for _, tc := range []struct {
		fault, path string
		want        time.Duration
	}{
		{Hang, "/healthz", 20 * time.Second},
		{HTTPLatency, "/", 5 * time.Second},
		{HTTPLatency, "/healthz", 0},
	} {
		synctest.Test(t, func(t *testing.T) {
			a := newApp(load(t, map[string]string{"LEMONPOD_DURATION": "20s"}, tc.fault))
			go a.RunFaults(t.Context())
			synctest.Wait()
			start := time.Now()
			if code := status(a, tc.path); code != 200 || time.Since(start) != tc.want {
				t.Errorf("%s %s: %d after %v, want 200 after %v", tc.fault, tc.path, code, time.Since(start), tc.want)
			}
			time.Sleep(time.Minute)
		})
	}
}

func exitCode(a *App) int {
	select {
	case code := <-a.exit:
		return code
	default:
		return -1 // still running
	}
}

func TestExitFaults(t *testing.T) {
	ctx := t.Context()
	env := map[string]string{"LEMONPOD_EXIT_CODE": "3"}

	a := newApp(load(t, env))
	a.crash(ctx)
	if got := exitCode(a); got != 3 {
		t.Errorf("crash exited with %d", got)
	}
	a.complete(ctx)
	if got := exitCode(a); got != 0 {
		t.Errorf("complete exited with %d", got)
	}

	file := filepath.Join(t.TempDir(), "config.yaml")
	env["LEMONPOD_REQUIRED_ENV"], env["LEMONPOD_REQUIRED_FILES"] = "LEMONPOD_TEST_SETTING", file
	a = newApp(load(t, env))
	a.checkConfig(ctx)
	if got := exitCode(a); got != 3 {
		t.Errorf("missing config exited with %d", got)
	}
	t.Setenv("LEMONPOD_TEST_SETTING", "x")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	a.checkConfig(ctx)
	if got := exitCode(a); got != -1 {
		t.Errorf("present config exited with %d", got)
	}

	env["LEMONPOD_WRITE_PATH"] = filepath.Join(t.TempDir(), "missing-dir", "x")
	a = newApp(load(t, env))
	a.writeForbiddenPath(ctx)
	if got := exitCode(a); got != 3 {
		t.Errorf("unwritable path exited with %d", got)
	}
}

func TestDiskFillStopsAtCapAndCleansUp(t *testing.T) {
	dir := t.TempDir()
	a := newApp(load(t, map[string]string{"LEMONPOD_DISK_PATH": dir, "LEMONPOD_DISK_MAX_MB": "3"}))
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { a.fillDisk(ctx); close(done) }()
	size := func() (n int64) {
		files, _ := filepath.Glob(filepath.Join(dir, "*"))
		for _, f := range files {
			if info, err := os.Stat(f); err == nil {
				n += info.Size()
			}
		}
		return n
	}
	for end := time.Now().Add(5 * time.Second); size() < 3*mib && time.Now().Before(end); {
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond)
	if got := size(); got != 3*mib {
		t.Errorf("wrote %d bytes, want 3 MiB", got)
	}
	cancel()
	<-done
	if got := size(); got != 0 {
		t.Errorf("%d bytes left behind", got)
	}
}

func TestDependencyRecovers(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	a := newApp(load(t, map[string]string{"LEMONPOD_DEPENDENCY": listener.Addr().String()}))
	a.dependencyDown.Store(true)
	if got := status(a, "/readyz"); got != 503 {
		t.Errorf("readyz = %d while the dependency is down", got)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go a.checkDependency(ctx)
	for end := time.Now().Add(5 * time.Second); a.dependencyDown.Load() && time.Now().Before(end); {
		time.Sleep(10 * time.Millisecond)
	}
	if got := status(a, "/readyz"); got != 200 {
		t.Errorf("readyz = %d once the dependency is up", got)
	}
}

func TestListPods(t *testing.T) {
	code := http.StatusForbidden
	api := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/namespaces/practice/pods" || r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("unexpected request %s %v", r.URL, r.Header)
		}
		w.WriteHeader(code)
	}))
	defer api.Close()
	dir := t.TempDir()
	ca := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: api.Certificate().Raw})
	for name, data := range map[string]string{"token": "tok\n", "namespace": "practice", "ca.crt": string(ca)} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	u, _ := url.Parse(api.URL)
	if err := listPods(t.Context(), dir, u.Hostname(), u.Port()); err == nil || !strings.Contains(err.Error(), "403") {
		t.Errorf("want a 403 error, got %v", err)
	}
	code = http.StatusOK
	if err := listPods(t.Context(), dir, u.Hostname(), u.Port()); err != nil {
		t.Error(err)
	}
}

func TestMetrics(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newApp(load(t, nil, HTTPError))
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go a.RunFaults(ctx)
		synctest.Wait()
		status(a, "/")
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/metrics", nil))
		for _, line := range []string{
			`lemonpod_fault_active{fault="http-error"} 1`, `lemonpod_http_requests_total{code="500"} 1`,
		} {
			if !strings.Contains(w.Body.String(), line) {
				t.Errorf("metrics lack %s:\n%s", line, w.Body)
			}
		}
	})
}
