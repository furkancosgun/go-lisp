package lists

import (
	"go-lisp/pkg/core"
)

type CarFunction struct{}

func (f *CarFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for car")
	}

	list, ok := args[0].(*core.ListValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected list for car")
	}

	if len(list.Elements) == 0 {
		return nil, core.NewRuntimeError("car called on empty list")
	}

	return list.Elements[0], nil
}

type CdrFunction struct{}

func (f *CdrFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for cdr")
	}

	list, ok := args[0].(*core.ListValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected list for cdr")
	}

	if len(list.Elements) == 0 {
		return nil, core.NewRuntimeError("cdr called on empty list")
	}

	return &core.ListValue{Elements: list.Elements[1:]}, nil
}

type ConsFunction struct{}

func (f *ConsFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for cons")
	}

	val := args[0]
	list, ok := args[1].(*core.ListValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected list as second argument for cons")
	}

	newElements := append([]core.Value{val}, list.Elements...)
	return &core.ListValue{Elements: newElements}, nil
}

type ListFunction struct{}

func (f *ListFunction) Apply(args []core.Value) (core.Value, error) {
	return &core.ListValue{Elements: args}, nil
}

// --- New Functional Programming Utils ---

type MapFunction struct{}

func (f *MapFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for map (func, list)")
	}

	fn, ok := args[0].(core.Function)
	// Some functions are wrapped in FunctionValue
	if !ok {
		if fVal, okVal := args[0].(*core.FunctionValue); okVal {
			fn = fVal.Fn
		} else {
			return nil, core.NewRuntimeError("Expected function as first argument for map")
		}
	}

	list, ok := args[1].(*core.ListValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected list as second argument for map")
	}

	var newElements []core.Value
	for _, el := range list.Elements {
		res, err := fn.Apply([]core.Value{el})
		if err != nil {
			return nil, err
		}
		newElements = append(newElements, res)
	}

	return &core.ListValue{Elements: newElements}, nil
}

type FilterFunction struct{}

func (f *FilterFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for filter (func, list)")
	}

	fn, ok := args[0].(core.Function)
	if !ok {
		if fVal, okVal := args[0].(*core.FunctionValue); okVal {
			fn = fVal.Fn
		} else {
			return nil, core.NewRuntimeError("Expected function as first argument for filter")
		}
	}

	list, ok := args[1].(*core.ListValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected list as second argument for filter")
	}

	var newElements []core.Value
	for _, el := range list.Elements {
		res, err := fn.Apply([]core.Value{el})
		if err != nil {
			return nil, err
		}

		isTrue := false
		if b, ok := res.(*core.BooleanValue); ok {
			isTrue = b.Val
		} else {
			// In our lisp, non-boolean values might be truthy, but let's stick to true explicit logic for now
			// or treat non-false as true.
			// Let's assume strict boolean for predicate for clarity, or lax.
			// Let's do lax: anything not false is true (except nil/error which we don't have as values exactly)
			isTrue = true
		}
		// RE-CHECK: Logic ops treat false as false.
		if b, ok := res.(*core.BooleanValue); ok && !b.Val {
			isTrue = false
		}

		if isTrue {
			newElements = append(newElements, el)
		}
	}

	return &core.ListValue{Elements: newElements}, nil
}

type ReduceFunction struct{}

func (f *ReduceFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 3 {
		return nil, core.NewRuntimeError("Expected 3 arguments for reduce (func, initial, list)")
	}

	fn, ok := args[0].(core.Function)
	if !ok {
		if fVal, okVal := args[0].(*core.FunctionValue); okVal {
			fn = fVal.Fn
		} else {
			return nil, core.NewRuntimeError("Expected function as first argument for reduce")
		}
	}

	accumulator := args[1]

	list, ok := args[2].(*core.ListValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected list as third argument for reduce")
	}

	var err error
	for _, el := range list.Elements {
		accumulator, err = fn.Apply([]core.Value{accumulator, el})
		if err != nil {
			return nil, err
		}
	}

	return accumulator, nil
}

type AppendFunction struct{}

func (f *AppendFunction) Apply(args []core.Value) (core.Value, error) {
	var newElements []core.Value

	for _, arg := range args {
		if list, ok := arg.(*core.ListValue); ok {
			newElements = append(newElements, list.Elements...)
		} else {
			newElements = append(newElements, arg)
		}
	}

	return &core.ListValue{Elements: newElements}, nil
}

type ReverseFunction struct{}

func (f *ReverseFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for reverse")
	}

	list, ok := args[0].(*core.ListValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected list for reverse")
	}

	length := len(list.Elements)
	newElements := make([]core.Value, length)
	for i, el := range list.Elements {
		newElements[length-1-i] = el
	}

	return &core.ListValue{Elements: newElements}, nil
}

// --- Phase 3 Extensions ---

type IsNullFunction struct{}

func (f *IsNullFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for null?")
	}

	list, ok := args[0].(*core.ListValue)
	// Some lisps treat nil as null list, here we check for empty list
	if ok && len(list.Elements) == 0 {
		return &core.BooleanValue{Val: true}, nil
	}

	return &core.BooleanValue{Val: false}, nil
}

type LengthFunction struct{}

func (f *LengthFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for length")
	}

	list, ok := args[0].(*core.ListValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected list for length")
	}

	return &core.NumberValue{Val: float64(len(list.Elements))}, nil
}

type CadrFunction struct{}

func (f *CadrFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for cadr")
	}

	list, ok := args[0].(*core.ListValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected list for cadr")
	}

	if len(list.Elements) < 2 {
		return nil, core.NewRuntimeError("List too short for cadr")
	}

	return list.Elements[1], nil
}
