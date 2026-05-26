package ledger

import (
	"context"
)

type Stats struct {
	Transactions int `json:"transactions"`
	Accounts     int `json:"accounts"`
}

func (ctrl *DefaultController) GetStats(ctx context.Context) (Stats, error) {
	_ = "STUB: not implemented"
	return *new(Stats), nil
}
