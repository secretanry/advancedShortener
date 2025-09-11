package database

import (
	"context"
	"fmt"

	"base/modules/pg"
)

type PostgresDatabase struct {
	db *pg.Postgres
}

func NewPostgres(postgres *pg.Postgres) *PostgresDatabase {
	return &PostgresDatabase{
		db: postgres,
	}
}

// HealthCheck performs a health check on the database
func (p *PostgresDatabase) HealthCheck(ctx context.Context) error {
	// Simple ping query to check database connectivity using WBF dbpg
	wbfDB := p.db.GetWBF()
	if wbfDB == nil {
		return fmt.Errorf("WBF database not initialized")
	}

	// Use a simple query to test connectivity
	_, err := wbfDB.Master.QueryContext(ctx, "SELECT 1")
	return err
}
