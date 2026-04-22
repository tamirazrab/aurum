package entity

import "github.com/ducnpdev/godev-kit/pkg/errutil"

// Domain errors specific to the payment context.
var (
	ErrPaymentNotFound     = errutil.ErrNotFound
	ErrPaymentAccessDenied = errutil.ErrForbidden
	ErrPaymentAlreadyPaid  = errutil.ErrInvalidInput
	ErrPaymentFailed       = errutil.ErrPaymentFailed
	ErrInvalidWebhook      = errutil.ErrUnauthorized
)
