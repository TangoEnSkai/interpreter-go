# ADR-0004: Do not keep a copy of the book's code

- Status: Accepted
- Date: 2026-12-23

## Context

The repository contained the sample code of *Writing an Interpreter in Go*, 190 KB of Go in four nested modules. It
outweighed the project's own code tenfold, dominated search results and statistics, and made it hard to tell what
was written here.

## Decision

Remove it and link to the [download page](https://interpreterbook.com/waiig_code_1.7.zip). The implementation is
written from scratch, with the book as inspiration for the language.

## Consequences

- Everything in the repository belongs to the project.
- The copy remains available in the history, up to commit `9466f02`.
