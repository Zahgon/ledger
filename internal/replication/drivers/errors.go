package drivers

type ErrMalformedConfiguration struct {
	exporter string
	err      error
}

func (e *ErrMalformedConfiguration) Error() string { _ = "STUB: not implemented"; return "" }

func NewErrMalformedConfiguration(exporter string, err error) *ErrMalformedConfiguration {
	_ = "STUB: not implemented"
	return nil
}

type ErrInvalidConfiguration struct {
	exporter string
	err      error
}

func (e *ErrInvalidConfiguration) Error() string { _ = "STUB: not implemented"; return "" }

func NewErrInvalidConfiguration(exporter string, err error) *ErrInvalidConfiguration {
	_ = "STUB: not implemented"
	return nil
}

type ErrDriverNotFound struct {
	driver string
}

func (e *ErrDriverNotFound) Error() string { _ = "STUB: not implemented"; return "" }

func NewErrDriverNotFound(driver string) *ErrDriverNotFound { _ = "STUB: not implemented"; return nil }

type ErrExporterNotFound string

func (e ErrExporterNotFound) Error() string { _ = "STUB: not implemented"; return "" }

func NewErrExporterNotFound(id string) ErrExporterNotFound {
	_ = "STUB: not implemented"
	return *new(ErrExporterNotFound)
}
