package machine

import (
	"math/big"
)

type Allotment []big.Rat

func (Allotment) GetType() Type { _ = "STUB: not implemented"; return *new(Type) }

func NewAllotment(portions []Portion) (*Allotment, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// temporary

func (a Allotment) String() string { _ = "STUB: not implemented"; return "" }

func (a Allotment) Allocate(amount *MonetaryInt) []*MonetaryInt {
	_ = "STUB: not implemented"
	return nil
}

// for every part in the allotment, calculate the floored value
