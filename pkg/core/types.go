package core

import "fmt"

// Value represents any value in the Lisp system
type Value interface {
	String() string
	Type() string
}

// Expression represents a node in the AST that can be evaluated
type Expression interface {
	Evaluate(env *Environment) (Value, error)
}

// Function represents a callable function (built-in or user-defined)
type Function interface {
	Apply(args []Value) (Value, error)
}

// NumberValue represents a numeric value
type NumberValue struct {
	Val float64
}

func (n NumberValue) String() string {
	if n.Val == float64(int64(n.Val)) {
		return fmt.Sprintf("%d", int64(n.Val))
	}
	return fmt.Sprintf("%g", n.Val)
}
func (n NumberValue) Type() string { return "number" }
func (n *NumberValue) Evaluate(env *Environment) (Value, error) {
	return n, nil
}

// StringValue represents a string value
type StringValue struct {
	Val string
}

func (s StringValue) String() string { return fmt.Sprintf("\"%s\"", s.Val) }
func (s StringValue) Type() string   { return "string" }
func (s *StringValue) Evaluate(env *Environment) (Value, error) {
	return s, nil
}

// BooleanValue represents a boolean value
type BooleanValue struct {
	Val bool
}

func (b BooleanValue) String() string {
	if b.Val {
		return "true"
	}
	return "false"
}
func (b BooleanValue) Type() string { return "boolean" }
func (b *BooleanValue) Evaluate(env *Environment) (Value, error) {
	return b, nil
}

// SymbolValue represents a symbol (as a Value, e.g. quoted)
type SymbolValue struct {
	Val string
}

func (s SymbolValue) String() string { return s.Val }
func (s SymbolValue) Type() string   { return "symbol" }
func (s *SymbolValue) Evaluate(env *Environment) (Value, error) {
	return s, nil
}

// ListValue represents a list of values
type ListValue struct {
	Elements []Value
}

func (l ListValue) String() string {
	s := "("
	for i, e := range l.Elements {
		if i > 0 {
			s += " "
		}
		s += e.String()
	}
	s += ")"
	return s
}
func (l ListValue) Type() string { return "list" }
func (l *ListValue) Evaluate(env *Environment) (Value, error) {
	return l, nil
}

// FunctionValue wraps a Function to treat it as a Value
type FunctionValue struct {
	Fn Function
}

func (f FunctionValue) String() string { return "<function>" }
func (f FunctionValue) Type() string   { return "function" }
func (f *FunctionValue) Evaluate(env *Environment) (Value, error) {
	return f, nil
}

// MacroValue represents a macro
type MacroValue struct {
	Fn Function // Reusing Function interface, but applied differently
}

func (m MacroValue) String() string { return "<macro>" }
func (m MacroValue) Type() string   { return "macro" }
func (m *MacroValue) Evaluate(env *Environment) (Value, error) {
	return m, nil
}

// VectorValue represents a fast random-access array
type VectorValue struct {
	Elements []Value
}

func (v VectorValue) String() string {
	s := "["
	for i, e := range v.Elements {
		if i > 0 {
			s += " "
		}
		s += e.String()
	}
	s += "]"
	return s
}
func (v VectorValue) Type() string { return "vector" }
func (v *VectorValue) Evaluate(env *Environment) (Value, error) {
	return v, nil
}

// MapValue represents a hash map
type MapValue struct {
	Data map[string]Value
}

func (m MapValue) String() string {
	s := "{"
	first := true
	for k, v := range m.Data {
		if !first {
			s += " "
		}
		s += fmt.Sprintf("\"%s\" %s", k, v.String())
		first = false
	}
	s += "}"
	return s
}
func (m MapValue) Type() string { return "map" }
func (m *MapValue) Evaluate(env *Environment) (Value, error) {
	return m, nil
}

// SpecialForm represents a special form that handles its own argument evaluation (e.g. if, define)
type SpecialForm interface {
	Apply(args []Expression, env *Environment) (Value, error)
}

