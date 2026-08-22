package cli

import "fmt"

// InvalidArgsError is returned when a subcommand receives the wrong
// number or kind of arguments. It is printed verbatim on stderr and the
// process exits non-zero.
type InvalidArgsError struct {
	Message string
}

func (e *InvalidArgsError) Error() string {
	return e.Message
}

// InvalidArgs builds an InvalidArgsError. The message should describe
// the expected usage so the user can repair the command line.
func InvalidArgs(format string, args ...interface{}) error {
	return &InvalidArgsError{Message: fmt.Sprintf(format, args...)}
}

// UsageError is a marker for errors that should be followed by the
// top-level usage text on stderr.
type UsageError struct {
	Message string
}

func (e *UsageError) Error() string {
	return e.Message
}

// Usage builds a UsageError.
func Usage(format string, args ...interface{}) error {
	return &UsageError{Message: fmt.Sprintf(format, args...)}
}
