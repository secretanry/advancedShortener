package pg

import (
	"context"
	"fmt"

	"github.com/wb-go/wbf/dbpg"

	"base/modules/config"
)

var (
	globalPostgres *Postgres
)

type Postgres struct {
	WBF *dbpg.DB
}

func (p *Postgres) Init(_ chan error) error {
	cfg := config.GetConfig()

	masterDSN := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable",
		cfg.DbHost, cfg.DbUser, cfg.DbPass, cfg.DbName, cfg.DbPort)

	slaveDSNs := []string{masterDSN}

	opts := &dbpg.Options{
		MaxOpenConns: 10,
		MaxIdleConns: 5,
	}

	wbfDB, err := dbpg.New(masterDSN, slaveDSNs, opts)
	if err != nil {
		return fmt.Errorf("failed to initialize WBF PostgreSQL: %v", err)
	}
	p.WBF = wbfDB

	globalPostgres = p
	return nil
}

func (p *Postgres) SuccessfulMessage() string {
	return "Postgres successfully initialized"
}

func (p *Postgres) Shutdown(_ context.Context) error {
	if p.WBF != nil {
		if p.WBF.Master != nil {
			if err := p.WBF.Master.Close(); err != nil {
				return fmt.Errorf("failed to close WBF master connection: %v", err)
			}
		}
		for i, slave := range p.WBF.Slaves {
			if slave != nil {
				if err := slave.Close(); err != nil {
					return fmt.Errorf("failed to close WBF slave connection %d: %v", i, err)
				}
			}
		}
	}

	return nil
}

func (p *Postgres) GetWBF() *dbpg.DB {
	return p.WBF
}

func GetWBF() *dbpg.DB {
	if globalPostgres == nil {
		return nil
	}
	return globalPostgres.WBF
}
