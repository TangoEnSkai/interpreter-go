# ADR-0005: Calls in tail position do not use the stack

- Status: Accepted
- Date: 2027-01-01

## Context

Recursion is the only way to repeat something in Gopher, but [ADR-0002](0002-limits-instead-of-crashes.md) limits its
depth. A simple function could repeat something about 30,000 times. That is enough for a demonstration, but not for
working through a long list.

Loops would be the usual solution. They need variables that change, and values and names in Gopher do not.

## Decision

If the value of a call is the result of the function that contains it, the evaluator ends that function first and makes
the call afterwards, in a loop. It passes the pending call upwards in the place of the value (`tailCall`).

The operands of `&&` and `||` are not in tail position, because their value has to be turned into a boolean.

## Consequences

- Recursion with an accumulator runs in constant memory, and can replace every loop.
- A function that calls itself forever in tail position never fails. Ctrl-C has to stop it, and `Evaluator.MaxSteps`
  where nobody can press it. Other runaway recursion still reports an error.
- Error messages cannot list the calls of functions that have ended. They show the first and the last one of a chain of
  tail calls, and how many were in between.
- Calls that are not in tail position work as before, at the same speed.
