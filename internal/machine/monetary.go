package machine

import (
	"math/big"
)

type Monetary struct {
	Asset  Asset        `json:"asset"`
	Amount *MonetaryInt `json:"amount"`
}

func (Monetary) GetType() Type { _ = "STUB: not implemented"; return *new(Type) }

func (m Monetary) String() string { _ = "STUB: not implemented"; return "" }

func (m Monetary) GetAsset() Asset { _ = "STUB: not implemented"; return *new(Asset) }

var Zero = NewMonetaryInt(0)

func ParseMonetary(mon Monetary) error { _ = "STUB: not implemented"; return nil }

type MonetaryInt big.Int

func (MonetaryInt) GetType() Type { _ = "STUB: not implemented"; return *new(Type) }

func (a *MonetaryInt) Add(b *MonetaryInt) *MonetaryInt { _ = "STUB: not implemented"; return nil }

func (a *MonetaryInt) Sub(b *MonetaryInt) *MonetaryInt { _ = "STUB: not implemented"; return nil }

func (a *MonetaryInt) Neg() *MonetaryInt { _ = "STUB: not implemented"; return nil }

func (a *MonetaryInt) OrZero() *MonetaryInt { _ = "STUB: not implemented"; return nil }

func (a *MonetaryInt) Lte(b *MonetaryInt) bool { _ = "STUB: not implemented"; return false }

func (a *MonetaryInt) Gte(b *MonetaryInt) bool { _ = "STUB: not implemented"; return false }

func (a *MonetaryInt) Lt(b *MonetaryInt) bool { _ = "STUB: not implemented"; return false }

func (a *MonetaryInt) Ltz() bool { _ = "STUB: not implemented"; return false }

func (a *MonetaryInt) Gt(b *MonetaryInt) bool { _ = "STUB: not implemented"; return false }

func (a *MonetaryInt) Eq(b *MonetaryInt) bool { _ = "STUB: not implemented"; return false }

func (a *MonetaryInt) Equal(b *MonetaryInt) bool { _ = "STUB: not implemented"; return false }

func (a *MonetaryInt) Cmp(b *MonetaryInt) int { _ = "STUB: not implemented"; return 0 }

func (a *MonetaryInt) Uint64() uint64 { _ = "STUB: not implemented"; return 0 }

func (a *MonetaryInt) String() string { _ = "STUB: not implemented"; return "" }

func (a *MonetaryInt) UnmarshalJSON(b []byte) error { _ = "STUB: not implemented"; return nil }

func (a *MonetaryInt) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (a *MonetaryInt) MarshalText() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (a *MonetaryInt) UnmarshalText(b []byte) error { _ = "STUB: not implemented"; return nil }

func (a *MonetaryInt) ToBigInt() *big.Int { _ = "STUB: not implemented"; return nil }

func NewMonetaryInt(i int64) *MonetaryInt { _ = "STUB: not implemented"; return nil }

func NewMonetaryIntFromBigInt(v *big.Int) *MonetaryInt { _ = "STUB: not implemented"; return nil }

func ParseMonetaryInt(s string) (*MonetaryInt, error) { _ = "STUB: not implemented"; return nil, nil }
