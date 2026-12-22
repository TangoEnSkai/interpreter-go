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

func Start(in io.Reader, out io.Writer) {
	scanner := bufio.NewScanner(in)

	for {
		fmt.Fprint(out, PROMPT)
		scanned := scanner.Scan()
		if !scanned {
			return
		}

		line := scanner.Text()

		l := lexer.New(line)
		for tok := l.NextToken(); tok.Type != token.EOF; tok = l.NextToken() {
			fmt.Fprintf(out, "%+v\n", tok)
		}
	}
}
