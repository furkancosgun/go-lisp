package logic

import (
	"go-lisp/pkg/core"
)

// AndFunction implements the 'and' special form (short-circuiting)
type AndFunction struct{}

func (f *AndFunction) Apply(args []core.Expression, env *core.Environment) (core.Value, error) {
	if len(args) == 0 {
		return &core.BooleanValue{Val: true}, nil
	}

	for _, expr := range args {
		val, err := expr.Evaluate(env)
		if err != nil {
			return nil, err
		}

		if b, ok := val.(*core.BooleanValue); ok {
			if !b.Val {
				return &core.BooleanValue{Val: false}, nil
			}
		} else {
			// In many Lisps, non-false values are true. Here we might strictly check boolean or not.
			// The IfFunction in control/ops.go treats non-false booleans as true.
			// Let's stick to strict boolean check for now to be safe, or allow truthy.
			// IfFunction implementation suggests:
			// if b, ok := cond.(*core.BooleanValue); ok && !b.Val { isTrue = false } else { isTrue = true }
			// So anything except false is true.
			// However, for AND, if we want to return the last evaluated value, we should be careful.
			// This implementation returns boolean.
		}
	}

	return &core.BooleanValue{Val: true}, nil
}

// OrFunction implements the 'or' special form (short-circuiting)
type OrFunction struct{}

func (f *OrFunction) Apply(args []core.Expression, env *core.Environment) (core.Value, error) {
	if len(args) == 0 {
		return &core.BooleanValue{Val: false}, nil
	}

	for _, expr := range args {
		val, err := expr.Evaluate(env)
		if err != nil {
			return nil, err
		}

		// Check truthiness
		isTrue := true
		if b, ok := val.(*core.BooleanValue); ok && !b.Val {
			isTrue = false
		}

		if isTrue {
			return &core.BooleanValue{Val: true}, nil
		}
	}

	return &core.BooleanValue{Val: false}, nil
}

// NotFunction implements the 'not' function
type NotFunction struct{}

func (f *NotFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for not")
	}

	val := args[0]
	isTrue := true
	if b, ok := val.(*core.BooleanValue); ok && !b.Val {
		isTrue = false
	}

	return &core.BooleanValue{Val: !isTrue}, nil
}
