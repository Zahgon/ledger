package ledger

import (
	"context"

	"github.com/formancehq/go-libs/v5/pkg/types/metadata"
	"github.com/formancehq/numscript"

	ledger "github.com/formancehq/ledger/internal"
	"github.com/formancehq/ledger/internal/machine/vm/program"
)

type NumscriptExecutionResult struct {
	Postings        ledger.Postings   `json:"postings"`
	Metadata        metadata.Metadata `json:"metadata"`
	AccountMetadata map[string]metadata.Metadata
}

//go:generate mockgen -write_source_comment=false -write_package_comment=false -source numscript_runtime.go -destination numscript_runtime_generated_test.go -package ledger . NumscriptRuntime
type NumscriptRuntime interface {
	Execute(context.Context, Store, map[string]string) (*NumscriptExecutionResult, error)
}

type MachineNumscriptRuntimeAdapter struct {
	program program.Program
}

func (d *MachineNumscriptRuntimeAdapter) Execute(ctx context.Context, store Store, vars map[string]string) (*NumscriptExecutionResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// notes(gfyrag): machines modify the map, copy it to keep our original parameters unchanged

func NewMachineNumscriptRuntimeAdapter(p program.Program) *MachineNumscriptRuntimeAdapter {
	_ = "STUB: not implemented"
	return nil
}

var _ NumscriptRuntime = (*MachineNumscriptRuntimeAdapter)(nil)

// numscript rewrite implementation
var _ NumscriptRuntime = (*DefaultInterpreterMachineAdapter)(nil)

type DefaultInterpreterMachineAdapter struct {
	parseResult  numscript.ParseResult
	featureFlags map[string]struct{}
}

func NewDefaultInterpreterMachineAdapter(parseResult numscript.ParseResult, featureFlags map[string]struct{}) *DefaultInterpreterMachineAdapter {
	_ = "STUB: not implemented"
	return nil
}

func (d *DefaultInterpreterMachineAdapter) Execute(ctx context.Context, store Store, vars map[string]string) (*NumscriptExecutionResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func castMetadata(numscriptMeta numscript.Metadata) metadata.Metadata {
	_ = "STUB: not implemented"
	return *new(metadata.Metadata)
}

func castAccountsMetadata(numscriptAccountsMetadata numscript.AccountsMetadata) map[string]metadata.Metadata {
	_ = "STUB: not implemented"
	return nil
}
