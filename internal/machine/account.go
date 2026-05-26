package machine

type AccountAddress string

func (AccountAddress) GetType() Type    { _ = "STUB: not implemented"; return *new(Type) }
func (a AccountAddress) String() string { _ = "STUB: not implemented"; return "" }

func ValidateAccountAddress(acc AccountAddress) error { _ = "STUB: not implemented"; return nil }
