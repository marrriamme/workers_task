package errs

import (
	"errors"
)

var (
	ErrReadRequestData    = errors.New("failed to read request data")
	ErrParseRequestData   = errors.New("failed to parse request data")
	ErrTaskValidation     = errors.New("task validation failed")
	ErrTaskAlreadyExists  = errors.New("task already exists")
	ErrTaskNotFound       = errors.New("task not found")
	ErrQueueFull          = errors.New("queue is full")
	ErrTimeout            = errors.New("operation timed out")
	ErrInternal           = errors.New("internal error")
	ErrServiceUnavailable = errors.New("service unavailable")
)
