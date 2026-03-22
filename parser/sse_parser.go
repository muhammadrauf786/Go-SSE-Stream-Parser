package parser

import (
	"bufio"
	"bytes"
	"io"
)

// ParseSSE streams Server-Sent Events from an io.Reader and returns the
// "data" payloads through a channel. It stops and closes the channel when it 
// encounters a `[DONE]` signal, an EOF, or an error.
func ParseSSE(r io.Reader) (<-chan string, <-chan error) {
	dataChan := make(chan string)
	errChan := make(chan error, 1)

	go func() {
		defer close(dataChan)
		defer close(errChan)

		scanner := bufio.NewScanner(r)
		// SSE specification requires parsing line by line
		for scanner.Scan() {
			line := scanner.Bytes()

			// Skip empty lines or comments
			if len(line) == 0 || line[0] == ':' {
				continue
			}

			// Looking for "data:"
			const dataPrefix = "data:"
			if bytes.HasPrefix(line, []byte(dataPrefix)) {
				// Strip the prefix and any leading spaces
				payload := bytes.TrimSpace(line[len(dataPrefix):])
				
				if string(payload) == "[DONE]" {
					return // End of stream gracefully
				}

				if len(payload) > 0 {
					dataChan <- string(payload)
				}
			}
		}

		if err := scanner.Err(); err != nil && err != io.EOF {
			errChan <- err
		}
	}()

	return dataChan, errChan
}
