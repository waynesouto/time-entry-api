package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/waynesouto/time-entry-api/internal/application/auth"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
	"github.com/waynesouto/time-entry-api/internal/shared/httpresponse"
)

type AuthHandler struct {
	service auth.Service
}

func NewAuthHandler(service auth.Service) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) RegisterRoutes(r *gin.RouterGroup, rateLimit gin.HandlerFunc) {
	g := r.Group("/auth", rateLimit)
	{
		g.POST("/register", h.Register)
		g.POST("/login", h.Login)
	}
}

// Register godoc
// @Summary Register a user
// @Description Creates a user and returns an access token. No permissions are assigned automatically.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param input body auth.RegisterUserInput true "User registration data"
// @Success 201 {object} httpresponse.Envelope{body=auth.RegisterUserResult}
// @Failure 400 {object} httpresponse.Envelope
// @Failure 409 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Failure 429 {object} httpresponse.Envelope
// @Router /auth/register [post]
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

// Login godoc
// @Summary Log in
// @Tags Authentication
// @Accept json
// @Produce json
// @Param input body auth.LoginUserInput true "Login credentials"
// @Success 200 {object} httpresponse.Envelope{body=auth.LoginUserResult}
// @Failure 400 {object} httpresponse.Envelope
// @Failure 401 {object} httpresponse.Envelope
// @Failure 500 {object} httpresponse.Envelope
// @Failure 429 {object} httpresponse.Envelope
// @Router /auth/login [post]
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
