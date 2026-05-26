package elasticsearch

import (
	"github.com/formancehq/ledger/internal/replication/config"
)

const (
	DefaultIndex = "unified-stack-data"
)

type Authentication struct {
	Username   string `json:"username"`
	Password   string `json:"password"`
	AWSEnabled bool   `json:"awsEnabled"`
}

func (a Authentication) Validate() error { _ = "STUB: not implemented"; return nil }

type Config struct {
	Endpoint       string          `json:"endpoint"`
	Authentication *Authentication `json:"authentication"`
	Index          string          `json:"index"`
}

func (e *Config) SetDefaults() { _ = "STUB: not implemented"; return }

func (e *Config) Validate() error { _ = "STUB: not implemented"; return nil }

var _ config.Validator = (*Config)(nil)
var _ config.Defaulter = (*Config)(nil)
