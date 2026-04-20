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
		configPath := bindConfigFlag(fs)
		if err := fs.Parse(args); err != nil {
			return 2
		}
		if fs.NArg() != 0 {
			fmt.Fprintf(stderr, "serve: unexpected args: %s\n", strings.Join(fs.Args(), " "))
			return 2
		}
		return runServe(*configPath, stderr, getenv)
	case "daemon":
		return runDaemon(args, stdout, stderr, getenv)
	case "check-config":
		fs := newFlagSet("check-config", stderr)
		configPath := bindConfigFlag(fs)
		if err := fs.Parse(args); err != nil {
			return 2
		}
		if fs.NArg() != 0 {
			fmt.Fprintf(stderr, "check-config: unexpected args: %s\n", strings.Join(fs.Args(), " "))
			return 2
		}
		cfg, err := config.Load(getenv, *configPath)
		if err != nil {
			fmt.Fprintf(stderr, "invalid config: %v\n", err)
			return 1
		}
		printConfigSummary(stdout, cfg)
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

func runServe(configPath string, stderr io.Writer, getenv func(string) string) int {
	cfg, err := config.Load(getenv, configPath)
	if err != nil {
		fmt.Fprintf(stderr, "load config failed: %v\n", err)
		return 1
	}

	a, err := app.New(cfg, nil)
	if err != nil {
		fmt.Fprintf(stderr, "init app failed: %v\n", err)
		return 1
	}
	defer func() {
		_ = a.Close()
	}()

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
		slog.Info("server starting", "addr", cfg.ListenAddr, "basePath", cfg.BasePath, "dataDir", cfg.DataDir)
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

	if n, err := a.CleanupNow(context.Background()); err != nil {
		slog.Warn("cleanup on shutdown failed", "err", err)
	} else {
		slog.Info("cleanup on shutdown completed", "expiredUploads", n)
	}

	return 0
}

func newFlagSet(name string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	return fs
}

func bindConfigFlag(fs *flag.FlagSet) *string {
	configPath := fs.String("config", "", "Path to YAML config file")
	fs.StringVar(configPath, "c", "", "Path to YAML config file (shorthand)")
	return configPath
}

func printConfigSummary(w io.Writer, cfg config.Config) {
	fmt.Fprintln(w, "Configuration valid")
	fmt.Fprintf(w, "listen_addr=%s\n", cfg.ListenAddr)
	fmt.Fprintf(w, "base_path=%s\n", cfg.BasePath)
	fmt.Fprintf(w, "data_dir=%s\n", cfg.DataDir)
	fmt.Fprintf(w, "retention=%s\n", cfg.Retention)
	fmt.Fprintf(w, "cleanup_interval=%s\n", cfg.CleanupInterval)
	fmt.Fprintf(w, "max_upload_size_mb=%d\n", cfg.MaxUploadSizeMB)
	fmt.Fprintf(w, "upload_rate_limit_per_minute=%d\n", cfg.UploadRateLimitPerMinute)
	fmt.Fprintf(w, "storage_type=%s\n", cfg.Storage.Type)
	if cfg.Storage.Type == config.StorageS3 {
		fmt.Fprintf(w, "s3_endpoint=%s\n", cfg.Storage.S3.Endpoint)
		fmt.Fprintf(w, "s3_region=%s\n", cfg.Storage.S3.Region)
		fmt.Fprintf(w, "s3_bucket=%s\n", cfg.Storage.S3.Bucket)
	}
	fmt.Fprintf(w, "token_secret=*** (len=%d)\n", len(cfg.TokenSecret))
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  tus-server serve [-c|--config path]")
	fmt.Fprintln(w, "  tus-server daemon start [-c|--config path] [--pid-file path] [--stdout-file path] [--stderr-file path] [--stop-timeout duration]")
	fmt.Fprintln(w, "  tus-server daemon stop [-c|--config path] [--pid-file path] [--stop-timeout duration]")
	fmt.Fprintln(w, "  tus-server daemon status [-c|--config path] [--pid-file path]")
	fmt.Fprintln(w, "  tus-server daemon restart [-c|--config path] [--pid-file path] [--stdout-file path] [--stderr-file path] [--stop-timeout duration]")
	fmt.Fprintln(w, "  tus-server check-config [-c|--config path]")
	fmt.Fprintln(w, "  tus-server version")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "If no command is given, defaults to: serve")
}
