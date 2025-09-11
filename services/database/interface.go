package database

import (
	"context"
)

var (
	dbInstance    Database
	wbfDbInstance WBFDatabase
)

type Database interface {
	HealthCheck(ctx context.Context) error
}

type WBFDatabase interface {
	InsertWithWBF(ctx context.Context, query string, args ...interface{}) error
	GetWithWBF(ctx context.Context, query string, args ...interface{}) ([]map[string]interface{}, error)
	BatchInsertWithWBF(ctx context.Context, queries []string) error
	HealthCheck(ctx context.Context) error
}

func SetDatabase(database Database) {
	dbInstance = database
}

func GetDatabase() Database {
	return dbInstance
}

func SetWBFDatabase(database WBFDatabase) {
	wbfDbInstance = database
}

func GetWBFDatabase() WBFDatabase {
	return wbfDbInstance
}
