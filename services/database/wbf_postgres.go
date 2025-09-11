package database

import (
	"context"
	"time"

	"github.com/wb-go/wbf/retry"

	"base/modules/pg"
)

// WBFPostgresDatabase demonstrates usage of WBF dbpg with retry mechanisms
type WBFPostgresDatabase struct {
	db *pg.Postgres
}

func NewWBFPostgres(postgres *pg.Postgres) *WBFPostgresDatabase {
	return &WBFPostgresDatabase{
		db: postgres,
	}
}

// InsertWithWBF demonstrates WBF dbpg usage with retry
func (p *WBFPostgresDatabase) InsertWithWBF(ctx context.Context, query string, args ...interface{}) error {
	wbfDB := p.db.GetWBF()
	if wbfDB == nil {
		return ErrDataInvalid{"WBF database not initialized"}
	}

	// Use WBF retry mechanism for database operations
	retryStrategy := retry.Strategy{
		Attempts: 3,
		Delay:    time.Second,
		Backoff:  2,
	}

	_, err := wbfDB.ExecWithRetry(ctx, retryStrategy, query, args...)
	if err != nil {
		return ErrDataInvalid{err.Error()}
	}

	return nil
}

// GetWithWBF demonstrates WBF dbpg read operations with retry
func (p *WBFPostgresDatabase) GetWithWBF(ctx context.Context, query string, args ...interface{}) ([]map[string]interface{}, error) {
	wbfDB := p.db.GetWBF()
	if wbfDB == nil {
		return nil, ErrDataInvalid{"WBF database not initialized"}
	}

	// Use WBF retry mechanism for database operations
	retryStrategy := retry.Strategy{
		Attempts: 3,
		Delay:    time.Second,
		Backoff:  2,
	}

	rows, err := wbfDB.QueryWithRetry(ctx, retryStrategy, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		// This is a simplified example - in practice you'd scan into proper structs
		// For now, we'll just return empty results to demonstrate the pattern
		results = append(results, make(map[string]interface{}))
	}

	return results, nil
}

// BatchInsertWithWBF demonstrates WBF batch operations
func (p *WBFPostgresDatabase) BatchInsertWithWBF(ctx context.Context, queries []string) error {
	wbfDB := p.db.GetWBF()
	if wbfDB == nil {
		return ErrDataInvalid{"WBF database not initialized"}
	}

	// Create a channel for batch operations
	ch := make(chan string)

	// Start batch execution in a goroutine
	go wbfDB.BatchExec(ctx, ch)

	// Send queries to the batch channel
	for _, query := range queries {
		select {
		case ch <- query:
		case <-ctx.Done():
			close(ch)
			return ctx.Err()
		}
	}

	// Close the channel to signal completion
	close(ch)

	return nil
}

// HealthCheck performs a health check using WBF database
func (p *WBFPostgresDatabase) HealthCheck(ctx context.Context) error {
	wbfDB := p.db.GetWBF()
	if wbfDB == nil {
		return ErrDataInvalid{"WBF database not initialized"}
	}

	// Simple ping query using WBF
	_, err := wbfDB.ExecWithRetry(ctx, retry.Strategy{
		Attempts: 1,
		Delay:    time.Second,
		Backoff:  1,
	}, "SELECT 1")

	return err
}
