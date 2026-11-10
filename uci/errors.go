package uci

import "errors"

var (
	ErrForbidPath  = errors.New("uci: forbid path")
	ErrForbidType  = errors.New("uci: forbid type")
	ErrForbidValue = errors.New("uci: forbid value")
)

var (
	ErrFailedRunning    = errors.New("uci: failed running")
	ErrFailedConnecting = errors.New("uci: failed connecting")
	ErrFailedConverting = errors.New("uci: failed converting")
)

var (
	ErrInvalidConnection = errors.New("uci: passing invalid connection produced a panic")
	ErrInvalidTarget     = errors.New("uci: passing invalid target produced a panic")
)
