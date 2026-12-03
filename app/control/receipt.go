package control

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	model "github.com/jeon-jihyeon/meetproxy/internal/control"
)

func encodeResult(out Result) ([]byte, error) {
	output := out.Output
	out.Output = nil
	encoded, err := json.Marshal(out)
	if err != nil || len(output) == 0 {
		return encoded, err
	}
	encoded = append(encoded[:len(encoded)-1], `,"output":`...)
	encoded = append(encoded, output...)
	return append(encoded, '}'), nil
}

func decodeResult(data []byte) (Result, error) {
	metadata, output, err := receiptParts(data)
	if err != nil {
		return Result{}, fmt.Errorf("%w: JSON", ErrReceipt)
	}
	var out Result
	if err := json.Unmarshal(metadata, &out); err != nil {
		return Result{}, fmt.Errorf("%w: JSON", ErrReceipt)
	}
	out.Output = output
	if _, err := model.New(out.ID, out.Tool, "receipt"); err != nil || out.ID == "" {
		return Result{}, fmt.Errorf("%w: identity", ErrReceipt)
	}
	if out.State != string(model.Unknown) && !out.Recorded {
		return Result{}, fmt.Errorf("%w: unrecorded outcome", ErrReceipt)
	}
	if out.State == string(model.Completed) && !json.Valid(out.Output) {
		return Result{}, fmt.Errorf("%w: output", ErrReceipt)
	}
	switch model.State(out.State) {
	case model.NotStarted, model.Completed, model.Unknown:
		return out, nil
	default:
		return Result{}, fmt.Errorf("%w: state", ErrReceipt)
	}
}

func receiptParts(data []byte) ([]byte, []byte, error) {
	remaining := bytes.Trim(data, " \t\r\n")
	if len(remaining) < 2 || remaining[0] != '{' {
		return nil, nil, ErrReceipt
	}
	metadata := []byte{'{'}
	remaining = bytes.TrimLeft(remaining[1:], " \t\r\n")
	var output []byte
	for len(remaining) != 0 && remaining[0] != '}' {
		key, start, end, err := receiptMember(remaining)
		if err != nil {
			return nil, nil, err
		}
		metadata = append(metadata, remaining[:start]...)
		if strings.EqualFold(key, "output") {
			output = bytes.Clone(remaining[start:end])
			metadata = append(metadata, "null"...)
		} else {
			metadata = append(metadata, remaining[start:end]...)
		}
		remaining = remaining[end:]
		if len(remaining) != 0 && remaining[0] == '}' {
			break
		}
		if len(remaining) == 0 || remaining[0] != ',' {
			return nil, nil, ErrReceipt
		}
		metadata = append(metadata, ',')
		remaining = bytes.TrimLeft(remaining[1:], " \t\r\n")
		if len(remaining) == 0 || remaining[0] == '}' {
			return nil, nil, ErrReceipt
		}
	}
	if len(remaining) != 1 || remaining[0] != '}' {
		return nil, nil, ErrReceipt
	}
	return append(metadata, '}'), output, nil
}

func receiptMember(data []byte) (string, int, int, error) {
	if data[0] != '"' {
		return "", 0, 0, ErrReceipt
	}
	var key string
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&key); err != nil {
		return "", 0, 0, err
	}
	value := bytes.TrimLeft(data[decoder.InputOffset():], " \t\r\n")
	if len(value) == 0 || value[0] != ':' {
		return "", 0, 0, ErrReceipt
	}
	value = value[1:]
	start := len(data) - len(value)
	// Supported output nesting budget through independent value decoding
	decoder = json.NewDecoder(bytes.NewReader(value))
	var raw json.RawMessage
	if err := decoder.Decode(&raw); err != nil {
		return "", 0, 0, err
	}
	end := start + int(decoder.InputOffset())
	tail := bytes.TrimLeft(data[end:], " \t\r\n")
	return key, start, len(data) - len(tail), nil
}
