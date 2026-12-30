package preset

import "strings"

// BankKey is where the patch memories are kept, and BankSlots how many there are.
const (
	BankKey   = "wasmstuff-patchbank"
	BankSlots = 8
)

// Bank is the patch memories: a serialized state each, "" for an empty one.
type Bank [BankSlots]string

// BankDecode reads what BankKey holds.
func BankDecode(s string) (b Bank) {
	copy(b[:], strings.Split(s, fieldSep))
	return b
}

// Encode is the bank as BankKey holds it.
func (b Bank) Encode() string { return strings.Join(b[:], fieldSep) }
