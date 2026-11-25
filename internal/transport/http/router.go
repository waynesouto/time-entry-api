package http

import (
	"github.com/gin-gonic/gin"
	"github.com/waynesouto/time-entry-api/internal/bootstrap"
	"github.com/waynesouto/time-entry-api/internal/config"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
	"github.com/waynesouto/time-entry-api/internal/shared/httpresponse"
	"github.com/waynesouto/time-entry-api/internal/transport/http/middlewares"
)

func NewRouter(app *bootstrap.App, cfg config.Config) *gin.Engine {
	router := gin.New()
	router.HandleMethodNotAllowed = true
	router.Use(middlewares.RequestLogger(), gin.Recovery())

	// middlewares
	guard := middlewares.NewGuard(cfg.JWTSecret, app.PermissionService)

	// handlers
	authHandler := NewAuthHandler(app.AuthService)
	userHandler := NewUserHandler(app.UserService, app.PermissionService)
	projectHandler := NewProjectHandler(app.ProjectService)
	eventHandler := NewEventHandler(app.EventService)
	timeEntryHandler := NewTimeEntryHandler(app.TimeEntryService)

	// TODO: uncomment and improve later, maybe this is valid only on auth routes
	// rateLimit := middlewares.NewRateLimiter()
	// r.Use(rateLimit.Middleware())

	// routes
	api := router.Group("/v1")
	{
		authHandler.RegisterRoutes(api)
		userHandler.RegisterRoutes(api, guard)
		projectHandler.RegisterRoutes(api, guard)
		eventHandler.RegisterRoutes(api, guard)
		timeEntryHandler.RegisterRoutes(api, guard)
	}

	// utils
	router.NoMethod(func(ctx *gin.Context) {
		httpresponse.Error(ctx, apperror.MethodNotAllowed("Method not allowed"))
	})
	router.NoRoute(func(ctx *gin.Context) {
		httpresponse.Error(ctx, apperror.NotFound("Route not found"))
	})

	return router
}
