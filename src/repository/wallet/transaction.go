package wallet

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

func (r Repository) CreatePointTransaction(ctx context.Context, tx pgx.Tx, customerID int64, pointID int64, transactionType string, amount decimal.Decimal, balanceBefore decimal.Decimal, balanceAfter decimal.Decimal, referenceID string, description string) (int64, error) {
	var transactionID int64
	err := tx.QueryRow(ctx, `
		INSERT INTO point_transactions 
		(customer_id, point_id, transaction_type, amount, balance_before, balance_after, reference_id, description)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`, customerID, pointID, transactionType, amount, balanceBefore, balanceAfter, referenceID, description).Scan(&transactionID)

	if err != nil {
		r.Logger.Errorf("error creating point transaction: %v", err)
		return 0, err
	}

	return transactionID, nil
}

func (r Repository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.db.Begin(ctx)
}
