package compiler

import (
	"github.com/formancehq/ledger/internal/machine"
	"github.com/formancehq/ledger/internal/machine/script/parser"
)

type FallbackAccount machine.Address

// VisitValueAwareSource returns the resource addresses of all the accounts
func (p *parseVisitor) VisitValueAwareSource(c parser.IValueAwareSourceContext, pushAsset func(), monAddr *machine.Address) (map[machine.Address]struct{}, *CompileError) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *parseVisitor) TakeFromSource(fallback *FallbackAccount) error {
	_ = "STUB: not implemented"
	return nil
}

func (p parseVisitor) isOverdraftUnbounded(overdraftCtx parser.ISourceAccountOverdraftContext) bool {
	_ = "STUB: not implemented"
	return false
}

// even though this branch should be unreachable,
// we default to `false` instead of panicking
// in order to have a more conservative behaviour

// VisitSource returns the resource addresses of all the accounts,
// the addresses of accounts already emptied,
// and possibly a fallback account if the source has an unbounded overdraft allowance or contains @world
func (p *parseVisitor) VisitSource(c parser.ISourceContext, pushAsset func(), isAll bool) (map[machine.Address]struct{}, map[machine.Address]struct{}, *FallbackAccount, *CompileError) {
	_ = "STUB: not implemented"
	return nil, nil, nil, nil
}

// no overdraft: use zero monetary
