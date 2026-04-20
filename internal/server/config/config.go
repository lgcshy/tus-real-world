package config

import (
	"errors"
	"fmt"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	ListenAddr               string
	BasePath                 string
	DataDir                  string
	UploadPassword           string
	TokenSecret              []byte
	Retention                time.Duration
	CleanupInterval          time.Duration
	MaxUploadSizeMB          int64
	UploadRateLimitPerMinute int
	Storage                  StorageConfig
}

const (
	StorageFile = "file"
	StorageS3   = "s3"
)

type StorageConfig struct {
	Type string
	File FileStorageConfig
	S3   S3StorageConfig
}

type FileStorageConfig struct {
	UploadDir string
}

type S3StorageConfig struct {
	Endpoint        string
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	UsePathStyle    bool
	ObjectPrefix    string
	MetadataPrefix  string
	TemporaryDir    string
	PartSizeMB      int64
}

type fileConfig struct {
	ListenAddr               *string `yaml:"listen_addr"`
	BasePath                 *string `yaml:"base_path"`
	DataDir                  *string `yaml:"data_dir"`
	UploadPassword           *string `yaml:"upload_password"`
	TokenSecret              *string `yaml:"token_secret"`
	RetentionHours           *int64  `yaml:"retention_hours"`
	CleanupInterval          *string `yaml:"cleanup_interval"`
	MaxUploadSizeMB          *int64  `yaml:"max_upload_size_mb"`
	UploadRateLimitPerMinute *int    `yaml:"upload_rate_limit_per_minute"`
	Storage                  *struct {
		Type *string `yaml:"type"`
		File *struct {
			UploadDir *string `yaml:"upload_dir"`
		} `yaml:"file"`
		S3 *struct {
			Endpoint        *string `yaml:"endpoint"`
			Region          *string `yaml:"region"`
			Bucket          *string `yaml:"bucket"`
			AccessKeyID     *string `yaml:"access_key_id"`
			SecretAccessKey *string `yaml:"secret_access_key"`
			UsePathStyle    *bool   `yaml:"use_path_style"`
			ObjectPrefix    *string `yaml:"object_prefix"`
			MetadataPrefix  *string `yaml:"metadata_prefix"`
			TemporaryDir    *string `yaml:"temporary_dir"`
			PartSizeMB      *int64  `yaml:"part_size_mb"`
		} `yaml:"s3"`
	} `yaml:"storage"`
}

