package initializer

import (
	"context"
	"fmt"
	"log"

	dbmigrate "base/database"
	"base/modules/config"
	"base/modules/graceful"
	"base/modules/monitoring"
	"base/modules/pg"
	"base/modules/server"
	"base/services/cache"
	"base/services/database"
)

var (
	initializedUnitsList []Initializable
)

func Init() {
	var err error
	err = graceful.Init()
	if err != nil {
		log.Fatal(err)
	}
	unitsList := []Initializable{
		new(config.Config),
		new(monitoring.Monitoring),
	}
	initUnits(unitsList)

	optionalUnits, err := identifyOptionalUnits()
	if err != nil {
		log.Printf("Database initialization failed: %v", err)
		graceful.DoShutdown()
		return
	}
	initUnits(optionalUnits)

	if err := cache.InitRedis(); err != nil {
		log.Printf("Failed to initialize Redis: %v", err)
	}

	serverUnit := new(server.Server)
	if err := serverUnit.Init(make(chan error)); err != nil {
		log.Printf("Failed to initialize server: %v", err)
		graceful.DoShutdown()
	} else {
		initializedUnitsList = append(initializedUnitsList, serverUnit)
		log.Println(serverUnit.SuccessfulMessage())
	}

	if mon := monitoring.GetMonitoring(); mon != nil {
		healthChecker := mon.GetHealthChecker()
		if healthChecker != nil {
			if dbInstance := database.GetDatabase(); dbInstance != nil {
				healthChecker.SetDatabase(dbInstance)
			}
			cacheHealthChecker := cache.NewCacheHealthChecker()
			healthChecker.SetCache(cacheHealthChecker)
		}
	}
}

func Shutdown(ctx context.Context) {
	for _, u := range initializedUnitsList {
		err := u.Shutdown(ctx)
		if err != nil {
			log.Println(err)
		}
	}
}

func handleErrors(errChan chan error) {
	for {
		select {
		case <-graceful.GetContext().Done():
			return
		case err := <-errChan:
			log.Printf("asyncronous task error: %v", err)
			graceful.DoShutdown()
			return
		}
	}
}

func identifyOptionalUnits() ([]Initializable, error) {
	units := make([]Initializable, 0)
	switch config.GetConfig().DbType {
	case "postgres":
		instance := new(pg.Postgres)
		units = append(units, instance)
		database.SetDatabase(database.NewPostgres(instance))
		// Also set WBF database for advanced operations
		database.SetWBFDatabase(database.NewWBFPostgres(instance))
	default:
		return nil, fmt.Errorf("unknown db type: %s", config.GetConfig().DbType)
	}

	// Run database migrations after database is initialized
	if err := dbmigrate.RunMigrations(); err != nil {
		log.Printf("Failed to run migrations: %v", err)
		// Don't fail the initialization, just log the error
	}

	return units, nil
}

func initUnits(units []Initializable) {
	errChan := make(chan error)
	go handleErrors(errChan)
	for i := range units {
		u := units[i]
		select {
		case <-graceful.GetContext().Done():
			return
		default:
			err := u.Init(errChan)
			if err != nil {
				log.Println(err)
				graceful.DoShutdown()
			} else {
				initializedUnitsList = append(initializedUnitsList, u)
				log.Println(u.SuccessfulMessage())
			}
		}
	}
}

type Initializable interface {
	Init(chan error) error
	SuccessfulMessage() string
	Shutdown(ctx context.Context) error
}
