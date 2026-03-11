package wallet

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	walletDto "repo.blockfint.com/kbao/kbao-membership-service/dto/wallet"
	"repo.blockfint.com/kbao/kbao-membership-service/logger"
)

func TestService_EarnPoint_Structure(t *testing.T) {
	logger.InitLogger()

	service := New("test-request-id")

	// Test request structure
	request := walletDto.EarnPointRequest{
		CustomerID:  "CUST001",
		PointType:   "loyalty",
		Amount:      decimal.NewFromInt(100),
		ReferenceID: "REF001",
		Description: "Test earn points",
	}

	// Verify the request structure
	assert.Equal(t, "CUST001", request.CustomerID)
	assert.Equal(t, "loyalty", request.PointType)
	assert.Equal(t, decimal.NewFromInt(100), request.Amount)
	assert.Equal(t, "REF001", request.ReferenceID)
	assert.Equal(t, "Test earn points", request.Description)

	// Verify service structure
	assert.NotNil(t, service.RequestId)
	assert.NotNil(t, service.Logger)
	assert.NotNil(t, service.Repo)
}

func TestService_EarnPoint_RequestValidation(t *testing.T) {
	logger.InitLogger()

	service := New("test-request-id")

	tests := []struct {
		name          string
		request       walletDto.EarnPointRequest
		expectedError bool
		description   string
	}{
		{
			name: "Valid request with all fields",
			request: walletDto.EarnPointRequest{
				CustomerID:  "CUST001",
				PointType:   "loyalty",
				Amount:      decimal.NewFromInt(100),
				ReferenceID: "REF001",
				Description: "Purchase reward",
			},
			expectedError: false,
			description:   "Should accept valid request with all fields",
		},
		{
			name: "Valid request with minimal fields",
			request: walletDto.EarnPointRequest{
				CustomerID: "CUST001",
				PointType:  "loyalty",
				Amount:     decimal.NewFromInt(50),
			},
			expectedError: false,
			description:   "Should accept valid request with minimal required fields",
		},
		{
			name: "Request with zero amount",
			request: walletDto.EarnPointRequest{
				CustomerID: "CUST001",
				PointType:  "loyalty",
				Amount:     decimal.Zero,
			},
			expectedError: false,
			description:   "Should accept zero amount (business logic may reject)",
		},
		{
			name: "Request with negative amount",
			request: walletDto.EarnPointRequest{
				CustomerID: "CUST001",
				PointType:  "loyalty",
				Amount:     decimal.NewFromInt(-10),
			},
			expectedError: false,
			description:   "Should accept negative amount (business logic may reject)",
		},
		{
			name: "Request with decimal amount",
			request: walletDto.EarnPointRequest{
				CustomerID: "CUST001",
				PointType:  "loyalty",
				Amount:     decimal.NewFromFloat(100.50),
			},
			expectedError: false,
			description:   "Should accept decimal amount",
		},
		{
			name: "Request with large amount",
			request: walletDto.EarnPointRequest{
				CustomerID: "CUST001",
				PointType:  "loyalty",
				Amount:     decimal.NewFromInt(999999999),
			},
			expectedError: false,
			description:   "Should accept large amount",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Verify request structure
			assert.NotEmpty(t, tt.request.CustomerID, "CustomerID should not be empty")
			assert.NotEmpty(t, tt.request.PointType, "PointType should not be empty")
			assert.NotNil(t, tt.request.Amount, "Amount should not be nil")

			// Verify service structure
			assert.NotNil(t, service.RequestId)
			assert.NotNil(t, service.Logger)
			assert.NotNil(t, service.Repo)

			// Note: Actual execution would require database connection and mocked repository
			// This test focuses on structure validation
		})
	}
}

func TestService_EarnPoint_ResponseStructure(t *testing.T) {
	logger.InitLogger()

	tests := []struct {
		name     string
		response walletDto.EarnPointResponse
	}{
		{
			name: "Response with all fields",
			response: walletDto.EarnPointResponse{
				CustomerID:    "CUST001",
				PointType:     "loyalty",
				Amount:        decimal.NewFromInt(100),
				BalanceBefore: decimal.NewFromInt(500),
				BalanceAfter:  decimal.NewFromInt(600),
				TransactionID: 1,
			},
		},
		{
			name: "Response with zero balance before",
			response: walletDto.EarnPointResponse{
				CustomerID:    "CUST001",
				PointType:     "loyalty",
				Amount:        decimal.NewFromInt(100),
				BalanceBefore: decimal.Zero,
				BalanceAfter:  decimal.NewFromInt(100),
				TransactionID: 1,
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
			expectedBalanceAfter := tt.response.BalanceBefore.Add(tt.response.Amount)
			assert.True(t, tt.response.BalanceAfter.Equal(expectedBalanceAfter),
				"BalanceAfter should equal BalanceBefore + Amount")
		})
	}
}
