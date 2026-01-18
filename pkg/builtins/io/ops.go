package io

import (
	"go-lisp/pkg/core"
	"go-lisp/pkg/parser"
	"os"
)

type ReadFileFunction struct{}

func (f *ReadFileFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for read-file")
	}

	path, ok := args[0].(*core.StringValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected string path for read-file")
	}

	content, err := os.ReadFile(path.Val)
	if err != nil {
		return nil, core.NewRuntimeError("Failed to read file: %s", err)
	}

	return &core.StringValue{Val: string(content)}, nil
}

type WriteFileFunction struct{}

func (f *WriteFileFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for write-file (path, content)")
	}

	path, ok1 := args[0].(*core.StringValue)
	content, ok2 := args[1].(*core.StringValue)

	if !ok1 || !ok2 {
		return nil, core.NewRuntimeError("Expected string path and content for write-file")
	}

	err := os.WriteFile(path.Val, []byte(content.Val), 0644)
	if err != nil {
		return nil, core.NewRuntimeError("Failed to write file: %s", err)
	}

	return &core.BooleanValue{Val: true}, nil
}

type FileExistsFunction struct{}

func (f *FileExistsFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for file-exists")
	}

	path, ok1 := args[0].(*core.StringValue)

	if !ok1 {
		return nil, core.NewRuntimeError("Expected string path for file-exists")
	}

	_, err := os.Stat(path.Val)
	if err == nil {
		return &core.BooleanValue{Val: true}, nil
	}

	if os.IsNotExist(err) {
		return &core.BooleanValue{Val: false}, nil
	}

	return nil, core.NewRuntimeError("Failed to check file existence: %s", err)
}

type LoadFunction struct{}

func (f *LoadFunction) Apply(args []core.Expression, env *core.Environment) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for load")
	}

	pathExpr, err := args[0].Evaluate(env)
	if err != nil {
		return nil, err
	}

	path, ok := pathExpr.(*core.StringValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected string path for load")
	}

	content, err := os.ReadFile(path.Val)
	if err != nil {
		return nil, core.NewRuntimeError("Failed to read file: %s", err)
	}

	// Parse and evaluate the file content
	lexer := parser.NewLexer(string(content))
	p := parser.NewParser(lexer)
	exprs, err := p.Parse()
	if err != nil {
		return nil, err
	}

	var result core.Value
	for _, expr := range exprs {
		result, err = expr.Evaluate(env)
		if err != nil {
			return nil, err
		}
	}

	return result, nil
}
