package rackmcp

import "testing"

func TestCaptionOfChecksAndFillsIn(t *testing.T) {
	c, err := captionOf(CaptionSetArgs{Text: "  hello  "})
	if err != nil || c.Text != "hello" || c.Position != "bottom" || c.Size != 1 {
		t.Fatalf("defaults: %+v %v", c, err)
	}
	for _, a := range []CaptionSetArgs{
		{Text: "x", Position: "left"},
		{Text: "x", Size: 9},
		{Text: "x", Seconds: -1},
	} {
		if _, err := captionOf(a); err == nil {
			t.Errorf("%+v was taken", a)
		}
	}
}
