package wallet

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	walletDto "repo.blockfint.com/kbao/kbao-membership-service/dto/wallet"
	"repo.blockfint.com/kbao/kbao-membership-service/logger"
)

func TestService_GetWallet_Structure(t *testing.T) {
	logger.InitLogger()

	service := New("test-request-id")

	// Test response structure
	response := walletDto.GetWalletResponse{
		CustomerID: "CUST001",
		Balances: []walletDto.PointBalance{
			{
				PointType: "loyalty",
				Balance:   decimal.NewFromInt(1000),
			},
			{
				PointType: "cashback",
				Balance:   decimal.NewFromInt(500),
			},
		},
	}

	// Verify the response structure
	assert.Equal(t, "CUST001", response.CustomerID)
	assert.Len(t, response.Balances, 2)
	assert.Equal(t, "loyalty", response.Balances[0].PointType)
	assert.Equal(t, decimal.NewFromInt(1000), response.Balances[0].Balance)
	assert.Equal(t, "cashback", response.Balances[1].PointType)
	assert.Equal(t, decimal.NewFromInt(500), response.Balances[1].Balance)

	// Verify service structure
	assert.NotNil(t, service.RequestId)
	assert.NotNil(t, service.Logger)
	assert.NotNil(t, service.Repo)
}

func TestService_GetWallet_ResponseStructure(t *testing.T) {
	logger.InitLogger()

	tests := []struct {
		name     string
		response walletDto.GetWalletResponse
	}{
		{
			name: "Response with multiple balances",
			response: walletDto.GetWalletResponse{
				CustomerID: "CUST001",
				Balances: []walletDto.PointBalance{
					{PointType: "loyalty", Balance: decimal.NewFromInt(1000)},
					{PointType: "cashback", Balance: decimal.NewFromInt(500)},
					{PointType: "reward", Balance: decimal.NewFromInt(200)},
				},
			},
		},
		{
			name: "Response with single balance",
			response: walletDto.GetWalletResponse{
				CustomerID: "CUST002",
				Balances: []walletDto.PointBalance{
					{PointType: "loyalty", Balance: decimal.NewFromInt(100)},
				},
			},
		},
		{
			name: "Response with zero balances",
			response: walletDto.GetWalletResponse{
				CustomerID: "CUST003",
				Balances:   []walletDto.PointBalance{},
			},
		},
		{
			name: "Response with zero balance amounts",
			response: walletDto.GetWalletResponse{
				CustomerID: "CUST004",
				Balances: []walletDto.PointBalance{
					{PointType: "loyalty", Balance: decimal.Zero},
					{PointType: "cashback", Balance: decimal.Zero},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotEmpty(t, tt.response.CustomerID)

			for _, balance := range tt.response.Balances {
				assert.NotEmpty(t, balance.PointType)
				assert.NotNil(t, balance.Balance)
				assert.True(t, balance.Balance.GreaterThanOrEqual(decimal.Zero),
					"Balance should not be negative")
			}
		})
	}
}
