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

var (
	// ErrNoCommand reports a command that is empty or whitespace only.
	ErrNoCommand = errors.New("no command")
)
