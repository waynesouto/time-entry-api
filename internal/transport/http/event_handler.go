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
