package system

import (
	"github.com/uptrace/bun"
)

type StoreFactory interface {
	Create(db bun.IDB) Store
}

type DefaultStoreFactory struct {
	options []Option
}

func (s DefaultStoreFactory) Create(db bun.IDB) Store {
	_ = "STUB: not implemented"
	return *new(Store)
}

var _ StoreFactory = DefaultStoreFactory{}

func NewStoreFactory(opts ...Option) DefaultStoreFactory {
	_ = "STUB: not implemented"
	return *new(DefaultStoreFactory)
}
