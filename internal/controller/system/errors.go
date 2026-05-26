package system

import (
	"errors"

	"github.com/formancehq/ledger/internal/storage/driver"
	systemstore "github.com/formancehq/ledger/internal/storage/system"
)

var (
	ErrLedgerAlreadyExists          = systemstore.ErrLedgerAlreadyExists
	ErrBucketOutdated               = driver.ErrBucketOutdated
	ErrExperimentalFeaturesDisabled = errors.New("experimental features are disabled")
)

type ErrInvalidLedgerConfiguration struct {
	err error
}

func (e ErrInvalidLedgerConfiguration) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrInvalidLedgerConfiguration) Is(err error) bool { _ = "STUB: not implemented"; return false }

func newErrInvalidLedgerConfiguration(err error) ErrInvalidLedgerConfiguration {
	_ = "STUB: not implemented"
	return *new(ErrInvalidLedgerConfiguration)
}

// ErrExporterNotFound denotes an attempt to use a not found exporter
type ErrExporterNotFound string

func (e ErrExporterNotFound) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrExporterNotFound) Is(err error) bool { _ = "STUB: not implemented"; return false }

func NewErrExporterNotFound(exporterID string) ErrExporterNotFound {
	_ = "STUB: not implemented"
	return *new(ErrExporterNotFound)
}

type ErrInvalidDriverConfiguration struct {
	name string
	err  error
}

func (e ErrInvalidDriverConfiguration) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrInvalidDriverConfiguration) Is(err error) bool { _ = "STUB: not implemented"; return false }

func (e ErrInvalidDriverConfiguration) Unwrap() error { _ = "STUB: not implemented"; return nil }

func NewErrInvalidDriverConfiguration(name string, err error) ErrInvalidDriverConfiguration {
	_ = "STUB: not implemented"
	return *new(ErrInvalidDriverConfiguration)
}

type ErrExporterUsed string

func (e ErrExporterUsed) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrExporterUsed) Is(err error) bool { _ = "STUB: not implemented"; return false }

func NewErrExporterUsed(id string) ErrExporterUsed {
	_ = "STUB: not implemented"
	return *new(ErrExporterUsed)
}
