package ledger

type ErrInvalidLedgerName struct {
	err  error
	name string
}

func (e ErrInvalidLedgerName) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrInvalidLedgerName) Is(err error) bool { _ = "STUB: not implemented"; return false }

func newErrInvalidLedgerName(name string, err error) ErrInvalidLedgerName {
	_ = "STUB: not implemented"
	return *new(ErrInvalidLedgerName)
}

type ErrInvalidBucketName struct {
	err    error
	bucket string
}

func (e ErrInvalidBucketName) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrInvalidBucketName) Is(err error) bool { _ = "STUB: not implemented"; return false }

func newErrInvalidBucketName(bucket string, err error) ErrInvalidBucketName {
	_ = "STUB: not implemented"
	return *new(ErrInvalidBucketName)
}

// ErrPipelineAlreadyExists denotes a pipeline already created
// The store is in charge of returning this error on a failing call on Store.CreatePipeline
type ErrPipelineAlreadyExists PipelineConfiguration

func (e ErrPipelineAlreadyExists) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrPipelineAlreadyExists) Is(err error) bool { _ = "STUB: not implemented"; return false }

func NewErrPipelineAlreadyExists(pipelineConfiguration PipelineConfiguration) ErrPipelineAlreadyExists {
	_ = "STUB: not implemented"
	return *new(ErrPipelineAlreadyExists)
}

type ErrPipelineNotFound string

func (e ErrPipelineNotFound) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrPipelineNotFound) Is(err error) bool { _ = "STUB: not implemented"; return false }

func NewErrPipelineNotFound(id string) ErrPipelineNotFound {
	_ = "STUB: not implemented"
	return *new(ErrPipelineNotFound)
}

type ErrAlreadyStarted string

func (e ErrAlreadyStarted) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrAlreadyStarted) Is(err error) bool { _ = "STUB: not implemented"; return false }

func NewErrAlreadyStarted(id string) ErrAlreadyStarted {
	_ = "STUB: not implemented"
	return *new(ErrAlreadyStarted)
}

type ErrInvalidSchema struct {
	err error
}

func (e ErrInvalidSchema) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrInvalidSchema) Is(err error) bool { _ = "STUB: not implemented"; return false }

func NewErrInvalidSchema(err error) ErrInvalidSchema {
	_ = "STUB: not implemented"
	return *new(ErrInvalidSchema)
}

type ErrInvalidAccount struct {
	path            []string
	segment         string
	hasSubsegments  bool
	patternMismatch bool
}

func (e ErrInvalidAccount) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrInvalidAccount) Is(err error) bool { _ = "STUB: not implemented"; return false }
