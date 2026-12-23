package rackmcp

import "testing"

func TestCaptionOfChecksAndFillsIn(t *testing.T) {
	c, err := CaptionOf(CaptionSetArgs{Text: "  hello  "})
	if err != nil || c.Text != "hello" || c.Position != "bottom" || c.Size != 1 {
		t.Fatalf("defaults: %+v %v", c, err)
	}
	for _, a := range []CaptionSetArgs{
		{Text: "x", Position: "left"},
		{Text: "x", Size: 9},
		{Text: "x", Seconds: -1},
	} {
		if _, err := CaptionOf(a); err == nil {
			t.Errorf("%+v was taken", a)
		}
	}
}

func TestCaptionQuotesCurl(t *testing.T) {
	for in, want := range map[string]string{
		"it's Thomas' knot":    "it’s Thomas’ knot",
		"the '80s rock'n'roll": "the ‘80s rock’n’roll",
		"a ' alone":            "a ' alone",
		"no quotes":            "no quotes",
	} {
		if got := captionQuotesCurl(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}