func Load(getenv func(string) string, configPath string) (Config, error) {
	cfg := defaultConfig()

	resolvedPath, err := resolveConfigPath(configPath)
	if err != nil {
		return Config{}, err
	}
	if resolvedPath != "" {
		if err := applyFile(&cfg, resolvedPath); err != nil {
			return Config{}, err
		}
	}

	if err := applyEnv(&cfg, getenv); err != nil {
		return Config{}, err
	}

	if err := validate(&cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func LoadFromEnv(getenv func(string) string) (Config, error) {
	return Load(getenv, "")
}

func defaultConfig() Config {
	return Config{
		ListenAddr:               ":8080",
		BasePath:                 "/",
		DataDir:                  "./data",
		Retention:                24 * time.Hour,
		CleanupInterval:          10 * time.Minute,
		MaxUploadSizeMB:          2048,
		UploadRateLimitPerMinute: 60,
		Storage: StorageConfig{
			Type: StorageFile,
			S3: S3StorageConfig{
				Region:     "us-east-1",
				PartSizeMB: 50,
			},
		},
	}
}

func resolveConfigPath(configPath string) (string, error) {
	trimmed := strings.TrimSpace(configPath)
	if trimmed != "" {
		info, err := os.Stat(trimmed)
		if err != nil {
			return "", fmt.Errorf("read config file %q: %w", trimmed, err)
		}
		if info.IsDir() {
			return "", fmt.Errorf("config path %q is a directory", trimmed)
		}
		return trimmed, nil
	}

	candidates := []string{"./config.yaml", "/etc/tus-real-word/config.yaml"}
	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err == nil {
			if info.IsDir() {
				return "", fmt.Errorf("config path %q is a directory", candidate)
			}
			return candidate, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("read config file %q: %w", candidate, err)
		}
	}
	return "", nil
}

func applyFile(cfg *Config, configPath string) error {
	raw, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("read config file %q: %w", configPath, err)
	}

	var fc fileConfig
	if err := yaml.Unmarshal(raw, &fc); err != nil {
		return fmt.Errorf("parse config file %q: %w", configPath, err)
	}

	if fc.ListenAddr != nil {
		cfg.ListenAddr = *fc.ListenAddr
	}
	if fc.BasePath != nil {
		cfg.BasePath = *fc.BasePath
	}
	if fc.DataDir != nil {
		cfg.DataDir = *fc.DataDir
	}
	if fc.UploadPassword != nil {
		cfg.UploadPassword = *fc.UploadPassword
	}
	if fc.TokenSecret != nil {
		cfg.TokenSecret = []byte(*fc.TokenSecret)
	}
	if fc.RetentionHours != nil {
		cfg.Retention = time.Duration(*fc.RetentionHours) * time.Hour
	}
	if fc.CleanupInterval != nil {
		interval, err := time.ParseDuration(strings.TrimSpace(*fc.CleanupInterval))
		if err != nil {
			return fmt.Errorf("invalid cleanup_interval in file: %w", err)
		}
		cfg.CleanupInterval = interval
	}
	if fc.MaxUploadSizeMB != nil {
		cfg.MaxUploadSizeMB = *fc.MaxUploadSizeMB
	}
	if fc.UploadRateLimitPerMinute != nil {
		cfg.UploadRateLimitPerMinute = *fc.UploadRateLimitPerMinute
	}
	if fc.Storage != nil {
		if fc.Storage.Type != nil {
			cfg.Storage.Type = *fc.Storage.Type
		}
		if fc.Storage.File != nil && fc.Storage.File.UploadDir != nil {
			cfg.Storage.File.UploadDir = *fc.Storage.File.UploadDir
		}
		if fc.Storage.S3 != nil {
			if fc.Storage.S3.Endpoint != nil {
				cfg.Storage.S3.Endpoint = *fc.Storage.S3.Endpoint
			}
			if fc.Storage.S3.Region != nil {
				cfg.Storage.S3.Region = *fc.Storage.S3.Region
			}
			if fc.Storage.S3.Bucket != nil {
				cfg.Storage.S3.Bucket = *fc.Storage.S3.Bucket
			}
			if fc.Storage.S3.AccessKeyID != nil {
				cfg.Storage.S3.AccessKeyID = *fc.Storage.S3.AccessKeyID
			}
			if fc.Storage.S3.SecretAccessKey != nil {
				cfg.Storage.S3.SecretAccessKey = *fc.Storage.S3.SecretAccessKey
			}
			if fc.Storage.S3.UsePathStyle != nil {
				cfg.Storage.S3.UsePathStyle = *fc.Storage.S3.UsePathStyle
			}
			if fc.Storage.S3.ObjectPrefix != nil {
				cfg.Storage.S3.ObjectPrefix = *fc.Storage.S3.ObjectPrefix
			}
			if fc.Storage.S3.MetadataPrefix != nil {
				cfg.Storage.S3.MetadataPrefix = *fc.Storage.S3.MetadataPrefix
			}
			if fc.Storage.S3.TemporaryDir != nil {
				cfg.Storage.S3.TemporaryDir = *fc.Storage.S3.TemporaryDir
			}
			if fc.Storage.S3.PartSizeMB != nil {
				cfg.Storage.S3.PartSizeMB = *fc.Storage.S3.PartSizeMB
			}
		}
	}
	return nil
}

func applyEnv(cfg *Config, getenv func(string) string) error {
	if raw := strings.TrimSpace(getenv("LISTEN_ADDR")); raw != "" {
		cfg.ListenAddr = raw
	}
	if raw := strings.TrimSpace(getenv("BASE_PATH")); raw != "" {
		cfg.BasePath = raw
	}
	if raw := strings.TrimSpace(getenv("DATA_DIR")); raw != "" {
		cfg.DataDir = raw
	}
	if raw := getenv("UPLOAD_PASSWORD"); raw != "" {
		cfg.UploadPassword = raw
	}
	if raw := getenv("TOKEN_SECRET"); raw != "" {
		cfg.TokenSecret = []byte(raw)
	}
	if raw := strings.TrimSpace(getenv("RETENTION_HOURS")); raw != "" {
		hours, err := time.ParseDuration(raw + "h")
		if err != nil {
			return fmt.Errorf("invalid RETENTION_HOURS: %w", err)
		}
		cfg.Retention = hours
	}
	if raw := strings.TrimSpace(getenv("CLEANUP_INTERVAL")); raw != "" {
		interval, err := time.ParseDuration(raw)
		if err != nil {
			return fmt.Errorf("invalid CLEANUP_INTERVAL: %w", err)
		}
		cfg.CleanupInterval = interval
	}
	if raw := strings.TrimSpace(getenv("MAX_UPLOAD_SIZE_MB")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid MAX_UPLOAD_SIZE_MB: %w", err)
		}
		cfg.MaxUploadSizeMB = v
	}
	if raw := strings.TrimSpace(getenv("UPLOAD_RATE_LIMIT_PER_MINUTE")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return fmt.Errorf("invalid UPLOAD_RATE_LIMIT_PER_MINUTE: %w", err)
		}
		cfg.UploadRateLimitPerMinute = v
	}
	if raw := strings.TrimSpace(getenv("STORAGE_TYPE")); raw != "" {
		cfg.Storage.Type = raw
	}
	if raw := strings.TrimSpace(getenv("FILE_UPLOAD_DIR")); raw != "" {
		cfg.Storage.File.UploadDir = raw
	}
	if raw := strings.TrimSpace(getenv("S3_ENDPOINT")); raw != "" {
		cfg.Storage.S3.Endpoint = raw
	}
	if raw := strings.TrimSpace(getenv("S3_REGION")); raw != "" {
		cfg.Storage.S3.Region = raw
	}
	if raw := strings.TrimSpace(getenv("S3_BUCKET")); raw != "" {
		cfg.Storage.S3.Bucket = raw
	}
	if raw := strings.TrimSpace(getenv("S3_ACCESS_KEY_ID")); raw != "" {
		cfg.Storage.S3.AccessKeyID = raw
	}
	if raw := strings.TrimSpace(getenv("S3_SECRET_ACCESS_KEY")); raw != "" {
		cfg.Storage.S3.SecretAccessKey = raw
	}
	if raw := strings.TrimSpace(getenv("S3_USE_PATH_STYLE")); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return fmt.Errorf("invalid S3_USE_PATH_STYLE: %w", err)
		}
		cfg.Storage.S3.UsePathStyle = v
	}
	if raw := strings.TrimSpace(getenv("S3_OBJECT_PREFIX")); raw != "" {
		cfg.Storage.S3.ObjectPrefix = raw
	}
	if raw := strings.TrimSpace(getenv("S3_METADATA_PREFIX")); raw != "" {
		cfg.Storage.S3.MetadataPrefix = raw
	}
	if raw := strings.TrimSpace(getenv("S3_TEMPORARY_DIR")); raw != "" {
		cfg.Storage.S3.TemporaryDir = raw
	}
	if raw := strings.TrimSpace(getenv("S3_PART_SIZE_MB")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid S3_PART_SIZE_MB: %w", err)
		}
		cfg.Storage.S3.PartSizeMB = v
	}
	return nil
}

