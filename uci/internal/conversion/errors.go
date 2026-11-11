package conversion

import "errors"

var (
	ErrForbidData = errors.New("conversion: forbid data")
)

var (
	ErrRejectedInvalidData = errors.New("conversion: rejected invalid data")
)
