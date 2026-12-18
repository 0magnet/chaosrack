//go:build js && wasm && !canvasonly

package attractor

import "testing"

// The readout setter formats a knob's number in JavaScript (fastSource
// readoutMirror), so its readoutText must write what Go's does.
func TestReadoutTextJSIsGos(t *testing.T) {
	jsReadout := fastDOM().Get("readoutText")
	for _, in := range []string{
		"043.0", "0.500", "-012.5", "+0.02", "000", "-173.0", "", "0", ".5",
		"!12.5", "!0.0", "!!3", " 042 ", "\t-07\n", "00.0", "-0", "+",
		"-", "123456789", "1e-6", "0x1", "\u00a0 5 \u3000", "\u00e90",
		"0\u00e9", "\u22125", "12.34567890",
	} {
		want := readoutText(in)
		if got := jsReadout.Invoke(in, bankValChars).String(); got != want {
			t.Errorf("readoutText(%q): JavaScript %q, Go %q", in, got, want)
		}
	}
}
