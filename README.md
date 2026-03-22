# Go Custom Streaming Parser

![License](https://img.shields.io/badge/license-MIT-blue.svg)

This repository implements a lightweight Server-Sent Events (SSE) parser in Go from scratch. It is designed to consume an `io.Reader` from a streamed LLM API response, parsing out the JSON chunks and stopping gracefully when a `[DONE]` signal is encountered.

> **White-Hat Educational Disclaimer:** This tool is for educational purposes. All code is ethical and explicitly compliant with GitHub's Terms of Service and Community Guidelines.

## Features
- Streams tokens asynchronously through Go channels.
- Safely skips comments, empty lines, and non-data payloads.
- Stops cleanly on `[DONE]` or EOF.
- Built using standard `bufio` to prevent memory exhaustion on large stream payloads.

## Setup & Testing
This project requires Go 1.20+.

```bash
# Run tests
go test ./parser/... -v
```

## License
MIT License. See the `LICENSE` file for details.
