package response

import "github.com/gin-gonic/gin"

type APIError struct {
	Success bool              `json:"success"`
	Message string            `json:"message"`
	Errors  map[string]string `json:"errors,omitempty"`
}

func ErrorJSON(c *gin.Context, code int, message string, errors map[string]string) {
	c.JSON(code, APIError{
		Success: false,
		Message: message,
		Errors:  errors,
	})
}
