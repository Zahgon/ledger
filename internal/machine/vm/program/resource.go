package program

import (
	"github.com/formancehq/ledger/internal/machine"
)

type Resource interface {
	GetType() machine.Type
}

type Constant struct {
	Inner machine.Value
}

func (c Constant) GetType() machine.Type { _ = "STUB: not implemented"; return *new(machine.Type) }
func (c Constant) String() string        { _ = "STUB: not implemented"; return "" }

type Variable struct {
	Typ  machine.Type
	Name string
}

func (p Variable) GetType() machine.Type { _ = "STUB: not implemented"; return *new(machine.Type) }
func (p Variable) String() string        { _ = "STUB: not implemented"; return "" }

type VariableAccountMetadata struct {
	Typ     machine.Type
	Name    string
	Account machine.Address
	Key     string
}

func (m VariableAccountMetadata) GetType() machine.Type {
	_ = "STUB: not implemented"
	return *new(machine.Type)
}
func (m VariableAccountMetadata) String() string { _ = "STUB: not implemented"; return "" }

type VariableAccountBalance struct {
	Name    string
	Account machine.Address
	Asset   machine.Address
}

func (a VariableAccountBalance) GetType() machine.Type {
	_ = "STUB: not implemented"
	return *new(machine.Type)
}
func (a VariableAccountBalance) String() string { _ = "STUB: not implemented"; return "" }

type Monetary struct {
	Asset  machine.Address
	Amount *machine.MonetaryInt
}

func (a Monetary) GetType() machine.Type { _ = "STUB: not implemented"; return *new(machine.Type) }
func (a Monetary) String() string        { _ = "STUB: not implemented"; return "" }