// SpecialFormValue wraps a SpecialForm to treat it as a Value
type SpecialFormValue struct {
	Fn SpecialForm
}

func (f SpecialFormValue) String() string { return "<special-form>" }
func (f SpecialFormValue) Type() string   { return "special-form" }
func (f *SpecialFormValue) Evaluate(env *Environment) (Value, error) {
	return f, nil
}

// SymbolExpression represents a variable reference
type SymbolExpression struct {
	Name string
}

func (s *SymbolExpression) Evaluate(env *Environment) (Value, error) {
	return env.Get(s.Name)
}

// ListExpression represents a function call or special form
type ListExpression struct {
	Elements []Expression
}

func (l *ListExpression) Evaluate(env *Environment) (Value, error) {
	if len(l.Elements) == 0 {
		return &ListValue{Elements: []Value{}}, nil
	}

	// 1. Evaluate first element to get function
	first, err := l.Elements[0].Evaluate(env)
	if err != nil {
		return nil, err
	}

	// Check for SpecialForm
	if sf, ok := first.(*SpecialFormValue); ok {
		return sf.Fn.Apply(l.Elements[1:], env)
	}

	// Check for Macro
	if mac, ok := first.(*MacroValue); ok {
		// 1. Convert AST expressions to Values (quoted) for the macro function
		var args []Value
		for _, argExpr := range l.Elements[1:] {
			args = append(args, exprToValue(argExpr)) // We need exprToValue helper accessible here or duplicated
		}

		// 2. Apply macro function (expansion)
		expandedVal, err := mac.Fn.Apply(args)
		if err != nil {
			return nil, err
		}

		// 3. Convert expanded Value back to Expression (AST)
		expandedExpr := valueToExpr(expandedVal) // Need valueToExpr helper

		// 4. Evaluate the expanded AST
		return expandedExpr.Evaluate(env)
	}

	// Check if it's a function
	if fn, ok := first.(*FunctionValue); ok {
		// 2. Evaluate arguments
		var args []Value
		for _, argExpr := range l.Elements[1:] {
			argVal, err := argExpr.Evaluate(env)
			if err != nil {
				return nil, err
			}
			args = append(args, argVal)
		}
		// 3. Apply function
		return fn.Fn.Apply(args)
	}

	return nil, NewRuntimeError("First element is not a function, special form, or macro: %s", first)
}

// Helper to convert Expression to Value (Quote-like)
// NOTE: duplicated from control/ops.go basically, but needed in core for AST manipulation
func exprToValue(expr Expression) Value {
	switch e := expr.(type) {
	case *NumberValue:
		return e
	case *StringValue:
		return e
	case *BooleanValue:
		return e
	case *SymbolExpression:
		return &SymbolValue{Val: e.Name}
	case *ListExpression:
		var listVals []Value
		for _, el := range e.Elements {
			listVals = append(listVals, exprToValue(el))
		}
		return &ListValue{Elements: listVals}
	default:
		if val, ok := expr.(Value); ok {
			return val
		}
		return &StringValue{Val: fmt.Sprintf("%v", expr)}
	}
}

// Helper to convert Value back to Expression for Eval
func valueToExpr(val Value) Expression {
	switch v := val.(type) {
	case *NumberValue:
		return v
	case *StringValue:
		return v
	case *BooleanValue:
		return v
	case *SymbolValue:
		return &SymbolExpression{Name: v.Val}
	case *ListValue:
		var exprs []Expression
		for _, el := range v.Elements {
			exprs = append(exprs, valueToExpr(el))
		}
		return &ListExpression{Elements: exprs}
	case *FunctionValue:
		return v
	case *MacroValue:
		return v
	case *SpecialFormValue:
		return v
	default:
		// Fallback
		return &StringValue{Val: fmt.Sprintf("%v", v)}
	}
}
