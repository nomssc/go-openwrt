package run

import "errors"

var (
	ErrRejectedOperation       = errors.New("run: rejected operation")
	ErrRejectedFileContents    = errors.New("run: rejected file contents")
	ErrRejectedDuplicate       = errors.New("run: rejected duplicate")
	ErrRejectedNotExistingPath = errors.New("run: rejected not existing path")
)
