package ledger

import (
	"errors"

	"github.com/formancehq/go-libs/v5/pkg/storage/postgres"
	"github.com/formancehq/numscript"

	"github.com/formancehq/ledger/internal/machine"
)

var ErrNotFound = postgres.ErrNotFound

type ErrTooManyClient = postgres.ErrTooManyClient

// ErrInUsePipeline denotes a pipeline which is actually used
// The client has to retry later if still relevant
type ErrInUsePipeline string

func (e ErrInUsePipeline) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrInUsePipeline) Is(err error) bool { _ = "STUB: not implemented"; return false }

func NewErrInUsePipeline(id string) ErrInUsePipeline {
	_ = "STUB: not implemented"
	return *new(ErrInUsePipeline)
}

type ErrImport struct {
	err error
}

func (i ErrImport) Error() string { _ = "STUB: not implemented"; return "" }

func (i ErrImport) Is(err error) bool { _ = "STUB: not implemented"; return false }

var _ error = (*ErrImport)(nil)

func NewErrImport(err error) ErrImport { _ = "STUB: not implemented"; return *new(ErrImport) }

var _ error = (*ErrInvalidHash)(nil)

type ErrInvalidHash struct {
	logID    uint64
	expected []byte
	got      []byte
}

func (i ErrInvalidHash) Error() string { _ = "STUB: not implemented"; return "" }

var _ error = (*ErrInvalidHash)(nil)

func newErrInvalidHash(logID uint64, got, expected []byte) ErrImport {
	_ = "STUB: not implemented"
	return *new(ErrImport)
}

// todo(waiting): need a more precise underlying error
// notes(gfyrag): Waiting new interpreter
type ErrInsufficientFunds = machine.ErrInsufficientFund

var ErrNoPostings = errors.New("numscript execution returned no postings")

type ErrAlreadyReverted struct {
	id uint64
}

func (e ErrAlreadyReverted) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrAlreadyReverted) Is(err error) bool { _ = "STUB: not implemented"; return false }

var _ error = (*ErrAlreadyReverted)(nil)

func newErrAlreadyReverted(id uint64) ErrAlreadyReverted {
	_ = "STUB: not implemented"
	return *new(ErrAlreadyReverted)
}

type ErrIdempotencyKeyConflict struct {
	ik string
}

func (e ErrIdempotencyKeyConflict) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrIdempotencyKeyConflict) Is(err error) bool { _ = "STUB: not implemented"; return false }

func NewErrIdempotencyKeyConflict(ik string) ErrIdempotencyKeyConflict {
	_ = "STUB: not implemented"
	return *new(ErrIdempotencyKeyConflict)
}

type ErrTransactionReferenceConflict struct {
	reference string
}

func (e ErrTransactionReferenceConflict) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrTransactionReferenceConflict) Is(err error) bool {
	_ = "STUB: not implemented"
	return false
}

func NewErrTransactionReferenceConflict(reference string) ErrTransactionReferenceConflict {
	_ = "STUB: not implemented"
	return *new(ErrTransactionReferenceConflict)
}

type ErrInvalidVars = machine.ErrInvalidVars

// ErrCompilationFailed is used for any errors returned by the numscript interpreter
type ErrCompilationFailed struct {
	err error
}

func (e ErrCompilationFailed) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrCompilationFailed) Is(err error) bool { _ = "STUB: not implemented"; return false }

func newErrCompilationFailed(err error) ErrCompilationFailed {
	_ = "STUB: not implemented"
	return *new(ErrCompilationFailed)
}

type ErrRuntime struct {
	Source string
	numscript.InterpreterError
}

func (e ErrRuntime) Is(err error) bool { _ = "STUB: not implemented"; return false }

func (e ErrRuntime) Unwrap() error { _ = "STUB: not implemented"; return nil }

type ErrParsing struct {
	Source string
	// Precondition: Errors is not empty
	Errors []numscript.ParserError
}

func (e ErrParsing) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrParsing) Is(err error) bool { _ = "STUB: not implemented"; return false }

// ErrMetadataOverride is used when a metadata is defined at numscript level AND at the input level
type ErrMetadataOverride struct {
	key string
}

func (e *ErrMetadataOverride) Error() string { _ = "STUB: not implemented"; return "" }

func (e *ErrMetadataOverride) Is(err error) bool { _ = "STUB: not implemented"; return false }

func newErrMetadataOverride(key string) *ErrMetadataOverride { _ = "STUB: not implemented"; return nil }

// ErrInvalidIdempotencyInput is used when a IK is used with an inputs different from the original one.
// For example, try to use the same IK with a different numscript script will result with that error.
type ErrInvalidIdempotencyInput struct {
	idempotencyKey          string
	expectedIdempotencyHash string
	computedIdempotencyHash string
}

func (e ErrInvalidIdempotencyInput) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrInvalidIdempotencyInput) Is(err error) bool { _ = "STUB: not implemented"; return false }

func newErrInvalidIdempotencyInputs(idempotencyKey, expectedIdempotencyHash, gotIdempotencyHash string) ErrInvalidIdempotencyInput {
	_ = "STUB: not implemented"
	return *new(ErrInvalidIdempotencyInput)
}

type ErrSchemaNotFound struct {
	requestedVersion string
	latestVersion    *string
}

func (e ErrSchemaNotFound) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrSchemaNotFound) Is(err error) bool { _ = "STUB: not implemented"; return false }

func newErrSchemaNotFound(requestedVersion string, latestVersion *string) ErrSchemaNotFound {
	_ = "STUB: not implemented"
	return *new(ErrSchemaNotFound)
}

type ErrSchemaValidationError struct {
	requestedSchema string
	err             error
}

func (e ErrSchemaValidationError) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrSchemaValidationError) Is(err error) bool { _ = "STUB: not implemented"; return false }

func newErrSchemaValidationError(requestedSchema string, err error) ErrSchemaValidationError {
	_ = "STUB: not implemented"
	return *new(ErrSchemaValidationError)
}

type ErrSchemaNotSpecified struct {
	latestVersion string
}

func (e ErrSchemaNotSpecified) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrSchemaNotSpecified) Is(err error) bool { _ = "STUB: not implemented"; return false }

func newErrSchemaNotSpecified(latestVersion string) ErrSchemaNotSpecified {
	_ = "STUB: not implemented"
	return *new(ErrSchemaNotSpecified)
}

type ErrSchemaAlreadyExists struct {
	version string
}

func (e ErrSchemaAlreadyExists) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrSchemaAlreadyExists) Is(err error) bool { _ = "STUB: not implemented"; return false }

func newErrSchemaAlreadyExists(version string) ErrSchemaAlreadyExists {
	_ = "STUB: not implemented"
	return *new(ErrSchemaAlreadyExists)
}

type ErrQueryValidation struct {
	err error
}

func (e ErrQueryValidation) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrQueryValidation) Is(err error) bool { _ = "STUB: not implemented"; return false }

func newErrQueryValidation(err error) ErrQueryValidation {
	_ = "STUB: not implemented"
	return *new(ErrQueryValidation)
}
