package vm

import (
	"github.com/formancehq/ledger/internal/machine"
)

func (m *Machine) popValue() machine.Value { _ = "STUB: not implemented"; return *new(machine.Value) }

func pop[T machine.Value](m *Machine) T { _ = "STUB: not implemented"; return *new(T) }

func (m *Machine) pushValue(v machine.Value) { _ = "STUB: not implemented"; return }
