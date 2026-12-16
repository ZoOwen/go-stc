package handler

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/zoowen/go-stc/internal/service"
	"github.com/zoowen/go-stc/pkg/response"
)

func bindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "validation failed", strings.Split(err.Error(), "\n"))
		return false
	}
	return true
}

func writeError(c *gin.Context, err error) {
	var status int
	switch {
	case errors.Is(err, service.ErrNameRequired), errors.Is(err, service.ErrPasswordTooLong):
		response.Error(c, http.StatusUnprocessableEntity, "validation failed", []string{err.Error()})
		return
	case errors.Is(err, service.ErrInvalidCredentials):
		status = http.StatusUnauthorized
	case errors.Is(err, service.ErrEmailTaken):
		status = http.StatusConflict
	case errors.Is(err, service.ErrUserNotFound):
		status = http.StatusNotFound
	default:
		log.Printf("%s %s: %v", c.Request.Method, c.FullPath(), err)
		response.Error(c, http.StatusInternalServerError, "internal server error", nil)
		return
	}
	response.Error(c, status, err.Error(), nil)
}
