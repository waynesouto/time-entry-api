package middlewares

import (
	"errors"
	"log/slog"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
)

func RequestLogger() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		start := time.Now()
		ctx.Next()

		status := ctx.Writer.Status()
		path := ctx.FullPath()
		if path == "" {
			path = ctx.Request.URL.Path
		}

		attrs := []any{
			"method", ctx.Request.Method,
			"path", path,
			"status", status,
			"duration", time.Since(start).Round(time.Microsecond),
			"ip", ctx.ClientIP(),
		}

		switch {
		case status >= 500:
			var appErr *apperror.AppError
			if last := ctx.Errors.Last(); last != nil {
				attrs = append(attrs, "error", last.Err.Error())
				if errors.As(last.Err, &appErr) && appErr.Cause != nil {
					attrs = append(attrs, "cause", appErr.Cause.Error())
				}
			}
			slog.Error("request", attrs...)
			if appErr != nil && len(appErr.Stack) > 0 {
				os.Stderr.Write(appErr.Stack)
			}
		case status >= 400:
			slog.Warn("request", attrs...)
		}
	}
}
