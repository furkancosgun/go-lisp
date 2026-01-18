package control

import (
	"fmt"
	"go-lisp/pkg/core"
)

type DefineFunction struct{}

func (f *DefineFunction) Apply(args []core.Expression, env *core.Environment) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for define")
	}

	sym, ok := args[0].(*core.SymbolExpression)
	if !ok {
		return nil, core.NewRuntimeError("Expected symbol for define")
	}

	val, err := args[1].Evaluate(env)
	if err != nil {
		return nil, err
	}

	env.Define(sym.Name, val)
	return val, nil
}

type IfFunction struct{}

func (f *IfFunction) Apply(args []core.Expression, env *core.Environment) (core.Value, error) {
	if len(args) < 2 || len(args) > 3 {
		return nil, core.NewRuntimeError("Expected 2 or 3 arguments for if")
	}

	cond, err := args[0].Evaluate(env)
	if err != nil {
		return nil, err
	}

	isTrue := false
	if b, ok := cond.(*core.BooleanValue); ok {
		isTrue = b.Val
	} else {
		if b, ok := cond.(*core.BooleanValue); ok && !b.Val {
			isTrue = false
		} else {
			isTrue = true
		}
	}

	if isTrue {
		return args[1].Evaluate(env)
	}

	if len(args) == 3 {
		return args[2].Evaluate(env)
	}

	return &core.BooleanValue{Val: false}, nil
}

type QuoteFunction struct{}

func (f *QuoteFunction) Apply(args []core.Expression, env *core.Environment) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for quote")
	}
	return exprToValue(args[0]), nil
}

func exprToValue(expr core.Expression) core.Value {
	switch e := expr.(type) {
	case *core.NumberValue:
		return e
	case *core.StringValue:
		return e
	case *core.BooleanValue:
		return e
	case *core.SymbolExpression:
		return &core.SymbolValue{Val: e.Name}
	case *core.ListExpression:
		var listVals []core.Value
		for _, el := range e.Elements {
			listVals = append(listVals, exprToValue(el))
		}
		return &core.ListValue{Elements: listVals}
	default:
		if val, ok := expr.(core.Value); ok {
			return val
		}
		return &core.StringValue{Val: fmt.Sprintf("%v", expr)}
	}
}

// valueToExpr converts a core.Value back to a core.Expression.
func valueToExpr(val core.Value) core.Expression {
	switch v := val.(type) {
	case *core.NumberValue:
		return v
	case *core.StringValue:
		return v
	case *core.BooleanValue:
		return v
	case *core.SymbolValue:
		return &core.SymbolExpression{Name: v.Val}
	case *core.ListValue:
		var exprs []core.Expression
		for _, el := range v.Elements {
			exprs = append(exprs, valueToExpr(el))
		}
		return &core.ListExpression{Elements: exprs}
	case *core.FunctionValue:
		return v
	case *core.MacroValue:
		return v
	case *core.SpecialFormValue:
		return v
	default:
		return &core.StringValue{Val: fmt.Sprintf("%v", v)}
	}
}

type LambdaFunction struct{}

func (f *LambdaFunction) Apply(args []core.Expression, env *core.Environment) (core.Value, error) {
	if len(args) < 2 {
		return nil, core.NewRuntimeError("Expected at least 2 arguments for lambda")
	}

	paramsExpr, ok := args[0].(*core.ListExpression)
	if !ok {
		return nil, core.NewRuntimeError("Expected list of parameters for lambda")
	}

	var params []string
	for _, p := range paramsExpr.Elements {
		sym, ok := p.(*core.SymbolExpression)
		if !ok {
			return nil, core.NewRuntimeError("Expected symbols in parameter list")
		}
		params = append(params, sym.Name)
	}

	body := args[1:]

	return &core.FunctionValue{
		Fn: &UserDefinedFunction{
			Params:     params,
			Body:       body,
			ClosureEnv: env,
		},
	}, nil
}

type UserDefinedFunction struct {
	Params     []string
	Body       []core.Expression
	ClosureEnv *core.Environment
}

