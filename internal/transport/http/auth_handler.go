package http

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/waynesouto/chronos/internal/application/auth"
	"github.com/waynesouto/chronos/internal/shared/apperror"
	"github.com/waynesouto/chronos/internal/shared/httpresponse"
)

type AuthService interface {
	Register(ctx context.Context, input auth.RegisterUserInput) (*auth.RegisterUserResult, error)
}

type AuthHandler struct {
	service AuthService
}

func NewAuthHandler(service AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) RegisterRoutes(r *gin.RouterGroup) {
	g := r.Group("/auth")
	{
		g.POST("/register", h.Register)
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var input auth.RegisterUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		httpresponse.Error(c, apperror.BadRequest("invalid json body"))
		return
	}

	t, err := h.service.Register(c, input)
	if err != nil {
		httpresponse.Error(c, err)
		return
	}
	httpresponse.Success(c, http.StatusCreated, t)
}
