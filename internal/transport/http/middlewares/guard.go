package middlewares

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/permission"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
	"github.com/waynesouto/time-entry-api/internal/shared/httpresponse"
)

type Guard struct {
	authenticate gin.HandlerFunc
	checker      PermissionChecker
}

func NewGuard(JWTSecret string, checker PermissionChecker) *Guard {
	return &Guard{authenticate: Authenticate(JWTSecret), checker: checker}
}

func (g *Guard) Auth() gin.HandlerFunc {
	return g.authenticate
}

func (g *Guard) Can(p permission.Permission) gin.HandlerFunc {
	return g.CanOn(p, "")
}

func (g *Guard) CanOn(p permission.Permission, param string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		g.authenticate(ctx)
		if ctx.IsAborted() {
			return
		}

		var pID *uuid.UUID
		if param != "" {
			id, err := uuid.Parse(ctx.Param(param))
			if err != nil {
				httpresponse.Error(ctx, apperror.BadRequest("invalid "+param))
				ctx.Abort()
				return
			}
			pID = &id
		}

		RequirePermission(g.checker, p, pID)(ctx)
	}
}
