package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	daemonlib "github.com/sevlyar/go-daemon"

	"tus-real-word/internal/server/config"
)

type daemonOptions struct {
	configPath  string
	pidFile     string
	stdoutFile  string
	stderrFile  string
	stopTimeout time.Duration
}

type daemonPaths struct {
	pidFile    string
	stdoutFile string
	stderrFile string
}

type daemonRuntimeStatus int

const (
	daemonStatusRunning daemonRuntimeStatus = iota
	daemonStatusStopped
	daemonStatusStale
)

func runDaemon(args []string, stdout io.Writer, stderr io.Writer, getenv func(string) string) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "daemon: missing subcommand (start|stop|status|restart)")
		return 2
	}

	switch args[0] {
	case "start":
		opts, err := parseDaemonStartFlags(args[1:], stderr)
		if err != nil {
			fmt.Fprintf(stderr, "daemon start: %v\n", err)
			return 2
		}
		return runDaemonStart(opts, stdout, stderr, getenv)
	case "stop":
		opts, err := parseDaemonStopFlags(args[1:], stderr)
		if err != nil {
			fmt.Fprintf(stderr, "daemon stop: %v\n", err)
			return 2
		}
		return runDaemonStop(opts, stdout, stderr, getenv)
	case "status":
		opts, err := parseDaemonStatusFlags(args[1:], stderr)
		if err != nil {
			fmt.Fprintf(stderr, "daemon status: %v\n", err)
			return 2
		}
		return runDaemonStatus(opts, stdout, stderr, getenv)
	case "restart":
		opts, err := parseDaemonStartFlags(args[1:], stderr)
		if err != nil {
			fmt.Fprintf(stderr, "daemon restart: %v\n", err)
			return 2
		}
		if code := runDaemonStop(opts, stdout, stderr, getenv); code > 1 {
			return code
		}
		return runDaemonStart(opts, stdout, stderr, getenv)
	default:
		fmt.Fprintf(stderr, "daemon: unknown subcommand: %s\n", args[0])
		return 2
	}
}

func parseDaemonStartFlags(args []string, stderr io.Writer) (daemonOptions, error) {
	fs := newFlagSet("daemon start", stderr)
	configPath := bindConfigFlag(fs)
	pidFile := fs.String("pid-file", "", "Path to daemon PID file")
	stdoutFile := fs.String("stdout-file", "", "Path to daemon stdout log file")
	stderrFile := fs.String("stderr-file", "", "Path to daemon stderr log file")
	stopTimeout := fs.Duration("stop-timeout", 10*time.Second, "Timeout before SIGKILL in stop/restart")
	if err := fs.Parse(args); err != nil {
		return daemonOptions{}, err
	}
	if fs.NArg() != 0 {
		return daemonOptions{}, fmt.Errorf("unexpected args: %s", strings.Join(fs.Args(), " "))
	}
	if *stopTimeout <= 0 {
		return daemonOptions{}, errors.New("stop-timeout must be > 0")
	}
	return daemonOptions{
		configPath:  *configPath,
		pidFile:     strings.TrimSpace(*pidFile),
		stdoutFile:  strings.TrimSpace(*stdoutFile),
		stderrFile:  strings.TrimSpace(*stderrFile),
		stopTimeout: *stopTimeout,
	}, nil
}

func parseDaemonStopFlags(args []string, stderr io.Writer) (daemonOptions, error) {
	fs := newFlagSet("daemon stop", stderr)
	configPath := bindConfigFlag(fs)
	pidFile := fs.String("pid-file", "", "Path to daemon PID file")
	stopTimeout := fs.Duration("stop-timeout", 10*time.Second, "Timeout to wait before SIGKILL")
	if err := fs.Parse(args); err != nil {
		return daemonOptions{}, err
	}
	if fs.NArg() != 0 {
		return daemonOptions{}, fmt.Errorf("unexpected args: %s", strings.Join(fs.Args(), " "))
	}
	if *stopTimeout <= 0 {
		return daemonOptions{}, errors.New("stop-timeout must be > 0")
	}
	return daemonOptions{
		configPath:  *configPath,
		pidFile:     strings.TrimSpace(*pidFile),
		stopTimeout: *stopTimeout,
	}, nil
}

