package conversion

import "errors"

var (
	ErrConversionForbidData = errors.New("conversion: forbid data")
)

var (
	ErrConversionRejectedInvalidData = errors.New("conversion: rejected invalid data")
)
