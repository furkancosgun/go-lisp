package builtins

import (
	"go-lisp/pkg/builtins/arithmetic"
	"go-lisp/pkg/builtins/control"
	"go-lisp/pkg/builtins/data"
	"go-lisp/pkg/builtins/io"
	"go-lisp/pkg/builtins/lists"
	"go-lisp/pkg/builtins/logic"
	"go-lisp/pkg/builtins/network"
	"go-lisp/pkg/builtins/strlib"
	"go-lisp/pkg/builtins/system"
	"go-lisp/pkg/builtins/types"
	"go-lisp/pkg/core"
	"math"
)

func RegisterBuiltins(env *core.Environment) {
	// Arithmetic & Math
	env.Define("+", &core.FunctionValue{Fn: &arithmetic.AddFunction{}})
	env.Define("-", &core.FunctionValue{Fn: &arithmetic.SubtractFunction{}})
	env.Define("*", &core.FunctionValue{Fn: &arithmetic.MultiplyFunction{}})
	env.Define("/", &core.FunctionValue{Fn: &arithmetic.DivideFunction{}})
	env.Define("mod", &core.FunctionValue{Fn: &arithmetic.ModuloFunction{}})
	env.Define("pow", &core.FunctionValue{Fn: &arithmetic.PowerFunction{}})
	env.Define("abs", &core.FunctionValue{Fn: &arithmetic.AbsFunction{}})
	env.Define("sqrt", &core.FunctionValue{Fn: &arithmetic.SqrtFunction{}})

	// Exponential & Logarithmic
	env.Define("exp", &core.FunctionValue{Fn: &arithmetic.ExpFunction{}})
	env.Define("ln", &core.FunctionValue{Fn: &arithmetic.LnFunction{}})
	env.Define("log10", &core.FunctionValue{Fn: &arithmetic.Log10Function{}})
	env.Define("log2", &core.FunctionValue{Fn: &arithmetic.Log2Function{}})

	// Trigonometric
	env.Define("sin", &core.FunctionValue{Fn: &arithmetic.SinFunction{}})
	env.Define("cos", &core.FunctionValue{Fn: &arithmetic.CosFunction{}})
	env.Define("tan", &core.FunctionValue{Fn: &arithmetic.TanFunction{}})
	env.Define("asin", &core.FunctionValue{Fn: &arithmetic.AsinFunction{}})
	env.Define("acos", &core.FunctionValue{Fn: &arithmetic.AcosFunction{}})
	env.Define("atan", &core.FunctionValue{Fn: &arithmetic.AtanFunction{}})

	// Other Math
	env.Define("ceil", &core.FunctionValue{Fn: &arithmetic.CeilFunction{}})
	env.Define("floor", &core.FunctionValue{Fn: &arithmetic.FloorFunction{}})
	env.Define("round", &core.FunctionValue{Fn: &arithmetic.RoundFunction{}})
	env.Define("random", &core.FunctionValue{Fn: &arithmetic.RandomFunction{}})

	// Helpers
	env.Define("min", &core.FunctionValue{Fn: &arithmetic.MinFunction{}})
	env.Define("max", &core.FunctionValue{Fn: &arithmetic.MaxFunction{}})

	// Comparison
	env.Define("=", &core.FunctionValue{Fn: &arithmetic.EqualFunction{}})
	env.Define(">", &core.FunctionValue{Fn: &arithmetic.GreaterThanFunction{}})
	env.Define("<", &core.FunctionValue{Fn: &arithmetic.LessThanFunction{}})

	// Logic
	env.Define("and", &core.SpecialFormValue{Fn: &logic.AndFunction{}})
	env.Define("or", &core.SpecialFormValue{Fn: &logic.OrFunction{}})
	env.Define("not", &core.FunctionValue{Fn: &logic.NotFunction{}})

	// List
	env.Define("car", &core.FunctionValue{Fn: &lists.CarFunction{}})
	env.Define("cdr", &core.FunctionValue{Fn: &lists.CdrFunction{}})
	env.Define("cons", &core.FunctionValue{Fn: &lists.ConsFunction{}})
	env.Define("list", &core.FunctionValue{Fn: &lists.ListFunction{}})
	// Functional Programming
	env.Define("map", &core.FunctionValue{Fn: &lists.MapFunction{}})
	env.Define("filter", &core.FunctionValue{Fn: &lists.FilterFunction{}})
	env.Define("reduce", &core.FunctionValue{Fn: &lists.ReduceFunction{}})
	env.Define("append", &core.FunctionValue{Fn: &lists.AppendFunction{}})
	env.Define("reverse", &core.FunctionValue{Fn: &lists.ReverseFunction{}})
	// List Utils
	env.Define("null?", &core.FunctionValue{Fn: &lists.IsNullFunction{}})
	env.Define("length", &core.FunctionValue{Fn: &lists.LengthFunction{}})
	env.Define("cadr", &core.FunctionValue{Fn: &lists.CadrFunction{}})

	// String
	env.Define("str-length", &core.FunctionValue{Fn: &strlib.StringLengthFunction{}})
	env.Define("str-concat", &core.FunctionValue{Fn: &strlib.StringConcatFunction{}})
	env.Define("substring", &core.FunctionValue{Fn: &strlib.SubstringFunction{}})
	env.Define("to-upper", &core.FunctionValue{Fn: &strlib.ToUpperFunction{}})
	env.Define("to-lower", &core.FunctionValue{Fn: &strlib.ToLowerFunction{}})
	// String Manipulation
	env.Define("str-split", &core.FunctionValue{Fn: &strlib.SplitFunction{}})
	env.Define("str-join", &core.FunctionValue{Fn: &strlib.JoinFunction{}})
	env.Define("str-replace", &core.FunctionValue{Fn: &strlib.ReplaceFunction{}})
	env.Define("str-trim", &core.FunctionValue{Fn: &strlib.TrimFunction{}})
	env.Define("str-index", &core.FunctionValue{Fn: &strlib.IndexFunction{}})
	env.Define("str-contains?", &core.FunctionValue{Fn: &strlib.ContainsFunction{}})
	env.Define("str-prefix?", &core.FunctionValue{Fn: &strlib.HasPrefixFunction{}})
	env.Define("str-suffix?", &core.FunctionValue{Fn: &strlib.HasSuffixFunction{}})
	env.Define("str-compare", &core.FunctionValue{Fn: &strlib.CompareFunction{}})
	env.Define("str-equal?", &core.FunctionValue{Fn: &strlib.EqualFunction{}})

	// Type Predicates
	env.Define("number?", &core.FunctionValue{Fn: &types.NumberPredicate{}})
	env.Define("string?", &core.FunctionValue{Fn: &types.StringPredicate{}})
	env.Define("list?", &core.FunctionValue{Fn: &types.ListPredicate{}})
	env.Define("boolean?", &core.FunctionValue{Fn: &types.BooleanPredicate{}})
	env.Define("symbol?", &core.FunctionValue{Fn: &types.SymbolPredicate{}})
	// Type Conversions
	env.Define("string->number", &core.FunctionValue{Fn: &types.StringToNumberFunction{}})
	env.Define("number->string", &core.FunctionValue{Fn: &types.NumberToStringFunction{}})
	env.Define("string->symbol", &core.FunctionValue{Fn: &types.StringToSymbolFunction{}})

	// System
	env.Define("time", &core.FunctionValue{Fn: &system.TimeFunction{}})
	env.Define("env", &core.FunctionValue{Fn: &system.EnvFunction{}})
	env.Define("exit", &core.FunctionValue{Fn: &system.ExitFunction{}})
	// System
	env.Define("exec", &core.FunctionValue{Fn: &system.ExecFunction{}})
	env.Define("sleep", &core.FunctionValue{Fn: &system.SleepFunction{}})
	env.Define("getenv", &core.FunctionValue{Fn: &system.GetEnvFunction{}})
	env.Define("setenv", &core.FunctionValue{Fn: &system.SetEnvFunction{}})

	// I/O
	env.Define("read-file", &core.FunctionValue{Fn: &io.ReadFileFunction{}})
	env.Define("write-file", &core.FunctionValue{Fn: &io.WriteFileFunction{}})
	env.Define("file-exists?", &core.FunctionValue{Fn: &io.FileExistsFunction{}})
	env.Define("load", &core.SpecialFormValue{Fn: &io.LoadFunction{}})

	// Control Flow (Special Forms)
	env.Define("define", &core.SpecialFormValue{Fn: &control.DefineFunction{}})
	env.Define("if", &core.SpecialFormValue{Fn: &control.IfFunction{}})
	env.Define("quote", &core.SpecialFormValue{Fn: &control.QuoteFunction{}})
	env.Define("lambda", &core.SpecialFormValue{Fn: &control.LambdaFunction{}})
	env.Define("begin", &core.SpecialFormValue{Fn: &control.BeginFunction{}})
	env.Define("set!", &core.SpecialFormValue{Fn: &control.SetFunction{}})
	env.Define("cond", &core.SpecialFormValue{Fn: &control.CondFunction{}})
	env.Define("let", &core.SpecialFormValue{Fn: &control.LetFunction{}})
	env.Define("defmacro", &core.SpecialFormValue{Fn: &control.DefMacroFunction{}})
	env.Define("try", &core.SpecialFormValue{Fn: &control.TryFunction{}})
	env.Define("while", &core.SpecialFormValue{Fn: &control.WhileFunction{}})
	env.Define("for-each", &core.SpecialFormValue{Fn: &control.ForEachFunction{}})
	env.Define("do-times", &core.SpecialFormValue{Fn: &control.DoTimesFunction{}})

	// Meta-Programming
	env.Define("eval", &core.SpecialFormValue{Fn: &control.EvalFunction{}})
	env.Define("apply", &core.FunctionValue{Fn: &control.ApplyFunction{}})

	// Data Structures (Phase 4)
	env.Define("vector", &core.FunctionValue{Fn: &data.VectorFunction{}})
	env.Define("vector-get", &core.FunctionValue{Fn: &data.VectorGetFunction{}})
	env.Define("vector-set!", &core.FunctionValue{Fn: &data.VectorSetFunction{}})
	env.Define("hash-map", &core.FunctionValue{Fn: &data.HashMapFunction{}})
	env.Define("map-get", &core.FunctionValue{Fn: &data.MapGetFunction{}})
	env.Define("map-set!", &core.FunctionValue{Fn: &data.MapSetFunction{}})
	env.Define("make-hash", &core.FunctionValue{Fn: &data.MakeHashFunction{}})
	env.Define("hash-get", &core.FunctionValue{Fn: &data.HashGetFunction{}})
	env.Define("hash-set", &core.FunctionValue{Fn: &data.HashSetFunction{}})
	env.Define("hash-keys", &core.FunctionValue{Fn: &data.HashKeysFunction{}})
	env.Define("hash?", &core.FunctionValue{Fn: &data.IsHashFunction{}})

	// Network
	env.Define("http-get", &core.FunctionValue{Fn: &network.HttpGetFunction{}})

	env.Define("http-post", &core.FunctionValue{Fn: &network.HttpPostFunction{}})
	env.Define("http-put", &core.FunctionValue{Fn: &network.HttpPutFunction{}})
	env.Define("http-delete", &core.FunctionValue{Fn: &network.HttpDeleteFunction{}})

	// Constants
	env.Define("pi", &core.NumberValue{Val: math.Pi})
	env.Define("e", &core.NumberValue{Val: math.E})
	env.Define("true", &core.BooleanValue{Val: true})
	env.Define("false", &core.BooleanValue{Val: false})
}
