package flame

import (
	"bytes"
	"testing"
	"time"
)

// waits until ok, and fails after a while.
func waits(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(time.Minute); !ok(); time.Sleep(2 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal(what)
		}
	}
}

func (l *Live) atWork() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.working
}

// A flame is there at once, follows a knob, fills in while it is looked at, and
// costs nothing when it is not.
func TestLive(t *testing.T) {
	var l Live
	s, light := ShapeDefault(), white()
	pic, change := l.Show(1, s, light)
	if pic == nil {
		t.Fatal("nothing is shown at once")
	}
	kept := bytes.Clone(pic.Pix)
	s.Turn = 40
	waits(t, "a turned knob made no new picture", func() bool {
		_, now := l.Show(1, s, light)
		return now > change
	})
	waits(t, "the picture did not fill in", func() bool {
		p, _ := l.Show(1, s, light)
		return p.Rect.Dx() == CellWide
	})
	if !bytes.Equal(pic.Pix, kept) {
		t.Error("a picture that was handed out was painted on")
	}
	waits(t, "it works on with nobody looking", func() bool { return !l.atWork() })
}

// A settled picture is whole when it is shown.
func TestLiveSettled(t *testing.T) {
	l := Live{Settled: true}
	pic, _ := l.Show(1, ShapeDefault(), white())
	if pic.Rect.Dx() != CellWide || l.atWork() {
		t.Errorf("a settled picture is %v wide and at work: %v", pic.Rect.Dx(), l.atWork())
	}
}
