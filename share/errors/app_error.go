package errors

import "fmt"

// AppError 应用错误
type AppError struct {
	Code    int    // 错误码
	Message string // 错误信息
	Err     error  // 原始错误
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

// NewAppError 创建应用错误
func NewAppError(code int, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// 常见错误码
const (
	ErrCodeBadRequest          = 400
	ErrCodeUnauthorized        = 401
	ErrCodeForbidden           = 403
	ErrCodeNotFound            = 404
	ErrCodeInternalServerError = 500
)

// 预定义错误
var (
	ErrBadRequest          = NewAppError(ErrCodeBadRequest, "bad request", nil)
	ErrUnauthorized        = NewAppError(ErrCodeUnauthorized, "unauthorized", nil)
	ErrForbidden           = NewAppError(ErrCodeForbidden, "forbidden", nil)
	ErrNotFound            = NewAppError(ErrCodeNotFound, "not found", nil)
	ErrInternalServerError = NewAppError(ErrCodeInternalServerError, "internal server error", nil)
)
