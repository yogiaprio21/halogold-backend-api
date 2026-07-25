package handler

import (
	"halogold-backend-api/dto"
	"halogold-backend-api/usecase"

	"github.com/gin-gonic/gin"
)

var _ dto.PriceResponse

type PriceHandler struct {
	priceUsecase *usecase.PriceUsecase
}

func NewPriceHandler(priceUsecase *usecase.PriceUsecase) *PriceHandler {
	return &PriceHandler{priceUsecase: priceUsecase}
}

// GetPrice godoc
// @Summary      Get current gold price
// @Description  Returns the current gold price per gram in Indonesian Rupiah
// @Tags         Price
// @Produce      json
// @Success      200  {object}  dto.PriceResponse
// @Router       /price [get]
func (h *PriceHandler) GetPrice(c *gin.Context) {
	price := h.priceUsecase.GetPrice()
	c.JSON(200, price)
}
