package utils

import (
	"fmt"
	"net/http"
)

// ErrorCode 定义错误码类型
type ErrorCode string

const (
	ErrInternal          ErrorCode = "INTERNAL_ERROR"
	ErrNotFound          ErrorCode = "NOT_FOUND"
	ErrInvalidInput      ErrorCode = "INVALID_INPUT"
	ErrAlreadyExists     ErrorCode = "ALREADY_EXISTS"
	ErrPermissionDenied ErrorCode = "PERMISSION_DENIED"
	ErrTimeout           ErrorCode = "TIMEOUT"
	ErrServiceNotFound   ErrorCode = "SERVICE_NOT_FOUND"
	ErrServiceRunning    ErrorCode = "SERVICE_ALREADY_RUNNING"
	ErrInvalidCommand    ErrorCode = "INVALID_COMMAND"
	ErrPortConflict      ErrorCode = "PORT_CONFLICT"
)

// Error 自定义错误类型
type Error struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Details interface{} `json:"details,omitempty"`
	Err     error     `json:"-"`
}

// Error 实现 error 接口
func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap 支持错误解包
func (e *Error) Unwrap() error {
	return e.Err
}

// NewError 创建新错误
func NewError(code ErrorCode, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
	}
}

// WrapError 包装现有错误
func WrapError(err error, code ErrorCode, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// WithDetails 添加错误详情
func (e *Error) WithDetails(details interface{}) *Error {
	e.Details = details
	return e
}

// HTTPStatus 获取对应的 HTTP 状态码
func (e *Error) HTTPStatus() int {
	switch e.Code {
	case ErrNotFound, ErrServiceNotFound:
		return http.StatusNotFound
	case ErrInvalidInput, ErrInvalidCommand:
		return http.StatusBadRequest
	case ErrAlreadyExists, ErrServiceRunning:
		return http.StatusConflict
	case ErrPermissionDenied:
		return http.StatusForbidden
	case ErrTimeout:
		return http.StatusRequestTimeout
	default:
		return http.StatusInternalServerError
	}
}

// 预定义错误
var (
	ErrServiceNotRunning = NewError(ErrNotFound, "service is not running")
	ErrInvalidProcfile   = NewError(ErrInvalidInput, "invalid Procfile format")
	ErrProcessExit       = NewError(ErrInternal, "process exited unexpectedly")
)

// Is 检查错误是否匹配
func Is(err error, code ErrorCode) bool {
	if e, ok := err.(*Error); ok {
		return e.Code == code
	}
	return false
}

// GetCode 获取错误码
func GetCode(err error) ErrorCode {
	if e, ok := err.(*Error); ok {
		return e.Code
	}
	return ErrInternal
}