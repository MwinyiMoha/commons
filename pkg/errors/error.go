package errors

import (
	"fmt"
)

type ErrorCode int

const (
	Unknown ErrorCode = iota + 1
	NotFound
	InvalidArgument
	Internal
	Unauthenticated
	Unauthorized
	Conflict
	QuotaExceeded
	BadRequest
	NotImplemented
	ServiceUnavailable
	DeadlineExceeded
	PreconditionFailed
	TooEarly
	FailedDependency
	Gone
	UnprocessableEntity
	PayloadTooLarge
	UnsupportedMediaType
)

// FieldViolation represents a validation field violation.
type FieldViolation struct {
	Field       string
	Description string
}

// Error is the unified application error type.
// It carries a stable code, message, optional wrapped error and optional field violations.
type Error struct {
	Original        error
	Message         string
	ErrCode         ErrorCode
	FieldViolations []*FieldViolation
}

func (e *Error) Error() string {
	if len(e.FieldViolations) > 0 {
		var msgs []string
		for _, v := range e.FieldViolations {
			msgs = append(msgs, fmt.Sprintf("%s: %s", v.Field, v.Description))
		}
		return fmt.Sprintf("validation error(s): %v", msgs)
	}

	if e.Original != nil {
		return fmt.Sprintf("code: %d, message: %s, original error: %s", e.ErrCode, e.Message, e.Original)
	}

	return fmt.Sprintf("code: %d, message: %s", e.ErrCode, e.Message)
}

func (e *Error) Code() ErrorCode {
	return e.ErrCode
}

func (e *Error) Unwrap() error {
	return e.Original
}

// WrapError wraps an existing error into the unified Error type.
func WrapError(original error, code ErrorCode, format string, a ...any) error {
	message := format
	if len(a) > 0 {
		message = fmt.Sprintf(format, a...)
	}

	return &Error{
		ErrCode:  code,
		Original: original,
		Message:  message,
	}
}

// NewErrorf creates a new Error without wrapping an existing one.
func NewErrorf(code ErrorCode, format string, a ...any) error {
	return WrapError(nil, code, format, a...)
}

// NewValidationError builds an InvalidArgument error with validation details.
func NewValidationError(violations []*FieldViolation, msg ...string) *Error {
	message := "bad request"
	if len(msg) > 0 && msg[0] != "" {
		message = msg[0]
	}

	return &Error{
		Message:         message,
		ErrCode:         InvalidArgument,
		FieldViolations: violations,
	}
}
