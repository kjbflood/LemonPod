package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	mib           = 1 << 20
	retryInterval = 5 * time.Second
	serviceAcct   = "/var/run/secrets/kubernetes.io/serviceaccount"
)

// App holds the state shared by the fault workers and the HTTP handlers.
type App struct {
	cfg  Config
	log  *slog.Logger
	exit chan int // a fault sends the process exit code here

	mu     sync.Mutex
	window context.Context // non-nil while the faults are active

	dependencyDown atomic.Bool
	rbacDenied     atomic.Bool
	requests       requestCounter
}

func NewApp(cfg Config, log *slog.Logger) *App {
	return &App{cfg: cfg, log: log, exit: make(chan int, 1)}
}

// Active reports whether a fault is configured and in its active window.
func (a *App) Active(fault string) bool { return a.activeWindow(fault) != nil }

// activeWindow returns a context that ends when the fault does, or nil if the
// fault is not active now.
func (a *App) activeWindow(fault string) context.Context {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.window == nil || a.window.Err() != nil || !a.cfg.Has(fault) {
		return nil
	}
	return a.window
}

// RunFaults runs the schedule: healthy for Delay, faulty for Duration, repeated
// if asked. It returns when the schedule is over or ctx ends.
func (a *App) RunFaults(ctx context.Context) {
	if len(a.cfg.Faults) == 0 {
		return
	}
	for {
		if !sleep(ctx, a.cfg.Delay) {
			return
		}
		a.runWindow(ctx)
		if ctx.Err() != nil || !a.cfg.Repeat {
			return
		}
	}
}

func (a *App) runWindow(ctx context.Context) {
	window, cancel := context.WithCancel(ctx)
	if a.cfg.Duration > 0 {
		window, cancel = context.WithTimeout(ctx, a.cfg.Duration)
	}
	defer cancel()

	workers := map[string]func(context.Context){
		Crash:         a.crash,
		Complete:      a.complete,
		OOM:           a.leakMemory,
		CPU:           a.burnCPU,
		Disk:          a.fillDisk,
		LogSpam:       a.spamLogs,
		MissingConfig: a.checkConfig,
		Dependency:    a.checkDependency,
		Permission:    a.writeForbiddenPath,
		RBAC:          a.listPods,
	}

	// Set before the window opens so readiness never passes in between.
	a.dependencyDown.Store(a.cfg.Has(Dependency))
	a.rbacDenied.Store(a.cfg.Has(RBAC))
	a.mu.Lock()
	a.window = window
	a.mu.Unlock()
	a.log.Warn("faults active", "faults", a.cfg.Faults)

	var wg sync.WaitGroup
	for _, fault := range a.cfg.Faults {
		if work := workers[fault]; work != nil {
			wg.Go(func() { work(window) })
		}
	}
	<-window.Done()
	wg.Wait()
	a.dependencyDown.Store(false)
	a.rbacDenied.Store(false)
	if ctx.Err() == nil {
		a.log.Info("faults ended, healthy again", "faults", a.cfg.Faults)
	}
}

func (a *App) stop(code int) {
	select {
	case a.exit <- code:
	default: // another fault is already ending the process
	}
}

func (a *App) crash(context.Context) {
	a.log.Error("fatal error, exiting", "exit_code", a.cfg.ExitCode)
	a.stop(a.cfg.ExitCode)
}

func (a *App) complete(context.Context) {
	a.log.Info("work finished, exiting", "exit_code", 0)
	a.stop(0)
}

func (a *App) leakMemory(ctx context.Context) {
	var held [][]byte
	total := 0
	for {
		step := a.cfg.MemoryRateMB
		if limit := a.cfg.MemoryMaxMB; limit > 0 {
			step = min(step, limit-total)
		}
		if step == 0 {
			a.log.Warn("memory cap reached, holding; set a lower memory limit to be OOMKilled", "held_mb", total)
			<-ctx.Done()
			break
		}
		block := make([]byte, step*mib)
		for i := 0; i < len(block); i += 4096 {
			block[i] = 1 // touch each page so it counts as used memory
		}
		held = append(held, block)
		total += step
		a.log.Info("allocated memory", "held_mb", total)
		if !sleep(ctx, time.Second) {
			break
		}
	}
	runtime.KeepAlive(held)
	held = nil
	debug.FreeOSMemory()
}

func (a *App) burnCPU(ctx context.Context) {
	// Leave a thread free so the probes still answer.
	if runtime.GOMAXPROCS(0) <= a.cfg.CPUWorkers {
		runtime.GOMAXPROCS(a.cfg.CPUWorkers + 1)
	}
	a.log.Info("burning CPU", "workers", a.cfg.CPUWorkers)
	var wg sync.WaitGroup
	for range a.cfg.CPUWorkers {
		wg.Go(func() {
			for ctx.Err() == nil {
			}
		})
	}
	wg.Wait()
}

