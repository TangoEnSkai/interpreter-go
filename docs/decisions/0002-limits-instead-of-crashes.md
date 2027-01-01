# ADR-0002: Enforce limits instead of running out of stack or memory

- Status: Accepted. [ADR-0005](0005-tail-calls.md) lifts the limit for calls in tail position.
- Date: 2026-12-23

## Context

The parser and the evaluator are recursive. When a Go program exhausts its stack, the runtime ends the process, and
`recover` does not help. A one-line Gopher program such as `let f = fn() { f() }; f()` would take the prompt down, along
with everything defined in it. Repeatedly doubling a string uses up all memory just as quickly.

## Decision

Count nesting and report an error at a fixed limit: 10,000 levels in the source text, 100,000 levels of evaluation, and
16 MiB per string. Tests run runaway programs of different shapes to make sure that the limits are reached first.

## Consequences

- A runaway program is an ordinary error with a position.
- Recursion is the only way to repeat something in Gopher, so the limit also bounds iteration, to roughly 30,000
  rounds in a simple function. Tail call elimination would lift that.
- A program can still use much memory in other ways, or run forever. `Evaluator.MaxSteps` exists for callers that need
  a bound.