func (f *UserDefinedFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != len(f.Params) {
		return nil, core.NewRuntimeError("Expected %d arguments, got %d", len(f.Params), len(args))
	}

	newEnv := core.NewEnvironment(f.ClosureEnv)
	for i, param := range f.Params {
		newEnv.Define(param, args[i])
	}

	var result core.Value
	var err error
	for _, expr := range f.Body {
		result, err = expr.Evaluate(newEnv)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

type BeginFunction struct{}

func (f *BeginFunction) Apply(args []core.Expression, env *core.Environment) (core.Value, error) {
	if len(args) == 0 {
		return &core.BooleanValue{Val: false}, nil
	}
	var result core.Value
	var err error
	for _, expr := range args {
		result, err = expr.Evaluate(env)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

type SetFunction struct{}

func (f *SetFunction) Apply(args []core.Expression, env *core.Environment) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for set!")
	}

	sym, ok := args[0].(*core.SymbolExpression)
	if !ok {
		return nil, core.NewRuntimeError("Expected symbol for set!")
	}

	val, err := args[1].Evaluate(env)
	if err != nil {
		return nil, err
	}

	err = env.Set(sym.Name, val)
	if err != nil {
		return nil, err
	}

	return val, nil
}

// --- Phase 3 Extensions ---

type CondFunction struct{}

func (f *CondFunction) Apply(args []core.Expression, env *core.Environment) (core.Value, error) {
	for _, arg := range args {
		clause, ok := arg.(*core.ListExpression)
		if !ok || len(clause.Elements) < 1 {
			return nil, core.NewRuntimeError("Invalid clause in cond")
		}

		// Check condition
		var isTrue bool

		// Handle "else" keyword
		if sym, ok := clause.Elements[0].(*core.SymbolExpression); ok && sym.Name == "else" {
			isTrue = true
		} else {
			condVal, err := clause.Elements[0].Evaluate(env)
			if err != nil {
				return nil, err
			}

			// Truthiness check
			if b, ok := condVal.(*core.BooleanValue); ok && !b.Val {
				isTrue = false
			} else {
				isTrue = true
			}
		}

		if isTrue {
			if len(clause.Elements) == 1 {
				return clause.Elements[0].Evaluate(env)
			}

			var result core.Value
			var err error
			for _, expr := range clause.Elements[1:] {
				result, err = expr.Evaluate(env)
				if err != nil {
					return nil, err
				}
			}
			return result, nil
		}
	}

	return &core.BooleanValue{Val: false}, nil
}

type LetFunction struct{}

func (f *LetFunction) Apply(args []core.Expression, env *core.Environment) (core.Value, error) {
	if len(args) < 2 {
		return nil, core.NewRuntimeError("Expected bindings and body for let")
	}

	bindingsExpr, ok := args[0].(*core.ListExpression)
	if !ok {
		return nil, core.NewRuntimeError("Expected list of bindings for let")
	}

	newEnv := core.NewEnvironment(env)

	for _, bindExpr := range bindingsExpr.Elements {
		bindList, ok := bindExpr.(*core.ListExpression)
		if !ok || len(bindList.Elements) != 2 {
			return nil, core.NewRuntimeError("Invalid binding format in let")
		}

		sym, ok := bindList.Elements[0].(*core.SymbolExpression)
		if !ok {
			return nil, core.NewRuntimeError("Expected symbol in let binding")
		}

		val, err := bindList.Elements[1].Evaluate(env)
		if err != nil {
			return nil, err
		}

		newEnv.Define(sym.Name, val)
	}

	// Execute body in new environment
	var result core.Value
	var err error
	for _, expr := range args[1:] {
		result, err = expr.Evaluate(newEnv)
		if err != nil {
			return nil, err
		}
	}

	return result, nil
}

type EvalFunction struct{}

func (f *EvalFunction) Apply(args []core.Expression, env *core.Environment) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for eval")
	}

	// 1. Evaluate argument to get the code (Value)
	val, err := args[0].Evaluate(env)
	if err != nil {
		return nil, err
	}

	// 2. Convert Value back to Expression (AST)
	expr := valueToExpr(val)

	// 3. Evaluate the AST in the current environment
	return expr.Evaluate(env)
}

type ApplyFunction struct{}

func (f *ApplyFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) < 2 {
		return nil, core.NewRuntimeError("Expected at least 2 arguments for apply (func, list)")
	}

	var fn core.Function
	if fVal, okVal := args[0].(core.Function); okVal {
		fn = fVal
	} else if fVal, okVal := args[0].(*core.FunctionValue); okVal {
		fn = fVal.Fn
	} else {
		return nil, core.NewRuntimeError("Expected function as first argument for apply, got %T: %v", args[0], args[0])
	}

	// Last argument must be a list
	lastArg := args[len(args)-1]
	listArg, ok := lastArg.(*core.ListValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected list as last argument for apply")
	}

	// Combine logical args: args[1...n-1] + listElements
	var applyArgs []core.Value
	applyArgs = append(applyArgs, args[1:len(args)-1]...)
	applyArgs = append(applyArgs, listArg.Elements...)

	return fn.Apply(applyArgs)
}

// --- Phase 4 Extensions ---

type DefMacroFunction struct{}

func (f *DefMacroFunction) Apply(args []core.Expression, env *core.Environment) (core.Value, error) {
	if len(args) < 3 {
		return nil, core.NewRuntimeError("Expected at least 3 arguments for defmacro (name params body...)")
	}

	sym, ok := args[0].(*core.SymbolExpression)
	if !ok {
		return nil, core.NewRuntimeError("Expected symbol for macro name")
	}

	paramsExpr, ok := args[1].(*core.ListExpression)
	if !ok {
		return nil, core.NewRuntimeError("Expected list of parameters for macro")
	}

	var params []string
	for _, p := range paramsExpr.Elements {
		psym, ok := p.(*core.SymbolExpression)
		if !ok {
			return nil, core.NewRuntimeError("Expected symbols in macro parameter list")
		}
		params = append(params, psym.Name)
	}

	body := args[2:]

	macroVal := &core.MacroValue{
		Fn: &UserDefinedFunction{
			Params:     params,
			Body:       body,
			ClosureEnv: env,
		},
	}

	env.Define(sym.Name, macroVal)
	return &core.SymbolValue{Val: sym.Name}, nil
}

