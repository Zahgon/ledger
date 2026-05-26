/*
Provides `Machine`, which executes programs and outputs postings.
1: Create New Machine
2: Set Variables (with `internal.Value`s or JSON)
3: Resolve Resources (answer requests on channel)
4: Resolve Balances (answer requests on channel)
6: Execute
*/
package vm

import (
	"context"

	"github.com/formancehq/go-libs/v5/pkg/types/metadata"

	"github.com/formancehq/ledger/internal/machine"
	"github.com/formancehq/ledger/internal/machine/vm/program"
)

type Machine struct {
	P                          uint
	Program                    program.Program
	Vars                       map[string]machine.Value
	UnresolvedResources        []program.Resource
	Resources                  []machine.Value // Constants and Variables
	UnresolvedResourceBalances map[string]int
	resolveCalled              bool
	Balances                   map[machine.AccountAddress]map[machine.Asset]*machine.MonetaryInt // keeps track of balances throughout execution
	Stack                      []machine.Value
	Postings                   []Posting                                           // accumulates postings throughout execution
	TxMeta                     map[string]machine.Value                            // accumulates transaction meta throughout execution
	AccountsMeta               map[machine.AccountAddress]map[string]machine.Value // accumulates accounts meta throughout execution
	Printer                    func(chan machine.Value)
	printChan                  chan machine.Value
	Debug                      bool
}

type Posting struct {
	Source      string               `json:"source"`
	Destination string               `json:"destination"`
	Amount      *machine.MonetaryInt `json:"amount"`
	Asset       string               `json:"asset"`
}

type Metadata map[string]any

func NewMachine(p program.Program) *Machine { _ = "STUB: not implemented"; return nil }

func StdOutPrinter(c chan machine.Value) { _ = "STUB: not implemented"; return }

func (m *Machine) GetTxMetaJSON() metadata.Metadata {
	_ = "STUB: not implemented"
	return *new(metadata.Metadata)
}

func (m *Machine) GetAccountsMetaJSON() map[string]metadata.Metadata {
	_ = "STUB: not implemented"
	return nil
}

func (m *Machine) getResource(addr machine.Address) (*machine.Value, bool) {
	_ = "STUB: not implemented"
	return nil, false
}

func (m *Machine) withdrawAll(account machine.AccountAddress, asset machine.Asset, overdraft *machine.MonetaryInt) (*machine.Funding, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *Machine) withdrawAlways(account machine.AccountAddress, mon machine.Monetary) (*machine.Funding, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *Machine) credit(account machine.AccountAddress, funding machine.Funding) {
	_ = "STUB: not implemented"
	return
}

func (m *Machine) repay(funding machine.Funding) { _ = "STUB: not implemented"; return }

// no asset: the source has to be an unbounded source
// which NEVER appears as bounded
// this means we don't need to track it's balance

func (m *Machine) tick() (bool, error) { _ = "STUB: not implemented"; return false, nil }

// note: if the balance is not present, it means it's never used as a source so we don't need to save anything

func (m *Machine) Execute() error { _ = "STUB: not implemented"; return nil }

func (m *Machine) ResolveBalances(ctx context.Context, store Store) error {
	_ = "STUB: not implemented"

	// map account/asset/resourceIndex
	return nil
}

// for every account that we need balances of, check if it's there

// for every asset, register the query

func (m *Machine) ResolveResources(ctx context.Context, store Store) error {
	_ = "STUB: not implemented"
	return nil
}

func (m *Machine) SetVarsFromJSON(vars map[string]string) error {
	_ = "STUB: not implemented"
	return nil
}
