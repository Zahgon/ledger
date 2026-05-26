package stdout

import (
	"context"
	"io"

	logging "github.com/formancehq/go-libs/v5/pkg/observe/log"

	"github.com/formancehq/ledger/internal/replication/drivers"
)

type Driver struct {
	output io.Writer
}

func (driver *Driver) Stop(_ context.Context) error { _ = "STUB: not implemented"; return nil }

func (driver *Driver) Start(_ context.Context) error { _ = "STUB: not implemented"; return nil }

func (driver *Driver) ClearData(_ context.Context, _ string) error {
	_ = "STUB: not implemented"
	return nil
}

func (driver *Driver) Accept(_ context.Context, logs ...drivers.LogWithLedger) ([]error, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func NewDriver(_ struct{}, _ logging.Logger) (*Driver, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

var _ drivers.Driver = (*Driver)(nil)
