package machine

type Type byte

const (
	TypeAccount   = Type(iota + 1) // address of an account
	TypeAsset                      // name of an asset
	TypeNumber                     // 64bit unsigned integer
	TypeString                     // string
	TypeMonetary                   // [asset number]
	TypePortion                    // rational number between 0 and 1 both inclusive
	TypeAllotment                  // list of portions
	TypeAmount                     // either ALL or a SPECIFIC number
	TypeFunding                    // (asset, []{amount, account})
)

func (t Type) String() string { _ = "STUB: not implemented"; return "" }

type Value interface {
	GetType() Type
}

type String string

func (String) GetType() Type    { _ = "STUB: not implemented"; return *new(Type) }
func (s String) String() string { _ = "STUB: not implemented"; return "" }

func ValueEquals(lhs, rhs Value) bool { _ = "STUB: not implemented"; return false }
