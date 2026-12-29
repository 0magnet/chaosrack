//go:build !js

package uitool

import "testing"

// The words, the lamps and a number's worth count, and its zeros do not.
func TestHandLooks(t *testing.T) {
	for _, q := range []struct {
		page, window string
		same         bool
	}{
		{`"211000 1e+03" ring **..`, `"211000 1000" ring **..`, true},
		{`"250° 0" ring`, `"254° 0.00" ring`, true},
		{`"359°" ring`, `"002°" ring`, true},
		{`"250°" ring`, `"256°" ring`, false},
		{`"0.50" ring`, `"-0.50" ring`, true},
		{`"1.50" ring`, `"1.60" ring`, false},
		{`"208000 1000" ring`, `"208000" ring`, false},
		{`"rnd" ring *..`, `"rnd" ring .*.`, false},
	} {
		if got := handLooksSame(q.page, q.window); got != q.same {
			t.Errorf("%s and %s are the same: %v", q.page, q.window, got)
		}
	}
}
