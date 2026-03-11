package migration

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
	"github.com/spf13/viper"

	"repo.blockfint.com/kbao/kbao-membership-service/global_variable"
	"repo.blockfint.com/kbao/kbao-membership-service/logger"
)

var migrationTable = "migrations"

type Migration struct {
	Number uint
	Name   string

	Forwards func(pool *pgxpool.Pool) error
}

var Migrations []*Migration

func Migrate(dryRun bool, number int, forceMigrate bool, isTest bool) error {
	dbHost := viper.GetString("Database.Host")
	dbPort := viper.GetString("Database.Port")
	dbUser := viper.GetString("Database.Username")

	if dbUser == "" {
		dbUser = "postgres"
	}

	dbPassword := viper.GetString("Database.Password")
	if dbPassword == "" {
		dbPassword = "postgres"
	}
	dbName := viper.GetString("Database.DatabaseName")

	dbSchema := ""
	if isTest {
		dbSchema = viper.GetString("Database.DatabaseTestSchema")
	} else {
		dbSchema = viper.GetString("Database.DatabaseSchema")
	}

	if dryRun {
		logger.Logger.Infof("=== DRY RUN ===")
	}

	// check for duplicate migration Number
	migrationIDs := make(map[uint]struct{})
	for _, migration := range Migrations {
		if _, ok := migrationIDs[migration.Number]; ok {
			err := fmt.Errorf("duplicate migration Number found: %d", migration.Number)
			logger.Logger.Errorf("Unable to apply migrations, err: %+v", err)
			return err
		}

		migrationIDs[migration.Number] = struct{}{}
	}

	sort.Slice(Migrations, func(i, j int) bool {
		return Migrations[i].Number < Migrations[j].Number
	})

	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s search_path=%s sslmode=disable TimeZone=%s",
		dbHost,
		dbPort,
		dbUser,
		dbPassword,
		dbName,
		dbSchema,
		global_variable.TimeZone,
	)

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		logger.Logger.Errorf("unable to connect db: %+v", err)
		return errors.Wrap(err, "unable to connect db")
	}
	defer pool.Close()

	// Force Migrate Zone
	if forceMigrate {
		logger.Logger.Infof("=== FORCE MIGRATE ===")
		_, err := pool.Exec(ctx, "DROP TABLE IF EXISTS migrations")
		if err != nil {
			return errors.Wrap(err, "unable to drop migrations table")
		}
	}
	// create schema
	_, err = pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+dbSchema)
	if err != nil {
		return errors.Wrap(err, "unable to create schema")
	}

	// Make sure Migration table is there
	logger.Logger.Debugf("ensuring migrations table is present")
	createTableSQL := `
		CREATE TABLE IF NOT EXISTS ` + migrationTable + ` (
			number SERIAL PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`
	_, err = pool.Exec(ctx, createTableSQL)
	if err != nil {
		return errors.Wrap(err, "unable to create migrations table")
	}

	if number == -1 {
		number = int(Migrations[len(Migrations)-1].Number)
	}

	skipNumberError := false
	for _, migration := range Migrations {
		if migration.Number > uint(number) {
			break
		}
		// check number is exist
		var existingNumber uint
		err := pool.QueryRow(ctx, "SELECT number FROM "+migrationTable+" WHERE number = $1", migration.Number).Scan(&existingNumber)
		if err == nil {
			logger.Logger.Infof("skip migration number: %d", migration.Number)
			continue
		}

		migrationLogger := logger.Logger.With(
			"migration_number", migration.Number,
		)

		migrationLogger.Infof("applying migration %q", migration.Name)

		if dryRun {
			continue
		}

		tx, err := pool.Begin(ctx)
		if err != nil {
			logger.Logger.Errorf("unable to begin transaction. err: %+v", err)
			if !skipNumberError {
				break
			}
			continue
		}

		if err := migration.Forwards(pool); err != nil {
			logger.Logger.Errorf("unable to apply migration, rolling back. err: %+v", err)
			if err := tx.Rollback(ctx); err != nil {
				logger.Logger.Errorf("unable to rollback... err: %+v", err)
			}
			if !skipNumberError {
				break
			}
			logger.Logger.Errorf("skip migration number : %+v", migration.Number)
			continue
		}

		if err := tx.Commit(ctx); err != nil {
			tx.Rollback(ctx)
			logger.Logger.Errorf("unable to commit transaction... err: %+v", err)
			if !skipNumberError {
				break
			}
			continue
		}

		// Create migration record
		_, err = pool.Exec(ctx, "INSERT INTO "+migrationTable+" (number, name, created_at) VALUES ($1, $2, $3)", migration.Number, migration.Name, time.Now())
		if err != nil {
			logger.Logger.Errorf("unable to create migration record. err: %+v", err)
			if !skipNumberError {
				break
			}
		}

	}

	return nil
}
