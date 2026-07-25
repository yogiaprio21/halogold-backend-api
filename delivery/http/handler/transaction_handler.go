package handler

import (
	"errors"
	"log"
	"reflect"
	"strings"

	"halogold-backend-api/dto"
	"halogold-backend-api/pkg/response"
	"halogold-backend-api/usecase"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type TransactionHandler struct {
	txUsecase *usecase.TransactionUsecase
	validate  *validator.Validate
}

func NewTransactionHandler(txUsecase *usecase.TransactionUsecase) *TransactionHandler {
	return &TransactionHandler{
		txUsecase: txUsecase,
		validate:  validator.New(),
	}
}

// GetTransactions godoc
// @Summary      Get all transactions
// @Description  Returns all gold buy/sell transactions
// @Tags         Transactions
// @Produce      json
// @Success      200  {object}  dto.TransactionsResponse
// @Failure      500  {object}  response.APIError
// @Router       /transactions [get]
func (h *TransactionHandler) GetTransactions(c *gin.Context) {
	resp, err := h.txUsecase.GetTransactions()
	if err != nil {
		log.Printf("GetTransactions error: %v", err)
		response.ErrorJSON(c, 500, "internal server error", nil)
		return
	}

	c.JSON(200, resp)
}

// Buy godoc
// @Summary      Buy gold
// @Description  Buy gold with IDR amount. Gram = amount / gold price.
// @Tags         Transactions
// @Accept       json
// @Produce      json
// @Param        body  body      dto.BuyRequest  true  "Buy Request"
// @Success      201   {object}  dto.BuyResponse
// @Failure      400   {object}  response.APIError
// @Failure      500   {object}  response.APIError
// @Router       /buy [post]
func (h *TransactionHandler) Buy(c *gin.Context) {
	var req dto.BuyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorJSON(c, 400, "invalid request body", nil)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.ErrorJSON(c, 400, "validation failed", formatValidationErrors(err, req))
		return
	}

	resp, err := h.txUsecase.Buy(req)
	if err != nil {
		if errors.Is(err, usecase.ErrUserNotFound) {
			response.ErrorJSON(c, 400, "user not found", nil)
		} else {
			log.Printf("Buy error: %v", err)
			response.ErrorJSON(c, 500, "internal server error", nil)
		}
		return
	}

	c.JSON(201, resp)
}

// Sell godoc
// @Summary      Sell gold
// @Description  Sell gold by gram amount. Requires sufficient gold balance.
// @Tags         Transactions
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SellRequest  true  "Sell Request"
// @Success      201   {object}  dto.SellResponse
// @Failure      400   {object}  response.APIError
// @Failure      500   {object}  response.APIError
// @Router       /sell [post]
func (h *TransactionHandler) Sell(c *gin.Context) {
	var req dto.SellRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorJSON(c, 400, "invalid request body", nil)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.ErrorJSON(c, 400, "validation failed", formatValidationErrors(err, req))
		return
	}

	resp, err := h.txUsecase.Sell(req)
	if err != nil {
		if errors.Is(err, usecase.ErrUserNotFound) || errors.Is(err, usecase.ErrInsufficientBalance) {
			response.ErrorJSON(c, 400, err.Error(), nil)
		} else {
			log.Printf("Sell error: %v", err)
			response.ErrorJSON(c, 500, "internal server error", nil)
		}
		return
	}

	c.JSON(201, resp)
}

func formatValidationErrors(err error, v interface{}) map[string]string {
	errors := make(map[string]string)
	if vErrs, ok := err.(validator.ValidationErrors); ok {
		for _, fieldErr := range vErrs {
			field := jsonFieldName(v, fieldErr.Field())
			errors[field] = formatTagMessage(fieldErr.Tag())
		}
	}
	return errors
}

func jsonFieldName(v interface{}, fieldName string) string {
	t := reflect.TypeOf(v)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return strings.ToLower(fieldName)
	}
	for i := 0; i < t.NumField(); i++ {
		if t.Field(i).Name == fieldName {
			if tag := t.Field(i).Tag.Get("json"); tag != "" {
				return strings.Split(tag, ",")[0]
			}
			return strings.ToLower(fieldName)
		}
	}
	return strings.ToLower(fieldName)
}

func formatTagMessage(tag string) string {
	messages := map[string]string{
		"required": "this field is required",
		"min":      "value is too low",
	}
	if msg, ok := messages[tag]; ok {
		return msg
	}
	return "invalid value"
}
