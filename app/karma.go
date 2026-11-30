package app

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nxrmqlly/district/config"
	"github.com/nxrmqlly/district/store"
)

type KarmaWorker struct {
	queries *store.Queries
	pool    *pgxpool.Pool
}

func NewKarmaWorker(pool *pgxpool.Pool) *KarmaWorker {
	return &KarmaWorker{queries: store.New(pool), pool: pool}
}

func (w *KarmaWorker) ProcessBatch(ctx context.Context) error {
	tx, err := w.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	qtx := w.queries.WithTx(tx)
	if err := qtx.ApplyPendingKarma(ctx, 100); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (w *KarmaWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		if err := w.ProcessBatch(ctx); err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("karma worker: %v", err)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (w *KarmaWorker) SpawnAll(ctx context.Context) {
	count := config.Get().Workers.Karma
	if count < 1 {
		panic("cfg: required 1 or more karma workers")
	}
	for c := range count {
		go w.Run(ctx)
		log.Printf("karma worker %d started", c)
	}
}
