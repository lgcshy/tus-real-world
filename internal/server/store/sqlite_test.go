package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestInsertAndGetByCode(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "meta.db")
	s, err := NewSQLite(dbPath)
	if err != nil {
		t.Fatalf("NewSQLite() error = %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	ctx := context.Background()
	now := time.Now().UTC()
	rec := FileRecord{
		UploadID:         "upload-1",
		ShareCode:        "ABC12345",
		FileName:         "demo.bin",
		FileType:         "application/octet-stream",
		Size:             100,
		IsPrivate:        true,
		DownloadPassHash: "hash-value",
		CreatedAt:        now,
		ExpiresAt:        now.Add(24 * time.Hour),
	}

	if err := s.InsertFile(ctx, rec); err != nil {
		t.Fatalf("InsertFile() error = %v", err)
	}

	got, err := s.GetByCode(ctx, rec.ShareCode)
	if err != nil {
		t.Fatalf("GetByCode() error = %v", err)
	}
	if got.UploadID != rec.UploadID {
		t.Fatalf("UploadID = %q, want %q", got.UploadID, rec.UploadID)
	}
	if !got.IsPrivate {
		t.Fatal("IsPrivate should be true")
	}
	if got.DownloadPassHash != "hash-value" {
		t.Fatalf("DownloadPassHash = %q, want %q", got.DownloadPassHash, "hash-value")
	}
}

func TestDeleteExpired(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "meta.db")
	s, err := NewSQLite(dbPath)
	if err != nil {
		t.Fatalf("NewSQLite() error = %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	ctx := context.Background()
	now := time.Now().UTC()
	if err := s.InsertFile(ctx, FileRecord{
		UploadID:  "upload-2",
		ShareCode: "ZXCV1234",
		FileName:  "old.bin",
		FileType:  "application/octet-stream",
		Size:      100,
		CreatedAt: now.Add(-48 * time.Hour),
		ExpiresAt: now.Add(-1 * time.Hour),
	}); err != nil {
		t.Fatalf("InsertFile() error = %v", err)
	}

	uploadIDs, err := s.DeleteExpired(ctx, now)
	if err != nil {
		t.Fatalf("DeleteExpired() error = %v", err)
	}
	if len(uploadIDs) != 1 || uploadIDs[0] != "upload-2" {
		t.Fatalf("DeleteExpired() = %v, want [upload-2]", uploadIDs)
	}
}

func TestInitMigratesLegacySchema(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "meta.db")
	rawDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	defer rawDB.Close()

	if _, err := rawDB.Exec(`
CREATE TABLE files (
  upload_id TEXT PRIMARY KEY,
  share_code TEXT UNIQUE NOT NULL,
  file_name TEXT NOT NULL,
  file_type TEXT NOT NULL,
  size INTEGER NOT NULL,
  created_at INTEGER NOT NULL,
  expires_at INTEGER NOT NULL
);`); err != nil {
		t.Fatalf("create legacy schema error = %v", err)
	}

	s, err := NewSQLite(dbPath)
	if err != nil {
		t.Fatalf("NewSQLite() error = %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	now := time.Now().UTC()
	rec := FileRecord{
		UploadID:  "legacy-upload",
		ShareCode: "LEGACY01",
		FileName:  "legacy.bin",
		FileType:  "application/octet-stream",
		Size:      7,
		CreatedAt: now,
		ExpiresAt: now.Add(time.Hour),
	}
	if err := s.InsertFile(context.Background(), rec); err != nil {
		t.Fatalf("InsertFile() error = %v", err)
	}
}
