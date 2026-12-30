package racklink

import (
	"strings"
	"sync"
	"time"
)

// The reaction strip's limits, on the page and in the native window.
const (
	// ReactionsShownFor is how long the strip stays after an agent's last call.
	ReactionsShownFor = 10 * time.Minute
	// ReactionNoteMax is the most letters a note has.
	ReactionNoteMax = 200

	reactionsKept = 500
)

// ReactionNote is the Kind of a reaction with a note and no button.
const ReactionNote = "note"

// ReactionButton is one button of the strip: the Kind it gives, its face and its tooltip.
type ReactionButton struct{ Kind, Label, Tip string }

// ReactionButtons are the strip's, left to right. The note's field comes after them.
var ReactionButtons = [...]ReactionButton{
	{"up", "👍", "I like this"},
	{"down", "👎", "I do not like this"},
	{"more", "more of this", "More of this"},
}

// ReactionLog keeps the strip's last presses.
type ReactionLog struct {
	mu   sync.Mutex
	kept []Reaction
}

// Add keeps a reaction of kind with note, at time at of the audio clock. It reports
// false for a note alone that says nothing.
func (l *ReactionLog) Add(kind, note string, at float64) bool {
	note = strings.TrimSpace(note)
	if kind == ReactionNote && note == "" {
		return false
	}
	if letters := []rune(note); len(letters) > ReactionNoteMax {
		note = string(letters[:ReactionNoteMax])
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.kept = append(l.kept, Reaction{At: at, Wall: time.Now().UnixMilli(), Kind: kind, Note: note})
	if over := len(l.kept) - reactionsKept; over > 0 {
		l.kept = l.kept[over:]
	}
	return true
}

// Since is the reactions at or after time at of the audio clock, which is now.
func (l *ReactionLog) Since(at, now float64) Reactions {
	out := Reactions{Now: now, Reactions: []Reaction{}}
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, r := range l.kept {
		if r.At >= at {
			out.Reactions = append(out.Reactions, r)
		}
	}
	return out
}
