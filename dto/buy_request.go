package dto

type BuyRequest struct {
	UserID uint    `json:"user_id" validate:"required,min=1" example:"1"`
	Amount float64 `json:"amount" validate:"required,min=1" example:"500000"`
}
