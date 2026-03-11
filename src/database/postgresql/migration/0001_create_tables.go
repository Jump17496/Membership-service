package migration

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

var createTablesMigration = &Migration{
	Number: 1,
	Name:   "create wallet and loyalty system tables",
	Forwards: func(pool *pgxpool.Pool) error {
		ctx := context.Background()

		// Create customers table
		customersSQL := `
			CREATE TABLE IF NOT EXISTS "customers" (
				"id" SERIAL PRIMARY KEY,
				"customer_id" VARCHAR(255) NOT NULL UNIQUE,
				"name" VARCHAR(255) NOT NULL,
				"email" VARCHAR(255),
				"phone" VARCHAR(50),
				"created_at" TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
				"updated_at" TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
				"deleted_at" TIMESTAMPTZ NULL
			);
			CREATE INDEX IF NOT EXISTS idx_customers_customer_id ON "customers"("customer_id");
			CREATE INDEX IF NOT EXISTS idx_customers_deleted_at ON "customers"("deleted_at");
		`
		_, err := pool.Exec(ctx, customersSQL)
		if err != nil {
			return errors.Wrap(err, "unable to create customers table")
		}

		// Create points table
		pointsSQL := `
			CREATE TABLE IF NOT EXISTS "points" (
				"id" SERIAL PRIMARY KEY,
				"point_type" VARCHAR(100) NOT NULL UNIQUE,
				"description" TEXT,
				"created_at" TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
				"updated_at" TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
				"deleted_at" TIMESTAMPTZ NULL
			);
			CREATE INDEX IF NOT EXISTS idx_points_point_type ON "points"("point_type");
			CREATE INDEX IF NOT EXISTS idx_points_deleted_at ON "points"("deleted_at");
		`
		_, err = pool.Exec(ctx, pointsSQL)
		if err != nil {
			return errors.Wrap(err, "unable to create points table")
		}

		// Create point_balances table
		pointBalancesSQL := `
			CREATE TABLE IF NOT EXISTS "point_balances" (
				"id" SERIAL PRIMARY KEY,
				"customer_id" INTEGER NOT NULL REFERENCES "customers"("id"),
				"point_id" INTEGER NOT NULL REFERENCES "points"("id"),
				"balance" DECIMAL(20, 2) NOT NULL DEFAULT 0,
				"created_at" TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
				"updated_at" TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
				"deleted_at" TIMESTAMPTZ NULL,
				UNIQUE("customer_id", "point_id")
			);
			CREATE INDEX IF NOT EXISTS idx_point_balances_customer_id ON "point_balances"("customer_id");
			CREATE INDEX IF NOT EXISTS idx_point_balances_point_id ON "point_balances"("point_id");
			CREATE INDEX IF NOT EXISTS idx_point_balances_deleted_at ON "point_balances"("deleted_at");
		`
		_, err = pool.Exec(ctx, pointBalancesSQL)
		if err != nil {
			return errors.Wrap(err, "unable to create point_balances table")
		}

		// Create exchange_rates table
		exchangeRatesSQL := `
			CREATE TABLE IF NOT EXISTS "exchange_rates" (
				"id" SERIAL PRIMARY KEY,
				"from_point_id" INTEGER NOT NULL REFERENCES "points"("id"),
				"to_point_id" INTEGER NOT NULL REFERENCES "points"("id"),
				"rate" DECIMAL(20, 6) NOT NULL,
				"created_at" TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
				"updated_at" TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
				"deleted_at" TIMESTAMPTZ NULL,
				UNIQUE("from_point_id", "to_point_id")
			);
			CREATE INDEX IF NOT EXISTS idx_exchange_rates_from_point_id ON "exchange_rates"("from_point_id");
			CREATE INDEX IF NOT EXISTS idx_exchange_rates_to_point_id ON "exchange_rates"("to_point_id");
			CREATE INDEX IF NOT EXISTS idx_exchange_rates_deleted_at ON "exchange_rates"("deleted_at");
		`
		_, err = pool.Exec(ctx, exchangeRatesSQL)
		if err != nil {
			return errors.Wrap(err, "unable to create exchange_rates table")
		}

		// Create point_transactions table
		pointTransactionsSQL := `
			CREATE TABLE IF NOT EXISTS "point_transactions" (
				"id" SERIAL PRIMARY KEY,
				"customer_id" INTEGER NOT NULL REFERENCES "customers"("id"),
				"point_id" INTEGER NOT NULL REFERENCES "points"("id"),
				"transaction_type" VARCHAR(50) NOT NULL,
				"amount" DECIMAL(20, 2) NOT NULL,
				"balance_before" DECIMAL(20, 2) NOT NULL,
				"balance_after" DECIMAL(20, 2) NOT NULL,
				"reference_id" VARCHAR(255),
				"description" TEXT,
				"created_at" TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
				"deleted_at" TIMESTAMPTZ NULL
			);
			CREATE INDEX IF NOT EXISTS idx_point_transactions_customer_id ON "point_transactions"("customer_id");
			CREATE INDEX IF NOT EXISTS idx_point_transactions_point_id ON "point_transactions"("point_id");
			CREATE INDEX IF NOT EXISTS idx_point_transactions_transaction_type ON "point_transactions"("transaction_type");
			CREATE INDEX IF NOT EXISTS idx_point_transactions_reference_id ON "point_transactions"("reference_id");
			CREATE INDEX IF NOT EXISTS idx_point_transactions_deleted_at ON "point_transactions"("deleted_at");
		`
		_, err = pool.Exec(ctx, pointTransactionsSQL)
		if err != nil {
			return errors.Wrap(err, "unable to create point_transactions table")
		}

		// Create transaction_logs table
		transactionLogsSQL := `
			CREATE TABLE IF NOT EXISTS "transaction_logs" (
				"id" SERIAL PRIMARY KEY,
				"request_id" VARCHAR(255) NOT NULL,
				"endpoint" VARCHAR(255) NOT NULL,
				"method" VARCHAR(10) NOT NULL,
				"request_body" JSONB,
				"response_body" JSONB,
				"response_code" INTEGER,
				"created_at" TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
				"deleted_at" TIMESTAMPTZ NULL
			);
			CREATE INDEX IF NOT EXISTS idx_transaction_logs_request_id ON "transaction_logs"("request_id");
			CREATE INDEX IF NOT EXISTS idx_transaction_logs_endpoint ON "transaction_logs"("endpoint");
			CREATE INDEX IF NOT EXISTS idx_transaction_logs_deleted_at ON "transaction_logs"("deleted_at");
		`
		_, err = pool.Exec(ctx, transactionLogsSQL)
		if err != nil {
			return errors.Wrap(err, "unable to create transaction_logs table")
		}

		// Create idempotency_keys table
		idempotencyKeysSQL := `
			CREATE TABLE IF NOT EXISTS "idempotency_keys" (
				"id" SERIAL PRIMARY KEY,
				"request_id" VARCHAR(255) NOT NULL UNIQUE,
				"response_body" JSONB,
				"response_code" INTEGER,
				"created_at" TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
				"deleted_at" TIMESTAMPTZ NULL
			);
			CREATE INDEX IF NOT EXISTS idx_idempotency_keys_request_id ON "idempotency_keys"("request_id");
			CREATE INDEX IF NOT EXISTS idx_idempotency_keys_deleted_at ON "idempotency_keys"("deleted_at");
		`
		_, err = pool.Exec(ctx, idempotencyKeysSQL)
		if err != nil {
			return errors.Wrap(err, "unable to create idempotency_keys table")
		}

		return nil
	},
}

func init() {
	Migrations = append(Migrations, createTablesMigration)
}
