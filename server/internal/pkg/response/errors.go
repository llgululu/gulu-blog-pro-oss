package response

import "fmt"

// AppError is a custom error type that carries an HTTP status code, business
// error code, and human-readable message.
type AppError struct {
	HTTPStatus int    `json:"-"`
	Code       int    `json:"code"`
	Message    string `json:"message"`
}

func (e *AppError) Error() string {
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

// NewAppError creates a new AppError.
func NewAppError(httpStatus, code int, message string) *AppError {
	return &AppError{
		HTTPStatus: httpStatus,
		Code:       code,
		Message:    message,
	}
}

// Common error constructors

// ErrBadRequest returns a 400 AppError.
func ErrBadRequest(msg string) *AppError {
	return NewAppError(400, ErrCodeBadRequest, msg)
}

// ErrUnauthorized returns a 401 AppError.
func ErrUnauthorized(msg string) *AppError {
	return NewAppError(401, ErrCodeUnauthorized, msg)
}

// ErrForbidden returns a 403 AppError.
func ErrForbidden(msg string) *AppError {
	return NewAppError(403, ErrCodeForbidden, msg)
}

// ErrNotFound returns a 404 AppError.
func ErrNotFound(msg string) *AppError {
	return NewAppError(404, ErrCodeNotFound, msg)
}

// ErrConflict returns a 409 AppError.
func ErrConflict(msg string) *AppError {
	return NewAppError(409, ErrCodeConflict, msg)
}

// ErrInternal returns a 500 AppError.
func ErrInternal(msg string) *AppError {
	return NewAppError(500, ErrCodeInternal, msg)
}

// HandleAppError writes an AppError as a JSON response. If the error is not an
// *AppError it falls back to a generic 500 response.
func HandleAppError(c interface{ JSON(int, interface{}) }, err error) {
	if appErr, ok := err.(*AppError); ok {
		c.JSON(appErr.HTTPStatus, Response{
			Code:    appErr.Code,
			Message: appErr.Message,
			Data:    nil,
		})
		return
	}
	c.JSON(500, Response{
		Code:    ErrCodeInternal,
		Message: "服务器内部错误",
		Data:    nil,
	})
}
