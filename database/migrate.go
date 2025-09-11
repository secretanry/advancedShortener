package database

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"base/modules/pg"
)

func RunMigrations() error {
	wbfDB := pg.GetWBF()
	if wbfDB == nil {
		return fmt.Errorf("WBF database not initialized")
	}

	schemaPath := filepath.Join("database", "schema.sql")
	schemaSQL, err := os.ReadFile(schemaPath)
	if err != nil {
		return fmt.Errorf("failed to read schema file: %v", err)
	}

	ctx := context.Background()
	_, err = wbfDB.Master.ExecContext(ctx, string(schemaSQL))
	if err != nil {
		return fmt.Errorf("failed to execute schema: %v", err)
	}

	fmt.Println("Database migrations completed successfully")
	return nil
}
