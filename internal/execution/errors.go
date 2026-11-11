package execution

import "errors"

var (
	ErrForbidCommand   = errors.New("execution: forbid command")
	ErrForbidArguments = errors.New("execution: forbid arguments")
)

var (
	ErrRejectedNotExistingPath  = errors.New("execution: rejected not existing path")
	ErrRejectedFaultyConnection = errors.New("execution: rejected faulty connection")
)

var ErrUnexpectedOutcome = errors.New("execution: unexpected outcome")
