package ledger

type ErrInvalidQuery struct {
	msg string
}

func (e ErrInvalidQuery) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrInvalidQuery) Is(err error) bool { _ = "STUB: not implemented"; return false }

func NewErrInvalidQuery(msg string, args ...any) ErrInvalidQuery {
	_ = "STUB: not implemented"
	return *new(ErrInvalidQuery)
}

type ErrMissingFeature struct {
	feature string
}

func (e ErrMissingFeature) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrMissingFeature) Is(err error) bool { _ = "STUB: not implemented"; return false }

func NewErrMissingFeature(feature string) ErrMissingFeature {
	_ = "STUB: not implemented"
	return *new(ErrMissingFeature)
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

// ErrConcurrentTransaction can be raised in case of conflicting between an import and a single transaction
type ErrConcurrentTransaction struct {
	id uint64
}

func (e ErrConcurrentTransaction) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrConcurrentTransaction) Is(err error) bool { _ = "STUB: not implemented"; return false }

func NewErrConcurrentTransaction(id uint64) ErrConcurrentTransaction {
	_ = "STUB: not implemented"
	return *new(ErrConcurrentTransaction)
}
