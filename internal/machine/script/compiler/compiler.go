package compiler

import (
	"github.com/antlr/antlr4/runtime/Go/antlr"

	"github.com/formancehq/ledger/internal/machine"
	"github.com/formancehq/ledger/internal/machine/script/parser"
	"github.com/formancehq/ledger/internal/machine/vm/program"
)

type parseVisitor struct {
	errListener  *ErrorListener
	instructions []byte
	// resources must not exceed 65536 elements
	resources []program.Resource
	// sources store all source accounts
	// a source can be also a destination of another posting
	sources map[machine.Address]struct{}
	// varIdx maps name to resource index
	varIdx map[string]machine.Address
	// needBalances store for each account, the set of assets needed
	neededBalances map[machine.Address]map[machine.Address]struct{}
}

// Allocates constants if it hasn't already been,
// and returns its resource address.
func (p *parseVisitor) findConstant(constant program.Constant) (*machine.Address, bool) {
	_ = "STUB: not implemented"
	return nil, false
}

func (p *parseVisitor) AllocateResource(res program.Resource) (*machine.Address, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *parseVisitor) isWorld(addr machine.Address) bool { _ = "STUB: not implemented"; return false }

func (p *parseVisitor) VisitVariable(c parser.IVariableContext, push bool) (machine.Type, *machine.Address, *CompileError) {
	_ = "STUB: not implemented"
	return *
	// strip '$' prefix
	new(machine.Type), nil, nil
}

func (p *parseVisitor) VisitExpr(c parser.IExpressionContext, push bool) (machine.Type, *machine.Address, *CompileError) {
	_ = "STUB: not implemented"
	return *new(machine.Type), nil, nil
}

func (p *parseVisitor) VisitLit(c parser.ILiteralContext, push bool) (machine.Type, *machine.Address, *CompileError) {
	_ = "STUB: not implemented"
	return *new(machine.Type), nil, nil
}

func (p *parseVisitor) VisitMonetaryAll(c *parser.SendContext, monAll parser.IMonetaryAllContext) *CompileError {
	_ = "STUB: not implemented"
	return nil
}

func (p *parseVisitor) VisitMonetary(c *parser.SendContext, mon parser.IExpressionContext) *CompileError {
	_ = "STUB: not implemented"
	return nil
}

func (p *parseVisitor) setNeededBalances(accounts map[machine.Address]struct{}, addr *machine.Address) {
	_ = "STUB: not implemented"
	return
}

func (p *parseVisitor) VisitSend(c *parser.SendContext) *CompileError {
	_ = "STUB: not implemented"
	return nil
}

func (p *parseVisitor) VisitSetTxMeta(ctx *parser.SetTxMetaContext) *CompileError {
	_ = "STUB: not implemented"
	return nil
}

func (p *parseVisitor) VisitSetAccountMeta(ctx *parser.SetAccountMetaContext) *CompileError {
	_ = "STUB: not implemented"
	return nil
}

func (p *parseVisitor) VisitSaveFromAccount(c *parser.SaveFromAccountContext) *CompileError {
	_ = "STUB: not implemented"
	return nil
}

func (p *parseVisitor) VisitPrint(ctx *parser.PrintContext) *CompileError {
	_ = "STUB: not implemented"
	return nil
}

func (p *parseVisitor) VisitVars(c *parser.VarListDeclContext) *CompileError {
	_ = "STUB: not implemented"
	return nil
}

func (p *parseVisitor) VisitScript(c parser.IScriptContext) *CompileError {
	_ = "STUB: not implemented"
	return nil
}

type CompileArtifacts struct {
	Source  string
	Tokens  []antlr.Token
	Errors  []CompileError
	Program *program.Program
}

func CompileFull(input string) CompileArtifacts {
	_ = "STUB: not implemented"
	return *new(CompileArtifacts)
}

func Compile(input string) (*program.Program, error) { _ = "STUB: not implemented"; return nil, nil }
