package wallet

import "github.com/shopspring/decimal"

// GetWalletRequest represents the request for getting wallet
type GetWalletRequest struct {
	CustomerID string `json:"customer_id" binding:"required"`
}

// GetWalletResponse represents the response for getting wallet
type GetWalletResponse struct {
	CustomerID string          `json:"customer_id"`
	Balances   []PointBalance  `json:"balances"`
}

// PointBalance represents a point balance
type PointBalance struct {
	PointType string          `json:"point_type"`
	Balance   decimal.Decimal `json:"balance"`
}

// EarnPointRequest represents the request for earning points
type EarnPointRequest struct {
	CustomerID string          `json:"customer_id" binding:"required"`
	PointType  string          `json:"point_type" binding:"required"`
	Amount     decimal.Decimal `json:"amount" binding:"required"`
	ReferenceID string         `json:"reference_id"`
	Description string         `json:"description"`
}

// EarnPointResponse represents the response for earning points
type EarnPointResponse struct {
	CustomerID    string          `json:"customer_id"`
	PointType     string          `json:"point_type"`
	Amount        decimal.Decimal `json:"amount"`
	BalanceBefore decimal.Decimal `json:"balance_before"`
	BalanceAfter  decimal.Decimal `json:"balance_after"`
	TransactionID int64           `json:"transaction_id"`
}

// BurnPointRequest represents the request for burning points
type BurnPointRequest struct {
	CustomerID   string          `json:"customer_id" binding:"required"`
	PointType    string          `json:"point_type" binding:"required"`
	Amount       decimal.Decimal `json:"amount" binding:"required"`
	ReferenceID  string          `json:"reference_id"`
	Description  string          `json:"description"`
}

// BurnPointResponse represents the response for burning points
type BurnPointResponse struct {
	CustomerID    string          `json:"customer_id"`
	PointType     string          `json:"point_type"`
	Amount        decimal.Decimal `json:"amount"`
	BalanceBefore decimal.Decimal `json:"balance_before"`
	BalanceAfter  decimal.Decimal `json:"balance_after"`
	TransactionID int64           `json:"transaction_id"`
}

// ExchangePointRequest represents the request for exchanging points
type ExchangePointRequest struct {
	CustomerID   string          `json:"customer_id" binding:"required"`
	FromPointType string         `json:"from_point_type" binding:"required"`
	ToPointType   string         `json:"to_point_type" binding:"required"`
	Amount        decimal.Decimal `json:"amount" binding:"required"`
	ReferenceID   string         `json:"reference_id"`
	Description   string         `json:"description"`
}

// ExchangePointResponse represents the response for exchanging points
type ExchangePointResponse struct {
	CustomerID      string          `json:"customer_id"`
	FromPointType   string          `json:"from_point_type"`
	ToPointType     string          `json:"to_point_type"`
	FromAmount      decimal.Decimal `json:"from_amount"`
	ToAmount         decimal.Decimal `json:"to_amount"`
	ExchangeRate    decimal.Decimal `json:"exchange_rate"`
	FromBalanceBefore decimal.Decimal `json:"from_balance_before"`
	FromBalanceAfter  decimal.Decimal `json:"from_balance_after"`
	ToBalanceBefore   decimal.Decimal `json:"to_balance_before"`
	ToBalanceAfter    decimal.Decimal `json:"to_balance_after"`
	FromTransactionID int64           `json:"from_transaction_id"`
	ToTransactionID   int64           `json:"to_transaction_id"`
}
