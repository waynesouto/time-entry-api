package http

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/waynesouto/chronos/internal/application/user"
	"github.com/waynesouto/chronos/internal/shared/apperror"
	"github.com/waynesouto/chronos/internal/shared/httpresponse"
)

type UserService interface {
	CreateUser(ctx context.Context, input user.CreateUserInput) (*user.User, error)
	FindByID(ctx context.Context, id uint) (*user.User, error)
	FindAll(ctx context.Context) ([]user.User, error)
}

type UserHandler struct {
	service UserService
}

func NewUserHandler(service UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) RegisterRoutes(r *gin.RouterGroup) {
	g := r.Group("/users")
	{
		g.POST("/", h.Create)
		g.GET("/", h.List)
		g.GET("/:id", h.FindByID)
	}
}

func (h *UserHandler) Create(c *gin.Context) {
	var input user.CreateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		httpresponse.Error(c, apperror.BadRequest("invalid json body"))
		return
	}

	u, err := h.service.CreateUser(c, input)
	if err != nil {
		httpresponse.Error(c, err)
		return
	}
	httpresponse.Success(c, http.StatusCreated, u)
}

func (h *UserHandler) FindByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		httpresponse.Error(c, apperror.BadRequest("invalid id"))
		return
	}

	u, err := h.service.FindByID(c, uint(id))
	if err != nil {
		httpresponse.Error(c, err)
		return
	}

	httpresponse.Success(c, http.StatusOK, u)
}

func (h *UserHandler) List(c *gin.Context) {
	users, err := h.service.FindAll(c)
	if err != nil {
		httpresponse.Error(c, err)
		return
	}

	httpresponse.Success(c, http.StatusOK, users)
}
