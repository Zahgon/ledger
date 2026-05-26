package replication

import (
	"context"
	"time"

	logging "github.com/formancehq/go-libs/v5/pkg/observe/log"

	"github.com/formancehq/ledger/internal/replication/drivers"
)

type DriverFacade struct {
	drivers.Driver
	readyChan     chan struct{}
	logger        logging.Logger
	retryInterval time.Duration

	startContext context.Context
	cancelStart  func()
	startingChan chan struct{}
}

func (c *DriverFacade) Ready() chan struct{} { _ = "STUB: not implemented"; return nil }

func (c *DriverFacade) Run(ctx context.Context) { _ = "STUB: not implemented"; return }

func (c *DriverFacade) Stop(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// running phase
// not in starting phase

// Cancel start

// Wait for the termination of the routine starting the driver

// Check if driver has been started

func (c *DriverFacade) Accept(ctx context.Context, logs ...drivers.LogWithLedger) ([]error, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

var _ drivers.Driver = (*DriverFacade)(nil)

func newDriverFacade(driver drivers.Driver, logger logging.Logger, retryInterval time.Duration) *DriverFacade {
	_ = "STUB: not implemented"
	return nil
}
