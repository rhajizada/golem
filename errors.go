package golem

import "fmt"

// ValidationError reports invalid user input before command execution.
type ValidationError struct {
	Field   string
	Message string
}

// Error implements the error interface.
func (e ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Message)
}

// ParseError reports that a command response could not be parsed.
type ParseError struct {
	Command string
	Raw     string
	Message string
}

// Error implements the error interface.
func (e ParseError) Error() string {
	return fmt.Sprintf("parse %q response: %s", e.Command, e.Message)
}

// CommandError reports that the server rejected an otherwise well-formed command.
type CommandError struct {
	Command string
	Raw     string
	Message string
}

// Error implements the error interface.
func (e CommandError) Error() string {
	return fmt.Sprintf("command %q failed: %s", e.Command, e.Message)
}
