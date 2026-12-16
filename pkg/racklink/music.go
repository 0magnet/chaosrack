package racklink

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/0magnet/chaosrack/pkg/notesched"
)

// The calls an agent plays music on a page with (pkg/rackmcp's notes_play,
// midi_play, midi_stop, drum_hit and notes_stop).
const (
	OpNotesPlay = "notesplay"
	OpNotesStop = "notesstop"
	OpMIDIPlay  = "midiplay"
	OpMIDIStop  = "midistop"
	OpDrumHit   = "drumhit"
)

// PageMusician is what a page offers to play notes, MIDI files and drums.
// A page built before these were added answers them "no operation".
type PageMusician interface {
	NotesPlay(notes []notesched.Note) error
	NotesStop() error
	MIDIPlay(name string, data []byte) (float64, error)
	MIDIStop() error
	DrumHit(note, vel int) error
}

type midiArgs struct {
	Name string `json:"name"`
	Data string `json:"data"` // base64
}

type midiAnswer struct {
	Length float64 `json:"length"`
}

type drumArgs struct {
	Note     int `json:"note"`
	Velocity int `json:"velocity"`
}

// answerMusician answers the music calls, and reports false for any other op.
func answerMusician(rack PageRack, r Request) (json.RawMessage, bool, error) {
	switch r.Op {
	case OpNotesPlay, OpNotesStop, OpMIDIPlay, OpMIDIStop, OpDrumHit:
	default:
		return nil, false, nil
	}
	m, ok := rack.(PageMusician)
	if !ok {
		return nil, true, fmt.Errorf("racklink: no operation %q", r.Op)
	}
	switch r.Op {
	case OpNotesPlay:
		var notes []notesched.Note
		if err := json.Unmarshal(r.Args, &notes); err != nil {
			return nil, true, err
		}
		return nil, true, m.NotesPlay(notes)
	case OpNotesStop:
		return nil, true, m.NotesStop()
	case OpMIDIPlay:
		var a midiArgs
		if err := json.Unmarshal(r.Args, &a); err != nil {
			return nil, true, err
		}
		data, err := base64.StdEncoding.DecodeString(a.Data)
		if err != nil {
			return nil, true, err
		}
		length, err := m.MIDIPlay(a.Name, data)
		if err != nil {
			return nil, true, err
		}
		b, err := json.Marshal(midiAnswer{Length: length})
		return b, true, err
	case OpMIDIStop:
		return nil, true, m.MIDIStop()
	default:
		var a drumArgs
		if err := json.Unmarshal(r.Args, &a); err != nil {
			return nil, true, err
		}
		return nil, true, m.DrumHit(a.Note, a.Velocity)
	}
}

// NotesPlay plays notes on the page, their times in seconds from now.
func (cl *Client) NotesPlay(notes []notesched.Note) error {
	return cl.play(OpNotesPlay, notes, nil)
}

// NotesStop stops the notes sent that have not yet sounded.
func (cl *Client) NotesStop() error { return cl.play(OpNotesStop, nil, nil) }

// MIDIPlay plays a Standard MIDI File in the page's Player, and says how
// long it is in seconds.
func (cl *Client) MIDIPlay(name string, data []byte) (float64, error) {
	var a midiAnswer
	err := cl.play(OpMIDIPlay, midiArgs{Name: name, Data: base64.StdEncoding.EncodeToString(data)}, &a)
	return a.Length, err
}

// MIDIStop stops the page's Player and the notes sent.
func (cl *Client) MIDIStop() error { return cl.play(OpMIDIStop, nil, nil) }

// DrumHit strikes a General MIDI drum on the page's Drums.
func (cl *Client) DrumHit(note, vel int) error {
	return cl.play(OpDrumHit, drumArgs{Note: note, Velocity: vel}, nil)
}
