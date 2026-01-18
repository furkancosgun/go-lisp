package arithmetic

import (
	"go-lisp/pkg/core"
	"math"
	"math/rand"
	"time"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

type AddFunction struct{}

func (f *AddFunction) Apply(args []core.Value) (core.Value, error) {
	sum := 0.0
	for _, arg := range args {
		num, ok := arg.(*core.NumberValue)
		if !ok {
			return nil, core.NewRuntimeError("Expected number for addition, got %s", arg.Type())
		}
		sum += num.Val
	}
	return &core.NumberValue{Val: sum}, nil
}

type SubtractFunction struct{}

func (f *SubtractFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) == 0 {
		return nil, core.NewRuntimeError("Expected at least 1 argument for subtraction")
	}

	first, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for subtraction")
	}

	if len(args) == 1 {
		return &core.NumberValue{Val: -first.Val}, nil
	}

	result := first.Val
	for _, arg := range args[1:] {
		num, ok := arg.(*core.NumberValue)
		if !ok {
			return nil, core.NewRuntimeError("Expected number for subtraction")
		}
		result -= num.Val
	}
	return &core.NumberValue{Val: result}, nil
}

type MultiplyFunction struct{}

func (f *MultiplyFunction) Apply(args []core.Value) (core.Value, error) {
	product := 1.0
	for _, arg := range args {
		num, ok := arg.(*core.NumberValue)
		if !ok {
			return nil, core.NewRuntimeError("Expected number for multiplication")
		}
		product *= num.Val
	}
	return &core.NumberValue{Val: product}, nil
}

type DivideFunction struct{}

func (f *DivideFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) == 0 {
		return nil, core.NewRuntimeError("Expected at least 1 argument for division")
	}

	first, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for division")
	}

	if len(args) == 1 {
		if first.Val == 0 {
			return nil, core.NewRuntimeError("Division by zero")
		}
		return &core.NumberValue{Val: 1.0 / first.Val}, nil
	}

	result := first.Val
	for _, arg := range args[1:] {
		num, ok := arg.(*core.NumberValue)
		if !ok {
			return nil, core.NewRuntimeError("Expected number for division")
		}
		if num.Val == 0 {
			return nil, core.NewRuntimeError("Division by zero")
		}
		result /= num.Val
	}
	return &core.NumberValue{Val: result}, nil
}

type EqualFunction struct{}

func valuesEqual(a, b core.Value) bool {
	if a.Type() != b.Type() {
		return false
	}
	switch vA := a.(type) {
	case *core.NumberValue:
		return vA.Val == b.(*core.NumberValue).Val
	case *core.StringValue:
		return vA.Val == b.(*core.StringValue).Val
	case *core.BooleanValue:
		return vA.Val == b.(*core.BooleanValue).Val
	case *core.SymbolValue:
		return vA.Val == b.(*core.SymbolValue).Val
	case *core.ListValue:
		vB := b.(*core.ListValue)
		if len(vA.Elements) != len(vB.Elements) {
			return false
		}
		for i, el := range vA.Elements {
			if !valuesEqual(el, vB.Elements[i]) {
				return false
			}
		}
		return true
	default:
		return false // Functions, etc.
	}
}

func (f *EqualFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) < 2 {
		return nil, core.NewRuntimeError("Expected at least 2 arguments for equality check")
	}
	first := args[0]

	for _, arg := range args[1:] {
		if !valuesEqual(first, arg) {
			return &core.BooleanValue{Val: false}, nil
		}
	}

	return &core.BooleanValue{Val: true}, nil
}

type GreaterThanFunction struct{}

func (f *GreaterThanFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) < 2 {
		return nil, core.NewRuntimeError("Expected at least 2 arguments for >")
	}

	prev, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for >")
	}

	for _, arg := range args[1:] {
		curr, ok := arg.(*core.NumberValue)
		if !ok {
			return nil, core.NewRuntimeError("Expected number for >")
		}
		if !(prev.Val > curr.Val) {
			return &core.BooleanValue{Val: false}, nil
		}
		prev = curr
	}
	return &core.BooleanValue{Val: true}, nil
}

type LessThanFunction struct{}

func (f *LessThanFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) < 2 {
		return nil, core.NewRuntimeError("Expected at least 2 arguments for <")
	}

	prev, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for <")
	}

	for _, arg := range args[1:] {
		curr, ok := arg.(*core.NumberValue)
		if !ok {
			return nil, core.NewRuntimeError("Expected number for <")
		}
		if !(prev.Val < curr.Val) {
			return &core.BooleanValue{Val: false}, nil
		}
		prev = curr
	}
	return &core.BooleanValue{Val: true}, nil
}

// --- New Math Functions ---

type ModuloFunction struct{}

func (f *ModuloFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for mod")
	}
	a, ok1 := args[0].(*core.NumberValue)
	b, ok2 := args[1].(*core.NumberValue)
	if !ok1 || !ok2 {
		return nil, core.NewRuntimeError("Expected numbers for mod")
	}
	return &core.NumberValue{Val: math.Mod(a.Val, b.Val)}, nil
}

type PowerFunction struct{}

