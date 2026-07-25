package usecase

import (
	"halogold-backend-api/constants"
	"halogold-backend-api/dto"
)

type PriceUsecase struct{}

func NewPriceUsecase() *PriceUsecase {
	return &PriceUsecase{}
}

func (u *PriceUsecase) GetPrice() dto.PriceResponse {
	return dto.PriceResponse{
		Price: constants.GoldPricePerGram,
	}
}
