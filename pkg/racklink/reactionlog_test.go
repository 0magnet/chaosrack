package racklink

import (
	"strings"
	"testing"
)

func TestTheReactionLogKeepsWhatWasSaid(t *testing.T) {
	var l ReactionLog
	if l.Add(ReactionNote, "  ", 1) {
		t.Error("a note that says nothing is kept")
	}
	if !l.Add("up", "", 1) || !l.Add(ReactionNote, strings.Repeat("é", 300), 2) {
		t.Fatal("a reaction is not kept")
	}
	got := l.Since(1.5, 3)
	if got.Now != 3 || len(got.Reactions) != 1 || len([]rune(got.Reactions[0].Note)) != ReactionNoteMax {
		t.Errorf("since 1.5: %+v", got)
	}
	for range 2 * reactionsKept {
		l.Add("more", "", 4)
	}
	if n := len(l.Since(0, 5).Reactions); n != reactionsKept {
		t.Errorf("%d reactions kept, want %d", n, reactionsKept)
	}
}
