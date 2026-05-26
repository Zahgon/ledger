package queries

func FieldTypeFromString(s string) (FieldType, error) {
	_ = "STUB: not implemented"
	return *new(FieldType), nil
}

func FieldTypeToString(t FieldType) string { _ = "STUB: not implemented"; return "" }

type FieldType interface {
	Operators() []string
	ValidateValue(operator string, value any) error
	Index() FieldType // later we might want to pass the index as argument
	IsPaginated() bool
}

type Field struct {
	Aliases     []string
	Type        FieldType
	IsPaginated bool
}

func (f Field) WithAliases(aliases ...string) Field { _ = "STUB: not implemented"; return *new(Field) }

func (f Field) Paginated() Field { _ = "STUB: not implemented"; return *new(Field) }

func (f Field) MatchKey(name, key string) bool { _ = "STUB: not implemented"; return false }

func NewField(t FieldType) Field { _ = "STUB: not implemented"; return *new(Field) }

// NewStringField creates a new field with TypeString as its type.
func NewStringField() Field { _ = "STUB: not implemented"; return *new(Field) }

// NewDateField creates a new field with TypeDate as its type.
func NewDateField() Field { _ = "STUB: not implemented"; return *new(Field) }

// NewMapField creates a new field with TypeMap as its type, using the provided underlying type.
func NewMapField(underlyingType FieldType) Field { _ = "STUB: not implemented"; return *new(Field) }

// NewNumericField creates a new field with TypeNumeric as its type.
func NewNumericField() Field { _ = "STUB: not implemented"; return *new(Field) }

// NewBooleanField creates a new field with TypeBoolean as its type.
func NewBooleanField() Field { _ = "STUB: not implemented"; return *new(Field) }

// NewStringMapField creates a new field with TypeMap as its type, using TypeString as the underlying type.
func NewStringMapField() Field { _ = "STUB: not implemented"; return *new(Field) }

// NewNumericMapField creates a new field with TypeMap as its type, using TypeNumeric as the underlying type.
func NewNumericMapField() Field { _ = "STUB: not implemented"; return *new(Field) }

type TypeString struct{}

func (t TypeString) IsPaginated() bool { _ = "STUB: not implemented"; return false }

func (t TypeString) Index() FieldType { _ = "STUB: not implemented"; return *new(FieldType) }

func (t TypeString) Operators() []string { _ = "STUB: not implemented"; return nil }

func (t TypeString) ValidateValue(operator string, value any) error {
	_ = "STUB: not implemented"
	return nil
}

var _ FieldType = (*TypeString)(nil)

func NewTypeString() TypeString { _ = "STUB: not implemented"; return *new(TypeString) }

type TypeDate struct{}

func (t TypeDate) IsPaginated() bool { _ = "STUB: not implemented"; return false }

func (t TypeDate) Index() FieldType { _ = "STUB: not implemented"; return *new(FieldType) }

func (t TypeDate) Operators() []string { _ = "STUB: not implemented"; return nil }

func (t TypeDate) ValidateValue(_ string, value any) error { _ = "STUB: not implemented"; return nil }

func NewTypeDate() TypeDate { _ = "STUB: not implemented"; return *new(TypeDate) }

var _ FieldType = (*TypeDate)(nil)

type TypeMap struct {
	underlyingType FieldType
}

func (t TypeMap) IsPaginated() bool { _ = "STUB: not implemented"; return false }

func (t TypeMap) Index() FieldType { _ = "STUB: not implemented"; return *new(FieldType) }

func (t TypeMap) Operators() []string { _ = "STUB: not implemented"; return nil }

func (t TypeMap) ValidateValue(operator string, value any) error {
	_ = "STUB: not implemented"
	return nil
}

func NewTypeMap(underlyingType FieldType) TypeMap { _ = "STUB: not implemented"; return *new(TypeMap) }

var _ FieldType = (*TypeMap)(nil)

type TypeNumeric struct{}

func (t TypeNumeric) IsPaginated() bool { _ = "STUB: not implemented"; return false }

func (t TypeNumeric) Index() FieldType { _ = "STUB: not implemented"; return *new(FieldType) }

func (t TypeNumeric) Operators() []string { _ = "STUB: not implemented"; return nil }

func (t TypeNumeric) ValidateValue(_ string, value any) error {
	_ = "STUB: not implemented"
	return nil
}

func NewTypeNumeric() TypeNumeric { _ = "STUB: not implemented"; return *new(TypeNumeric) }

var _ FieldType = (*TypeNumeric)(nil)

type TypeBoolean struct{}

func (t TypeBoolean) IsPaginated() bool { _ = "STUB: not implemented"; return false }

func (t TypeBoolean) Index() FieldType { _ = "STUB: not implemented"; return *new(FieldType) }

func (t TypeBoolean) Operators() []string { _ = "STUB: not implemented"; return nil }

func (t TypeBoolean) ValidateValue(_ string, value any) error {
	_ = "STUB: not implemented"
	return nil
}

func NewTypeBoolean() TypeBoolean { _ = "STUB: not implemented"; return *new(TypeBoolean) }

var _ FieldType = (*TypeBoolean)(nil)
