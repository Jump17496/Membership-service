package wallet

import (
	"context"
)

func (r Repository) CreateTransactionLog(ctx context.Context, requestID string, endpoint string, method string, requestBody []byte, responseBody []byte, responseCode int) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO transaction_logs 
		(request_id, endpoint, method, request_body, response_body, response_code)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, requestID, endpoint, method, requestBody, responseBody, responseCode)

	if err != nil {
		r.Logger.Errorf("error creating transaction log: %v", err)
		return err
	}

	return nil
}
