package audiosrc

import "testing"

func TestOwnWordsComeBackAsSaid(t *testing.T) {
	for _, w := range []OwnWord{OwnIdle, OwnStarting, OwnOut, OwnUnclear} {
		if got := OwnWordFromPage([]byte(w.FromPage())); got != w {
			t.Errorf("page said %q, read %q", w, got)
		}
		if got := OwnWordFromServer(w.FromServer()); got != w {
			t.Errorf("server said %q, read %q", w, got)
		}
	}
}

// A page from before the words takes a server's for no audio, and audio is
// never a word.
func TestOwnWordsAreNotAudio(t *testing.T) {
	var r Reassembler
	if p := r.Next(OwnOut.FromServer()); p != nil {
		t.Errorf("the reassembler made %d bytes of audio of a word", len(p))
	}
	for _, x := range [][]float32{nil, {0}, make([]float32, 64), {0.5, -0.5, 1}} {
		if w := OwnWordFromServer(Float32ToBytes(x)); w != "" {
			t.Errorf("%v read as the word %q", x, w)
		}
	}
}
