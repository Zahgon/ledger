package compiler

import (
	"github.com/formancehq/ledger/internal/machine/script/parser"
)

func (p *parseVisitor) VisitDestination(c parser.IDestinationContext) *CompileError {
	_ = "STUB: not implemented"
	return nil
}

func (p *parseVisitor) VisitDestinationRecursive(c parser.IDestinationContext) *CompileError {
	_ = "STUB: not implemented"
	return nil
}

// initialize the `kept` accumulator

func (p *parseVisitor) VisitKeptOrDestination(c parser.IKeptOrDestinationContext) *CompileError {
	_ = "STUB: not implemented"
	return nil
}

func (p *parseVisitor) VisitDestinationAllotment(c parser.IDestinationAllotmentContext) *CompileError {
	_ = "STUB: not implemented"
	return nil
}

func (p *parseVisitor) VisitAllocDestination(dests []parser.IKeptOrDestinationContext) *CompileError {
	_ = "STUB: not implemented"
	return nil
}
