package attractor

import "testing"

func TestDisplayLinesBreaksAtASpace(t *testing.T) {
	for _, c := range []struct{ in, first, second string }{
		{"", "", ""},
		{"WXYZ 88.5", "WXYZ 88.5", ""},
		{"exactly eighteen c", "exactly eighteen c", ""},
		{"eighteen and then a space", "eighteen and then", "a space"},
		{"exactly eighteen a word", "exactly eighteen a", "word"},
		{"Atotallyunbrokennameof38characterslong", "Atotallyunbrokenna", "meof38characterslo"},
		{"one two three four five six seven eight nine ten", "one two three four", "five six seven eig"},
	} {
		if first, second := DisplayLines(c.in, ReceiverNameChars); first != c.first || second != c.second {
			t.Errorf("%q is on the lines %q and %q, want %q and %q", c.in, first, second, c.first, c.second)
		}
	}
}
