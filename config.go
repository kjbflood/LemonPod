package main

import (
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Fault names accepted by LEMONPOD_FAULTS and as command arguments.
const (
	Crash         = "crash"
	Complete      = "complete"
	OOM           = "oom"
	CPU           = "cpu"
	Disk          = "disk"
	Liveness      = "liveness"
	Readiness     = "readiness"
	Startup       = "startup"
	Hang          = "hang"
	HTTPError     = "http-error"
	HTTPLatency   = "http-latency"
	IgnoreSigterm = "ignore-sigterm"
	LogSpam       = "log-spam"
	MissingConfig = "missing-config"
	Dependency    = "dependency"
	Permission    = "permission"
	RBAC          = "rbac"
)

var allFaults = []string{
	Crash, Complete, OOM, CPU, Disk, Liveness, Readiness, Startup, Hang, HTTPError,
	HTTPLatency, IgnoreSigterm, LogSpam, MissingConfig, Dependency, Permission, RBAC,
}

type Config struct {
	Port   int
	Faults []string

	Delay    time.Duration // healthy time before the faults start
	Duration time.Duration // how long the faults last; 0 means forever
	Repeat   bool          // alternate between Delay and Duration

	ExitCode      int
	MemoryRateMB  int
	MemoryMaxMB   int // 0 means no cap
	CPUWorkers    int
	DiskPath      string
	DiskRateMB    int
	DiskMaxMB     int // 0 means no cap
	HTTPStatus    int
	ErrorRate     int
	Latency       time.Duration
	LogRate       int
	RequiredEnv   []string
	RequiredFiles []string
	Dependency    string
	WritePath     string
}

// LoadConfig reads the environment. Fault names in args replace LEMONPOD_FAULTS.
// Every problem is reported, not just the first.
func LoadConfig(args []string, getenv func(string) string) (Config, error) {
	var problems []string
	fail := func(format string, a ...any) { problems = append(problems, fmt.Sprintf(format, a...)) }

	str := func(name, def string) string {
		if v := strings.TrimSpace(getenv("LEMONPOD_" + name)); v != "" {
			return v
		}
		return def
	}
	integer := func(name string, def, min, max int) int {
		v := str(name, strconv.Itoa(def))
		n, err := strconv.Atoi(v)
		if err != nil || n < min || n > max {
			fail("LEMONPOD_%s must be a whole number from %d to %d, got %q", name, min, max, v)
			return def
		}
		return n
	}
	duration := func(name, def string) time.Duration {
		v := str(name, def)
		d, err := time.ParseDuration(v)
		if err != nil || d < 0 {
			fail("LEMONPOD_%s must be a duration such as 30s or 5m, got %q", name, v)
		}
		return d
	}

	const maxMB = 1 << 20 // 1 TiB
	c := Config{
		// Not LEMONPOD_PORT: Kubernetes sets that to tcp://... in every pod that
		// shares a namespace with a Service named lemonpod.
		Port:          integer("LISTEN_PORT", 8080, 1, 65535),
		Delay:         duration("DELAY", "0s"),
		Duration:      duration("DURATION", "0s"),
		ExitCode:      integer("EXIT_CODE", 1, 1, 255),
		MemoryRateMB:  integer("MEMORY_RATE_MB", 20, 1, maxMB),
		MemoryMaxMB:   integer("MEMORY_MAX_MB", 1024, 0, maxMB),
		CPUWorkers:    integer("CPU_WORKERS", 1, 1, 1024),
		DiskPath:      str("DISK_PATH", "/tmp/lemonpod"),
		DiskRateMB:    integer("DISK_RATE_MB", 20, 1, maxMB),
		DiskMaxMB:     integer("DISK_MAX_MB", 1024, 0, maxMB),
		HTTPStatus:    integer("HTTP_STATUS", 500, 400, 599),
		ErrorRate:     integer("ERROR_RATE", 100, 0, 100),
		Latency:       duration("LATENCY", "5s"),
		LogRate:       integer("LOG_RATE", 100, 1, 1_000_000),
		RequiredEnv:   splitList(str("REQUIRED_ENV", "")),
		RequiredFiles: splitList(str("REQUIRED_FILES", "")),
		Dependency:    str("DEPENDENCY", "lemonpod-missing-dependency:5432"),
		WritePath:     str("WRITE_PATH", "/etc/lemonpod.lock"),
	}
	if len(c.RequiredEnv) == 0 && len(c.RequiredFiles) == 0 {
		c.RequiredEnv = []string{"DATABASE_URL"}
	}

	repeat, err := strconv.ParseBool(str("REPEAT", "false"))
	if err != nil {
		fail("LEMONPOD_REPEAT must be true or false, got %q", str("REPEAT", ""))
	}
	c.Repeat = repeat
	if c.Repeat && (c.Delay == 0 || c.Duration == 0) {
		fail("LEMONPOD_REPEAT needs both LEMONPOD_DELAY and LEMONPOD_DURATION above zero")
	}
	if _, _, err := net.SplitHostPort(c.Dependency); err != nil {
		fail("LEMONPOD_DEPENDENCY must be host:port, got %q", c.Dependency)
	}

	names := splitList(str("FAULTS", ""))
	if len(args) > 0 {
		names = splitList(strings.Join(args, ","))
	}
	for _, name := range names {
		if !slices.Contains(allFaults, name) {
			fail("unknown fault %q; choose from %s", name, strings.Join(allFaults, ", "))
		} else if !slices.Contains(c.Faults, name) {
			c.Faults = append(c.Faults, name)
		}
	}

	if len(problems) > 0 {
		return c, fmt.Errorf("%s", strings.Join(problems, "; "))
	}
	return c, nil
}

func (c Config) Has(fault string) bool { return slices.Contains(c.Faults, fault) }

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
