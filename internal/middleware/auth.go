package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/zoowen/go-stc/pkg/response"
	"github.com/zoowen/go-stc/pkg/token"
)

const userIDKey = "userID"

func Auth(tokens *token.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		scheme, raw, ok := strings.Cut(c.GetHeader("Authorization"), " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") {
			response.Abort(c, http.StatusUnauthorized, "missing bearer token")
			return
		}
		uid, err := tokens.Parse(strings.TrimSpace(raw))
		if err != nil {
			response.Abort(c, http.StatusUnauthorized, "invalid or expired token")
			return
		}
		c.Set(userIDKey, uid)
		c.Next()
	}
}

// UserID returns the authenticated user's ID; only valid behind Auth.
func UserID(c *gin.Context) int64 {
	return c.GetInt64(userIDKey)
}
