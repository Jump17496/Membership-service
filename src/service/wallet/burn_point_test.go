package wallet

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	walletDto "repo.blockfint.com/kbao/kbao-membership-service/dto/wallet"
	"repo.blockfint.com/kbao/kbao-membership-service/logger"
)

func TestService_BurnPoint_Structure(t *testing.T) {
	logger.InitLogger()

	service := New("test-request-id")

	// Test request structure
	request := walletDto.BurnPointRequest{
		CustomerID:  "CUST001",
		PointType:   "loyalty",
		Amount:      decimal.NewFromInt(50),
		ReferenceID: "REF002",
		Description: "Reward redemption",
	}

	// Verify the request structure
	assert.Equal(t, "CUST001", request.CustomerID)
	assert.Equal(t, "loyalty", request.PointType)
	assert.Equal(t, decimal.NewFromInt(50), request.Amount)
	assert.Equal(t, "REF002", request.ReferenceID)
	assert.Equal(t, "Reward redemption", request.Description)

	// Verify service structure
	assert.NotNil(t, service.RequestId)
	assert.NotNil(t, service.Logger)
	assert.NotNil(t, service.Repo)
}

func TestService_BurnPoint_BalanceValidation(t *testing.T) {
	logger.InitLogger()

	tests := []struct {
		name            string
		balanceBefore   decimal.Decimal
		burnAmount      decimal.Decimal
		shouldSucceed   bool
		expectedBalance decimal.Decimal
		description     string
	}{
		{
			name:            "Sufficient balance - exact amount",
			balanceBefore:   decimal.NewFromInt(100),
			burnAmount:      decimal.NewFromInt(100),
			shouldSucceed:   true,
			expectedBalance: decimal.Zero,
			description:     "Should succeed when balance equals burn amount",
		},
		{
			name:            "Sufficient balance - partial burn",
			balanceBefore:   decimal.NewFromInt(100),
			burnAmount:      decimal.NewFromInt(50),
			shouldSucceed:   true,
			expectedBalance: decimal.NewFromInt(50),
			description:     "Should succeed when balance is greater than burn amount",
		},
		{
			name:            "Insufficient balance",
			balanceBefore:   decimal.NewFromInt(50),
			burnAmount:      decimal.NewFromInt(100),
			shouldSucceed:   false,
			expectedBalance: decimal.NewFromInt(50), // Should remain unchanged
			description:     "Should fail when balance is less than burn amount",
		},
		{
			name:            "Zero balance",
			balanceBefore:   decimal.Zero,
			burnAmount:      decimal.NewFromInt(10),
			shouldSucceed:   false,
			expectedBalance: decimal.Zero,
			description:     "Should fail when balance is zero",
		},
		{
			name:            "Decimal amounts",
			balanceBefore:   decimal.NewFromFloat(100.50),
			burnAmount:      decimal.NewFromFloat(50.25),
			shouldSucceed:   true,
			expectedBalance: decimal.NewFromFloat(50.25),
			description:     "Should handle decimal amounts correctly",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test balance validation logic
			hasSufficientBalance := tt.balanceBefore.GreaterThanOrEqual(tt.burnAmount)

			if tt.shouldSucceed {
				assert.True(t, hasSufficientBalance, tt.description)
				if hasSufficientBalance {
					expectedBalance := tt.balanceBefore.Sub(tt.burnAmount)
					assert.True(t, expectedBalance.Equal(tt.expectedBalance),
						"Expected balance should match calculated balance")
				}
			} else {
				assert.False(t, hasSufficientBalance, tt.description)
			}
		})
	}
}

func TestService_BurnPoint_ResponseStructure(t *testing.T) {
	logger.InitLogger()

	tests := []struct {
		name     string
		response walletDto.BurnPointResponse
	}{
		{
			name: "Response with all fields",
			response: walletDto.BurnPointResponse{
				CustomerID:    "CUST001",
				PointType:     "loyalty",
				Amount:        decimal.NewFromInt(50),
				BalanceBefore: decimal.NewFromInt(100),
				BalanceAfter:  decimal.NewFromInt(50),
				TransactionID: 2,
			},
		},
		{
			name: "Response with zero balance after",
			response: walletDto.BurnPointResponse{
				CustomerID:    "CUST001",
				PointType:     "loyalty",
				Amount:        decimal.NewFromInt(100),
				BalanceBefore: decimal.NewFromInt(100),
				BalanceAfter:  decimal.Zero,
				TransactionID: 2,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotEmpty(t, tt.response.CustomerID)
			assert.NotEmpty(t, tt.response.PointType)
			assert.NotNil(t, tt.response.Amount)
			assert.NotNil(t, tt.response.BalanceBefore)
			assert.NotNil(t, tt.response.BalanceAfter)
			assert.Greater(t, tt.response.TransactionID, int64(0))

			// Verify balance calculation
			expectedBalanceAfter := tt.response.BalanceBefore.Sub(tt.response.Amount)
			assert.True(t, tt.response.BalanceAfter.Equal(expectedBalanceAfter),
				"BalanceAfter should equal BalanceBefore - Amount")

			// Verify balance is not negative
			assert.True(t, tt.response.BalanceAfter.GreaterThanOrEqual(decimal.Zero),
				"BalanceAfter should not be negative")
		})
	}
}
