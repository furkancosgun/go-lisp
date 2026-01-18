package types

import (
	"fmt"
	"go-lisp/pkg/core"
	"strconv"
)

type NumberPredicate struct{}

func (f *NumberPredicate) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for number?")
	}
	_, ok := args[0].(*core.NumberValue)
	return &core.BooleanValue{Val: ok}, nil
}

type StringPredicate struct{}

func (f *StringPredicate) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for string?")
	}
	_, ok := args[0].(*core.StringValue)
	return &core.BooleanValue{Val: ok}, nil
}

type ListPredicate struct{}

func (f *ListPredicate) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for list?")
	}
	_, ok := args[0].(*core.ListValue)
	return &core.BooleanValue{Val: ok}, nil
}

type BooleanPredicate struct{}

func (f *BooleanPredicate) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for boolean?")
	}
	_, ok := args[0].(*core.BooleanValue)
	return &core.BooleanValue{Val: ok}, nil
}

type SymbolPredicate struct{}

func (f *SymbolPredicate) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for symbol?")
	}
	_, ok := args[0].(*core.SymbolValue)
	return &core.BooleanValue{Val: ok}, nil
}

// --- Phase 3 Extensions ---

type StringToNumberFunction struct{}

func (f *StringToNumberFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for string->number")
	}
	str, ok := args[0].(*core.StringValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected string for string->number")
	}

	val, err := strconv.ParseFloat(str.Val, 64)
	if err != nil {
		return nil, core.NewRuntimeError("Invalid number format: %s", str.Val)
	}

	return &core.NumberValue{Val: val}, nil
}

type NumberToStringFunction struct{}

func (f *NumberToStringFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for number->string")
	}
	num, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for number->string")
	}

	return &core.StringValue{Val: fmt.Sprintf("%g", num.Val)}, nil
}

type StringToSymbolFunction struct{}

func (f *StringToSymbolFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for string->symbol")
	}
	str, ok := args[0].(*core.StringValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected string for string->symbol")
	}
	return &core.SymbolValue{Val: str.Val}, nil
}
