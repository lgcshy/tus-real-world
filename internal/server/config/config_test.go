package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadFromFileAndEnvOverride(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte(`listen_addr: ":18080"
base_path: "/from-file"
data_dir: "/tmp/from-file"
token_secret: "file-secret"
retention_hours: 48
cleanup_interval: "15m"
max_upload_size_mb: 3072
upload_rate_limit_per_minute: 20
`), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	t.Setenv("BASE_PATH", "/from-env")
	t.Setenv("RETENTION_HOURS", "24")
	t.Setenv("MAX_UPLOAD_SIZE_MB", "1024")
	t.Setenv("UPLOAD_RATE_LIMIT_PER_MINUTE", "10")

	cfg, err := Load(func(key string) string { return os.Getenv(key) }, cfgPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.ListenAddr != ":18080" {
		t.Fatalf("ListenAddr = %q, want %q", cfg.ListenAddr, ":18080")
	}
	if cfg.BasePath != "/from-env" {
		t.Fatalf("BasePath = %q, want %q", cfg.BasePath, "/from-env")
	}
	if cfg.Retention != 24*time.Hour {
		t.Fatalf("Retention = %s, want %s", cfg.Retention, 24*time.Hour)
	}
	if cfg.CleanupInterval != 15*time.Minute {
		t.Fatalf("CleanupInterval = %s, want %s", cfg.CleanupInterval, 15*time.Minute)
	}
	if cfg.MaxUploadSizeMB != 1024 {
		t.Fatalf("MaxUploadSizeMB = %d, want %d", cfg.MaxUploadSizeMB, 1024)
	}
	if cfg.UploadRateLimitPerMinute != 10 {
		t.Fatalf("UploadRateLimitPerMinute = %d, want %d", cfg.UploadRateLimitPerMinute, 10)
	}
}

func TestLoadUsesDefaultConfigPath(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() error = %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })

	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir() error = %v", err)
	}

	if err := os.WriteFile("config.yaml", []byte(`token_secret: "file-secret"
`), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	cfg, err := Load(func(string) string { return "" }, "")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if string(cfg.TokenSecret) != "file-secret" {
		t.Fatalf("TokenSecret = %q, want %q", string(cfg.TokenSecret), "file-secret")
	}
	if cfg.BasePath != "/" {
		t.Fatalf("BasePath = %q, want root default", cfg.BasePath)
	}
}

func TestLoadRequiresTokenSecret(t *testing.T) {
	t.Setenv("TOKEN_SECRET", "")
	_, err := Load(func(key string) string { return os.Getenv(key) }, "")
	if err == nil {
		t.Fatal("expected error when TOKEN_SECRET is missing")
	}
}

func TestLoadRejectsDirectoryConfigPath(t *testing.T) {
	_, err := Load(func(string) string { return "" }, t.TempDir())
	if err == nil {
		t.Fatal("expected error when config path points to directory")
	}
}

func TestLoadStorageDefaultsToFile(t *testing.T) {
	cfg := defaultConfig()
	cfg.TokenSecret = []byte("secret")
	if err := validate(&cfg); err != nil {
		t.Fatalf("validate() error = %v", err)
	}
	if cfg.Storage.Type != StorageFile {
		t.Fatalf("Storage.Type = %q, want %q", cfg.Storage.Type, StorageFile)
	}
	if cfg.Storage.File.UploadDir != "" {
		t.Fatalf("Storage.File.UploadDir = %q, want empty default", cfg.Storage.File.UploadDir)
	}
}

func TestLoadS3StorageFromFileAndEnv(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte(`token_secret: "secret"
storage:
  type: "s3"
  s3:
    endpoint: "http://file-minio:9000"
    region: "cn-west-1"
    bucket: "file-bucket"
    access_key_id: "file-access"
    secret_access_key: "file-secret"
    use_path_style: true
    object_prefix: "file-uploads/"
    metadata_prefix: "file-meta/"
    temporary_dir: "/tmp/tus"
    part_size_mb: 16
`), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	t.Setenv("S3_BUCKET", "env-bucket")
	t.Setenv("S3_PART_SIZE_MB", "32")

	cfg, err := Load(func(key string) string { return os.Getenv(key) }, cfgPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Storage.Type != StorageS3 {
		t.Fatalf("Storage.Type = %q, want %q", cfg.Storage.Type, StorageS3)
	}
	if cfg.Storage.S3.Endpoint != "http://file-minio:9000" {
		t.Fatalf("S3.Endpoint = %q", cfg.Storage.S3.Endpoint)
	}
	if cfg.Storage.S3.Bucket != "env-bucket" {
		t.Fatalf("S3.Bucket = %q, want env override", cfg.Storage.S3.Bucket)
	}
	if cfg.Storage.S3.PartSizeMB != 32 {
		t.Fatalf("S3.PartSizeMB = %d, want 32", cfg.Storage.S3.PartSizeMB)
	}
	if !cfg.Storage.S3.UsePathStyle {
		t.Fatal("S3.UsePathStyle = false, want true")
	}
}

func TestLoadRejectsInvalidS3Storage(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte(`token_secret: "secret"
storage:
  type: "s3"
  s3:
    endpoint: "http://minio:9000"
`), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, err := Load(func(string) string { return "" }, cfgPath)
	if err == nil {
		t.Fatal("expected error for missing S3 bucket")
	}
}
