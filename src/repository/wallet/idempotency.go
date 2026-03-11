package wallet

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (r Repository) CheckIdempotency(ctx context.Context, requestID string) (bool, []byte, int, error) {
	var responseBody []byte
	var responseCode int
	err := r.db.QueryRow(ctx, `
		SELECT response_body, response_code FROM idempotency_keys 
		WHERE request_id = $1 AND deleted_at IS NULL
	`, requestID).Scan(&responseBody, &responseCode)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil, 0, nil
		}
		r.Logger.Errorf("error checking idempotency: %v", err)
		return false, nil, 0, err
	}

	return true, responseBody, responseCode, nil
}

func (r Repository) SaveIdempotency(ctx context.Context, requestID string, responseBody []byte, responseCode int) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO idempotency_keys (request_id, response_body, response_code)
		VALUES ($1, $2, $3)
		ON CONFLICT (request_id) DO NOTHING
	`, requestID, responseBody, responseCode)

	if err != nil {
		r.Logger.Errorf("error saving idempotency: %v", err)
		return err
	}

	return nil
}
