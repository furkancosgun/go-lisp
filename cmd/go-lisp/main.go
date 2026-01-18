package main

import (
	"fmt"
	"go-lisp/pkg/interpreter"
	"io"
	"os"
	"strings"

	"github.com/chzyer/readline"
)

func main() {
	interp := interpreter.NewInterpreter()

	if len(os.Args) > 1 {
		runFile(interp, os.Args[1])
	} else {
		runRepl(interp)
	}
}

func runFile(interp *interpreter.Interpreter, filename string) {
	content, err := os.ReadFile(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: File '%s' not found\n", filename)
		os.Exit(1)
	}

	res, err := interp.Evaluate(string(content))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
	if res != nil {
		fmt.Printf("Result: %s\n", res.String())
	}
}

func runRepl(interp *interpreter.Interpreter) {
	usr, _ := os.UserHomeDir()
	historyFile := usr + "/.go-lisp-history"

	rl, err := readline.NewEx(&readline.Config{
		Prompt:            "\033[36mlisp>\033[0m ",
		HistoryFile:       historyFile,
		InterruptPrompt:   "^C",
		EOFPrompt:         "exit",
		HistorySearchFold: true,
	})
	if err != nil {
		panic(err)
	}
	defer rl.Close()

	fmt.Println("\033[1;32mLisp Interpreter (Go)\033[0m")
	fmt.Println("Type 'exit' to quit")
	fmt.Println("============================================================")

	for {
		line, err := rl.Readline()
		if err == readline.ErrInterrupt {
			if len(line) == 0 {
				break
			} else {
				continue
			}
		} else if err == io.EOF {
			break
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if line == "clear" || line == "cls" {
			fmt.Print("\033[2J\033[H")
			continue
		}
		if line == "exit" {
			break
		}

		// Handle multi-line input (basic paren counting)
		openParens := strings.Count(line, "(") - strings.Count(line, ")")
		if openParens > 0 {
			rl.SetPrompt("... ")
		}

		for openParens > 0 {
			nextLine, err := rl.Readline()
			if err != nil {
				break
			}
			line += " " + nextLine
			openParens += strings.Count(nextLine, "(") - strings.Count(nextLine, ")")
		}

		rl.SetPrompt("\033[36mlisp>\033[0m ")

		val, err := interp.Evaluate(line)
		if err != nil {
			fmt.Printf("\033[31mError: %s\033[0m\n", err)
		} else if val != nil {
			fmt.Printf("\033[32m=> %s\033[0m\n", val.String())
		}
	}
}
