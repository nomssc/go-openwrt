package run

import "errors"

var (
	ErrRunRejectedOperation       = errors.New("run: rejected operation")
	ErrRunRejectedFileContents    = errors.New("run: rejected file contents")
	ErrRunRejectedDuplicate       = errors.New("run: rejected duplicate")
	ErrRunRejectedNotExistingPath = errors.New("run: rejected not existing path")
)
