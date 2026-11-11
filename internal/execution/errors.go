package execution

import "errors"

var (
	ErrForbidCommand   = errors.New("execution: forbid command")
	ErrForbidArguments = errors.New("execution: forbid arguments")
)

var (
	ErrRejectedFaultyConnection = errors.New("execution: rejected faulty connection")
)

var ErrUnexpectedOutcome = errors.New("execution: unexpected outcome")
