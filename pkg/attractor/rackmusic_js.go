//go:build js && wasm && !canvasonly

package attractor

import (
	"errors"
	"fmt"

	"github.com/0magnet/chaosrack/pkg/drumkit"
	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/racklink"
)

// What the page offers an agent to play music with over the rack link
// (racklink.PageMusician, pkg/rackmcp's notes_play and the rest).
var _ racklink.PageMusician = inPageRack{}

// errNoAudio is the answer while the page has no audio context to play on.
var errNoAudio = errors.New("the page has no audio yet")

// NotesPlay plays notes, their times in seconds from now, on the Keys and
// (channel 10) the Drums.
func (inPageRack) NotesPlay(notes []notesched.Note) error {
	if !player.playNotes(notes) {
		return errNoAudio
	}
	return nil
}

// NotesStop stops the notes sent that have not yet sounded.
func (inPageRack) NotesStop() error {
	if player.notes != nil {
		player.notes.Stop()
	}
	if sharedAudioCtx.Truthy() {
		player.wholeCancel(sharedAudioCtx.Get("currentTime").Float())
	}
	return nil
}

// MIDIPlay plays a Standard MIDI File in the Player from its start.
func (inPageRack) MIDIPlay(name string, data []byte) (float64, error) {
	return player.play(name, data)
}

// MIDIStop stops the Player and the notes sent.
func (inPageRack) MIDIStop() error {
	player.halt()
	return nil
}

// DrumHit strikes a drum now.
func (inPageRack) DrumHit(note, vel int) error {
	if _, ok := drumkit.HitOf(note); !ok {
		return fmt.Errorf("no drum on note %d", note)
	}
	if !drums.hit(note, min(max(vel, 1), 127)) {
		return errNoAudio
	}
	return nil
}
