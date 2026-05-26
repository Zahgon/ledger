package queries

type VarDecl struct {
	Type    FieldType
	Default any
}

func (p *VarDecl) UnmarshalJSON(b []byte) error {
	_ = "STUB: not implemented"
	// handle plain string as type
	return nil
}

// handle full object case

func (p VarDecl) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func ValidateVarDeclarations(vars map[string]VarDecl) error { _ = "STUB: not implemented"; return nil }

// validate default

// expectedType must be non-nil
func validateValueType(expectedType FieldType, v any) error { _ = "STUB: not implemented"; return nil }

func castAndValidateValue[T any](value any, validate func(T) error) error {
	_ = "STUB: not implemented"
	return nil
}
