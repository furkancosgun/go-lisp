package core

import (
	"fmt"
)

// Environment holds the storage for variables and functions
type Environment struct {
	store  map[string]Value
	parent *Environment
}

// NewEnvironment creates a new environment, optionally with a parent
func NewEnvironment(parent *Environment) *Environment {
	return &Environment{
		store:  make(map[string]Value),
		parent: parent,
	}
}

// Define sets a value in the current environment
func (e *Environment) Define(name string, val Value) {
	e.store[name] = val
}

// Set updates a value in the chain of environments
func (e *Environment) Set(name string, val Value) error {
	if _, ok := e.store[name]; ok {
		e.store[name] = val
		return nil
	}

	if e.parent != nil {
		return e.parent.Set(name, val)
	}

	return fmt.Errorf("undefined variable: %s", name)
}

// Get retrieves a value from the environment chain
func (e *Environment) Get(name string) (Value, error) {
	if val, ok := e.store[name]; ok {
		return val, nil
	}

	if e.parent != nil {
		return e.parent.Get(name)
	}

	return nil, fmt.Errorf("undefined variable: %s", name)
}
