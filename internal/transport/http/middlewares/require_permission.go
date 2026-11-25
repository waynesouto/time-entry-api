package middlewares

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/permission"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
	"github.com/waynesouto/time-entry-api/internal/shared/httpresponse"
)

type PermissionChecker interface {
	Has(ctx context.Context, userID uuid.UUID, p permission.Permission, projectID *uuid.UUID) (bool, error)
}

func RequirePermission(checker PermissionChecker, p permission.Permission, projectID *uuid.UUID) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID, ok := getUserID(ctx)
		if !ok {
			httpresponse.Error(ctx, apperror.Unauthorized("unauthorized"))
			ctx.Abort()
			return
		}

		allowed, err := checker.Has(ctx, userID, p, projectID)
		if err != nil {
			httpresponse.Error(ctx, apperror.Internal("failed to check permission", err))
			ctx.Abort()
			return
		}
		if !allowed {
			httpresponse.Error(ctx, apperror.Forbidden("forbidden"))
			ctx.Abort()
			return
		}
	}
}
