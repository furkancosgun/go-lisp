package core

import "fmt"

// RuntimeError represents an error during evaluation
type RuntimeError struct {
	Message string
}

func (e *RuntimeError) Error() string {
	return fmt.Sprintf("Runtime Error: %s", e.Message)
}

// NewRuntimeError creates a new RuntimeError
func NewRuntimeError(format string, args ...interface{}) error {
	return &RuntimeError{
		Message: fmt.Sprintf(format, args...),
	}
}

// SyntaxError represents an error during parsing
type SyntaxError struct {
	Message string
	Line    int
	Col     int
}

// NewSyntaxError creates a new SyntaxError
func NewSyntaxError(message string, line, col int) error {
	return &SyntaxError{
		Message: message,
		Line:    line,
		Col:     col,
	}
}

func (e *SyntaxError) Error() string {
	return fmt.Sprintf("Syntax Error at %d:%d: %s", e.Line, e.Col, e.Message)
}
