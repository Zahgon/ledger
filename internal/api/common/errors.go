package common

import (
	"net/http"
)

const (
	ErrConflict            = "CONFLICT"
	ErrInsufficientFund    = "INSUFFICIENT_FUND"
	ErrValidation          = "VALIDATION"
	ErrAlreadyRevert       = "ALREADY_REVERT"
	ErrNoPostings          = "NO_POSTINGS"
	ErrCompilationFailed   = "COMPILATION_FAILED"
	ErrMetadataOverride    = "METADATA_OVERRIDE"
	ErrBulkSizeExceeded    = "BULK_SIZE_EXCEEDED"
	ErrLedgerAlreadyExists = "LEDGER_ALREADY_EXISTS"
	ErrSchemaAlreadyExists = "SCHEMA_ALREADY_EXISTS"
	ErrSchemaNotSpecified  = "SCHEMA_NOT_SPECIFIED"

	ErrInterpreterParse   = "INTERPRETER_PARSE"
	ErrInterpreterRuntime = "INTERPRETER_RUNTIME"

	// v1 only
	ErrScriptCompilationFailed = "COMPILATION_FAILED"
	ErrScriptMetadataOverride  = "METADATA_OVERRIDE"
)

func HandleCommonErrors(w http.ResponseWriter, r *http.Request, err error) {
	_ = "STUB: not implemented"
	return
}

func HandleCommonWriteErrors(w http.ResponseWriter, r *http.Request, err error) {
	_ = "STUB: not implemented"
	return
}

func HandleCommonPaginationErrors(w http.ResponseWriter, r *http.Request, err error) {
	_ = "STUB: not implemented"
	return
}

func InternalServerError(w http.ResponseWriter, r *http.Request, err error) {
	_ = "STUB: not implemented"
	return
}

//nolint:staticcheck
