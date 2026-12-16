package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/zoowen/go-stc/internal/middleware"
	"github.com/zoowen/go-stc/internal/service"
	"github.com/zoowen/go-stc/pkg/response"
)

type UserHandler struct {
	users service.UserService
}

func NewUserHandler(users service.UserService) *UserHandler {
	return &UserHandler{users: users}
}

func (h *UserHandler) Me(c *gin.Context) {
	user, err := h.users.GetByID(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		writeError(c, err)
		return
	}
	response.OK(c, http.StatusOK, "", user)
}
