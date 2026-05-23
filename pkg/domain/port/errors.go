package port

import "errors"

var (
	ErrIndexOutOfRange = errors.New("port index is out of range")
	ErrIncompatible    = errors.New("provided port is incompatible with other due to different size")
	ErrNonPositiveSize = errors.New("port size is not positive")
)
