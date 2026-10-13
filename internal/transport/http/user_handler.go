package http

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/waynesouto/chronos/internal/application/permission"
	"github.com/waynesouto/chronos/internal/application/user"
	"github.com/waynesouto/chronos/internal/shared/apperror"
	"github.com/waynesouto/chronos/internal/shared/httpresponse"
	"github.com/waynesouto/chronos/internal/transport/http/middlewares"
)

type UserService interface {
	Create(ctx context.Context, input user.CreateUserInput) (*user.User, error)
	Update(ctx context.Context, id uuid.UUID, input user.UpdateUserInput) (*user.User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*user.User, error)
	FindAll(ctx context.Context) ([]user.User, error)
}

type UserPermissionService interface {
	Set(ctx context.Context, callerID, targetID uuid.UUID, input permission.SetUserPermissionsInput) ([]permission.Grant, error)
}

type UserHandler struct {
	service               UserService
	userPermissionService UserPermissionService
}

func NewUserHandler(service UserService, userPermissionService UserPermissionService) *UserHandler {
	return &UserHandler{
		service:               service,
		userPermissionService: userPermissionService,
	}
}

func (h *UserHandler) RegisterRoutes(r *gin.RouterGroup, guard *middlewares.Guard) {
	g := r.Group("/users")
	{
		g.POST("/", guard.Can(permission.UserCreate), h.Create)
		g.GET("/", guard.Can(permission.UserList), h.List)
		g.GET("/:id", guard.Can(permission.UserRead), h.FindByID)
		g.GET("/me", guard.Auth(), middlewares.WithAuth(h.Me))
		g.PATCH("/me", guard.Auth(), middlewares.WithAuth(h.Update))
		g.PUT("/:id/permissions", guard.Can(permission.Manage), middlewares.WithAuth(h.SetPermissions))
	}
}

func (h *UserHandler) Create(ctx *gin.Context) {
	var input user.CreateUserInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		httpresponse.Error(ctx, apperror.BadRequest("invalid json body"))
		return
	}

	u, err := h.service.Create(ctx, input)
	if err != nil {
		httpresponse.Error(ctx, err)
		return
	}
	httpresponse.Success(ctx, http.StatusCreated, u)
}

func (h *UserHandler) Update(ctx *gin.Context, userID uuid.UUID) {
	var input user.UpdateUserInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		httpresponse.Error(ctx, apperror.BadRequest("invalid json body"))
		return
	}

	u, err := h.service.Update(ctx, userID, input)
	if err != nil {
		httpresponse.Error(ctx, err)
		return
	}
	httpresponse.Success(ctx, http.StatusOK, u)
}

func (h *UserHandler) FindByID(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		httpresponse.Error(ctx, apperror.BadRequest("invalid id"))
		return
	}

	u, err := h.service.FindByID(ctx, id)
	if err != nil {
		httpresponse.Error(ctx, err)
		return
	}

	httpresponse.Success(ctx, http.StatusOK, u)
}

func (h *UserHandler) Me(ctx *gin.Context, userID uuid.UUID) {
	u, err := h.service.FindByID(ctx, userID)
	if err != nil {
		httpresponse.Error(ctx, err)
		return
	}

	httpresponse.Success(ctx, http.StatusOK, u)
}

func (h *UserHandler) List(ctx *gin.Context) {
	users, err := h.service.FindAll(ctx)
	if err != nil {
		httpresponse.Error(ctx, err)
		return
	}

	httpresponse.Success(ctx, http.StatusOK, users)
}

func (h *UserHandler) SetPermissions(ctx *gin.Context, userID uuid.UUID) {
	targetID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		httpresponse.Error(ctx, apperror.BadRequest("invalid id"))
		return
	}

	var input permission.SetUserPermissionsInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		httpresponse.Error(ctx, apperror.BadRequest("invalid json body"))
		return
	}

	u, err := h.userPermissionService.Set(ctx, userID, targetID, input)
	if err != nil {
		httpresponse.Error(ctx, err)
		return
	}
	httpresponse.Success(ctx, http.StatusOK, u)
}
