package middlewares

import (
	"github.com/gin-gonic/gin"
	"github.com/waynesouto/chronos/internal/application/permission"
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
	return func(ctx *gin.Context) {
		g.authenticate(ctx)
		if ctx.IsAborted() {
			return
		}

		RequirePermission(g.checker, p)(ctx)
	}
}
