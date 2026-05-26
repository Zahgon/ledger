package elasticsearch

type errIncorrectIAMConfiguration struct{}

func (e errIncorrectIAMConfiguration) Error() string { _ = "STUB: not implemented"; return "" }

func (e errIncorrectIAMConfiguration) Is(target error) bool {
	_ = "STUB: not implemented"
	return false
}

func newErrIncorrectIAMConfiguration() error { _ = "STUB: not implemented"; return nil }