func validate(cfg *Config) error {
	cfg.BasePath = normalizeBasePath(cfg.BasePath)
	if strings.TrimSpace(cfg.ListenAddr) == "" {
		return errors.New("LISTEN_ADDR is required")
	}
	if strings.TrimSpace(cfg.DataDir) == "" {
		return errors.New("DATA_DIR is required")
	}
	if len(cfg.TokenSecret) == 0 {
		return errors.New("TOKEN_SECRET is required")
	}
	if cfg.Retention <= 0 {
		return errors.New("RETENTION_HOURS must be > 0")
	}
	if cfg.CleanupInterval <= 0 {
		return errors.New("CLEANUP_INTERVAL must be > 0")
	}
	if cfg.MaxUploadSizeMB <= 0 {
		return errors.New("MAX_UPLOAD_SIZE_MB must be > 0")
	}
	if cfg.UploadRateLimitPerMinute <= 0 {
		return errors.New("UPLOAD_RATE_LIMIT_PER_MINUTE must be > 0")
	}
	cfg.Storage.Type = strings.ToLower(strings.TrimSpace(cfg.Storage.Type))
	if cfg.Storage.Type == "" {
		cfg.Storage.Type = StorageFile
	}
	switch cfg.Storage.Type {
	case StorageFile:
		// UploadDir is optional; the app falls back to DATA_DIR/uploads.
	case StorageS3:
		if strings.TrimSpace(cfg.Storage.S3.Bucket) == "" {
			return errors.New("S3_BUCKET is required when STORAGE_TYPE=s3")
		}
		if strings.TrimSpace(cfg.Storage.S3.Region) == "" {
			return errors.New("S3_REGION is required when STORAGE_TYPE=s3")
		}
		if cfg.Storage.S3.PartSizeMB <= 0 {
			return errors.New("S3_PART_SIZE_MB must be > 0")
		}
	default:
		return fmt.Errorf("STORAGE_TYPE must be %q or %q", StorageFile, StorageS3)
	}
	return nil
}

func DemoConfig(dataDir string) Config {
	cfg := defaultConfig()
	cfg.ListenAddr = "127.0.0.1:18080"
	cfg.DataDir = dataDir
	cfg.TokenSecret = []byte("dev-demo-token-secret-change-me")
	cfg.Retention = 2 * time.Hour
	cfg.CleanupInterval = time.Minute
	cfg.MaxUploadSizeMB = 512
	return cfg
}

func (c Config) MaxUploadSizeBytes() int64 {
	if c.MaxUploadSizeMB <= 0 {
		return 0
	}
	return c.MaxUploadSizeMB * 1024 * 1024
}

func normalizeBasePath(v string) string {
	v = strings.TrimSpace(v)
	if v == "" || v == "/" {
		return "/"
	}
	if !strings.HasPrefix(v, "/") {
		v = "/" + v
	}
	clean := path.Clean(v)
	if clean == "." {
		return "/"
	}
	if !strings.HasPrefix(clean, "/") {
		return "/" + clean
	}
	return clean
}
