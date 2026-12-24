package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"link-helper/backend/worker/internal/processor"
)

func run(ctx context.Context) error {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	for ctx.Err() == nil {
		var jobID, articleID int64
		var address string
		err := pool.QueryRow(ctx, `WITH next AS (SELECT id FROM article_jobs WHERE status='pending' ORDER BY id FOR UPDATE SKIP LOCKED LIMIT 1) UPDATE article_jobs j SET status='processing' FROM next WHERE j.id=next.id RETURNING j.id,j.article_id,(SELECT url FROM articles WHERE id=j.article_id)`).Scan(&jobID, &articleID, &address)
		if errors.Is(err, pgx.ErrNoRows) {
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(time.Second):
				continue
			}
		}
		if err != nil {
			return err
		}
		title, content, fetchErr := processor.Fetch(ctx, address)
		if ctx.Err() != nil {
			return nil
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			return err
		}
		status := "ready"
		jobStatus := "done"
		if fetchErr != nil {
			status = "error"
			jobStatus = "error"
			slog.Warn("article processing failed", "job", jobID, "error", fetchErr)
		}
		_, err = tx.Exec(ctx, `UPDATE articles SET title=$1,content=$2,status=$3 WHERE id=$4`, title, content, status, articleID)
		if err == nil {
			_, err = tx.Exec(ctx, `UPDATE article_jobs SET status=$1 WHERE id=$2`, jobStatus, jobID)
		}
		if err == nil {
			err = tx.Commit(ctx)
		} else {
			_ = tx.Rollback(ctx)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("Worker stopped", "error", err)
		os.Exit(1)
	}
}