func (f *PowerFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for pow")
	}
	a, ok1 := args[0].(*core.NumberValue)
	b, ok2 := args[1].(*core.NumberValue)
	if !ok1 || !ok2 {
		return nil, core.NewRuntimeError("Expected numbers for pow")
	}
	return &core.NumberValue{Val: math.Pow(a.Val, b.Val)}, nil
}

type AbsFunction struct{}

func (f *AbsFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for abs")
	}
	a, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for abs")
	}
	return &core.NumberValue{Val: math.Abs(a.Val)}, nil
}

type SqrtFunction struct{}

func (f *SqrtFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for sqrt")
	}
	a, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for sqrt")
	}
	if a.Val < 0 {
		return nil, core.NewRuntimeError("Cannot calculate sqrt of negative number")
	}
	return &core.NumberValue{Val: math.Sqrt(a.Val)}, nil
}

type MinFunction struct{}

func (f *MinFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) == 0 {
		return nil, core.NewRuntimeError("Expected at least 1 argument for min")
	}

	minVal := math.Inf(1)
	for _, arg := range args {
		num, ok := arg.(*core.NumberValue)
		if !ok {
			return nil, core.NewRuntimeError("Expected number for min")
		}
		if num.Val < minVal {
			minVal = num.Val
		}
	}
	return &core.NumberValue{Val: minVal}, nil
}

type MaxFunction struct{}

func (f *MaxFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) == 0 {
		return nil, core.NewRuntimeError("Expected at least 1 argument for max")
	}

	maxVal := math.Inf(-1)
	for _, arg := range args {
		num, ok := arg.(*core.NumberValue)
		if !ok {
			return nil, core.NewRuntimeError("Expected number for max")
		}
		if num.Val > maxVal {
			maxVal = num.Val
		}
	}
	return &core.NumberValue{Val: maxVal}, nil
}

// --- Extended Math Functions (Phase 5) ---

// Exponential & Logarithmic

type ExpFunction struct{}

func (f *ExpFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for exp")
	}
	a, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for exp")
	}
	return &core.NumberValue{Val: math.Exp(a.Val)}, nil
}

type LnFunction struct{}

func (f *LnFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for ln")
	}
	a, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for ln")
	}
	return &core.NumberValue{Val: math.Log(a.Val)}, nil
}

type Log10Function struct{}

func (f *Log10Function) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for log10")
	}
	a, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for log10")
	}
	return &core.NumberValue{Val: math.Log10(a.Val)}, nil
}

type Log2Function struct{}

func (f *Log2Function) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for log2")
	}
	a, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for log2")
	}
	return &core.NumberValue{Val: math.Log2(a.Val)}, nil
}

// Trigonometric

type SinFunction struct{}

func (f *SinFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for sin")
	}
	a, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for sin")
	}
	return &core.NumberValue{Val: math.Sin(a.Val)}, nil
}

type CosFunction struct{}

func (f *CosFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for cos")
	}
	a, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for cos")
	}
	return &core.NumberValue{Val: math.Cos(a.Val)}, nil
}

type TanFunction struct{}

func (f *TanFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for tan")
	}
	a, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for tan")
	}
	return &core.NumberValue{Val: math.Tan(a.Val)}, nil
}

type AsinFunction struct{}

func (f *AsinFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for asin")
	}
	a, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for asin")
	}
	return &core.NumberValue{Val: math.Asin(a.Val)}, nil
}

type AcosFunction struct{}

func (f *AcosFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for acos")
	}
	a, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for acos")
	}
	return &core.NumberValue{Val: math.Acos(a.Val)}, nil
}

type AtanFunction struct{}

func (f *AtanFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for atan")
	}
	a, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for atan")
	}
	return &core.NumberValue{Val: math.Atan(a.Val)}, nil
}

// Rounding

type CeilFunction struct{}

func (f *CeilFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for ceil")
	}
	a, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for ceil")
	}
	return &core.NumberValue{Val: math.Ceil(a.Val)}, nil
}

type FloorFunction struct{}

func (f *FloorFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for floor")
	}
	a, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for floor")
	}
	return &core.NumberValue{Val: math.Floor(a.Val)}, nil
}

type RoundFunction struct{}

func (f *RoundFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for round")
	}
	a, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for round")
	}
	return &core.NumberValue{Val: math.Round(a.Val)}, nil
}

// Random

type RandomFunction struct{}

func (f *RandomFunction) Apply(args []core.Value) (core.Value, error) {
	// 0 args -> float [0.0, 1.0)
	// 1 arg (int) -> int [0, n)
	if len(args) == 0 {
		return &core.NumberValue{Val: rand.Float64()}, nil
	}

	if len(args) == 1 {
		limit, ok := args[0].(*core.NumberValue)
		if !ok {
			return nil, core.NewRuntimeError("Expected number for random limit")
		}
		if limit.Val <= 0 {
			return nil, core.NewRuntimeError("Random limit must be > 0")
		}
		// Ensure integer
		return &core.NumberValue{Val: float64(rand.Intn(int(limit.Val)))}, nil
	}

	return nil, core.NewRuntimeError("Expected 0 or 1 arguments for random")
}
