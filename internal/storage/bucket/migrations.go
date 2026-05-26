package bucket

import (
	"context"
	"embed"
	"io/fs"

	"github.com/uptrace/bun"
	"go.opentelemetry.io/otel/trace"

	"github.com/formancehq/go-libs/v5/pkg/storage/migrations"
)

//go:embed migrations
var MigrationsFS embed.FS

func GetMigrator(db bun.IDB, name string, options ...migrations.Option) *migrations.Migrator {
	_ = "STUB: not implemented"
	return nil
}

func runMigrate(ctx context.Context, tracer trace.Tracer, db bun.IDB, name string, options ...migrations.Option) error {
	_ = "STUB: not implemented"
	return nil
}

type MigrationFileSystem interface {
	ReadDir(dir string) ([]fs.DirEntry, error)
	ReadFile(filename string) ([]byte, error)
}

type notes struct {
	Name string `yaml:"name"`
}

type collectOptions struct {
	templateVars map[string]any
}

type CollectOption func(*collectOptions)

func WithTemplateVars(vars map[string]any) CollectOption {
	_ = "STUB: not implemented"
	return *new(CollectOption)
}

func CollectMigrations(_fs MigrationFileSystem, dir string, options ...CollectOption) ([]migrations.Migration, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func WalkMigrations[T any](_fs MigrationFileSystem, transformer func(entry fs.DirEntry) (*T, error)) ([]T, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func TemplateSQLFile(_fs MigrationFileSystem, schema, migrationDir, file string, vars map[string]any) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}
