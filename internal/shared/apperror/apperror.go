package apperror

type AppError struct {
	StatusCode int
	Message    string
}

func (e *AppError) Error() string { return e.Message }

func NotFound(msg string) *AppError    { return &AppError{StatusCode: 404, Message: msg} }
func BadRequest(msg string) *AppError  { return &AppError{StatusCode: 400, Message: msg} }
func Conflict(msg string) *AppError    { return &AppError{StatusCode: 409, Message: msg} }
func Internal(msg string) *AppError    { return &AppError{StatusCode: 500, Message: msg} }
func Unauthorized(msg string) *AppError { return &AppError{StatusCode: 401, Message: msg} }
