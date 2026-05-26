package machine

type Number = *MonetaryInt

func NewNumber(i int64) Number { _ = "STUB: not implemented"; return *new(Number) }

func ParseNumber(s string) (Number, error) { _ = "STUB: not implemented"; return *new(Number), nil }
