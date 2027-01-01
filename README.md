# interpreter-go

[![CI](https://github.com/TangoEnSkai/interpreter-go/actions/workflows/ci.yml/badge.svg)](https://github.com/TangoEnSkai/interpreter-go/actions/workflows/ci.yml)

An interpreter for Gopher, a small functional language, written in Go without dependencies.

Gopher starts from Monkey, the language built in [*Writing an Interpreter in Go*](https://interpreterbook.com/)
by Thorsten Ball, and goes its own way from there. The code here is not the book's code.

```gopher
let map = fn(list, f) {
  if (len(list) == 0) { return [] }
  let go = fn(i, acc) {
    if (i == len(list)) { acc } else { go(i + 1, push(acc, f(list[i]))) }
  }
  go(0, [])
}

let adder = fn(n) { fn(x) { x + n } }

map([1, 2, 3], adder(10))    // => [11, 12, 13]
```

## Install

```sh
go install github.com/TangoEnSkai/interpreter-go/cmd/gopher@latest
```

This needs Go 1.24 or newer.

## Use

```sh
gopher                             # interactive prompt
gopher examples/quicksort.gopher   # run a file
gopher -e '1 + 2 * 3'              # run code and print its value
echo 'puts("hi")' | gopher         # run a program from a pipe
```

Errors show the place they come from, and how the program got there:

```console
$ cat average.gopher
let sum = fn(list, total) { if (len(list) == 0) { total } else { sum(rest(list), total + first(list)) } }
let average = fn(list) { sum(list, 0) / len(list) }
puts(average([1, 2, 6]))
puts(average([]))
$ gopher average.gopher
3
average.gopher:2:39: division by zero
    2 | let average = fn(list) { sum(list, 0) / len(list) }
      |                                       ^
average.gopher:4:13: note: 'average' was called here
```

Ctrl-C stops a running program and shows where it was. At the prompt, everything defined so far remains.

The exit status is 0 on success, 1 if the program has an error, 2 for usage errors and unreadable files, and 130 after
Ctrl-C.

## The language in a minute

```gopher
// Values: integers, booleans, strings, null, arrays, hashes and functions.
let user = {"name": "Ada", "langs": ["en", "fr"]}
user["name"] + "!"           // => "Ada!"
user["langs"][1]             // => "fr"
user["age"]                  // => null

// if is an expression, and so is a function.
let sign = fn(n) { if (n < 0) { -1 } else if (n == 0) { 0 } else { 1 } }
sign(-7)                     // => -1

// Values never change. push returns a new array.
let a = [1, 2]
push(a, 3)                   // => [1, 2, 3]
a                            // => [1, 2]

// Mistakes are errors, not surprises.
1 + "1"                      // error: operator + is not defined for integer and string
```

The [language reference](docs/language.md) has the details, and [`examples/`](examples) has complete programs, from FizzBuzz
to symbolic derivatives, with an explanation of each.

## How it works

```
source text ──lexer──▶ tokens ──parser──▶ syntax tree ──check──▶ syntax tree ──evaluator──▶ value
```

| Package | Responsibility |
|---|---|
| [`internal/token`](internal/token) | token types and source positions |
| [`internal/lexer`](internal/lexer) | text to tokens |
| [`internal/ast`](internal/ast) | the syntax tree |
| [`internal/parser`](internal/parser) | tokens to syntax tree, syntax errors |
| [`internal/check`](internal/check) | finds undefined names before a program runs |
| [`internal/object`](internal/object) | values and scopes |
| [`internal/evaluator`](internal/evaluator) | runs a syntax tree, built-in functions |
| [`internal/report`](internal/report) | shows errors with the source line and the calls |
| [`internal/repl`](internal/repl) | the interactive prompt |
| [`internal/interrupt`](internal/interrupt) | stops a program with Ctrl-C |
| [`cmd/gopher`](cmd/gopher) | the command |

The decisions behind this design are recorded in [`docs/decisions`](docs/decisions).

## Develop

```sh
go test ./...                                         # unit tests, examples, and the code in the docs
go test -run '^$' -fuzz FuzzParse ./internal/parser   # fuzz the parser
go test -run '^$' -fuzz FuzzRun ./internal/evaluator  # fuzz the evaluator
go test -run '^$' -fuzz FuzzError ./internal/report   # fuzz the error messages
golangci-lint run
```

[`notes/`](notes) contains study notes on the first chapters of the book.

## License

[MIT](LICENSE)
