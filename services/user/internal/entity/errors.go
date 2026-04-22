package entity

import "github.com/ducnpdev/godev-kit/pkg/errutil"

// Domain errors specific to the user/auth context.
var (
	ErrUserNotFound    = errutil.ErrNotFound
	ErrEmailTaken      = errutil.ErrAlreadyExists
	ErrInvalidPassword = errutil.ErrUnauthorized
	ErrInvalidToken    = errutil.ErrUnauthorized
)
