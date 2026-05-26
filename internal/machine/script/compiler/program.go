package compiler

import (
	"github.com/formancehq/ledger/internal/machine"
)

func (p *parseVisitor) AppendInstruction(instruction byte) { _ = "STUB: not implemented"; return }

func (p *parseVisitor) PushAddress(addr machine.Address) { _ = "STUB: not implemented"; return }

func (p *parseVisitor) PushInteger(val machine.Number) error { _ = "STUB: not implemented"; return nil }

func (p *parseVisitor) Bump(n int64) error { _ = "STUB: not implemented"; return nil }
