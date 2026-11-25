package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/permission"
	"github.com/waynesouto/time-entry-api/internal/application/project"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
	"github.com/waynesouto/time-entry-api/internal/shared/httpresponse"
	"github.com/waynesouto/time-entry-api/internal/transport/http/middlewares"
)

type ProjectHandler struct {
	service project.Service
}

func NewProjectHandler(service project.Service) *ProjectHandler {
	return &ProjectHandler{service: service}
}

func (h *ProjectHandler) RegisterRoutes(r *gin.RouterGroup, guard *middlewares.Guard) {
	g := r.Group("/projects")
	{
		g.POST("", guard.Can(permission.ProjectCreate), h.Create)
		g.GET("", guard.Can(permission.ProjectRead), h.List)
		g.GET("/:id", guard.Can(permission.ProjectRead), h.FindByID)
		g.GET("/my", guard.Auth(), middlewares.WithAuth(h.FindMyProjects))
		g.PATCH("/:id", guard.Can(permission.ProjectCreate), h.Update)
		g.DELETE("/:id", guard.Can(permission.ProjectDelete), h.Delete)
	}
}

// Create godoc
// @Summary Create a project
// @Description Requires the global project.create permission.
// @Tags Projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param input body project.CreateProjectInput true "Project data"
// @Success 201 {object} httpresponse.Envelope{body=project.Project}
// @Failure 400 {object} httpresponse.Envelope
// @Failure 401 {object} httpresponse.Envelope
// @Failure 403 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /projects [post]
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

// Update godoc
// @Summary Update a project
// @Description Requires the global project.create permission in the current implementation.
// @Tags Projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Project ID" format(uuid)
// @Param input body project.UpdateProjectInput true "Fields to update"
// @Success 200 {object} httpresponse.Envelope{body=project.Project}
// @Failure 400 {object} httpresponse.Envelope
// @Failure 401 {object} httpresponse.Envelope
// @Failure 403 {object} httpresponse.Envelope
// @Failure 404 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /projects/{id} [patch]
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
	httpresponse.Success(ctx, http.StatusOK, p)
}

// FindByID godoc
// @Summary Get a project by ID
// @Tags Projects
// @Produce json
// @Security BearerAuth
// @Param id path string true "Project ID" format(uuid)
// @Success 200 {object} httpresponse.Envelope{body=project.Project}
// @Failure 400 {object} httpresponse.Envelope
// @Failure 401 {object} httpresponse.Envelope
// @Failure 403 {object} httpresponse.Envelope
// @Failure 404 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /projects/{id} [get]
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

// FindMyProjects godoc
// @Summary List active projects available to the authenticated user for time entry
// @Tags Projects
// @Produce json
// @Security BearerAuth
// @Success 200 {object} httpresponse.Envelope{body=[]project.Project}
// @Failure 401 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /projects/my [get]
func (h *ProjectHandler) FindMyProjects(ctx *gin.Context, userID uuid.UUID) {
	projects, err := h.service.FindTimeEntryProjectsByUserID(ctx, userID)
	if err != nil {
		httpresponse.Error(ctx, err)
		return
	}

	httpresponse.Success(ctx, http.StatusOK, projects)
}

// List godoc
// @Summary List projects
// @Tags Projects
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" minimum(1)
// @Param size query int false "Page size" minimum(1) maximum(100)
// @Param name query string false "Filter by project name"
// @Success 200 {object} httpresponse.Envelope{body=http.SwaggerProjectPage}
// @Failure 400 {object} httpresponse.Envelope
// @Failure 401 {object} httpresponse.Envelope
// @Failure 403 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /projects [get]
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

// Delete godoc
// @Summary Delete a project
// @Description Requires the global project.delete permission.
// @Tags Projects
// @Produce json
// @Security BearerAuth
// @Param id path string true "Project ID" format(uuid)
// @Success 204 "Project deleted"
// @Failure 400 {object} httpresponse.Envelope
// @Failure 401 {object} httpresponse.Envelope
// @Failure 403 {object} httpresponse.Envelope
// @Failure 404 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /projects/{id} [delete]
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
