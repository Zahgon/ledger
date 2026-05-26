package common

import (
	"math/big"

	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"
)

type PaginationConfig struct {
	MaxPageSize     uint64
	DefaultPageSize uint64
}

type (
	InitialPaginatedQuery[OptionsType any] struct {
		Column   string                     `json:"column"`
		Order    *paginate.Order            `json:"order"`
		PageSize uint64                     `json:"pageSize"`
		Options  ResourceQuery[OptionsType] `json:"filters"`
	}
	OffsetPaginatedQuery[OptionsType any] struct {
		InitialPaginatedQuery[OptionsType]
		Offset uint64 `json:"offset"`
	}
	ColumnPaginatedQuery[OptionsType any] struct {
		InitialPaginatedQuery[OptionsType]
		Bottom       *big.Int `json:"bottom"`
		PaginationID *big.Int `json:"paginationID"`
		Reverse      bool     `json:"reverse"`
	}
	PaginatedQuery[OptionsType any] interface {
		// Marker
		isPaginatedQuery()
	}
)

func (i InitialPaginatedQuery[OptionsType]) isPaginatedQuery() { _ = "STUB: not implemented"; return }

var _ PaginatedQuery[any] = (*InitialPaginatedQuery[any])(nil)

var _ PaginatedQuery[any] = (*OffsetPaginatedQuery[any])(nil)

var _ PaginatedQuery[any] = (*ColumnPaginatedQuery[any])(nil)

func UnmarshalInitialPaginatedQueryOpts[TO any](from InitialPaginatedQuery[map[string]any]) (*InitialPaginatedQuery[TO], error) {
	_ = "STUB: not implemented"
	return nil, nil
}
