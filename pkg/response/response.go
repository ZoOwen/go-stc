package response

import "github.com/gin-gonic/gin"

type success struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

type failure struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Errors  any    `json:"errors"`
}

func OK(c *gin.Context, status int, message string, data any) {
	c.JSON(status, success{Success: true, Message: message, Data: data})
}

func Error(c *gin.Context, status int, message string, errs any) {
	c.JSON(status, failure{Message: message, Errors: errs})
}

// Abort writes an error and stops the remaining handlers; for middleware.
func Abort(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, failure{Message: message})
}
