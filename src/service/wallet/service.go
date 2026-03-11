package wallet

import (
	"go.uber.org/zap"

	"membership-service/logger"
	walletRepo "membership-service/repository/wallet"
)

type Service struct {
	RequestId string
	Logger    *zap.SugaredLogger
	Repo      walletRepo.RepositoryInterface
}

func New(requestId string) *Service {
	return &Service{
		RequestId: requestId,
		Logger: logger.Logger.With(
			"request_id", requestId,
			"part", "service_wallet",
		),
		Repo: walletRepo.New(requestId, ""),
	}
}
