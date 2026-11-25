package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/clock"
	"github.com/waynesouto/time-entry-api/internal/application/permission"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
	"github.com/waynesouto/time-entry-api/internal/shared/httpresponse"
	"github.com/waynesouto/time-entry-api/internal/transport/http/middlewares"
)

type TimeEntryHandler struct {
	service clock.Service
}

func NewTimeEntryHandler(service clock.Service) *TimeEntryHandler {
	return &TimeEntryHandler{service: service}
}

func (h *TimeEntryHandler) RegisterRoutes(r *gin.RouterGroup, guard *middlewares.Guard) {
	byProject := r.Group("/projects/:projectId/time-entries")
	{
		byProject.POST("", guard.CanOn(permission.ProjectClock, "projectId"), middlewares.WithAuth(h.Create))
	}

	g := r.Group("/time-entries")
	{
		g.GET("", guard.Auth(), middlewares.WithAuth(h.FindByUserID))
	}
}

// Create godoc
// @Summary Create a time entry for a project
// @Description Requires the project.clock permission for the specified project. A note is required when the user's daily total exceeds dailyMinutes.
// @Tags Time entries
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param projectId path string true "Project ID" format(uuid)
// @Param input body clock.CreateTimeEntryInput true "Time entry data"
// @Success 201 {object} httpresponse.Envelope{body=clock.TimeEntry}
// @Failure 400 {object} httpresponse.Envelope
// @Failure 401 {object} httpresponse.Envelope
// @Failure 403 {object} httpresponse.Envelope
// @Failure 404 {object} httpresponse.Envelope
// @Failure 409 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /projects/{projectId}/time-entries [post]
func (h *TimeEntryHandler) Create(ctx *gin.Context, userID uuid.UUID) {
	var input clock.CreateTimeEntryInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		httpresponse.Error(ctx, apperror.BadRequest("invalid json body"))
		return
	}
	projectID, err := uuid.Parse(ctx.Param("projectId"))
	if err != nil {
		httpresponse.Error(ctx, apperror.BadRequest("invalid projectId"))
		return
	}

	t, err := h.service.Create(ctx, userID, projectID, input)
	if err != nil {
		httpresponse.Error(ctx, err)
		return
	}

	httpresponse.Success(ctx, http.StatusCreated, t)
}

// FindByUserID godoc
// @Summary List the authenticated user's time entries
// @Description The difference between from and to must not exceed 31 days.
// @Tags Time entries
// @Produce json
// @Security BearerAuth
// @Param from query string true "First work date, inclusive" format(date)
// @Param to query string true "Last work date, inclusive" format(date)
// @Param projectId query string false "Filter by project ID" format(uuid)
// @Success 200 {object} httpresponse.Envelope{body=[]clock.TimeEntry}
// @Failure 400 {object} httpresponse.Envelope
// @Failure 401 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /time-entries [get]
func (h *TimeEntryHandler) FindByUserID(ctx *gin.Context, userID uuid.UUID) {
	var input clock.FindByUserIDTimeEntriesInput
	if err := ctx.ShouldBindQuery(&input); err != nil {
		httpresponse.Error(ctx, err)
		return
	}

	entries, err := h.service.FindByUserID(ctx, userID, input)
	if err != nil {
		httpresponse.Error(ctx, err)
		return
	}

	httpresponse.Success(ctx, http.StatusOK, entries)
}
