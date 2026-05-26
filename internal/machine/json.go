package machine

import (
	"encoding/json"
)

type ValueJSON struct {
	Type  string          `json:"type"`
	Value json.RawMessage `json:"value"`
}

func NewValueFromString(typ Type, data string) (Value, error) {
	_ = "STUB: not implemented"
	return *new(Value), nil
}

func NewStringFromValue(value Value) (string, error) { _ = "STUB: not implemented"; return "", nil }
