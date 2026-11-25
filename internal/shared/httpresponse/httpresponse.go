package httpresponse

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
)

type Envelope struct {
	Process string `json:"process"`
	Body    any    `json:"body"`
}

func Success(c *gin.Context, status int, data any) {
	c.JSON(status, Envelope{Process: "success", Body: data})
}

func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

func Error(c *gin.Context, err error) {
	_ = c.Error(err)
	if appErr, ok := errors.AsType[*apperror.AppError](err); ok {
		c.JSON(appErr.StatusCode, Envelope{Process: "error", Body: appErr.Message})
		return
	}

	c.JSON(http.StatusInternalServerError, Envelope{Process: "error", Body: "internal server error"})
}
