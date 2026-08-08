package embedder

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// FormatJSONBytes pretty-prints JSON bytes with two-space indentation.
func FormatJSONBytes(data []byte) ([]byte, error) {
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, data, "", "  "); err != nil {
		return nil, fmt.Errorf("failed to format json: %w", err)
	}

	return pretty.Bytes(), nil
}

// MarshalAndFormatJSON marshals any Go value and returns formatted JSON bytes.
func MarshalAndFormatJSON(v any) ([]byte, error) {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal json: %w", err)
	}
	return raw, nil
}