type TryFunction struct{}

func (f *TryFunction) Apply(args []core.Expression, env *core.Environment) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for try (try-expr catch-expr)")
	}

	// Try to evaluate the first argument
	res, err := args[0].Evaluate(env)
	if err == nil {
		return res, nil
	}

	catchExpr, ok := args[1].(*core.ListExpression)
	if !ok || len(catchExpr.Elements) < 3 {
		return nil, core.NewRuntimeError("Invalid catch block syntax")
	}

	catchSym, ok := catchExpr.Elements[0].(*core.SymbolExpression)
	if !ok || catchSym.Name != "catch" {
		return nil, core.NewRuntimeError("Expected 'catch' in try block")
	}

	errVarList, ok := catchExpr.Elements[1].(*core.ListExpression)
	if !ok || len(errVarList.Elements) != 1 {
		return nil, core.NewRuntimeError("Expected error variable list in catch")
	}
	errVarSym, ok := errVarList.Elements[0].(*core.SymbolExpression)
	if !ok {
		return nil, core.NewRuntimeError("Expected error variable symbol")
	}

	// Bind error to variable in a new environment
	catchEnv := core.NewEnvironment(env)
	catchEnv.Define(errVarSym.Name, &core.StringValue{Val: err.Error()})

	var catchResult core.Value
	var catchErr error
	for _, expr := range catchExpr.Elements[2:] {
		catchResult, catchErr = expr.Evaluate(catchEnv)
		if catchErr != nil {
			return nil, catchErr
		}
	}

	return catchResult, nil
}

type WhileFunction struct{}

func (f *WhileFunction) Apply(args []core.Expression, env *core.Environment) (core.Value, error) {
	if len(args) < 2 {
		return nil, core.NewRuntimeError("Expected condition and body for while")
	}

	cond := args[0]
	body := args[1:]

	var lastResult core.Value = &core.BooleanValue{Val: false} // default if loop never runs

	for {
		// Eval condition
		condVal, err := cond.Evaluate(env)
		if err != nil {
			return nil, err
		}

		// Break if false
		if b, ok := condVal.(*core.BooleanValue); ok && !b.Val {
			break
		}

		// Eval body
		for _, expr := range body {
			lastResult, err = expr.Evaluate(env)
			if err != nil {
				return nil, err
			}
		}
	}
	return lastResult, nil
}

type ForEachFunction struct{}

func (f *ForEachFunction) Apply(args []core.Expression, env *core.Environment) (core.Value, error) {
	if len(args) < 3 {
		return nil, core.NewRuntimeError("Expected variable, list, and body for for-each")
	}

	// args[0] -> variable symbol
	varSym, ok := args[0].(*core.SymbolExpression)
	if !ok {
		return nil, core.NewRuntimeError("Expected symbol for variable in for-each")
	}

	// args[1] -> list
	listVal, err := args[1].Evaluate(env)
	if err != nil {
		return nil, err
	}
	list, ok := listVal.(*core.ListValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected list for for-each")
	}

	// args[2...] -> body
	body := args[2:]

	var lastResult core.Value = &core.BooleanValue{Val: false}

	for _, el := range list.Elements {
		iterEnv := core.NewEnvironment(env)
		iterEnv.Define(varSym.Name, el)

		for _, expr := range body {
			lastResult, err = expr.Evaluate(iterEnv)
			if err != nil {
				return nil, err
			}
		}
	}
	return lastResult, nil
}

type DoTimesFunction struct{}

func (f *DoTimesFunction) Apply(args []core.Expression, env *core.Environment) (core.Value, error) {
	if len(args) < 2 {
		return nil, core.NewRuntimeError("Expected (var count) and body for do-times")
	}

	declList, ok := args[0].(*core.ListExpression)
	if !ok || len(declList.Elements) != 2 {
		return nil, core.NewRuntimeError("Expected (var count) list for do-times")
	}

	varSym, ok := declList.Elements[0].(*core.SymbolExpression)
	if !ok {
		return nil, core.NewRuntimeError("Expected variable symbol in do-times")
	}

	countVal, err := declList.Elements[1].Evaluate(env)
	if err != nil {
		return nil, err
	}
	countNum, ok := countVal.(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for count in do-times")
	}

	count := int(countNum.Val)
	body := args[1:]
	var lastResult core.Value = &core.BooleanValue{Val: false}

	for i := 0; i < count; i++ {
		iterEnv := core.NewEnvironment(env)
		iterEnv.Define(varSym.Name, &core.NumberValue{Val: float64(i)})

		for _, expr := range body {
			lastResult, err = expr.Evaluate(iterEnv)
			if err != nil {
				return nil, err
			}
		}
	}
	return lastResult, nil
}
