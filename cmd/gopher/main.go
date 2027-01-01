// Command gopher runs programs written in the Gopher language.
//
// Usage:
//
//	gopher            start an interactive prompt, or run a program from a pipe
//	gopher file       run a program from a file; "-" stands for standard input
//	gopher -e code    run code and print its value
//
// The exit status is 0 on success, 1 if the program has an error, 2 if the
// command is used incorrectly or a file cannot be read, and 130 if the program
// was stopped with Ctrl-C.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/TangoEnSkai/interpreter-go/internal/check"
	"github.com/TangoEnSkai/interpreter-go/internal/evaluator"
	"github.com/TangoEnSkai/interpreter-go/internal/interrupt"
	"github.com/TangoEnSkai/interpreter-go/internal/object"
	"github.com/TangoEnSkai/interpreter-go/internal/parser"
	"github.com/TangoEnSkai/interpreter-go/internal/repl"
)

// Exit statuses.
const (
	exitOK = iota
	exitError
	exitUsage

	exitInterrupted = 130 // what shells report for a process that Ctrl-C ended
)

// maxErrors is the number of undefined names that are reported.
const maxErrors = 10

const usage = `usage: gopher            start an interactive prompt
       gopher file       run a program from a file ("-" for standard input)
       gopher -e code    run code and print its value
`

func main() {
	stat, err := os.Stdin.Stat()
	interactive := err == nil && stat.Mode()&os.ModeCharDevice != 0
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, interactive))
}

// run is main without its dependencies on the process. interactive tells
// whether stdin is a terminal.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer, interactive bool) int {
	flags := flag.NewFlagSet("gopher", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { _, _ = io.WriteString(stderr, usage) }
	code := flags.String("e", "", "")
	switch err := flags.Parse(args); {
	case errors.Is(err, flag.ErrHelp):
		return exitOK
	case err != nil:
		return exitUsage
	}
	hasCode := false
	flags.Visit(func(f *flag.Flag) { hasCode = hasCode || f.Name == "e" })

	switch {
	case flags.NArg() > 1 || hasCode && flags.NArg() > 0:
		flags.Usage()
		return exitUsage
	case hasCode:
		return execute("-e", *code, stdout, stderr, true)
	case flags.NArg() == 0 && interactive:
		if err := repl.Run(stdin, stdout); err != nil {
			return fail(stderr, exitError, err)
		}
		return exitOK
	}

	name, read := "stdin", func() ([]byte, error) { return io.ReadAll(stdin) }
	if file := flags.Arg(0); file != "" && file != "-" {
		name, read = file, func() ([]byte, error) { return os.ReadFile(file) }
	}
	src, err := read()
	if err != nil {
		return fail(stderr, exitUsage, err)
	}
	return execute(name, string(src), stdout, stderr, false)
}

// execute runs the program src, which is called name in error messages, and
// optionally prints its value.
func execute(name, src string, stdout, stderr io.Writer, printValue bool) int {
	program, err := parser.Parse(src)
	var syntaxErr *parser.SyntaxError
	if errors.As(err, &syntaxErr) {
		for _, e := range syntaxErr.Errors {
			fail(stderr, exitError, fmt.Errorf("%s:%w", name, e))
		}
		return exitError
	}
	if undefined := check.Undefined(program, evaluator.IsBuiltin); len(undefined) > 0 {
		for _, id := range undefined[:min(len(undefined), maxErrors)] {
			fail(stderr, exitError, fmt.Errorf("%s:%s: undefined name %s", name, id.Pos(), id.Name))
		}
		return exitError
	}

	out := bufio.NewWriter(stdout)
	eval, interrupted := evaluator.New(out), false
	release := interrupt.Watch(func() {
		interrupted = true
		eval.Interrupt()
	})
	value, err := eval.Run(program, object.NewEnvironment(nil))
	release()
	if err == nil && printValue && value != (object.Null{}) {
		_, err = fmt.Fprintln(out, object.Inspect(value))
	}
	// Flush first, so that the program's output precedes its error message.
	flushErr := out.Flush()
	var evalErr *evaluator.Error
	switch {
	case interrupted && errors.As(err, &evalErr):
		return fail(stderr, exitInterrupted, fmt.Errorf("%s:%w", name, err))
	case errors.As(err, &evalErr):
		return fail(stderr, exitError, fmt.Errorf("%s:%w", name, err))
	case errors.Join(err, flushErr) != nil:
		return fail(stderr, exitError, errors.Join(err, flushErr))
	}
	return exitOK
}

// fail prints an error and returns the exit status.
func fail(stderr io.Writer, status int, err error) int {
	_, _ = fmt.Fprintln(stderr, err) // there is nowhere left to report a failure
	return status
}
