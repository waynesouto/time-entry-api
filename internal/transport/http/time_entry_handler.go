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
