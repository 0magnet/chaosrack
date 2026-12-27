package attractor

import "testing"

// Links from when the Rutt-Etra had a COL of its own open in the colors they had.
func TestRuttEtraColorOfOldLinks(t *testing.T) {
	for _, c := range []struct{ old, now string }{
		{"#ruttetra&p.rutt-color=1", "#ruttetra&gs=14"},
		{"#ruttetra&p.rutt-color=0&gs=1&gc=8", "#ruttetra&gs=1&gc=8"},
		{"#ruttetra&gs=1&gc=8&p.rutt-color=1&lw=2", "#ruttetra&gc=8&lw=2&gs=14"},
		{"#ruttetra&gc=8&p.rutt-color=1&p.rutt-src=1", "#ruttetra&p.rutt-src=1&gs=15&gc=4"},
		{"#ruttetra&gc=8&lw=2", "#ruttetra&gc=8&lw=2"},
		{"ruttetra", "ruttetra"},
	} {
		if got := migrateHash(c.old); got != c.now {
			t.Errorf("%s: %s, want %s", c.old, got, c.now)
		}
	}
}
