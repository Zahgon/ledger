package vm

import (
	"context"
	"math/big"

	ledger "github.com/formancehq/ledger/internal"
)

// BalanceQuery is a map of account/asset
type BalanceQuery map[string][]string

// Balances is a map of account/asset/balance
type Balances map[string]map[string]*big.Int

type Store interface {
	GetBalances(ctx context.Context, query BalanceQuery) (Balances, error)
	GetAccount(ctx context.Context, address string) (*ledger.Account, error)
}

type emptyStore struct{}

func (e *emptyStore) GetBalances(context.Context, BalanceQuery) (Balances, error) {
	_ = "STUB: not implemented"
	return *new(Balances), nil
}

func (e *emptyStore) GetAccount(_ context.Context, address string) (*ledger.Account, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

var _ Store = (*emptyStore)(nil)

var EmptyStore = &emptyStore{}

type AccountWithBalances struct {
	ledger.Account
	Balances map[string]*big.Int
}

type StaticStore map[string]*AccountWithBalances

func (s StaticStore) GetBalances(_ context.Context, query BalanceQuery) (Balances, error) {
	_ = "STUB: not implemented"
	return *new(Balances), nil
}

func (s StaticStore) GetAccount(_ context.Context, address string) (*ledger.Account, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

var _ Store = StaticStore{}
