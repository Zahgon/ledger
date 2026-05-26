package queries

import (
	"encoding/json"
	"regexp"

	"github.com/formancehq/go-libs/v5/pkg/query"
)

func unmarshalWithNumber(data []byte, v any) error { _ = "STUB: not implemented"; return nil }

func ValidateFilterBody(resource ResourceKind, body json.RawMessage, varDecls map[string]VarDecl) error {
	_ = "STUB: not implemented"
	return nil
}

// we expect the value to be a slice of the same type as fieldType

// we expect the field to be a map, and the value to match its underlying type

func validateValue(expectedType FieldType, value any, vars map[string]FieldType) error {
	_ = "STUB: not implemented"
	// if value is a string and we don't expect a string,
	// it must be a variable placeholders that we need to validate
	return nil
}

// otherwise check that the value's type matches

func validateVarRef(expectedType FieldType, s string, vars map[string]FieldType) error {
	_ = "STUB: not implemented"
	return nil
}

// Resolve filter template using the provided vars
func ResolveFilterTemplate(resourceKind ResourceKind, body json.RawMessage, varDecls map[string]VarDecl, callVars map[string]any) (query.Builder, error) {
	_ = "STUB: not implemented"
	return *new(query.Builder), nil
}

func resolveFilter(operator string, fieldType FieldType, value any, vars map[string]any) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}

// we expect the value to be a values of the same type as fieldType

// we expect the field to be a map, and the value to match its underlying type

// we expect the field to be a map, and the value to match its underlying type

func resolveValue(fieldType FieldType, value string, vars map[string]any) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}

// fallback to float64 for now

var varRegex = regexp.MustCompile(`^\${([a-z_]+)}$`)

func extractVariableName(s string) (string, error) { _ = "STUB: not implemented"; return "", nil }

func extractVariable[T any](s string, vars map[string]any) (*T, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
