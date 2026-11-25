package bootstrap

import (
	"time"

	postgresAdapter "github.com/waynesouto/time-entry-api/internal/adapters/postgres"
	"github.com/waynesouto/time-entry-api/internal/application/auth"
	"github.com/waynesouto/time-entry-api/internal/application/clock"
	"github.com/waynesouto/time-entry-api/internal/application/event"
	"github.com/waynesouto/time-entry-api/internal/application/permission"
	"github.com/waynesouto/time-entry-api/internal/application/project"
	"github.com/waynesouto/time-entry-api/internal/application/user"
	"github.com/waynesouto/time-entry-api/internal/config"
	"gorm.io/gorm"
)

type App struct {
	AuthService       *auth.ServiceImpl
	UserService       *user.ServiceImpl
	PermissionService *permission.ServiceImpl
	ProjectService    *project.ServiceImpl
	EventService      *event.ServiceImpl
	TimeEntryService  *clock.ServiceImpl
}

func New(db *gorm.DB, cfg config.Config) *App {
	loc, _ := time.LoadLocation("America/Sao_Paulo")

	userRepo := postgresAdapter.NewUserRepository(db)
	userPermissionRepo := postgresAdapter.NewUserPermissionRepository(db)
	projectRepo := postgresAdapter.NewProjectRepository(db)
	eventRepo := postgresAdapter.NewEventRepository(db)
	timeEntryRepo := postgresAdapter.NewTimeEntryRepository(db)

	// services
	userService := user.NewService(userRepo)
	projectService := project.NewService(projectRepo)
	permissionService := permission.NewService(userPermissionRepo, userService, projectService)
	authService := auth.NewService(userRepo, cfg.JWTSecret)
	eventService := event.NewService(eventRepo, userService)
	timeEntryService := clock.NewService(timeEntryRepo, projectService, eventService, userService, loc)

	return &App{
		AuthService:       authService,
		UserService:       userService,
		PermissionService: permissionService,
		ProjectService:    projectService,
		EventService:      eventService,
		TimeEntryService:  timeEntryService,
	}
}
