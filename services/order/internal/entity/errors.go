package entity

import "github.com/ducnpdev/godev-kit/pkg/errutil"

// Domain errors specific to the order context. These wrap the shared
// sentinel errors so errutil.ToGRPCStatus can map them automatically.
var (
	ErrOrderNotFound      = errutil.ErrNotFound
	ErrInsufficientStock  = errutil.ErrInsufficientStock
	ErrOrderAlreadyPaid   = errutil.ErrInvalidInput
	ErrOrderAccessDenied  = errutil.ErrForbidden
)
