package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/event"
	"github.com/waynesouto/time-entry-api/internal/application/permission"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
	"github.com/waynesouto/time-entry-api/internal/shared/httpresponse"
	"github.com/waynesouto/time-entry-api/internal/transport/http/middlewares"
)

type EventHandler struct {
	service event.Service
}

func NewEventHandler(service event.Service) *EventHandler {
	return &EventHandler{service: service}
}

func (h *EventHandler) RegisterRoutes(r *gin.RouterGroup, guard *middlewares.Guard) {
	g := r.Group("/events")
	{
		g.POST("", guard.Can(permission.EventCreate), h.Create)
		g.GET("", guard.Can(permission.EventRead), h.List)
		g.GET("/:id", guard.Can(permission.EventRead), h.FindByID)
		g.PATCH("/:id", guard.Can(permission.EventCreate), h.Update)
		g.DELETE("/:id", guard.Can(permission.EventDelete), h.Delete)
	}
}

// Create godoc
// @Summary Create a calendar event
// @Description Requires the global event.create permission. VACATION requires userId; holiday event types do not allow it.
// @Tags Events
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param input body event.CreateEventInput true "Event data"
// @Success 201 {object} httpresponse.Envelope{body=event.Event}
// @Failure 400 {object} httpresponse.Envelope
// @Failure 401 {object} httpresponse.Envelope
// @Failure 403 {object} httpresponse.Envelope
// @Failure 404 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /events [post]
func (h *EventHandler) Create(ctx *gin.Context) {
	var input event.CreateEventInput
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
// @Summary Update an event
// @Description Requires the global event.create permission in the current implementation.
// @Tags Events
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID" format(uuid)
// @Param input body event.UpdateEventInput true "Fields to update"
// @Success 200 {object} httpresponse.Envelope{body=event.Event}
// @Failure 400 {object} httpresponse.Envelope
// @Failure 401 {object} httpresponse.Envelope
// @Failure 403 {object} httpresponse.Envelope
// @Failure 404 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /events/{id} [patch]
func (h *EventHandler) Update(ctx *gin.Context) {
	var input event.UpdateEventInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		httpresponse.Error(ctx, apperror.BadRequest("invalid json body"))
		return
	}
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		httpresponse.Error(ctx, apperror.BadRequest("invalid id"))
		return
	}

	ev, err := h.service.Update(ctx, id, input)
	if err != nil {
		httpresponse.Error(ctx, err)
		return
	}
	httpresponse.Success(ctx, http.StatusOK, ev)
}

// FindByID godoc
// @Summary Get an event by ID
// @Tags Events
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID" format(uuid)
// @Success 200 {object} httpresponse.Envelope{body=event.Event}
// @Failure 400 {object} httpresponse.Envelope
// @Failure 401 {object} httpresponse.Envelope
// @Failure 403 {object} httpresponse.Envelope
// @Failure 404 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /events/{id} [get]
func (h *EventHandler) FindByID(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		httpresponse.Error(ctx, apperror.BadRequest("invalid id"))
		return
	}

	ev, err := h.service.FindByID(ctx, id)
	if err != nil {
		httpresponse.Error(ctx, err)
		return
	}

	httpresponse.Success(ctx, http.StatusOK, ev)
}

// List godoc
// @Summary List calendar events
// @Tags Events
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" minimum(1)
// @Param size query int false "Page size" minimum(1) maximum(100)
// @Param name query string false "Filter by event name"
// @Param type query string false "Filter by event type" Enums(NATIONAL_HOLIDAY,MUNICIPAL_HOLIDAY,VACATION)
// @Param startDate query string false "Filter by start date" format(date)
// @Param endDate query string false "Filter by end date" format(date)
// @Success 200 {object} httpresponse.Envelope{body=http.SwaggerEventPage}
// @Failure 400 {object} httpresponse.Envelope
// @Failure 401 {object} httpresponse.Envelope
// @Failure 403 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /events [get]
func (h *EventHandler) List(ctx *gin.Context) {
	var input event.ListEventsInput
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
// @Summary Delete an event
// @Description Requires the global event.delete permission.
// @Tags Events
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID" format(uuid)
// @Success 204 "Event deleted"
// @Failure 400 {object} httpresponse.Envelope
// @Failure 401 {object} httpresponse.Envelope
// @Failure 403 {object} httpresponse.Envelope
// @Failure 404 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Router /events/{id} [delete]
func (h *EventHandler) Delete(ctx *gin.Context) {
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
