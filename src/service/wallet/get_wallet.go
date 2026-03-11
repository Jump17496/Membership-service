package wallet

import (
	"context"

	walletDto "repo.blockfint.com/kbao/kbao-membership-service/dto/wallet"
)

func (s *Service) GetWallet(ctx context.Context, customerID string) (*walletDto.GetWalletResponse, error) {
	s.Logger.Infof("getting wallet for customer: %s", customerID)

	// Get customer ID
	customerDBID, err := s.Repo.GetCustomerByID(ctx, customerID)
	if err != nil {
		return nil, err
	}

	// Get all balances
	balanceInfos, err := s.Repo.GetAllPointBalances(ctx, customerDBID)
	if err != nil {
		return nil, err
	}

	// Convert to DTO
	balances := make([]walletDto.PointBalance, len(balanceInfos))
	for i, balanceInfo := range balanceInfos {
		balances[i] = walletDto.PointBalance{
			PointType: balanceInfo.PointType,
			Balance:   balanceInfo.Balance,
		}
	}

	response := &walletDto.GetWalletResponse{
		CustomerID: customerID,
		Balances:   balances,
	}

	return response, nil
}
