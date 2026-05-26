package storage

import (
	"go.uber.org/fx"
)

const HealthCheckName = `storage-driver-up-to-date`

type ModuleConfig struct {
	AutoUpgrade bool
}

func NewFXModule(config ModuleConfig) fx.Option { _ = "STUB: not implemented"; return *new(fx.Option) }
