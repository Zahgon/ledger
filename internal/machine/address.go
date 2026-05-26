package machine

// Address represents an address in the machine's resources, which include
// constants (literals) and variables passed to the program
type Address uint16

func NewAddress(x uint16) Address { _ = "STUB: not implemented"; return *new(Address) }

func (a Address) ToBytes() []byte { _ = "STUB: not implemented"; return nil }

type Addresses []Address

func (a Addresses) Len() int { _ = "STUB: not implemented"; return 0 }

func (a Addresses) Less(i, j int) bool { _ = "STUB: not implemented"; return false }

func (a Addresses) Swap(i, j int) { _ = "STUB: not implemented"; return }
