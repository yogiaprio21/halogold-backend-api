package http

import (
	"halogold-backend-api/delivery/http/handler"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter(priceHandler *handler.PriceHandler, txHandler *handler.TransactionHandler) *gin.Engine {
	r := gin.Default()

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.GET("/price", priceHandler.GetPrice)

	r.GET("/transactions", txHandler.GetTransactions)
	r.POST("/buy", txHandler.Buy)
	r.POST("/sell", txHandler.Sell)

	return r
}
