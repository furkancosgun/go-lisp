package system

import (
	"go-lisp/pkg/core"
	"os"
	"os/exec"
	"strings"
	"time"
)

type TimeFunction struct{}

func (f *TimeFunction) Apply(args []core.Value) (core.Value, error) {
	return &core.NumberValue{Val: float64(time.Now().UnixMilli())}, nil
}

type EnvFunction struct{}

func (f *EnvFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for env")
	}

	key, ok := args[0].(*core.StringValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected string key for env")
	}

	val := os.Getenv(key.Val)
	return &core.StringValue{Val: val}, nil
}

type ExitFunction struct{}

func (f *ExitFunction) Apply(args []core.Value) (core.Value, error) {
	code := 0
	if len(args) > 0 {
		if num, ok := args[0].(*core.NumberValue); ok {
			code = int(num.Val)
		}
	}
	os.Exit(code)
	return nil, nil // Unreachable
}

type ExecFunction struct{}

func (f *ExecFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) == 0 {
		return nil, core.NewRuntimeError("Expected command for exec")
	}

	cmdName, ok := args[0].(*core.StringValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected string command name")
	}

	var cmdArgs []string
	for _, arg := range args[1:] {
		s, ok := arg.(*core.StringValue)
		if !ok {
			return nil, core.NewRuntimeError("Exec arguments must be strings")
		}
		cmdArgs = append(cmdArgs, s.Val)
	}

	cmd := exec.Command(cmdName.Val, cmdArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Check if it's a "command not found" to be nicer? Or simple error.
		return nil, core.NewRuntimeError("Exec failed: %s", err)
	}

	return &core.StringValue{Val: strings.TrimSpace(string(output))}, nil
}

type SleepFunction struct{}

func (f *SleepFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for sleep (milliseconds)")
	}

	ms, ok := args[0].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number for sleep duration")
	}

	time.Sleep(time.Duration(ms.Val) * time.Millisecond)
	return &core.BooleanValue{Val: true}, nil
}

type GetEnvFunction struct{}

func (f *GetEnvFunction) Apply(args []core.Value) (core.Value, error) {
	return (&EnvFunction{}).Apply(args)
} // Alias for existing

type SetEnvFunction struct{}

func (f *SetEnvFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for setenv (key value)")
	}
	key, ok1 := args[0].(*core.StringValue)
	val, ok2 := args[1].(*core.StringValue)
	if !ok1 || !ok2 {
		return nil, core.NewRuntimeError("Expected strings for setenv")
	}

	os.Setenv(key.Val, val.Val)
	return &core.BooleanValue{Val: true}, nil
}
