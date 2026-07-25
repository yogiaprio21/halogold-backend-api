package dto

type SellRequest struct {
	UserID uint    `json:"user_id" validate:"required,min=1" example:"1"`
	Gram   float64 `json:"gram" validate:"required,min=0.0001" example:"1"`
}
