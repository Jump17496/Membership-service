package wallet

import (
	"context"
	"fmt"

	"repo.blockfint.com/kbao/kbao-membership-service/custom_error"
	walletDto "repo.blockfint.com/kbao/kbao-membership-service/dto/wallet"
)

func (s *Service) ExchangePoint(ctx context.Context, request walletDto.ExchangePointRequest) (*walletDto.ExchangePointResponse, error) {
	s.Logger.Infof("exchanging points for customer: %s, from: %s, to: %s, amount: %s", request.CustomerID, request.FromPointType, request.ToPointType, request.Amount.String())

	// Get customer ID
	customerDBID, err := s.Repo.GetCustomerByID(ctx, request.CustomerID)
	if err != nil {
		return nil, err
	}

	// Get point IDs
	fromPointID, err := s.Repo.GetPointByType(ctx, request.FromPointType)
	if err != nil {
		return nil, err
	}

	toPointID, err := s.Repo.GetPointByType(ctx, request.ToPointType)
	if err != nil {
		return nil, err
	}

	// Get exchange rate
	exchangeRate, err := s.Repo.GetExchangeRate(ctx, fromPointID, toPointID)
	if err != nil {
		return nil, err
	}

	// Calculate amount to receive
	toAmount := request.Amount.Mul(exchangeRate)

	// Begin transaction
	tx, err := s.Repo.BeginTx(ctx)
	if err != nil {
		s.Logger.Errorf("error beginning transaction: %v", err)
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Get current balances
	fromBalanceBefore, err := s.Repo.GetPointBalance(ctx, customerDBID, fromPointID)
	if err != nil {
		return nil, err
	}

	// Validate balance
	if fromBalanceBefore.LessThan(request.Amount) {
		return nil, custom_error.ErrInsufficientBalance
	}

	toBalanceBefore, err := s.Repo.GetPointBalance(ctx, customerDBID, toPointID)
	if err != nil {
		return nil, err
	}

	// Calculate new balances
	fromBalanceAfter := fromBalanceBefore.Sub(request.Amount)
	toBalanceAfter := toBalanceBefore.Add(toAmount)

	// Update balances atomically
	err = s.Repo.CreateOrUpdatePointBalance(ctx, tx, customerDBID, fromPointID, fromBalanceAfter)
	if err != nil {
		return nil, err
	}

	err = s.Repo.CreateOrUpdatePointBalance(ctx, tx, customerDBID, toPointID, toBalanceAfter)
	if err != nil {
		return nil, err
	}

	// Create transaction records
	fromTransactionID, err := s.Repo.CreatePointTransaction(ctx, tx, customerDBID, fromPointID, "exchange_out", request.Amount, fromBalanceBefore, fromBalanceAfter, request.ReferenceID, request.Description)
	if err != nil {
		return nil, err
	}

	toTransactionID, err := s.Repo.CreatePointTransaction(ctx, tx, customerDBID, toPointID, "exchange_in", toAmount, toBalanceBefore, toBalanceAfter, request.ReferenceID, request.Description)
	if err != nil {
		return nil, err
	}

	// Commit transaction
	err = tx.Commit(ctx)
	if err != nil {
		s.Logger.Errorf("error committing transaction: %v", err)
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	response := &walletDto.ExchangePointResponse{
		CustomerID:        request.CustomerID,
		FromPointType:     request.FromPointType,
		ToPointType:       request.ToPointType,
		FromAmount:        request.Amount,
		ToAmount:          toAmount,
		ExchangeRate:      exchangeRate,
		FromBalanceBefore: fromBalanceBefore,
		FromBalanceAfter:  fromBalanceAfter,
		ToBalanceBefore:   toBalanceBefore,
		ToBalanceAfter:    toBalanceAfter,
		FromTransactionID: fromTransactionID,
		ToTransactionID:   toTransactionID,
	}

	return response, nil
}
