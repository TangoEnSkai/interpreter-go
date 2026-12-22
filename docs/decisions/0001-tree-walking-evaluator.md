# ADR-0001: Evaluate the syntax tree directly

- Status: Accepted
- Date: 2026-12-23

## Context

The interpreter can walk the syntax tree, or compile to bytecode and run that. Bytecode is several times faster and
needs a compiler, an instruction set and a virtual machine.

`return` needs a decision in either design. The book wraps the value in a special object that every operator has to
look out for. An operator that forgets to do so computes with the wrapper, as in `1 + if (x) { return 2 }`.

## Decision

Walk the tree. Pass a pending `return` upwards as a Go error value (`returnSignal`), which the enclosing function call
turns back into a value.

## Consequences

- The evaluator is one file that reads like the language reference.
- Every evaluation step already stops on an error, so `return` works at any depth without extra checks.
- Programs run slowly compared to a bytecode machine. That is fine for a language meant for learning.
