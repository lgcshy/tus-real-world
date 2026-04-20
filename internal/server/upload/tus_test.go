package upload

import (
	"testing"
	"time"

	"github.com/tus/tusd/v2/pkg/handler"

	"tus-real-word/internal/server/config"
	"tus-real-word/internal/server/token"
)

func TestValidateCreateHook(t *testing.T) {
	secret := []byte("secret")
	now := time.Unix(1700000000, 0)
	tok, err := token.Issue(secret, now, 10*time.Minute)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	hook := handler.HookEvent{Upload: handler.FileInfo{MetaData: handler.MetaData{"token": tok}}}
	if err := ValidateCreateHook(secret, now, hook); err != nil {
		t.Fatalf("ValidateCreateHook() error = %v", err)
	}
}

func TestValidateCreateHookRejectsMissingToken(t *testing.T) {
	secret := []byte("secret")
	now := time.Unix(1700000000, 0)
	hook := handler.HookEvent{Upload: handler.FileInfo{MetaData: handler.MetaData{}}}
	if err := ValidateCreateHook(secret, now, hook); err == nil {
		t.Fatal("expected error for missing token")
	}
}

func TestToUploadInfo(t *testing.T) {
	info := ToUploadInfo(handler.FileInfo{
		ID:     "u1",
		Size:   100,
		Offset: 40,
		MetaData: handler.MetaData{
			"filename": "a.bin",
			"filetype": "application/octet-stream",
			"token":    "tok",
		},
	})

	if info.ID != "u1" || info.Size != 100 || info.Offset != 40 {
		t.Fatalf("unexpected fields: %+v", info)
	}
	if info.FileName != "a.bin" || info.FileType != "application/octet-stream" || info.Token != "tok" {
		t.Fatalf("unexpected metadata mapping: %+v", info)
	}
}

func TestNewTusServiceFromConfigUsesFileStorage(t *testing.T) {
	cfg := config.Config{
		BasePath:        "/",
		DataDir:         t.TempDir(),
		TokenSecret:     []byte("secret"),
		MaxUploadSizeMB: 1,
		Storage: config.StorageConfig{
			Type: config.StorageFile,
		},
	}

	svc, err := NewTusServiceFromConfig(cfg, time.Now)
	if err != nil {
		t.Fatalf("NewTusServiceFromConfig() error = %v", err)
	}
	if svc.Handler() == nil {
		t.Fatal("Handler() = nil")
	}
}

func TestNewTusServiceFromConfigUsesS3Storage(t *testing.T) {
	cfg := config.Config{
		BasePath:        "/",
		DataDir:         t.TempDir(),
		TokenSecret:     []byte("secret"),
		MaxUploadSizeMB: 1,
		Storage: config.StorageConfig{
			Type: config.StorageS3,
			S3: config.S3StorageConfig{
				Endpoint:        "http://127.0.0.1:19000",
				Region:          "cn-west-1",
				Bucket:          "oss",
				AccessKeyID:     "minio@minio",
				SecretAccessKey: "minio@minio",
				UsePathStyle:    true,
				PartSizeMB:      8,
			},
		},
	}

	svc, err := NewTusServiceFromConfig(cfg, time.Now)
	if err != nil {
		t.Fatalf("NewTusServiceFromConfig() error = %v", err)
	}
	if svc.Handler() == nil {
		t.Fatal("Handler() = nil")
	}
}

func TestToUploadInfoDecodesBase64FilenameFallback(t *testing.T) {
	info := ToUploadInfo(handler.FileInfo{
		ID:     "u1",
		Size:   100,
		Offset: 100,
		MetaData: handler.MetaData{
			"filename_b64":      "5Lit5paHLnR4dA==",
			"filename_encoding": "base64",
			"filetype":          "text/plain",
			"token":             "tok",
		},
	})
	if info.FileName != "中文.txt" {
		t.Fatalf("FileName = %q, want decoded filename", info.FileName)
	}
}
