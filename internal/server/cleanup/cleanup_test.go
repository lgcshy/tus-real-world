package cleanup

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeMetaStore struct {
	uploadIDs []string
	err       error
}

func (f *fakeMetaStore) DeleteExpired(ctx context.Context, now time.Time) ([]string, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.uploadIDs, nil
}

type fakeUploader struct {
	deleted []string
	errFor  map[string]error
}

func (f *fakeUploader) DeleteUpload(ctx context.Context, id string) error {
	f.deleted = append(f.deleted, id)
	if err, ok := f.errFor[id]; ok {
		return err
	}
	return nil
}

func TestRunOnceDeletesExpiredUploads(t *testing.T) {
	meta := &fakeMetaStore{uploadIDs: []string{"a", "b"}}
	uploader := &fakeUploader{errFor: map[string]error{}}
	c := New(meta, uploader, func() time.Time { return time.Unix(1700000000, 0) })

	n, err := c.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("RunOnce() error = %v", err)
	}
	if n != 2 {
		t.Fatalf("RunOnce() = %d, want 2", n)
	}
	if len(uploader.deleted) != 2 {
		t.Fatalf("deleted count = %d, want 2", len(uploader.deleted))
	}
}

func TestRunOnceReturnsMetaStoreError(t *testing.T) {
	meta := &fakeMetaStore{err: errors.New("boom")}
	uploader := &fakeUploader{errFor: map[string]error{}}
	c := New(meta, uploader, time.Now)

	_, err := c.RunOnce(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
}
