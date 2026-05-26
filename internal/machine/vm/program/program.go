package program

import (
	"github.com/formancehq/ledger/internal/machine"
)

type Program struct {
	Instructions   []byte
	Resources      []Resource
	NeededBalances map[machine.Address]map[machine.Address]struct{}
}

func (p Program) String() string { _ = "STUB: not implemented"; return "" }

func (p *Program) ParseVariables(vars map[string]machine.Value) (map[string]machine.Value, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *Program) ParseVariablesJSON(vars map[string]string) (map[string]machine.Value, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
