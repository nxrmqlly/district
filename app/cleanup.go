package app

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nxrmqlly/district/config"
	"github.com/nxrmqlly/district/store"
)

type CleanupWorker struct {
	queries *store.Queries
}

func NewCleanupWorker(pool *pgxpool.Pool) *CleanupWorker {
	return &CleanupWorker{queries: store.New(pool)}
}

func (w *CleanupWorker) ProcessOnce(ctx context.Context) error {
	cutoff := time.Now().Add(-config.Get().Deletion.ScrubAfter)

	if n, err := w.queries.CleanupHardDeleteEligibleComments(ctx, cutoff); err != nil {
		return err
	} else if n > 0 {
		log.Printf("cleanup: hard-deleted %d eligible comments", n)
	}

	if n, err := w.queries.CleanupScrubDeletedComments(ctx, cutoff); err != nil {
		return err
	} else if n > 0 {
		log.Printf("cleanup: scrubbed %d deleted comments", n)
	}

	if n, err := w.queries.CleanupHardDeleteEligiblePosts(ctx, cutoff); err != nil {
		return err
	} else if n > 0 {
		log.Printf("cleanup: hard-deleted %d eligible posts", n)
	}

	if n, err := w.queries.CleanupScrubDeletedPosts(ctx, cutoff); err != nil {
		return err
	} else if n > 0 {
		log.Printf("cleanup: scrubbed %d deleted posts", n)
	}

	return nil
}

func (w *CleanupWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	// run once on startup
	if err := w.ProcessOnce(ctx); err != nil && ctx.Err() == nil {
		log.Printf("cleanup worker: %v", err)
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := w.ProcessOnce(ctx); err != nil {
				if ctx.Err() != nil {
					return
				}
				log.Printf("cleanup worker: %v", err)
			}
		}
	}
}

func (w *CleanupWorker) Start(ctx context.Context) {
	go w.Run(ctx)
	log.Printf("cleanup worker started (scrub_after=%s)", config.Get().Deletion.ScrubAfter)
}
