package http

import (
	"github.com/gin-gonic/gin"
	postgresAdapter "github.com/waynesouto/chronos/internal/adapters/postgres"
	"github.com/waynesouto/chronos/internal/application/auth"
	"github.com/waynesouto/chronos/internal/application/user"
	"github.com/waynesouto/chronos/internal/config"
	"github.com/waynesouto/chronos/internal/shared/apperror"
	"github.com/waynesouto/chronos/internal/shared/httpresponse"
	"github.com/waynesouto/chronos/internal/transport/http/middlewares"
	"gorm.io/gorm"
)

func NewRouter(db *gorm.DB, config config.Config) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	// handlers
	userRepo := postgresAdapter.NewUserRepository(db)
	userService := user.NewService(userRepo)
	userHandler := NewUserHandler(userService)
	authService := auth.NewService(userRepo, config.JwtSecret)
	authHandler := NewAuthHandler(authService)

	// middlewares
	authMiddleware := middlewares.Authenticate(config.JwtSecret)

	// routes
	api := r.Group("")
	{
		authHandler.RegisterRoutes(api)
		userHandler.RegisterRoutes(api, authMiddleware)
	}

	// utils
	r.NoMethod(func(ctx *gin.Context) {
		httpresponse.Error(ctx, apperror.MethodNotAllowed("Method not allowed"))
	})
	r.NoRoute(func(ctx *gin.Context) {
		httpresponse.Error(ctx, apperror.NotFound("Route not found"))
	})

	return r
}
