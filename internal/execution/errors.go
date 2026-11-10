package execution

import "errors"

var (
	ErrExecutionForbidCommand   = errors.New("execution: forbid command")
	ErrExecutionForbidArguments = errors.New("execution: forbid arguments")

	ErrExecutionUnexpectedOutcome = errors.New("execution: unexpected outcome")
)
