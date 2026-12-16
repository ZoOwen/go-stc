package router

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/zoowen/go-stc/internal/config"
	"github.com/zoowen/go-stc/internal/handler"
	"github.com/zoowen/go-stc/internal/middleware"
	"github.com/zoowen/go-stc/internal/repository"
	"github.com/zoowen/go-stc/internal/service"
	"github.com/zoowen/go-stc/pkg/response"
	"github.com/zoowen/go-stc/pkg/token"
)

func New(cfg config.Config, db *sql.DB) (*gin.Engine, error) {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	tokens := token.NewManager(cfg.JWTSecret, cfg.JWTTTL)
	userRepo := repository.NewUserRepository(db)

	healthHandler := handler.NewHealthHandler(db)
	authHandler := handler.NewAuthHandler(service.NewAuthService(userRepo, tokens))
	userHandler := handler.NewUserHandler(service.NewUserService(userRepo))
	// go-stc:handlers (keep this line, "go-stc crud" needs it)

	r := gin.New()
	// No reverse proxy is assumed, so X-Forwarded-For is not trusted.
	if err := r.SetTrustedProxies(nil); err != nil {
		return nil, fmt.Errorf("set trusted proxies: %w", err)
	}
	r.Use(gin.Logger(), gin.CustomRecovery(func(c *gin.Context, _ any) {
		response.Abort(c, http.StatusInternalServerError, "internal server error")
	}), middleware.CORS(cfg.CORSOrigins))
	r.NoRoute(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, "route not found", nil)
	})

	r.GET("/health", healthHandler.Check)

	v1 := r.Group("/api/v1")

	auth := v1.Group("/auth")
	auth.POST("/register", authHandler.Register)
	auth.POST("/login", authHandler.Login)

	protected := v1.Group("", middleware.Auth(tokens))
	protected.GET("/users/me", userHandler.Me)

	// go-stc:routes (keep this line, "go-stc crud" needs it)

	return r, nil
}