func parseDaemonStatusFlags(args []string, stderr io.Writer) (daemonOptions, error) {
	fs := newFlagSet("daemon status", stderr)
	configPath := bindConfigFlag(fs)
	pidFile := fs.String("pid-file", "", "Path to daemon PID file")
	if err := fs.Parse(args); err != nil {
		return daemonOptions{}, err
	}
	if fs.NArg() != 0 {
		return daemonOptions{}, fmt.Errorf("unexpected args: %s", strings.Join(fs.Args(), " "))
	}
	return daemonOptions{
		configPath: *configPath,
		pidFile:    strings.TrimSpace(*pidFile),
	}, nil
}

func runDaemonStart(opts daemonOptions, stdout io.Writer, stderr io.Writer, getenv func(string) string) int {
	cfg, err := config.Load(getenv, opts.configPath)
	if err != nil {
		fmt.Fprintf(stderr, "load config failed: %v\n", err)
		return 1
	}

	paths := resolveDaemonPaths(cfg.DataDir, opts.pidFile, opts.stdoutFile, opts.stderrFile)
	if !daemonlib.WasReborn() {
		if err := ensureDaemonDirs(paths); err != nil {
			fmt.Fprintf(stderr, "prepare daemon paths failed: %v\n", err)
			return 1
		}

		status, pid, err := inspectPIDFile(paths.pidFile)
		if err != nil {
			fmt.Fprintf(stderr, "check daemon status failed: %v\n", err)
			return 1
		}
		if status == daemonStatusRunning {
			fmt.Fprintf(stderr, "daemon already running pid=%d\n", pid)
			return 1
		}
		if status == daemonStatusStale {
			_ = os.Remove(paths.pidFile)
		}
	}

	workDir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "resolve working directory failed: %v\n", err)
		return 1
	}

	ctx := &daemonlib.Context{
		PidFileName: paths.pidFile,
		PidFilePerm: 0o644,
		LogFileName: paths.stderrFile,
		LogFilePerm: 0o644,
		WorkDir:     workDir,
		Umask:       0o027,
	}

	child, err := ctx.Reborn()
	if err != nil {
		fmt.Fprintf(stderr, "daemonize failed: %v\n", err)
		return 1
	}
	if child != nil {
		fmt.Fprintf(stdout, "daemon started pid=%d pid_file=%s\n", child.Pid, paths.pidFile)
		return 0
	}

	defer func() {
		_ = ctx.Release()
	}()

	if err := redirectStdout(paths.stdoutFile); err != nil {
		fmt.Fprintf(stderr, "redirect stdout failed: %v\n", err)
		return 1
	}

	return runServe(opts.configPath, stderr, getenv)
}

func runDaemonStop(opts daemonOptions, stdout io.Writer, stderr io.Writer, getenv func(string) string) int {
	pidFile, err := resolvePIDFile(opts.configPath, opts.pidFile, getenv)
	if err != nil {
		fmt.Fprintf(stderr, "resolve pid file failed: %v\n", err)
		return 1
	}

	status, pid, err := inspectPIDFile(pidFile)
	if err != nil {
		fmt.Fprintf(stderr, "inspect daemon status failed: %v\n", err)
		return 1
	}

	switch status {
	case daemonStatusStopped:
		fmt.Fprintln(stdout, "daemon not running")
		return 0
	case daemonStatusStale:
		_ = os.Remove(pidFile)
		fmt.Fprintf(stdout, "removed stale pid file: %s\n", pidFile)
		return 0
	case daemonStatusRunning:
		// continue
	default:
		fmt.Fprintln(stderr, "unknown daemon status")
		return 1
	}

	proc, err := os.FindProcess(pid)
	if err != nil {
		fmt.Fprintf(stderr, "find process failed: %v\n", err)
		return 1
	}

	if err := proc.Signal(syscall.SIGTERM); err != nil && !isProcessAlreadyGone(err) {
		fmt.Fprintf(stderr, "send SIGTERM failed: %v\n", err)
		return 1
	}

	if waitForProcessExit(pid, opts.stopTimeout) {
		_ = os.Remove(pidFile)
		fmt.Fprintf(stdout, "daemon stopped pid=%d\n", pid)
		return 0
	}

	_ = proc.Signal(syscall.SIGKILL)
	if waitForProcessExit(pid, 3*time.Second) {
		_ = os.Remove(pidFile)
		fmt.Fprintf(stdout, "daemon force-stopped pid=%d\n", pid)
		return 0
	}

	fmt.Fprintf(stderr, "failed to stop daemon pid=%d\n", pid)
	return 1
}

