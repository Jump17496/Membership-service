package wallet

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
	"repo.blockfint.com/kbao/kbao-membership-service/custom_error"
)

func (r Repository) GetExchangeRate(ctx context.Context, fromPointID int64, toPointID int64) (decimal.Decimal, error) {
	var rate decimal.Decimal
	err := r.db.QueryRow(ctx, `
		SELECT rate FROM exchange_rates 
		WHERE from_point_id = $1 AND to_point_id = $2 AND deleted_at IS NULL
	`, fromPointID, toPointID).Scan(&rate)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return decimal.Zero, custom_error.ErrExchangeRateNotFound
		}
		r.Logger.Errorf("error getting exchange rate: %v", err)
		return decimal.Zero, err
	}

	return rate, nil
}
