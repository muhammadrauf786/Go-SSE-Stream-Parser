package parser

import (
	"strings"
	"testing"
)

func TestParseSSE(t *testing.T) {
	mockStream := `
: this is a comment and should be ignored
data: {"content": "Hello"}

data: {"content": " world!"}
data: [DONE]

data: {"should_not_be_parsed": true}
`

	reader := strings.NewReader(strings.TrimSpace(mockStream))
	dataChan, errChan := ParseSSE(reader)

	expected := []string{
		`{"content": "Hello"}`,
		`{"content": " world!"}`,
	}
	
	idx := 0
	for data := range dataChan {
		if idx >= len(expected) {
			t.Fatalf("Received more data than expected: %s", data)
		}
		if data != expected[idx] {
			t.Errorf("Expected %s but got %s", expected[idx], data)
		}
		idx++
	}

	if idx != len(expected) {
		t.Errorf("Expected %d items, got %d", len(expected), idx)
	}

	// Check for errors
	select {
	case err, ok := <-errChan:
		if ok && err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
	default:
	}
}
