package models

import (
	"time"

	"github.com/shopspring/decimal" // Импорт
)

type Account struct {
	ID      int             `json:"id"`
	Name    string          `json:"name"`
	Balance decimal.Decimal `json:"balance"` // Было float64
}

type Transaction struct {
	ID            int             `json:"id"`
	Date          time.Time       `json:"date"`
	Amount        decimal.Decimal `json:"amount"` // Было float64
	Description   string          `json:"description"`
	FromAccountID *int            `json:"from_account_id,omitempty"`
	ToAccountID   *int            `json:"to_account_id,omitempty"`
}

type CreateAccountRequest struct {
	Name    string          `json:"name" binding:"required"`
	Balance decimal.Decimal `json:"balance" binding:"required"` // Было float64
}

// Остальные модели тоже обнови, где есть суммы
type CreateTransactionRequest struct {
	Date          string          `json:"date"`
	Amount        decimal.Decimal `json:"amount" binding:"required"`
	Description   string          `json:"description"`
	FromAccountID *int            `json:"from_account_id"`
	ToAccountID   *int            `json:"to_account_id"`
}

type TransferRequest struct {
	FromAccountID int             `json:"from_account_id" binding:"required"`
	ToAccountID   int             `json:"to_account_id" binding:"required"`
	Amount        decimal.Decimal `json:"amount" binding:"required"`
	Description   string          `json:"description"`
}
