# ADR-0003: The end of a line ends a statement

- Status: Accepted
- Date: 2026-12-23

## Context

Semicolons are optional in Monkey. Its parser keeps reading for as long as the next token can continue the expression,
whatever line it is on:

    let a = b
    (c)

is a call, `b(c)`, and a line that starts with `-` or `[` is absorbed in the same way. JavaScript has the same trap.

## Decision

A newline ends a statement if the expression before it is complete. Inside brackets, newlines have no meaning.

## Consequences

- Every line can be read on its own.
- An operator has to stand at the end of a line, not at the start of the next one, unless the expression is in
  parentheses. Go programmers are used to that.
- Two statements on one line without a semicolon are an error, where Monkey accepts them silently.