func (a *App) fillDisk(ctx context.Context) {
	// The name is stable across container restarts, so a restart reuses the
	// space instead of adding to it, and unique per pod on a shared volume.
	host, _ := os.Hostname()
	path := filepath.Join(a.cfg.DiskPath, "fill-"+host)
	if err := os.MkdirAll(a.cfg.DiskPath, 0o755); err != nil {
		a.log.Error("cannot fill disk", "error", err)
		return
	}
	file, err := os.Create(path)
	if err != nil {
		a.log.Error("cannot fill disk", "error", err)
		return
	}
	defer os.Remove(path)
	defer file.Close()

	block := make([]byte, mib)
	for i := range block {
		block[i] = byte(i)
	}
	total := 0
	for {
		for range a.cfg.DiskRateMB {
			if limit := a.cfg.DiskMaxMB; limit > 0 && total >= limit {
				a.log.Warn("disk cap reached, holding", "written_mb", total)
				<-ctx.Done()
				return
			}
			if _, err := file.Write(block); err != nil {
				a.log.Error("write failed, holding", "written_mb", total, "error", err)
				<-ctx.Done()
				return
			}
			total++
		}
		a.log.Info("wrote to disk", "path", path, "written_mb", total)
		if !sleep(ctx, time.Second) {
			return
		}
	}
}

func (a *App) spamLogs(ctx context.Context) {
	const tick = 100 * time.Millisecond
	start, written := time.Now(), 0
	for sleep(ctx, tick) {
		due := int(time.Since(start).Seconds() * float64(a.cfg.LogRate))
		for ; written < due && ctx.Err() == nil; written++ {
			a.log.Error("simulated log spam: something failed, retrying", "line", written+1)
		}
	}
}

func (a *App) checkConfig(context.Context) {
	var missing []string
	for _, name := range a.cfg.RequiredEnv {
		if os.Getenv(name) == "" {
			missing = append(missing, "environment variable "+name+" is not set")
		}
	}
	for _, path := range a.cfg.RequiredFiles {
		if file, err := os.Open(path); err != nil {
			missing = append(missing, err.Error())
		} else {
			file.Close()
		}
	}
	if len(missing) == 0 {
		a.log.Info("required configuration is present")
		return
	}
	a.log.Error("missing required configuration", "problems", strings.Join(missing, "; "))
	a.stop(a.cfg.ExitCode)
}

func (a *App) writeForbiddenPath(context.Context) {
	file, err := os.OpenFile(a.cfg.WritePath, os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		a.log.Error("cannot write file", "uid", os.Getuid(), "error", err)
		a.stop(a.cfg.ExitCode)
		return
	}
	file.Close()
	a.log.Info("file is writable", "path", a.cfg.WritePath)
}

func (a *App) checkDependency(ctx context.Context) {
	dialer := net.Dialer{Timeout: 3 * time.Second}
	a.retry(ctx, &a.dependencyDown, "dependency "+a.cfg.Dependency, func() error {
		conn, err := dialer.DialContext(ctx, "tcp", a.cfg.Dependency)
		if err == nil {
			conn.Close()
		}
		return err
	})
}

func (a *App) listPods(ctx context.Context) {
	a.retry(ctx, &a.rbacDenied, "Kubernetes API", func() error {
		return listPods(ctx, serviceAcct, os.Getenv("KUBERNETES_SERVICE_HOST"), os.Getenv("KUBERNETES_SERVICE_PORT"))
	})
}

// retry runs check until ctx ends, keeping failing (which readiness reads) up to
// date, so fixing the cause in the cluster makes the pod ready.
func (a *App) retry(ctx context.Context, failing *atomic.Bool, target string, check func() error) {
	for {
		err := check()
		if ctx.Err() != nil {
			return
		}
		failing.Store(err != nil)
		if err != nil {
			a.log.Error("cannot use "+target, "error", err)
		} else {
			a.log.Info("connected to " + target)
		}
		if !sleep(ctx, retryInterval) {
			return
		}
	}
}

// listPods lists the pods in this pod's own namespace with its service account.
func listPods(ctx context.Context, acctDir, host, port string) error {
	if host == "" {
		return errors.New("KUBERNETES_SERVICE_HOST is not set; not running in a cluster")
	}
	read := func(name string) (string, error) {
		b, err := os.ReadFile(filepath.Join(acctDir, name))
		return strings.TrimSpace(string(b)), err
	}
	token, err := read("token")
	if err != nil {
		return err
	}
	namespace, err := read("namespace")
	if err != nil {
		return err
	}
	ca, err := read("ca.crt")
	if err != nil {
		return err
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM([]byte(ca)) {
		return errors.New("no certificate found in the service account's ca.crt")
	}

	url := fmt.Sprintf("https://%s/api/v1/namespaces/%s/pods?limit=1", net.JoinHostPort(host, port), namespace)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}
	defer transport.CloseIdleConnections()
	client := http.Client{Timeout: 5 * time.Second, Transport: transport}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("list pods: %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return nil
}

// sleep waits for d and reports whether ctx is still live.
func sleep(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return ctx.Err() == nil
	}
}
