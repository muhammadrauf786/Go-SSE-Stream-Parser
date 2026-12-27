# Go SSE Stream Parser: Parse LLM Streaming Tokens in Go

A small Go SSE parser for LLM streaming responses, built from scratch with only the standard library. It reads an `io.Reader` line by line, skips comments and blank lines, extracts the payload from every `data:` line, sends each payload on a channel with backpressure, and stops cleanly on the OpenAI style `data: [DONE]` sentinel or EOF.

Full write-up: https://muhammadrauf.com/go-sse-parser-llm-streaming-server-sent-events/

## Scope, read first

This is a data line extractor, not a full Server-Sent Events implementation. The `event`, `id`, and `retry` fields are silently ignored, multi-line data is emitted line by line instead of joined into one event, and blank lines are skipped rather than treated as dispatch. That is enough for OpenAI compatible data only streams. Named event providers such as Anthropic style streams will lose event meaning. Payloads are raw strings: there is no JSON parsing in this repository, decoding belongs to the caller.

## Features

- Channel API: `ParseSSE(r io.Reader) (<-chan string, <-chan error)`, unbuffered data channel for backpressure, buffered error channel
- Comment heartbeat lines and blank lines skipped
- `data:` payload extraction with or without a space after the colon
- Clean stop on `[DONE]` or EOF, both channels always closed
- Zero dependencies, Go 1.20 or newer, only `bufio`, `bytes`, and `io`

## Installation

```bash
git clone https://github.com/muhammadrauf786/Go-SSE-Stream-Parser.git
cd Go-SSE-Stream-Parser
go test ./parser/... -v
```

The module path in `go.mod` is the local name `sse_parser`, so the package is not `go get` importable as published. Clone it, copy the `parser` package, or rename the module in your fork.

## Usage

```go
dataChan, errChan := parser.ParseSSE(resp.Body)
for payload := range dataChan {
    // payload is one raw data line, decode JSON here
    fmt.Println(payload)
}
if err := <-errChan; err != nil {
    log.Printf("stream error: %v", err)
}
```

The caller owns the HTTP request and closing the response body. Consume the data channel until it closes, or the parser goroutine blocks.

## Testing

```bash
go test ./parser/... -v
```

One test covers the happy path: comment skipped, two JSON chunks emitted in order, `[DONE]` stops parsing, trailing data ignored. It was read, not run, during the 2026-12-27 write-up because Go was unavailable in that environment.

## Limitations

- `event`, `id`, and `retry` fields ignored: no named events, no Last-Event-ID, no reconnection.
- Multi-line data emitted per line, never joined with newlines into one event.
- No JSON parsing: malformed JSON payloads pass through untouched.
- Default `bufio.Scanner` limit of about 64 KB per line, not raised and not configurable. Large tool call or base64 events fail with `bufio.ErrTooLong`.
- No context cancellation: if the consumer stops reading, the parser goroutine blocks on send and leaks with the connection.
- Clean EOF, disconnect, and `[DONE]` look identical to the caller. Completion is never signalled.
- `TrimSpace` removes leading and trailing spaces in raw text payloads, beyond the one optional space the SSE specification allows.
- A UTF-8 byte order mark breaks the first line. CR only line endings do not parse. Field names are exact and case sensitive.
- Empty data payloads are dropped. A nil reader panics inside the goroutine.

For production, raise the scanner buffer with an explicit maximum, add context cancellation, assemble whole events on blank lines, and surface the terminal sentinel.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Context cancellation, event assembly, and a configurable buffer limit are clean first contributions, each with tests.

## License

MIT License. See the `LICENSE` file for details. Copyright holder Shahzad Sial as stated in that file.

Maintainer: Muhammad Rauf. Related LLM streaming and AI automation work: https://muhammadrauf.com/ai-solutions/
