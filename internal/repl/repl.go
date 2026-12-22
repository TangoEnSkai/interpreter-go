// repl/repl.go

package repl

import (
	"bufio"
	"fmt"
	"io"

	"github.com/TangoEnSkai/interpreter-go/internal/lexer"
	"github.com/TangoEnSkai/interpreter-go/internal/token"
)

const PROMPT = "ʕ ◔ϖ◔ʔ >> "

func Start(in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)

	for {
		if _, err := fmt.Fprint(out, PROMPT); err != nil {
			return err
		}
		if !scanner.Scan() {
			return scanner.Err()
		}

		line := scanner.Text()

		l := lexer.New(line)
		for tok := l.NextToken(); tok.Type != token.EOF; tok = l.NextToken() {
			if _, err := fmt.Fprintf(out, "%+v\n", tok); err != nil {
				return err
			}
		}
	}
}
