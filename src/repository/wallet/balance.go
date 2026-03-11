package wallet

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

func (r Repository) GetPointBalance(ctx context.Context, customerID int64, pointID int64) (decimal.Decimal, error) {
	var balance decimal.Decimal
	err := r.db.QueryRow(ctx, `
		SELECT balance FROM point_balances 
		WHERE customer_id = $1 AND point_id = $2 AND deleted_at IS NULL
	`, customerID, pointID).Scan(&balance)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return decimal.Zero, nil
		}
		r.Logger.Errorf("error getting point balance: %v", err)
		return decimal.Zero, err
	}

	return balance, nil
}

func (r Repository) CreateOrUpdatePointBalance(ctx context.Context, tx pgx.Tx, customerID int64, pointID int64, balance decimal.Decimal) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO point_balances (customer_id, point_id, balance, updated_at)
		VALUES ($1, $2, $3, CURRENT_TIMESTAMP)
		ON CONFLICT (customer_id, point_id) 
		DO UPDATE SET balance = $3, updated_at = CURRENT_TIMESTAMP
		WHERE point_balances.deleted_at IS NULL
	`, customerID, pointID, balance)

	if err != nil {
		r.Logger.Errorf("error creating or updating point balance: %v", err)
		return err
	}

	return nil
}
