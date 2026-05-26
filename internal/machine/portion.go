package machine

import (
	"math/big"
)

type Portion struct {
	Remaining bool     `json:"remaining"`
	Specific  *big.Rat `json:"specific"`
}

func (Portion) GetType() Type { _ = "STUB: not implemented"; return *new(Type) }

func NewPortionRemaining() Portion { _ = "STUB: not implemented"; return *new(Portion) }

func NewPortionSpecific(r big.Rat) (*Portion, error) { _ = "STUB: not implemented"; return nil, nil }

func ValidatePortionSpecific(p Portion) error { _ = "STUB: not implemented"; return nil }

func (lhs Portion) Equals(rhs Portion) bool { _ = "STUB: not implemented"; return false }

func ParsePortionSpecific(input string) (*Portion, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p Portion) String() string { _ = "STUB: not implemented"; return "" }
