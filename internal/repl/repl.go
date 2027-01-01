// Package repl implements the interactive prompt.
package repl

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/TangoEnSkai/interpreter-go/internal/evaluator"
	"github.com/TangoEnSkai/interpreter-go/internal/interrupt"
	"github.com/TangoEnSkai/interpreter-go/internal/object"
	"github.com/TangoEnSkai/interpreter-go/internal/parser"
	"github.com/TangoEnSkai/interpreter-go/internal/report"
)

const (
	prompt     = "ʕ◔ϖ◔ʔ >> "
	promptMore = "      .. "
)

// Run reads programs from in until it ends, and prints their results and errors
// to out. All programs share one environment. A program that is incomplete at
// the end of a line continues on the next one; an empty line gives up on it.
// Ctrl-C stops a running program, and everything defined so far remains.
//
// The line numbers in errors count all lines of the input, because an error can
// be in a function that was defined earlier.
//
// The error is non-nil only if reading or writing fails.
func Run(in io.Reader, out io.Writer) error {
	r := &repl{
		in:   bufio.NewReader(in),
		out:  out,
		env:  object.NewEnvironment(nil),
		eval: evaluator.New(out),
		line: 1,
	}
	for {
		src, err := r.read()
		if src != "" {
			if err := r.run(src); err != nil {
				return err
			}
		}
		if errors.Is(err, io.EOF) {
			// The user's own newline is missing after the last prompt.
			_, err := fmt.Fprintln(out)
			return err
		}
		if err != nil {
			return err
		}
	}
}

type repl struct {
	in   *bufio.Reader
	out  io.Writer
	env  *object.Environment
	eval *evaluator.Evaluator

	text strings.Builder // everything that was read
	line int             // number of the next line
}

// read prompts for a program and returns its text. At the end of the input it
// returns io.EOF, together with any text that precedes it.
func (r *repl) read() (string, error) {
	var src strings.Builder
	for p := prompt; ; p = promptMore {
		if _, err := io.WriteString(r.out, p); err != nil {
			return "", err
		}
		line, err := r.in.ReadString('\n')
		src.WriteString(line)
		if err != nil || strings.TrimSpace(line) == "" {
			return src.String(), err
		}
		_, err = parser.Parse(src.String())
		var syntaxErr *parser.SyntaxError
		if !errors.As(err, &syntaxErr) || !syntaxErr.Incomplete {
			return src.String(), nil
		}
	}
}

// run executes a program and prints its value, unless it is null. Errors in the
// program are printed as well; the returned error is about writing to out.
func (r *repl) run(src string) error {
	r.text.WriteString(src)
	source := report.Source{Text: r.text.String()}
	program, err := parser.ParseFrom(src, r.line)
	r.line += strings.Count(src, "\n")
	if err != nil {
		_, err := io.WriteString(r.out, source.Error(err))
		return err
	}
	release := interrupt.Watch(r.eval.Interrupt)
	value, err := r.eval.Run(program, r.env)
	release()
	if err != nil {
		_, err := io.WriteString(r.out, source.Error(err))
		return err
	}
	if value == (object.Null{}) {
		return nil
	}
	_, err = fmt.Fprintln(r.out, object.Inspect(value))
	return err
}
