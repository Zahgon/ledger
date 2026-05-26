package common

type ErrInvalidQuery struct {
	msg string
}

func (e ErrInvalidQuery) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrInvalidQuery) Is(err error) bool { _ = "STUB: not implemented"; return false }

func NewErrInvalidQuery(msg string, args ...any) ErrInvalidQuery {
	_ = "STUB: not implemented"
	return *new(ErrInvalidQuery)
}

type ErrNotPaginatedField struct {
	field string
}

func (e ErrNotPaginatedField) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrNotPaginatedField) Is(err error) bool { _ = "STUB: not implemented"; return false }

func newErrNotPaginatedField(field string) ErrNotPaginatedField {
	_ = "STUB: not implemented"
	return *new(ErrNotPaginatedField)
}
