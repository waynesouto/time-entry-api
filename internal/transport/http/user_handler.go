package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/permission"
	"github.com/waynesouto/time-entry-api/internal/application/user"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
	"github.com/waynesouto/time-entry-api/internal/shared/httpresponse"
	"github.com/waynesouto/time-entry-api/internal/transport/http/middlewares"
	"golang.org/x/sync/errgroup"
)

type UserHandler struct {
	service           user.Service
	permissionService permission.Service
}

func NewUserHandler(
	service user.Service,
	permissionService permission.Service,
) *UserHandler {
	return &UserHandler{
		service:           service,
		permissionService: permissionService,
	}
}

func (h *UserHandler) RegisterRoutes(r *gin.RouterGroup, guard *middlewares.Guard) {
	g := r.Group("/users")
	{
		g.POST("", guard.Can(permission.UserCreate), h.Create)
		g.GET("", guard.Can(permission.UserRead), h.List)
		g.GET("/:id", guard.Can(permission.UserRead), h.FindByID)
		g.GET("/me", guard.Auth(), middlewares.WithAuth(h.Me))
		g.PATCH("/me", guard.Auth(), middlewares.WithAuth(h.Update))
		g.DELETE("/me", guard.Auth(), middlewares.WithAuth(h.DeleteMe))
		g.PUT("/:id/permissions", guard.Can(permission.Manage), middlewares.WithAuth(h.SetPermissions))
		g.DELETE("/:id", guard.Can(permission.UserDelete), h.Delete)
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
	var (
		u     *user.User
		perms []permission.UserPermission
	)

	g, gctx := errgroup.WithContext(ctx.Request.Context())

	g.Go(func() error {
		var err error
		u, err = h.service.FindByID(gctx, userID)
		return err
	})
	g.Go(func() error {
		var err error
		perms, err = h.permissionService.FindByUserID(gctx, userID)
		return err
	})

	if err := g.Wait(); err != nil {
		httpresponse.Error(ctx, err)
		return
	}

	httpresponse.Success(ctx, http.StatusOK, MeResponse{User: *u, Permissions: perms})
}

func (h *UserHandler) List(ctx *gin.Context) {
	var input user.ListUsersInput
	if err := ctx.ShouldBindQuery(&input); err != nil {
		httpresponse.Error(ctx, apperror.BadRequest("invalid query params"))
		return
	}

	page, err := h.service.List(ctx, input)
	if err != nil {
		httpresponse.Error(ctx, err)
		return
	}

	httpresponse.Success(ctx, http.StatusOK, page)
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

	u, err := h.permissionService.Set(ctx, userID, targetID, input)
	if err != nil {
		httpresponse.Error(ctx, err)
		return
	}
	httpresponse.Success(ctx, http.StatusOK, u)
}

func (h *UserHandler) DeleteMe(ctx *gin.Context, userID uuid.UUID) {
	if err := h.service.Delete(ctx, userID); err != nil {
		httpresponse.Error(ctx, err)
		return
	}

	httpresponse.NoContent(ctx)
}

func (h *UserHandler) Delete(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		httpresponse.Error(ctx, apperror.BadRequest("invalid id"))
		return
	}

	if err := h.service.Delete(ctx, id); err != nil {
		httpresponse.Error(ctx, err)
		return
	}

	httpresponse.NoContent(ctx)
}

type MeResponse struct {
	user.User
	Permissions []permission.UserPermission `json:"permissions"`
}
