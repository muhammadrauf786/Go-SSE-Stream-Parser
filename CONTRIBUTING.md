# Contributing

Thanks for your interest in Go SSE Stream Parser.

## Setup

- Go 1.20 or newer
- Clone the repo and run `go test ./parser/... -v`

## Process

- Open an issue first for protocol scope, event assembly, or API changes.
- Every behaviour change needs tests, including named events, multi-line data, large lines over 64 KB, and cancellation if added.
- Standard library only unless a dependency is clearly justified.
- One focused change per pull request, with test output in the description.
