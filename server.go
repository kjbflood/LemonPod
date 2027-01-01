package main

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"net/http"
	"os"
	"slices"
	"sync"
	"time"
)

// Handler serves app traffic on /, the three probes and Prometheus metrics.
func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", a.serveRoot)
	mux.HandleFunc("GET /startupz", a.probe(func() bool { return !a.Active(Startup) }))
	mux.HandleFunc("GET /healthz", a.probe(func() bool { return !a.Active(Liveness) }))
	mux.HandleFunc("GET /readyz", a.probe(func() bool {
		return !a.Active(Readiness) && !a.dependencyDown.Load() && !a.rbacDenied.Load()
	}))
	mux.HandleFunc("GET /metrics", a.serveMetrics)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if window := a.activeWindow(Hang); window != nil {
			select {
			case <-window.Done():
			case <-r.Context().Done():
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}

func (a *App) probe(ok func() bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if ok() {
			fmt.Fprintln(w, "ok")
			return
		}
		a.log.Warn("probe failing", "path", r.URL.Path)
		http.Error(w, "failing", http.StatusServiceUnavailable)
	}
}

func (a *App) serveRoot(w http.ResponseWriter, r *http.Request) {
	if window := a.activeWindow(HTTPLatency); window != nil {
		select {
		case <-time.After(a.cfg.Latency):
		case <-window.Done():
		case <-r.Context().Done():
			return
		}
	}
	status := http.StatusOK
	if a.Active(HTTPError) && rand.IntN(100) < a.cfg.ErrorRate {
		status = a.cfg.HTTPStatus
		a.log.Error("request failed", "path", r.URL.Path, "status", status)
	}
	a.requests.add(status)
	host, _ := os.Hostname()
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	fmt.Fprintf(w, "LemonPod %s: %d %s\n", host, status, http.StatusText(status))
}

func (a *App) serveMetrics(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	fmt.Fprintln(w, "# HELP lemonpod_fault_active Whether a configured fault is active now.")
	fmt.Fprintln(w, "# TYPE lemonpod_fault_active gauge")
	for _, fault := range a.cfg.Faults {
		value := 0
		if a.Active(fault) {
			value = 1
		}
		fmt.Fprintf(w, "lemonpod_fault_active{fault=%q} %d\n", fault, value)
	}
	fmt.Fprintln(w, "# HELP lemonpod_http_requests_total Requests to / by status code.")
	fmt.Fprintln(w, "# TYPE lemonpod_http_requests_total counter")
	counts := a.requests.snapshot()
	for _, code := range slices.Sorted(maps.Keys(counts)) {
		fmt.Fprintf(w, "lemonpod_http_requests_total{code=\"%d\"} %d\n", code, counts[code])
	}
}

type requestCounter struct {
	mu     sync.Mutex
	counts map[int]int
}

func (c *requestCounter) add(code int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.counts == nil {
		c.counts = map[int]int{}
	}
	c.counts[code]++
}

func (c *requestCounter) snapshot() map[int]int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return maps.Clone(c.counts)
}
