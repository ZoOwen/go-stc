package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/zoowen/go-stc/internal/service"
	"github.com/zoowen/go-stc/pkg/response"
)

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrNameRequired):
		writeValidationError(c, map[string]string{"name": "is required"})
	case errors.Is(err, service.ErrPasswordTooLong):
		writeValidationError(c, map[string]string{"password": "must be at most 72 bytes"})
	case errors.Is(err, service.ErrInvalidCredentials):
		response.Error(c, http.StatusUnauthorized, err.Error(), nil)
	case errors.Is(err, service.ErrEmailTaken):
		response.Error(c, http.StatusConflict, err.Error(), nil)
	case errors.Is(err, service.ErrUserNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), nil)
	default:
		log.Printf("%s %s: %v", c.Request.Method, c.FullPath(), err)
		response.Error(c, http.StatusInternalServerError, "internal server error", nil)
	}
}
