package queries

import (
	"regexp"
)

const (
	OperatorMatch  = "$match"
	OperatorIn     = "$in"
	OperatorExists = "$exists"
	OperatorLike   = "$like"
	OperatorLT     = "$lt"
	OperatorGT     = "$gt"
	OperatorLTE    = "$lte"
	OperatorGTE    = "$gte"
)

type EntitySchema struct {
	Fields map[string]Field
}

func (s EntitySchema) GetFieldByNameOrAlias(name string) (string, *Field) {
	_ = "STUB: not implemented"
	return "", nil
}

func (s EntitySchema) GetFieldType(access string) (FieldType, error) {
	_ = "STUB: not implemented"
	return *new(FieldType), nil
}

var accessRegex = regexp.MustCompile(`^([a-z_]+)(?:\[([a-zA-Z0-9_/]+)\])?$`)

func parseAccess(input string) (string, string, error) {
	_ = "STUB: not implemented"
	return "", "", nil
}
