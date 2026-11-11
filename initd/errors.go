package initd

import "errors"

var (
	ErrFailedRunning    = errors.New("initd: failed running")
	ErrFailedConnecting = errors.New("initd: failed connecting")
)

var (
	ErrInvalidConnection = errors.New("initd: passing invalid connection produced a panic")
	ErrInvalidTarget     = errors.New("initd: passing invalid target produced a panic")
)
