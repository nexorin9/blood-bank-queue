package errors

import (
	"errors"
	"fmt"
)

// Error codes for the application
type Code string

const (
	CodeInvalidInput     Code = "INVALID_INPUT"
	CodeDataLoad         Code = "DATA_LOAD"
	CodeQueueUnstable    Code = "QUEUE_UNSTABLE"
	CodeInventoryEmpty   Code = "INVENTORY_EMPTY"
	CodeBloodTypeInvalid Code = "BLOOD_TYPE_INVALID"
	CodeConfigLoad       Code = "CONFIG_LOAD"
	CodeSimulation       Code = "SIMULATION"
)

// AppError represents an application error with code and message
type AppError struct {
	Code    Code
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// WrapError wraps an error with code and message
func WrapError(code Code, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// New creates a new AppError without underlying error
func New(code Code, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}

// IsInvalidInput checks if error is INVALID_INPUT
func IsInvalidInput(err error) bool {
	return hasCode(err, CodeInvalidInput)
}

// IsDataLoad checks if error is DATA_LOAD
func IsDataLoad(err error) bool {
	return hasCode(err, CodeDataLoad)
}

// IsQueueUnstable checks if error is QUEUE_UNSTABLE
func IsQueueUnstable(err error) bool {
	return hasCode(err, CodeQueueUnstable)
}

// IsInventoryEmpty checks if error is INVENTORY_EMPTY
func IsInventoryEmpty(err error) bool {
	return hasCode(err, CodeInventoryEmpty)
}

// IsBloodTypeInvalid checks if error is BLOOD_TYPE_INVALID
func IsBloodTypeInvalid(err error) bool {
	return hasCode(err, CodeBloodTypeInvalid)
}

// IsConfigLoad checks if error is CONFIG_LOAD
func IsConfigLoad(err error) bool {
	return hasCode(err, CodeConfigLoad)
}

// IsSimulation checks if error is SIMULATION
func IsSimulation(err error) bool {
	return hasCode(err, CodeSimulation)
}

// hasCode checks if the error chain contains the given code
func hasCode(err error, code Code) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == code
	}
	return false
}
