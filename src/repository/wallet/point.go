package wallet

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"repo.blockfint.com/kbao/kbao-membership-service/custom_error"
)

func (r Repository) GetPointByType(ctx context.Context, pointType string) (int64, error) {
	var id int64
	err := r.db.QueryRow(ctx, `
		SELECT id FROM points 
		WHERE point_type = $1 AND deleted_at IS NULL
	`, pointType).Scan(&id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, custom_error.ErrPointNotFound
		}
		r.Logger.Errorf("error getting point by type: %v", err)
		return 0, err
	}

	return id, nil
}
