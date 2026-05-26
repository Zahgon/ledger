package machine

type FundingPart struct {
	Amount  *MonetaryInt
	Account AccountAddress
}

func (Funding) GetType() Type { _ = "STUB: not implemented"; return *new(Type) }

func (f Funding) GetAsset() Asset { _ = "STUB: not implemented"; return *new(Asset) }

func (lhs FundingPart) Equals(rhs FundingPart) bool { _ = "STUB: not implemented"; return false }

type Funding struct {
	Asset Asset
	Parts []FundingPart
}

func (lhs Funding) Equals(rhs Funding) bool { _ = "STUB: not implemented"; return false }

func (f Funding) String() string { _ = "STUB: not implemented"; return "" }

func (f Funding) Take(amount *MonetaryInt) (Funding, Funding, error) {
	_ = "STUB: not implemented"
	return *new(Funding), *new(Funding), nil
}

// if this part has excess balance, put it in the remainder & only take what's needed

func (f Funding) TakeMax(amount *MonetaryInt) (Funding, Funding) {
	_ = "STUB: not implemented"
	return *new(Funding), *new(Funding)
}

// if this part has excess balance, put it in the remainder & only take what's needed

func (f Funding) Concat(other Funding) (Funding, error) {
	_ = "STUB: not implemented"
	return *new(Funding), nil
}

func (f Funding) Total() *MonetaryInt { _ = "STUB: not implemented"; return nil }

func (f Funding) Reverse() Funding { _ = "STUB: not implemented"; return *new(Funding) }
