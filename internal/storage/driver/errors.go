package driver

type ErrRollbackDetected struct {
	LastRegisterVersion  int
	LastAvailableVersion int
}

func (e ErrRollbackDetected) Error() string { _ = "STUB: not implemented"; return "" }

func (e ErrRollbackDetected) Is(err error) bool { _ = "STUB: not implemented"; return false }

func newErrRollbackDetected(lastRegisterVersion, lastAvailableVersion int) ErrRollbackDetected {
	_ = "STUB: not implemented"
	return *new(ErrRollbackDetected)
}
