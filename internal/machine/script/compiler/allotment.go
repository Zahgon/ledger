package compiler

import (
	"github.com/antlr/antlr4/runtime/Go/antlr"

	"github.com/formancehq/ledger/internal/machine/script/parser"
)

func (p *parseVisitor) VisitAllotment(c antlr.ParserRuleContext, portions []parser.IAllotmentPortionContext) *CompileError {
	_ = "STUB: not implemented"
	return nil
}
