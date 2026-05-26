package ledger

import (
	"math/big"
)

type Posting struct {
	Source      string   `json:"source"`
	Destination string   `json:"destination"`
	Amount      *big.Int `json:"amount"`
	Asset       string   `json:"asset"`
}

func (p Posting) GetSource() string { _ = "STUB: not implemented"; return "" }

func (p Posting) GetDestination() string { _ = "STUB: not implemented"; return "" }

func NewPosting(source string, destination string, asset string, amount *big.Int) Posting {
	_ = "STUB: not implemented"
	return *new(Posting)
}

type Postings []Posting

func (p Postings) Reverse() Postings { _ = "STUB: not implemented"; return *new(Postings) }

func (p Postings) Validate() (int, error) { _ = "STUB: not implemented"; return 0, nil }
