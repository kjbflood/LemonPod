// LemonPod simulates common Kubernetes errors, for troubleshooting practice and
// for checking that alerts fire. See README.md for the faults and settings.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// exitBadConfig is distinct from the simulated exit codes' default, so a typo in
// the settings is not mistaken for a working fault. (EX_USAGE in sysexits.h.)
const exitBadConfig = 64

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cfg, err := LoadConfig(os.Args[1:], os.Getenv)
	if err != nil {
		log.Error("invalid LemonPod configuration", "error", err)
		os.Exit(exitBadConfig)
	}
	os.Exit(run(cfg, log))
}

func run(cfg Config, log *slog.Logger) int {
	app := NewApp(cfg, log)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT)

	server := &http.Server{Addr: fmt.Sprintf(":%d", cfg.Port), Handler: app.Handler()}
	serverErr := make(chan error, 1)
	go func() { serverErr <- server.ListenAndServe() }()
	log.Info("LemonPod started", "port", cfg.Port, "faults", cfg.Faults,
		"delay", cfg.Delay, "duration", cfg.Duration, "repeat", cfg.Repeat)

	faultsDone := make(chan struct{})
	go func() { app.RunFaults(ctx); close(faultsDone) }()

	for {
		select {
		case code := <-app.exit:
			return code
		case err := <-serverErr:
			if !errors.Is(err, http.ErrServerClosed) {
				log.Error("HTTP server failed", "error", err)
				return 1
			}
		case sig := <-signals:
			if sig == syscall.SIGTERM && app.Active(IgnoreSigterm) {
				log.Warn("ignoring SIGTERM; only SIGKILL will stop this container")
				continue
			}
			log.Info("shutting down", "signal", sig.String())
			cancel() // releases hung requests and lets the disk fault delete its file
			stop, done := context.WithTimeout(context.Background(), 5*time.Second)
			defer done()
			_ = server.Shutdown(stop)
			select {
			case <-faultsDone:
			case <-stop.Done():
			}
			return 0
		}
	}
}
