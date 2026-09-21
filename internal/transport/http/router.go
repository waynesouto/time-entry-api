package http

import (
	"github.com/gin-gonic/gin"
	postgresadapter "github.com/waynesouto/chronos/internal/adapters/postgres"
	"github.com/waynesouto/chronos/internal/application/auth"
	"github.com/waynesouto/chronos/internal/application/user"
	"github.com/waynesouto/chronos/internal/config"
	"gorm.io/gorm"
)

func NewRouter(db *gorm.DB, config config.Config) *gin.Engine {
	userRepo := postgresadapter.NewUserRepository(db)
	userService := user.NewService(userRepo)
	userHandler := NewUserHandler(userService)
	authService := auth.NewService(userRepo, config.JwtSecret)
	authHandler := NewAuthHandler(authService)

	r := gin.New()
	r.Use(gin.Recovery())
	api := r.Group("")
	{
		userHandler.RegisterRoutes(api)
		authHandler.RegisterRoutes(api)
	}
	return r
}
