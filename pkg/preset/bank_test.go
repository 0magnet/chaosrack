package preset

import "testing"

// The memories come back as they were kept, the empty ones too, and nothing kept is
// eight empty ones.
func TestTheBankComesBack(t *testing.T) {
	b := Bank{0: "lorenz&zm=5", 6: "thomas"}
	if got := BankDecode(b.Encode()); got != b {
		t.Errorf("%q comes back as %q", b, got)
	}
	if got := BankDecode(""); got != (Bank{}) {
		t.Errorf("nothing kept is %q", got)
	}
}
