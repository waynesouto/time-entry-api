package middlewares

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
	"github.com/waynesouto/time-entry-api/internal/shared/httpresponse"
)

type AuthenticatedHandler func(ctx *gin.Context, userID uuid.UUID)

func WithAuth(handler AuthenticatedHandler) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID, ok := getUserID(ctx)
		if !ok {
			httpresponse.Error(ctx, apperror.Unauthorized("unauthorized"))
			ctx.Abort()
			return
		}
		handler(ctx, userID)
	}
}

func getUserID(ctx *gin.Context) (uuid.UUID, bool) {
	raw, exists := ctx.Get("userID")
	if !exists {
		return uuid.UUID{}, false
	}

	id, ok := raw.(uuid.UUID)
	return id, ok
}
