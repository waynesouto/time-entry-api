package apperror

import (
	"fmt"
	"runtime"
	"strings"
)

type AppError struct {
	StatusCode int
	Message    string
	Cause      error
	Stack      []byte
}

func (e *AppError) Error() string { return e.Message }

func (e *AppError) Unwrap() error { return e.Cause }

func captureStack(skip int) []byte {
	pcs := make([]uintptr, 32)
	n := runtime.Callers(skip, pcs)
	frames := runtime.CallersFrames(pcs[:n])

	var b strings.Builder
	for {
		f, more := frames.Next()
		if !isNoise(f.Function) {
			fmt.Fprintf(&b, "%s\n\t%s:%d\n", f.Function, f.File, f.Line)
		}
		if !more {
			break
		}
	}
	return []byte(b.String())
}

func isNoise(fn string) bool {
	return strings.HasPrefix(fn, "runtime.") ||
		strings.HasPrefix(fn, "net/http.") ||
		strings.Contains(fn, "gin-gonic/gin")
}

func BadRequest(msg string) *AppError       { return &AppError{StatusCode: 400, Message: msg} }
func Unauthorized(msg string) *AppError     { return &AppError{StatusCode: 401, Message: msg} }
func Forbidden(msg string) *AppError        { return &AppError{StatusCode: 403, Message: msg} }
func NotFound(msg string) *AppError         { return &AppError{StatusCode: 404, Message: msg} }
func MethodNotAllowed(msg string) *AppError { return &AppError{StatusCode: 405, Message: msg} }
func Conflict(msg string) *AppError         { return &AppError{StatusCode: 409, Message: msg} }
func TooManyRequests(msg string) *AppError  { return &AppError{StatusCode: 429, Message: msg} }
func Internal(msg string, cause error) *AppError {
	return &AppError{
		StatusCode: 500,
		Message:    msg,
		Cause:      cause,
		Stack:      captureStack(3),
	}
}
