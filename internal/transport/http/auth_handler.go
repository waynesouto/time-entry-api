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
	Login(ctx context.Context, input auth.LoginUserInput) (*auth.LoginUserResult, error)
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
		g.POST("/login", h.Login)
	}
}

func (h *AuthHandler) Register(ctx *gin.Context) {
	var input auth.RegisterUserInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		httpresponse.Error(ctx, apperror.BadRequest("invalid json body"))
		return
	}

	t, err := h.service.Register(ctx, input)
	if err != nil {
		httpresponse.Error(ctx, err)
		return
	}
	httpresponse.Success(ctx, http.StatusCreated, t)
}

func (h *AuthHandler) Login(ctx *gin.Context) {
	var input auth.LoginUserInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		httpresponse.Error(ctx, apperror.BadRequest("invalid json body"))
		return
	}

	t, err := h.service.Login(ctx, input)
	if err != nil {
		httpresponse.Error(ctx, err)
		return
	}
	httpresponse.Success(ctx, http.StatusOK, t)
}
