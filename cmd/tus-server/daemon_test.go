package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDefaultDaemonPaths(t *testing.T) {
	paths := defaultDaemonPaths("/var/lib/sfs")
	if paths.pidFile != "/var/lib/sfs/run/tus-server.pid" {
		t.Fatalf("pidFile = %q", paths.pidFile)
	}
	if paths.stdoutFile != "/var/lib/sfs/logs/tus-server.out.log" {
		t.Fatalf("stdoutFile = %q", paths.stdoutFile)
	}
	if paths.stderrFile != "/var/lib/sfs/logs/tus-server.err.log" {
		t.Fatalf("stderrFile = %q", paths.stderrFile)
	}
}

func TestResolveDaemonPathsOverrides(t *testing.T) {
	paths := resolveDaemonPaths("/data", "/tmp/pid.pid", "", "/tmp/err.log")
	if paths.pidFile != "/tmp/pid.pid" {
		t.Fatalf("pidFile = %q", paths.pidFile)
	}
	if paths.stdoutFile != "/data/logs/tus-server.out.log" {
		t.Fatalf("stdoutFile = %q", paths.stdoutFile)
	}
	if paths.stderrFile != "/tmp/err.log" {
		t.Fatalf("stderrFile = %q", paths.stderrFile)
	}
}

func TestEnsureDaemonDirs(t *testing.T) {
	base := t.TempDir()
	paths := daemonPaths{
		pidFile:    filepath.Join(base, "run", "p.pid"),
		stdoutFile: filepath.Join(base, "logs", "o.log"),
		stderrFile: filepath.Join(base, "logs", "e.log"),
	}
	if err := ensureDaemonDirs(paths); err != nil {
		t.Fatalf("ensureDaemonDirs() error = %v", err)
	}
	for _, dir := range []string{filepath.Dir(paths.pidFile), filepath.Dir(paths.stdoutFile)} {
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			t.Fatalf("dir %s not created", dir)
		}
	}
}

func TestInspectPIDFileStates(t *testing.T) {
	base := t.TempDir()
	missing := filepath.Join(base, "missing.pid")
	status, _, err := inspectPIDFile(missing)
	if err != nil {
		t.Fatalf("inspect missing error = %v", err)
	}
	if status != daemonStatusStopped {
		t.Fatalf("missing status = %v", status)
	}

	invalid := filepath.Join(base, "invalid.pid")
	if err := os.WriteFile(invalid, []byte("not-a-pid"), 0o644); err != nil {
		t.Fatalf("WriteFile invalid error = %v", err)
	}
	status, _, err = inspectPIDFile(invalid)
	if err != nil {
		t.Fatalf("inspect invalid error = %v", err)
	}
	if status != daemonStatusStale {
		t.Fatalf("invalid status = %v", status)
	}

	live := filepath.Join(base, "live.pid")
	if err := os.WriteFile(live, []byte(fmt.Sprintf("%d", os.Getpid())), 0o644); err != nil {
		t.Fatalf("WriteFile live error = %v", err)
	}
	status, _, err = inspectPIDFile(live)
	if err != nil {
		t.Fatalf("inspect live error = %v", err)
	}
	if status != daemonStatusRunning {
		t.Fatalf("live status = %v", status)
	}
}

func TestWaitForProcessExitTimesOutForRunningProcess(t *testing.T) {
	if ok := waitForProcessExit(os.Getpid(), 200*time.Millisecond); ok {
		t.Fatal("expected timeout for current running pid")
	}
}
