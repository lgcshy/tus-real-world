package cleanup

import (
	"context"
	"time"
)

type MetaStore interface {
	DeleteExpired(ctx context.Context, now time.Time) ([]string, error)
}

type Uploader interface {
	DeleteUpload(ctx context.Context, id string) error
}

type Cleaner struct {
	metaStore MetaStore
	uploader  Uploader
	now       func() time.Time
}

func New(metaStore MetaStore, uploader Uploader, now func() time.Time) *Cleaner {
	if now == nil {
		now = time.Now
	}
	return &Cleaner{metaStore: metaStore, uploader: uploader, now: now}
}

func (c *Cleaner) RunOnce(ctx context.Context) (int, error) {
	uploadIDs, err := c.metaStore.DeleteExpired(ctx, c.now().UTC())
	if err != nil {
		return 0, err
	}

	for _, id := range uploadIDs {
		_ = c.uploader.DeleteUpload(ctx, id)
	}
	return len(uploadIDs), nil
}

func (c *Cleaner) Start(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 10 * time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, _ = c.RunOnce(ctx)
		}
	}
}
