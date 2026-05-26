package ledger

import (
	"github.com/formancehq/go-libs/v5/pkg/types/metadata"
)

const (
	formanceNamespace = "com.formance.spec/"
	revertKey         = "state/reverts"

	MetaTargetTypeAccount     = "ACCOUNT"
	MetaTargetTypeTransaction = "TRANSACTION"
)

func SpecMetadata(name string) string { _ = "STUB: not implemented"; return "" }

func MarkReverts(m metadata.Metadata, txID uint64) metadata.Metadata {
	_ = "STUB: not implemented"
	return *new(metadata.Metadata)
}

func RevertMetadataSpecKey() string { _ = "STUB: not implemented"; return "" }

func ComputeMetadata(key, value string) metadata.Metadata {
	_ = "STUB: not implemented"
	return *new(metadata.Metadata)
}

func RevertMetadata(txID uint64) metadata.Metadata {
	_ = "STUB: not implemented"
	return *new(metadata.Metadata)
}
