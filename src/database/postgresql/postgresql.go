package postgresql

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spf13/viper"

	"repo.blockfint.com/kbao/kbao-membership-service/logger"
)

var DatabasePool *pgxpool.Pool

type JSONB map[string]interface{}

func (a *JSONB) Value() (driver.Value, error) {
	return json.Marshal(*a)
}

func (a *JSONB) Scan(value interface{}) error {
	b, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(b, a)
}

func InitDatabasePool(isTest bool) {
	// Init Database Config
	userName := viper.GetString("Database.Username")
	password := viper.GetString("Database.Password")
	host := viper.GetString("Database.Host")
	port := viper.GetInt("Database.Port")
	databaseName := viper.GetString("Database.DatabaseName")
	databaseSchema := viper.GetString("Database.DatabaseSchema")
	connectionTimeout := viper.GetInt("Database.ConnectionTimeout")

	if isTest {
		databaseSchema = viper.GetString("Database.DatabaseTestSchema")
	}

	// Build connection string for pgxpool
	connStr := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s search_path=%s connect_timeout=%d",
		host,
		port,
		userName,
		password,
		databaseName,
		databaseSchema,
		connectionTimeout,
	)

	// Configure pgxpool
	config, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		logger.Logger.Errorf("Unable to parse database config: %s\n", err)
		os.Exit(1)
	}

	// Set connection pool settings
	config.MaxConns = int32(viper.GetInt("Database.MaxConnection"))
	config.MinConns = int32(viper.GetInt("Database.MinConnection"))
	config.MaxConnLifetime = time.Duration(viper.GetInt("Database.SetConnMaxLifetime")) * time.Second

	// Create connection pool
	ctx := context.Background()
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		logger.Logger.Errorf("Unable to connect to database: %s\n", err)
		os.Exit(1)
	}

	// Test the connection
	if err := pool.Ping(ctx); err != nil {
		logger.Logger.Errorf("Unable to ping database: %s\n", err)
		os.Exit(1)
	}

	if isTest {
		_, err = pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+databaseSchema)
		if err != nil {
			logger.Logger.Errorf("Unable to create schema: %s\n", err)
			os.Exit(1)
		}
	}

	// Enable pgcrypto extension
	if _, err := pool.Exec(ctx, "CREATE EXTENSION IF NOT EXISTS \"pgcrypto\";"); err != nil {
		logger.Logger.Errorf("Unable to enable pgcrypto extension: %s\n", err)
		os.Exit(1)
	}

	DatabasePool = pool
	logger.Logger.Info("Database connection pool initialized successfully")
}

func ShutdownDatabase() {
	logger.Logger.Info("Database pool is shutting down")
	if DatabasePool != nil {
		DatabasePool.Close()
	}
}
