package wallet

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"repo.blockfint.com/kbao/kbao-membership-service/custom_error"
)

func (r Repository) GetCustomerByID(ctx context.Context, customerID string) (int64, error) {
	var id int64
	err := r.db.QueryRow(ctx, `
		SELECT id FROM customers 
		WHERE customer_id = $1 AND deleted_at IS NULL
	`, customerID).Scan(&id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, custom_error.ErrCustomerNotFound
		}
		r.Logger.Errorf("error getting customer by ID: %v", err)
		return 0, err
	}

	return id, nil
}
