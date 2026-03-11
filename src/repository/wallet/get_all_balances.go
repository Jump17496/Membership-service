package wallet

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

func (r Repository) GetAllPointBalances(ctx context.Context, customerID int64) ([]BalanceInfo, error) {
	rows, err := r.db.Query(ctx, `
		SELECT p.point_type, COALESCE(pb.balance, 0) as balance
		FROM points p
		LEFT JOIN point_balances pb ON p.id = pb.point_id AND pb.customer_id = $1 AND pb.deleted_at IS NULL
		WHERE p.deleted_at IS NULL
		ORDER BY p.point_type
	`, customerID)

	if err != nil {
		r.Logger.Errorf("error getting all point balances: %v", err)
		return nil, err
	}
	defer rows.Close()

	var balances []BalanceInfo
	for rows.Next() {
		var balanceInfo BalanceInfo
		var balance decimal.Decimal
		err := rows.Scan(&balanceInfo.PointType, &balance)
		if err != nil {
			r.Logger.Errorf("error scanning balance: %v", err)
			return nil, err
		}
		balanceInfo.Balance = balance
		balances = append(balances, balanceInfo)
	}

	if err := rows.Err(); err != nil {
		if err != pgx.ErrNoRows {
			r.Logger.Errorf("error iterating balances: %v", err)
			return nil, err
		}
	}

	return balances, nil
}
