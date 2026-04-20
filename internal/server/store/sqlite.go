package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type FileRecord struct {
	UploadID         string
	ShareCode        string
	FileName         string
	FileType         string
	Size             int64
	IsPrivate        bool
	DownloadPassHash string
	CreatedAt        time.Time
	ExpiresAt        time.Time
}

type SQLite struct {
	db *sql.DB
}

func NewSQLite(path string) (*SQLite, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	s := &SQLite{db: db}
	if err := s.init(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *SQLite) Close() error {
	return s.db.Close()
}

func (s *SQLite) InsertFile(ctx context.Context, rec FileRecord) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO files(upload_id, share_code, file_name, file_type, size, is_private, download_pass_hash, created_at, expires_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(upload_id) DO UPDATE SET
  share_code = excluded.share_code,
  file_name = excluded.file_name,
  file_type = excluded.file_type,
  size = excluded.size,
  is_private = excluded.is_private,
  download_pass_hash = excluded.download_pass_hash,
  created_at = excluded.created_at,
  expires_at = excluded.expires_at
`, rec.UploadID, rec.ShareCode, rec.FileName, rec.FileType, rec.Size, boolToInt(rec.IsPrivate), rec.DownloadPassHash, rec.CreatedAt.Unix(), rec.ExpiresAt.Unix())
	if err != nil {
		return fmt.Errorf("insert file: %w", err)
	}
	return nil
}

func (s *SQLite) GetByCode(ctx context.Context, shareCode string) (FileRecord, error) {
	var rec FileRecord
	var createdAt int64
	var expiresAt int64
	var isPrivate int
	err := s.db.QueryRowContext(ctx, `
SELECT upload_id, share_code, file_name, file_type, size, is_private, download_pass_hash, created_at, expires_at
FROM files
WHERE share_code = ?
`, shareCode).Scan(&rec.UploadID, &rec.ShareCode, &rec.FileName, &rec.FileType, &rec.Size, &isPrivate, &rec.DownloadPassHash, &createdAt, &expiresAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return FileRecord{}, sql.ErrNoRows
		}
		return FileRecord{}, fmt.Errorf("get by code: %w", err)
	}
	rec.IsPrivate = isPrivate != 0
	rec.CreatedAt = time.Unix(createdAt, 0).UTC()
	rec.ExpiresAt = time.Unix(expiresAt, 0).UTC()
	return rec, nil
}

func (s *SQLite) GetByUploadID(ctx context.Context, uploadID string) (FileRecord, error) {
	var rec FileRecord
	var createdAt int64
	var expiresAt int64
	var isPrivate int
	err := s.db.QueryRowContext(ctx, `
SELECT upload_id, share_code, file_name, file_type, size, is_private, download_pass_hash, created_at, expires_at
FROM files
WHERE upload_id = ?
`, uploadID).Scan(&rec.UploadID, &rec.ShareCode, &rec.FileName, &rec.FileType, &rec.Size, &isPrivate, &rec.DownloadPassHash, &createdAt, &expiresAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return FileRecord{}, sql.ErrNoRows
		}
		return FileRecord{}, fmt.Errorf("get by upload id: %w", err)
	}
	rec.IsPrivate = isPrivate != 0
	rec.CreatedAt = time.Unix(createdAt, 0).UTC()
	rec.ExpiresAt = time.Unix(expiresAt, 0).UTC()
	return rec, nil
}

func (s *SQLite) DeleteExpired(ctx context.Context, now time.Time) ([]string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	rows, err := tx.QueryContext(ctx, `SELECT upload_id FROM files WHERE expires_at <= ?`, now.Unix())
	if err != nil {
		return nil, fmt.Errorf("query expired: %w", err)
	}
	defer rows.Close()

	var uploadIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan expired: %w", err)
		}
		uploadIDs = append(uploadIDs, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate expired: %w", err)
	}

	if len(uploadIDs) > 0 {
		if _, err := tx.ExecContext(ctx, `DELETE FROM files WHERE expires_at <= ?`, now.Unix()); err != nil {
			return nil, fmt.Errorf("delete expired: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}
	return uploadIDs, nil
}

func (s *SQLite) init() error {
	if _, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS files (
  upload_id TEXT PRIMARY KEY,
  share_code TEXT UNIQUE NOT NULL,
  file_name TEXT NOT NULL,
  file_type TEXT NOT NULL,
  size INTEGER NOT NULL,
  is_private INTEGER NOT NULL DEFAULT 0,
  download_pass_hash TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  expires_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_files_expires_at ON files(expires_at);
`); err != nil {
		return fmt.Errorf("init schema: %w", err)
	}
	if err := s.addColumnIfMissing("ALTER TABLE files ADD COLUMN is_private INTEGER NOT NULL DEFAULT 0"); err != nil {
		return err
	}
	if err := s.addColumnIfMissing("ALTER TABLE files ADD COLUMN download_pass_hash TEXT NOT NULL DEFAULT ''"); err != nil {
		return err
	}
	return nil
}

func (s *SQLite) addColumnIfMissing(stmt string) error {
	_, err := s.db.Exec(stmt)
	if err == nil {
		return nil
	}
	if strings.Contains(strings.ToLower(err.Error()), "duplicate column name") {
		return nil
	}
	return fmt.Errorf("migrate schema: %w", err)
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
