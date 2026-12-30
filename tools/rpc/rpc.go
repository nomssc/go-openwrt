//   _______  ____
//  / __/ _ \/ __/
// /_/ / .__/\__/
//    /_/

// Package rpc runs external commands locally or over SSH and returns their
// trimmed standard output.
//
// Two transports implement the same contract:
//   - [Default] runs commands on the local machine.
//   - [SSH] runs commands over a persistent connection opened by [NewSSH].
package rpc

import "errors"

const module = "go-rpc"

var (
	// ErrArgumentsMalformed is reported when a command is empty or whitespace
	// only.
	ErrArgumentsMalformed = errors.New("arguments are malformed")
	// ErrUtilityNotInstalled is reported when the requested utility is not available.
	ErrUtilityNotInstalled = errors.New("utility is not installed")
)