func runDaemonStatus(opts daemonOptions, stdout io.Writer, stderr io.Writer, getenv func(string) string) int {
	pidFile, err := resolvePIDFile(opts.configPath, opts.pidFile, getenv)
	if err != nil {
		fmt.Fprintf(stderr, "resolve pid file failed: %v\n", err)
		return 1
	}

	status, pid, err := inspectPIDFile(pidFile)
	if err != nil {
		fmt.Fprintf(stderr, "inspect daemon status failed: %v\n", err)
		return 1
	}

	switch status {
	case daemonStatusRunning:
		fmt.Fprintf(stdout, "running pid=%d pid_file=%s\n", pid, pidFile)
		return 0
	case daemonStatusStale:
		_ = os.Remove(pidFile)
		fmt.Fprintf(stdout, "stopped (stale pid file removed): %s\n", pidFile)
		return 1
	default:
		fmt.Fprintf(stdout, "stopped pid_file=%s\n", pidFile)
		return 1
	}
}

func resolveDaemonPaths(dataDir, pidFile, stdoutFile, stderrFile string) daemonPaths {
	defaults := defaultDaemonPaths(dataDir)
	out := defaults
	if strings.TrimSpace(pidFile) != "" {
		out.pidFile = strings.TrimSpace(pidFile)
	}
	if strings.TrimSpace(stdoutFile) != "" {
		out.stdoutFile = strings.TrimSpace(stdoutFile)
	}
	if strings.TrimSpace(stderrFile) != "" {
		out.stderrFile = strings.TrimSpace(stderrFile)
	}
	return out
}

func defaultDaemonPaths(dataDir string) daemonPaths {
	return daemonPaths{
		pidFile:    filepath.Join(dataDir, "run", "tus-server.pid"),
		stdoutFile: filepath.Join(dataDir, "logs", "tus-server.out.log"),
		stderrFile: filepath.Join(dataDir, "logs", "tus-server.err.log"),
	}
}

func resolvePIDFile(configPath, pidFile string, getenv func(string) string) (string, error) {
	pidFile = strings.TrimSpace(pidFile)
	if pidFile != "" {
		return pidFile, nil
	}

	cfg, err := config.Load(getenv, configPath)
	if err != nil {
		return "", err
	}
	return defaultDaemonPaths(cfg.DataDir).pidFile, nil
}

func ensureDaemonDirs(paths daemonPaths) error {
	for _, p := range []string{paths.pidFile, paths.stdoutFile, paths.stderrFile} {
		if strings.TrimSpace(p) == "" {
			continue
		}
		dir := filepath.Dir(p)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}

func inspectPIDFile(pidFile string) (daemonRuntimeStatus, int, error) {
	pid, err := daemonlib.ReadPidFile(pidFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return daemonStatusStopped, 0, nil
		}
		return daemonStatusStale, 0, nil
	}
	if pid <= 0 {
		return daemonStatusStale, 0, nil
	}
	alive, err := isPIDRunning(pid)
	if err != nil {
		return daemonStatusStale, pid, nil
	}
	if alive {
		return daemonStatusRunning, pid, nil
	}
	return daemonStatusStale, pid, nil
}

func isPIDRunning(pid int) (bool, error) {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false, err
	}
	err = proc.Signal(syscall.Signal(0))
	if err == nil {
		return true, nil
	}
	if errors.Is(err, syscall.EPERM) {
		return true, nil
	}
	if isProcessAlreadyGone(err) {
		return false, nil
	}
	return false, err
}

func isProcessAlreadyGone(err error) bool {
	return errors.Is(err, os.ErrProcessDone) || errors.Is(err, syscall.ESRCH)
}

func waitForProcessExit(pid int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for {
		alive, err := isPIDRunning(pid)
		if err != nil {
			return false
		}
		if !alive {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func redirectStdout(path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	if err := syscall.Dup2(int(f.Fd()), int(os.Stdout.Fd())); err != nil {
		_ = f.Close()
		return err
	}
	os.Stdout = f
	return nil
}
