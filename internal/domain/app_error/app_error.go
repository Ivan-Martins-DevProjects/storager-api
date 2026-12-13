package apperror

import (
	"fmt"
	"path/filepath"
	"runtime"
)

type AppError struct {
	StatusCode int    `json:"status"`
	Message    string `json:"message"`
	Err        error  `json:"-"`

	File string `json:"-"`
	Line int    `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}

	return e.Message
}

func (e *AppError) Status() int {
	return e.StatusCode
}

func newAppError(status int, message string, err error) *AppError {
	_, file, line, ok := runtime.Caller(2)

	if !ok {
		file = "unknown"
		line = 0
	}

	return &AppError{
		StatusCode: status,
		Message:    message,
		Err:        err,
		File:       filepath.Base(file),
		Line:       line,
	}
}

func InternalServerError(message string, err error) *AppError {
	return newAppError(500, message, err)
}

func BadRequest(message string, err error) *AppError {
	return newAppError(400, message, err)
}

func Unauthorized(message string, err error) *AppError {
	return newAppError(401, message, err)
}

func NotFound(message string, err error) *AppError {
	return newAppError(404, message, err)
}
