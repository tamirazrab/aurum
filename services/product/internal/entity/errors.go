package entity

import "github.com/ducnpdev/godev-kit/pkg/errutil"

// Domain errors specific to the product context.
var (
	ErrProductNotFound    = errutil.ErrNotFound
	ErrInsufficientStock  = errutil.ErrInsufficientStock
	ErrInvalidProductData = errutil.ErrInvalidInput
)
