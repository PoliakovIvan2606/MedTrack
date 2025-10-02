package apperror

import (
	"encoding/json"
	"errors"
	"fmt"
)

var (
	ErrNotFound = NewAppError("not found", "NS-000010", nil)
)

type AppError struct {
	Err              error  	 `json:"-"`
	Message          string 	 `json:"message,omitempty"`
	// DeveloperMessage string 	 `json:"developer_message,omitempty"`
	Code             string 	 `json:"code,omitempty"`
	Errors           interface{} `json:"errors,omitempty"`
}

func NewAppError(message, code string, errs any) *AppError {
	return &AppError{
		Err:              errors.New(message),
		Code:             code,
		Message:          message,
		Errors: 		  errs,
	}
}

func (e *AppError) Error() string {
	return e.Err.Error()
}

func (e *AppError) Unwrap() error { return e.Err }

func (e *AppError) Wrap(appErr *AppError, err error) *AppError {
	appErr.Err = fmt.Errorf(appErr.Error() + ": %w", err)
	return appErr
}

func (e *AppError) Marshal() []byte {
	bytes, err := json.Marshal(e)
	if err != nil {
		return nil 
	}
	return bytes
}

func UnauthorizedError(message string) *AppError {
	return NewAppError(message, "NS-000003", nil)
}

func BadRequestError(message string) *AppError {
	return NewAppError(message, "NS-000002", nil)
}

func NotFound(message string) *AppError {
	return NewAppError(message, "NS-000003", nil)
}

func AlreadyExists(message string) *AppError {
	return NewAppError(message, "NS-000006", nil)
}

func systemError() *AppError {
	return NewAppError("system error", "NS-000001", nil)
}

func APIError(code, message string, errs any) *AppError {
	return NewAppError(message, code, errs)
}
