package wallet

import (
	"context"
	"fmt"

	walletDto "repo.blockfint.com/kbao/kbao-membership-service/dto/wallet"
)

func (s *Service) EarnPoint(ctx context.Context, request walletDto.EarnPointRequest) (*walletDto.EarnPointResponse, error) {
	s.Logger.Infof("earning points for customer: %s, point_type: %s, amount: %s", request.CustomerID, request.PointType, request.Amount.String())

	// Get customer ID
	customerDBID, err := s.Repo.GetCustomerByID(ctx, request.CustomerID)
	if err != nil {
		return nil, err
	}

	// Get point ID
	pointID, err := s.Repo.GetPointByType(ctx, request.PointType)
	if err != nil {
		return nil, err
	}

	// Begin transaction
	tx, err := s.Repo.BeginTx(ctx)
	if err != nil {
		s.Logger.Errorf("error beginning transaction: %v", err)
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Get current balance
	balanceBefore, err := s.Repo.GetPointBalance(ctx, customerDBID, pointID)
	if err != nil {
		return nil, err
	}

	// Calculate new balance
	balanceAfter := balanceBefore.Add(request.Amount)

	// Update balance atomically
	err = s.Repo.CreateOrUpdatePointBalance(ctx, tx, customerDBID, pointID, balanceAfter)
	if err != nil {
		return nil, err
	}

	// Create transaction record
	transactionID, err := s.Repo.CreatePointTransaction(ctx, tx, customerDBID, pointID, "earn", request.Amount, balanceBefore, balanceAfter, request.ReferenceID, request.Description)
	if err != nil {
		return nil, err
	}

	// Commit transaction
	err = tx.Commit(ctx)
	if err != nil {
		s.Logger.Errorf("error committing transaction: %v", err)
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	response := &walletDto.EarnPointResponse{
		CustomerID:    request.CustomerID,
		PointType:     request.PointType,
		Amount:        request.Amount,
		BalanceBefore: balanceBefore,
		BalanceAfter:  balanceAfter,
		TransactionID: transactionID,
	}

	return response, nil
}
