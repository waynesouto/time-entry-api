package apperror

import "fmt"

type AppError struct {
	StatusCode int
	Message    string
	Cause      error
}

func (e *AppError) Error() string {
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Cause
}

func (e *AppError) WithCause(err error) *AppError {
	e.Cause = err
	return e
}

func (e *AppError) LogMessage() string {
	if e.Cause == nil {
		return e.Message
	}

	return fmt.Sprintf("%s: %v", e.Message, e.Cause)
}

func BadRequest(msg string) *AppError       { return &AppError{StatusCode: 400, Message: msg} }
func Unauthorized(msg string) *AppError     { return &AppError{StatusCode: 401, Message: msg} }
func Forbidden(msg string) *AppError        { return &AppError{StatusCode: 403, Message: msg} }
func NotFound(msg string) *AppError         { return &AppError{StatusCode: 404, Message: msg} }
func MethodNotAllowed(msg string) *AppError { return &AppError{StatusCode: 405, Message: msg} }
func Conflict(msg string) *AppError         { return &AppError{StatusCode: 409, Message: msg} }
func TooManyRequests(msg string) *AppError  { return &AppError{StatusCode: 429, Message: msg} }
func Internal(msg string) *AppError         { return &AppError{StatusCode: 500, Message: msg} }
