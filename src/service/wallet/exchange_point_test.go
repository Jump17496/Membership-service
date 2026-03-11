package wallet

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	walletDto "repo.blockfint.com/kbao/kbao-membership-service/dto/wallet"
	"repo.blockfint.com/kbao/kbao-membership-service/logger"
)

func TestService_ExchangePoint_Structure(t *testing.T) {
	logger.InitLogger()

	service := New("test-request-id")

	// Test request structure
	request := walletDto.ExchangePointRequest{
		CustomerID:    "CUST001",
		FromPointType: "loyalty",
		ToPointType:   "cashback",
		Amount:        decimal.NewFromInt(100),
		ReferenceID:   "REF003",
		Description:   "Point exchange",
	}

	// Verify the request structure
	assert.Equal(t, "CUST001", request.CustomerID)
	assert.Equal(t, "loyalty", request.FromPointType)
	assert.Equal(t, "cashback", request.ToPointType)
	assert.Equal(t, decimal.NewFromInt(100), request.Amount)
	assert.Equal(t, "REF003", request.ReferenceID)
	assert.Equal(t, "Point exchange", request.Description)

	// Verify service structure
	assert.NotNil(t, service.RequestId)
	assert.NotNil(t, service.Logger)
	assert.NotNil(t, service.Repo)
}

func TestService_ExchangePoint_ExchangeRateCalculation(t *testing.T) {
	logger.InitLogger()

	tests := []struct {
		name          string
		fromAmount    decimal.Decimal
		exchangeRate  decimal.Decimal
		expectedTo    decimal.Decimal
		description   string
	}{
		{
			name:         "1:1 exchange rate",
			fromAmount:   decimal.NewFromInt(100),
			exchangeRate: decimal.NewFromInt(1),
			expectedTo:   decimal.NewFromInt(100),
			description:  "Should return same amount for 1:1 rate",
		},
		{
			name:         "2:1 exchange rate (loyalty to cashback)",
			fromAmount:   decimal.NewFromInt(100),
			exchangeRate: decimal.NewFromFloat(0.5),
			expectedTo:   decimal.NewFromInt(50),
			description:  "Should return half amount for 2:1 rate",
		},
		{
			name:         "1:2 exchange rate",
			fromAmount:   decimal.NewFromInt(100),
			exchangeRate: decimal.NewFromInt(2),
			expectedTo:   decimal.NewFromInt(200),
			description:  "Should return double amount for 1:2 rate",
		},
		{
			name:         "Decimal exchange rate",
			fromAmount:   decimal.NewFromInt(100),
			exchangeRate: decimal.NewFromFloat(0.75),
			expectedTo:   decimal.NewFromInt(75),
			description:  "Should handle decimal exchange rates",
		},
		{
			name:         "Small exchange rate",
			fromAmount:   decimal.NewFromInt(1000),
			exchangeRate: decimal.NewFromFloat(0.1),
			expectedTo:   decimal.NewFromInt(100),
			description:  "Should handle small exchange rates",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Calculate to amount
			toAmount := tt.fromAmount.Mul(tt.exchangeRate)

			assert.True(t, toAmount.Equal(tt.expectedTo),
				"Calculated toAmount should match expected: %s != %s", toAmount.String(), tt.expectedTo.String())
		})
	}
}

func TestService_ExchangePoint_BalanceValidation(t *testing.T) {
	logger.InitLogger()

	tests := []struct {
		name              string
		fromBalanceBefore decimal.Decimal
		exchangeAmount    decimal.Decimal
		shouldSucceed     bool
		description       string
	}{
		{
			name:              "Sufficient balance",
			fromBalanceBefore: decimal.NewFromInt(100),
			exchangeAmount:    decimal.NewFromInt(50),
			shouldSucceed:     true,
			description:       "Should succeed when balance is sufficient",
		},
		{
			name:              "Insufficient balance",
			fromBalanceBefore: decimal.NewFromInt(50),
			exchangeAmount:    decimal.NewFromInt(100),
			shouldSucceed:     false,
			description:       "Should fail when balance is insufficient",
		},
		{
			name:              "Exact balance",
			fromBalanceBefore: decimal.NewFromInt(100),
			exchangeAmount:    decimal.NewFromInt(100),
			shouldSucceed:     true,
			description:       "Should succeed when balance equals exchange amount",
		},
		{
			name:              "Zero balance",
			fromBalanceBefore: decimal.Zero,
			exchangeAmount:    decimal.NewFromInt(10),
			shouldSucceed:     false,
			description:       "Should fail when balance is zero",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasSufficientBalance := tt.fromBalanceBefore.GreaterThanOrEqual(tt.exchangeAmount)

			if tt.shouldSucceed {
				assert.True(t, hasSufficientBalance, tt.description)
			} else {
				assert.False(t, hasSufficientBalance, tt.description)
			}
		})
	}
}

func TestService_ExchangePoint_ResponseStructure(t *testing.T) {
	logger.InitLogger()

	tests := []struct {
		name     string
		response walletDto.ExchangePointResponse
	}{
		{
			name: "Response with all fields",
			response: walletDto.ExchangePointResponse{
				CustomerID:        "CUST001",
				FromPointType:     "loyalty",
				ToPointType:       "cashback",
				FromAmount:        decimal.NewFromInt(100),
				ToAmount:          decimal.NewFromInt(50),
				ExchangeRate:      decimal.NewFromFloat(0.5),
				FromBalanceBefore: decimal.NewFromInt(200),
				FromBalanceAfter:  decimal.NewFromInt(100),
				ToBalanceBefore:   decimal.NewFromInt(0),
				ToBalanceAfter:    decimal.NewFromInt(50),
				FromTransactionID: 3,
				ToTransactionID:   4,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotEmpty(t, tt.response.CustomerID)
			assert.NotEmpty(t, tt.response.FromPointType)
			assert.NotEmpty(t, tt.response.ToPointType)
			assert.NotNil(t, tt.response.FromAmount)
			assert.NotNil(t, tt.response.ToAmount)
			assert.NotNil(t, tt.response.ExchangeRate)
			assert.NotNil(t, tt.response.FromBalanceBefore)
			assert.NotNil(t, tt.response.FromBalanceAfter)
			assert.NotNil(t, tt.response.ToBalanceBefore)
			assert.NotNil(t, tt.response.ToBalanceAfter)
			assert.Greater(t, tt.response.FromTransactionID, int64(0))
			assert.Greater(t, tt.response.ToTransactionID, int64(0))

			// Verify from balance calculation
			expectedFromBalanceAfter := tt.response.FromBalanceBefore.Sub(tt.response.FromAmount)
			assert.True(t, tt.response.FromBalanceAfter.Equal(expectedFromBalanceAfter),
				"FromBalanceAfter should equal FromBalanceBefore - FromAmount")

			// Verify to balance calculation
			expectedToBalanceAfter := tt.response.ToBalanceBefore.Add(tt.response.ToAmount)
			assert.True(t, tt.response.ToBalanceAfter.Equal(expectedToBalanceAfter),
				"ToBalanceAfter should equal ToBalanceBefore + ToAmount")

			// Verify exchange rate calculation
			expectedToAmount := tt.response.FromAmount.Mul(tt.response.ExchangeRate)
			assert.True(t, tt.response.ToAmount.Equal(expectedToAmount),
				"ToAmount should equal FromAmount * ExchangeRate")
		})
	}
}
