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

// Create godoc
// @Summary Create a user
// @Description Requires the global user.create permission.
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param input body user.CreateUserInput true "User data"
// @Success 201 {object} httpresponse.Envelope{body=user.User}
// @Failure 400 {object} httpresponse.Envelope
// @Failure 401 {object} httpresponse.Envelope
// @Failure 403 {object} httpresponse.Envelope
// @Failure 409 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /users [post]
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

// Update godoc
// @Summary Update the authenticated user's profile
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param input body user.UpdateUserInput true "Fields to update"
// @Success 200 {object} httpresponse.Envelope{body=user.User}
// @Failure 400 {object} httpresponse.Envelope
// @Failure 401 {object} httpresponse.Envelope
// @Failure 404 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /users/me [patch]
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

// FindByID godoc
// @Summary Get a user by ID
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID" format(uuid)
// @Success 200 {object} httpresponse.Envelope{body=user.User}
// @Failure 400 {object} httpresponse.Envelope
// @Failure 401 {object} httpresponse.Envelope
// @Failure 403 {object} httpresponse.Envelope
// @Failure 404 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /users/{id} [get]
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

// Me godoc
// @Summary Get the authenticated user's profile and permission grants
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} httpresponse.Envelope{body=http.MeResponse}
// @Failure 401 {object} httpresponse.Envelope
// @Failure 404 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /users/me [get]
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

// List godoc
// @Summary List users
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" minimum(1)
// @Param size query int false "Page size" minimum(1) maximum(100)
// @Param name query string false "Filter by name"
// @Success 200 {object} httpresponse.Envelope{body=http.SwaggerUserPage}
// @Failure 400 {object} httpresponse.Envelope
// @Failure 401 {object} httpresponse.Envelope
// @Failure 403 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /users [get]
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

// SetPermissions godoc
// @Summary Replace a user's permission grants
// @Description Requires the global permission.manage permission. Resource-scoped grants must reference an existing project.
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Target user ID" format(uuid)
// @Param input body permission.SetUserPermissionsInput true "Replacement permission grants"
// @Success 200 {object} httpresponse.Envelope{body=[]permission.Grant}
// @Failure 400 {object} httpresponse.Envelope
// @Failure 401 {object} httpresponse.Envelope
// @Failure 403 {object} httpresponse.Envelope
// @Failure 404 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /users/{id}/permissions [put]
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

// DeleteMe godoc
// @Summary Delete the authenticated user
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Success 204 "User deleted"
// @Failure 401 {object} httpresponse.Envelope
// @Failure 404 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /users/me [delete]
func (h *UserHandler) DeleteMe(ctx *gin.Context, userID uuid.UUID) {
	if err := h.service.Delete(ctx, userID); err != nil {
		httpresponse.Error(ctx, err)
		return
	}

	httpresponse.NoContent(ctx)
}

// Delete godoc
// @Summary Delete a user
// @Description Requires the global user.delete permission.
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID" format(uuid)
// @Success 204 "User deleted"
// @Failure 400 {object} httpresponse.Envelope
// @Failure 401 {object} httpresponse.Envelope
// @Failure 403 {object} httpresponse.Envelope
// @Failure 404 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /users/{id} [delete]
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
