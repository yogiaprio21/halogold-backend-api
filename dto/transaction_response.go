package dto

import "time"

type TransactionResponse struct {
	ID        uint      `json:"id" example:"1"`
	UserID    uint      `json:"user_id" example:"1"`
	Type      string    `json:"type" example:"buy"`
	Amount    float64   `json:"amount" example:"500000"`
	Gram      float64   `json:"gram" example:"0.2571"`
	CreatedAt time.Time `json:"created_at" example:"2026-07-25T10:00:00+07:00"`
}

type TransactionsResponse struct {
	Transactions []TransactionResponse `json:"transactions"`
}
