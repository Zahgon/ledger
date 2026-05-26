package generate

import (
	"context"

	"github.com/formancehq/ledger/pkg/client"
)

type GeneratorSet struct {
	vus            int
	script         string
	targetedLedger string
	client         *client.Formance
	untilLogID     uint64
}

func (s *GeneratorSet) Run(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// version < 2.2.0
// notes(gfyrag): avoid list logs for each parallel runner by checking only on the first vu

func NewGeneratorSet(vus int, script string, targetedLedger string, client *client.Formance, untilLogID uint64) *GeneratorSet {
	_ = "STUB: not implemented"
	return nil
}
