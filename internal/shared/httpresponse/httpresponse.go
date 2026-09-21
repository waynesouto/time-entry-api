package httpresponse

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/waynesouto/chronos/internal/shared/apperror"
)

type Envelope struct {
	Process string `json:"process"`
	Body    any    `json:"body"`
}

func Success(c *gin.Context, status int, data any) {
	c.JSON(status, Envelope{Process: "success", Body: data})
}

func Error(c *gin.Context, err error) {
	var appErr *apperror.AppError

	if errors.As(err, &appErr) {
		c.JSON(appErr.StatusCode, Envelope{Process: "error", Body: appErr.Message})
		return
	}

	c.JSON(http.StatusInternalServerError, Envelope{Process: "error", Body: "internal server error"})
}
