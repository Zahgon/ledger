package machine

type Asset string

func (Asset) GetType() Type    { _ = "STUB: not implemented"; return *new(Type) }
func (a Asset) String() string { _ = "STUB: not implemented"; return "" }

type HasAsset interface {
	GetAsset() Asset
}

func (a Asset) GetAsset() Asset { _ = "STUB: not implemented"; return *new(Asset) }

func ValidateAsset(ass Asset) error { _ = "STUB: not implemented"; return nil }
