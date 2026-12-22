# interpreter-go

An interpreter for Gopher, a small language that starts from Monkey, the language built in
[*Writing an Interpreter in Go*](https://interpreterbook.com/) by Thorsten Ball.

> **Status:** work in progress. The REPL prints tokens; expressions are not parsed or evaluated yet.
> See the [roadmap](https://github.com/TangoEnSkai/interpreter-go/issues/9).

## Run it

```sh
go run ./cmd/gopher
```

## Layout

| Path | Contents |
|---|---|
| `cmd/gopher` | the command |
| `internal/token`, `internal/lexer` | tokens and the scanner |
| `internal/ast`, `internal/parser` | syntax tree and parser |
| `internal/repl` | interactive prompt |
| `notes` | study notes from the book |

The book's sample code is not included. Download it from
[interpreterbook.com](https://interpreterbook.com/waiig_code_1.7.zip).
