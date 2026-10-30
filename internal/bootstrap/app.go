package bootstrap

import (
	postgresAdapter "github.com/waynesouto/chronos/internal/adapters/postgres"
	"github.com/waynesouto/chronos/internal/application/auth"
	"github.com/waynesouto/chronos/internal/application/event"
	"github.com/waynesouto/chronos/internal/application/permission"
	"github.com/waynesouto/chronos/internal/application/project"
	"github.com/waynesouto/chronos/internal/application/user"
	"github.com/waynesouto/chronos/internal/config"
	"gorm.io/gorm"
)

type App struct {
	AuthService       *auth.ServiceImpl
	UserService       *user.ServiceImpl
	PermissionService *permission.ServiceImpl
	ProjectService    *project.ServiceImpl
	EventService      *event.ServiceImpl
}

func New(db *gorm.DB, cfg config.Config) *App {
	userRepo := postgresAdapter.NewUserRepository(db)
	userPermissionRepo := postgresAdapter.NewUserPermissionRepository(db)
	projectRepo := postgresAdapter.NewProjectRepository(db)
	eventRepo := postgresAdapter.NewEventRepository(db)

	// services
	userService := user.NewService(userRepo)
	permissionService := permission.NewService(userPermissionRepo, userService)
	authService := auth.NewService(userRepo, cfg.JWTSecret)
	projectService := project.NewService(projectRepo)
	eventService := event.NewService(eventRepo, userService)

	return &App{
		AuthService:       authService,
		UserService:       userService,
		PermissionService: permissionService,
		ProjectService:    projectService,
		EventService:      eventService,
	}
}
