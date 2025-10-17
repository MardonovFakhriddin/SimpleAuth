package errs

import "errors"

var (
	ErrIncorrectID     = errors.New("incorrect id")
	ErrNotSpecifiedID  = errors.New("user ID not specified")
	ErrNotFound        = errors.New("not found")
	ErrInvalidPassword = errors.New("invalid password")
	ErrGenerateToken   = errors.New("faced an error generating token")
)
