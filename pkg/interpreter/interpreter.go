package interpreter

import (
	"go-lisp/pkg/builtins"
	"go-lisp/pkg/core"
	"go-lisp/pkg/parser"
)

// Interpreter represents the Lisp interpreter
type Interpreter struct {
	GlobalEnv *core.Environment
}

// NewInterpreter creates a new interpreter with initialized environment
func NewInterpreter() *Interpreter {
	env := core.NewEnvironment(nil)
	builtins.RegisterBuiltins(env)
	return &Interpreter{GlobalEnv: env}
}

// Evaluate evaluates a string of Lisp code
func (i *Interpreter) Evaluate(input string) (core.Value, error) {
	l := parser.NewLexer(input)
	p := parser.NewParser(l)

	// Determine if we are in single expression mode (REPL-like) or file mode
	// But Parser.Parse returns []Expression, which is general.
	// For "evaluate string", we probably want to evaluate all expressions and return the last result?
	// Or return a list of results?
	// The Python implementation returned the last result for `run_file` logic loop, or printed all results.
	// Let's return the last result for simplicity in single-call Evaluate,
	// but REPL might need specific handling.

	exprs, err := p.Parse()
	if err != nil {
		return nil, err
	}

	if len(exprs) == 0 {
		return nil, nil // No code
	}

	var result core.Value
	for _, expr := range exprs {
		result, err = expr.Evaluate(i.GlobalEnv)
		if err != nil {
			return nil, err
		}
	}

	return result, nil
}

// Repl starts the Read-Eval-Print Loop
// Note: We'll implement the loop in main.go, this helper might not be needed strictly
// but useful to expose "Parse and Evaluate Single" logic.
func (i *Interpreter) ReplEvaluate(input string) (core.Value, error) {
	// REPL often handles one expression at a time.
	return i.Evaluate(input)
}
