# Gopher language reference

In the examples, `// =>` shows the value of a statement and `// error:` the error it causes. All examples are
checked by the test suite.

## Source text

A program is UTF-8 text. Comments run from `//` to the end of the line.

Names consist of letters, digits and `_`, and do not start with a digit. Letters of any script are allowed.

The keywords are `fn let true false null if else return`.

## Statements

| Statement | Effect |
|---|---|
| `let name = expression` | defines a name in the current scope |
| `return expression` | leaves the enclosing function; the expression is optional |
| `expression` | evaluates the expression |

A statement ends at a semicolon, at the end of a line, or before a closing brace. An expression continues on the next
line if it is not complete yet, or inside `( )`, `[ ]` and the braces of a hash.

```gopher
let a = 1; let b = 2
let sum = a +
  b
sum         // => 3

let c = a
-b          // => -2
c           // => 1
(a
 - b)       // => -1
```

Two statements on one line need a semicolon between them.

## Values

| Type | Literals | Notes |
|---|---|---|
| integer | `42` | 64-bit signed; arithmetic wraps around on overflow |
| boolean | `true`, `false` | |
| string | `"hi\n"` | escapes: `\n \t \r \" \\`; a string cannot span lines |
| null | `null` | the absence of a value |
| array | `[1, "two", [3]]` | |
| hash | `{"a": 1, 2: "b"}` | keys are integers, booleans, strings or null; entries keep their order |
| function | `fn(a, b) { a + b }` | |

Values are immutable. A name can be defined again, but the value it had does not change. Functions such as `push` and
`set` return a new value instead. That is fast, because the new value shares what it has in common with the old one.

A trailing comma is allowed in arrays, hashes, parameters and arguments.

## Operators

From tightest to loosest binding. Binary operators are left associative.

| Operators | Operands | Result |
|---|---|---|
| `f(x)` `a[i]` | see below | |
| `-x` `!x` | integer; any | integer; boolean |
| `*` `/` `%` | integers | integer |
| `+` `-` | integers; `+` also joins strings | same type |
| `<` `<=` `>` `>=` | two integers or two strings | boolean |
| `==` `!=` | any two values, except two compound ones | boolean |
| `&&` | any | boolean |
| `\|\|` | any | boolean |

```gopher
-7 / 2              // => -3
-7 % 2              // => -1
1 / 0               // error: division by zero
"a" + "b" < "b"     // => true
1 + 2 * 3 == 7      // => true
```

Values of different types are not equal. Arrays, hashes and functions cannot be compared with each other, but they can be
compared with null.

```gopher
1 == "1"            // => false
[] == null          // => false
[1] == [1]          // error: cannot compare array and array
```

`false` and `null` count as false in a condition. Everything else counts as true, including `0` and `""`. `&&` and `||`
always produce a boolean, and evaluate the right side only if it matters.

```gopher
!0                      // => false
null || "x"             // => true
false && 1 / 0          // => false
```

## Conditionals

`if` is an expression. Its value is the value of the block that was chosen, or null if there is none.

```gopher
let size = fn(n) { if (n > 100) { "big" } else if (n > 10) { "medium" } else { "small" } }
size(50)                // => "medium"
if (false) { 1 }        // => null
```

## Blocks and scope

The value of a block is the value of its last statement if that is an expression, and null otherwise. A block has its
own scope: it can see the names around it, and names defined in it are gone afterwards.

```gopher
let x = 1
if (true) { let x = 2; x }      // => 2
x                               // => 1
```

## Functions

A function returns the value of its body, or that of a `return` statement. It must be called with exactly as many
arguments as it has parameters. Arguments are evaluated from left to right.

```gopher
let max = fn(a, b) { if (a > b) { return a }; b }
max(3, 7)               // => 7
max(3)                  // error: wrong number of arguments: want 2, got 1
```

Functions are values and remember the scope they were defined in.

```gopher
let compose = fn(f, g) { fn(x) { f(g(x)) } }
let inc = fn(x) { x + 1 }
compose(inc, inc)(1)    // => 3
```

There are no loops. A function repeats something by calling itself.

```gopher
let sum = fn(list) { if (len(list) == 0) { 0 } else { first(list) + sum(rest(list)) } }
sum([1, 2, 3, 4])       // => 10
```

### Tail calls

Every active call needs some memory, so `sum` above fails for very long lists. This does not apply to a call whose value
is the result of the function, because the function has nothing left to do. Such a call replaces the function instead of
adding to it, and can be repeated without a limit:

```gopher
let sum = fn(list, total) { if (len(list) == 0) { total } else { sum(rest(list), total + first(list)) } }
sum([1, 2, 3, 4], 0)    // => 10

let count = fn(i, n) { if (i == n) { i } else { count(i + 1, n) } }
count(0, 200000)        // => 200000
```

This works for a call that is the last statement of a function or of an `if` there, and for the value of `return`. It
does not work for `1 + f(x)`, where the addition remains, or for `a && f(x)`, whose result has to become a boolean.

## Indexing

Arrays and strings are indexed by integers from 0, strings by character. Hashes are indexed by key. A missing element
is null, not an error.

```gopher
[10, 20][1]             // => 20
[10, 20][2]             // => null
"héllo"[1]              // => "é"
{"a": 1}["b"]           // => null
[1]["a"]                // error: array index must be an integer, not string
```

## Built-in functions

| Function | Result |
|---|---|
| `len(x)` | number of characters, elements or entries of a string, an array or a hash |
| `first(array)`, `last(array)` | the first or last element; null if the array is empty |
| `rest(array)` | the array without its first element; null if it is empty |
| `push(array, x)` | a new array with `x` added at the end |
| `keys(hash)` | an array of the keys, in the order in which they were added |
| `set(hash, key, x)` | a new hash in which `key` has the value `x` |
| `str(x)` | `x` as text; a string is returned unchanged |
| `puts(x, ...)` | prints every argument on a line of its own; returns null |

```gopher
len("héllo")            // => 5
rest([1, 2, 3])         // => [2, 3]
keys({"b": 1, "a": 2})  // => ["b", "a"]
set({"a": 1}, "b", 2)   // => {"a": 1, "b": 2}
"n = " + str(42)        // => "n = 42"
```

Built-in functions are ordinary names. A program can define them again.

## Errors and limits

`gopher` looks for names that are defined nowhere before it runs a program, and reports all of them, even in code that
would not run. At the prompt, they are only noticed when they are used, because they may be defined later.

The first runtime error ends the program. There is no way to catch it. The message lists the function calls that led to
the error, the latest first. Calls in the middle of a deep recursion, and those that [tail calls](#tail-calls) have
replaced, are only counted.

- Function calls and expressions can be nested about 100,000 levels deep while running, and expressions 10,000 levels
  deep in the source text. A function call usually takes three to five levels, and a [tail call](#tail-calls) none.
- A program can run forever. Ctrl-C stops it.
- A string can be at most 16 MiB long.

## Differences from Monkey

- Added: `<= >= && || %`, `else if`, `null`, comments, string escapes, `keys`, `set` and `str`
- The end of a line ends a statement
- Blocks have their own scope
- Comparing two arrays, hashes or functions is an error instead of false
- `return` inside an operand or an argument leaves the function, as it does anywhere else
- Recursion in tail position has no limit
