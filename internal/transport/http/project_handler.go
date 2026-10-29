package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/waynesouto/chronos/internal/application/permission"
	"github.com/waynesouto/chronos/internal/application/project"
	"github.com/waynesouto/chronos/internal/shared/apperror"
	"github.com/waynesouto/chronos/internal/shared/httpresponse"
	"github.com/waynesouto/chronos/internal/transport/http/middlewares"
)

type ProjectHandler struct {
	service           project.Service
	permissionService permission.Service
}

func NewProjectHandler(
	service project.Service,
	permissionService permission.Service,
) *ProjectHandler {
	return &ProjectHandler{
		service:           service,
		permissionService: permissionService,
	}
}

func (h *ProjectHandler) RegisterRoutes(r *gin.RouterGroup, guard *middlewares.Guard) {
	g := r.Group("/projects")
	{
		g.POST("", guard.Auth(), guard.Can(permission.ProjectCreate), h.Create)
		g.GET("", guard.Auth(), guard.Can(permission.ProjectRead), h.List)
		g.GET("/:id", guard.Auth(), guard.Can(permission.ProjectRead), h.FindByID)
		g.PATCH("/:id", guard.Auth(), guard.Can(permission.ProjectCreate), h.Update)
		g.DELETE("/:id", guard.Auth(), guard.Can(permission.ProjectDelete), h.Delete)
	}
}

func (h *ProjectHandler) Create(ctx *gin.Context) {
	var input project.CreateProjectInput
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

func (h *ProjectHandler) Update(ctx *gin.Context) {
	var input project.UpdateProjectInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		httpresponse.Error(ctx, apperror.BadRequest("invalid json body"))
		return
	}
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		httpresponse.Error(ctx, apperror.BadRequest("invalid id"))
		return
	}

	p, err := h.service.Update(ctx, id, input)
	if err != nil {
		httpresponse.Error(ctx, err)
		return
	}
	httpresponse.Success(ctx, http.StatusCreated, p)
}

func (h *ProjectHandler) FindByID(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		httpresponse.Error(ctx, apperror.BadRequest("invalid id"))
		return
	}

	p, err := h.service.FindByID(ctx, id)
	if err != nil {
		httpresponse.Error(ctx, err)
		return
	}

	httpresponse.Success(ctx, http.StatusOK, p)
}

func (h *ProjectHandler) List(ctx *gin.Context) {
	var input project.ListProjectsInput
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

func (h *ProjectHandler) Delete(ctx *gin.Context) {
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
