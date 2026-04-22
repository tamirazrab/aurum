// Package errutil provides domain error types that map cleanly to gRPC status
// codes and HTTP status codes. Use these in the usecase layer so transport
// adapters (gRPC handlers, HTTP controllers) can translate them automatically.
package errutil

import (
	"errors"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Sentinel domain errors. Wrap these with fmt.Errorf("context: %w", ErrXxx)
// so callers can match with errors.Is().
var (
	ErrNotFound         = errors.New("resource not found")
	ErrAlreadyExists    = errors.New("resource already exists")
	ErrInvalidInput     = errors.New("invalid input")
	ErrUnauthorized     = errors.New("unauthorized")
	ErrForbidden        = errors.New("forbidden")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrPaymentFailed    = errors.New("payment failed")
	ErrInternal         = errors.New("internal error")
)

// ToGRPCStatus converts a domain error into an appropriate gRPC status error.
// If the error is not a known domain error, it returns codes.Internal.
func ToGRPCStatus(err error) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, ErrInvalidInput):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, ErrUnauthorized):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, ErrForbidden):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, ErrInsufficientStock):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, ErrPaymentFailed):
		return status.Error(codes.Aborted, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

// Wrap creates a new error that wraps a sentinel domain error with context.
// Example: errutil.Wrap(errutil.ErrNotFound, "order %d", orderID)
func Wrap(sentinel error, format string, args ...interface{}) error {
	msg := fmt.Sprintf(format, args...)
	return fmt.Errorf("%s: %w", msg, sentinel)
}
