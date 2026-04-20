package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"tus-real-word/internal/server/app"
	"tus-real-word/internal/server/config"
)

var (
	appVersion  = "dev"
	buildCommit = "none"
	buildTime   = "unknown"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, os.Getenv))
}

func run(args []string, stdout io.Writer, stderr io.Writer, getenv func(string) string) int {
	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
		args = args[1:]
	}

	switch cmd {
	case "serve":
		fs := newFlagSet("serve", stderr)
		configPath := fs.String("config", "", "Path to YAML config file")
		fs.StringVar(configPath, "c", "", "Path to YAML config file (shorthand)")
		if err := fs.Parse(args); err != nil {
			return 2
		}
		if fs.NArg() != 0 {
			fmt.Fprintf(stderr, "serve: unexpected args: %s\n", strings.Join(fs.Args(), " "))
			return 2
		}
		return runServe(*configPath, stdout, stderr, getenv)
	case "print-config":
		printDemoConfig(stdout)
		return 0
	case "version":
		fmt.Fprintf(stdout, "version=%s commit=%s buildTime=%s\n", appVersion, buildCommit, buildTime)
		return 0
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command: %s\n\n", cmd)
		printUsage(stderr)
		return 2
	}
}

func runServe(configPath string, stdout io.Writer, stderr io.Writer, getenv func(string) string) int {
	cfg, err := loadDemoConfig(configPath, getenv)
	if err != nil {
		fmt.Fprintf(stderr, "load config failed: %v\n", err)
		return 1
	}

	a, err := app.New(cfg, nil)
	if err != nil {
		fmt.Fprintf(stderr, "init app failed: %v\n", err)
		return 1
	}
	defer func() { _ = a.Close() }()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	a.StartCleanup(ctx, cfg.CleanupInterval)

	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           a.Handler(),
		ReadHeaderTimeout: 15 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("demo starting", "addr", cfg.ListenAddr, "basePath", cfg.BasePath, "dataDir", cfg.DataDir)
		fmt.Fprintf(stdout, "tus-demo serving at http://%s%s\n", displayAddr(cfg.ListenAddr), cfg.BasePath)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		slog.Info("shutdown signal received")
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintf(stderr, "server stopped unexpectedly: %v\n", err)
			return 1
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		fmt.Fprintf(stderr, "shutdown failed: %v\n", err)
		return 1
	}
	return 0
}

func loadDemoConfig(configPath string, getenv func(string) string) (config.Config, error) {
	if strings.TrimSpace(configPath) != "" {
		return config.Load(getenv, configPath)
	}
	dataDir := strings.TrimSpace(getenv("DATA_DIR"))
	if dataDir == "" {
		dataDir = filepath.Join(os.TempDir(), "tus-real-word-demo")
	}
	cfg := config.DemoConfig(dataDir)
	if raw := strings.TrimSpace(getenv("LISTEN_ADDR")); raw != "" {
		cfg.ListenAddr = raw
	}
	return cfg, nil
}

func newFlagSet(name string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	return fs
}

func printDemoConfig(w io.Writer) {
	fmt.Fprintln(w, `listen_addr: "127.0.0.1:18080"
base_path: "/"
data_dir: "./demo-data"
token_secret: "dev-demo-token-secret-change-me"
retention_hours: 2
cleanup_interval: "1m"
max_upload_size_mb: 512
upload_rate_limit_per_minute: 60
storage:
  type: "file"
  file:
    upload_dir: ""`)
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  tus-demo serve [-c|--config path]")
	fmt.Fprintln(w, "  tus-demo print-config")
	fmt.Fprintln(w, "  tus-demo version")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "If no command is given, defaults to: serve")
}

func displayAddr(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return "127.0.0.1" + addr
	}
	return addr
}
