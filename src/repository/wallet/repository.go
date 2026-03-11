package wallet

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"repo.blockfint.com/kbao/kbao-membership-service/database/postgresql"
	"repo.blockfint.com/kbao/kbao-membership-service/logger"
)

type BalanceInfo struct {
	PointType string
	Balance   decimal.Decimal
}

type RepositoryInterface interface {
	GetCustomerByID(ctx context.Context, customerID string) (int64, error)
	GetPointByType(ctx context.Context, pointType string) (int64, error)
	GetPointBalance(ctx context.Context, customerID int64, pointID int64) (decimal.Decimal, error)
	GetAllPointBalances(ctx context.Context, customerID int64) ([]BalanceInfo, error)
	CreateOrUpdatePointBalance(ctx context.Context, tx pgx.Tx, customerID int64, pointID int64, balance decimal.Decimal) error
	GetExchangeRate(ctx context.Context, fromPointID int64, toPointID int64) (decimal.Decimal, error)
	CreatePointTransaction(ctx context.Context, tx pgx.Tx, customerID int64, pointID int64, transactionType string, amount decimal.Decimal, balanceBefore decimal.Decimal, balanceAfter decimal.Decimal, referenceID string, description string) (int64, error)
	CheckIdempotency(ctx context.Context, requestID string) (bool, []byte, int, error)
	SaveIdempotency(ctx context.Context, requestID string, responseBody []byte, responseCode int) error
	CreateTransactionLog(ctx context.Context, requestID string, endpoint string, method string, requestBody []byte, responseBody []byte, responseCode int) error
	BeginTx(ctx context.Context) (pgx.Tx, error)
}

type Repository struct {
	RequestId string
	UserId    string
	Logger    *zap.SugaredLogger
	db        *pgxpool.Pool
}

func New(requestId string, userId string) RepositoryInterface {
	modelObj := Repository{
		RequestId: requestId,
		UserId:    userId,
		db:        postgresql.DatabasePool,
	}
	modelObj.Logger = logger.Logger.With(
		"request_id", requestId,
		"user_id", userId,
		"part", "repository_wallet",
	)
	return modelObj
}
