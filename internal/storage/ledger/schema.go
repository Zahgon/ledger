package ledger

import (
	"context"

	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"

	ledger "github.com/formancehq/ledger/internal"
	"github.com/formancehq/ledger/internal/storage/common"
)

func (s *Store) InsertSchema(ctx context.Context, schema *ledger.Schema) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *Store) FindSchema(ctx context.Context, version string) (*ledger.Schema, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *Store) FindLatestSchemaVersion(ctx context.Context) (*string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *Store) FindSchemas(ctx context.Context, query common.PaginatedQuery[any]) (*paginate.Cursor[ledger.Schema], error) {
	_ = "STUB: not implemented"
	return nil, nil
}
