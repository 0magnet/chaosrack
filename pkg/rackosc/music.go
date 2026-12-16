package rackosc

import (
	"errors"
	"fmt"
	"math"
)

// MusicPlayer is a rack that plays notes, drums and MIDI files:
// *rackhost.Rack is one.
type MusicPlayer interface {
	NotePlay(channel, note, vel int, dur float64) error
	DrumHit(note, vel int) error
	MIDIPlay(name string, data []byte) (float64, error)
	MIDIStop() error
}

// noteDurDefault and noteDurMax are a /note's length unless given, and at
// most, in seconds.
const (
	noteDurDefault = 0.5
	noteDurMax     = 60
)

// music answers the music addresses, and reports false for any other:
//
//	/chaosrack/note <note> <vel> [dur]   a note on the Keys, dur seconds
//	/chaosrack/drum <note> <vel>         a General MIDI drum on the Drums
//	/chaosrack/midi/play [blob]          plays a Standard MIDI File, or the one loaded
//	/chaosrack/midi/stop                 stops the Player
func (s *Server) music(path string, args []any) ([]Message, bool, error) {
	switch path {
	case "note", "drum", "midi/play", "midi/stop":
	default:
		return nil, false, nil
	}
	m, ok := s.rack.(MusicPlayer)
	if !ok {
		return nil, true, errors.New("this rack does not play notes")
	}
	switch path {
	case "note", "drum":
		if len(args) < 2 {
			return nil, true, fmt.Errorf("%s takes a note and a velocity", path)
		}
		note, okN := argNumber(args[0])
		vel, okV := argNumber(args[1])
		if !okN || !okV || note < 0 || note > 127 || vel < 1 || vel > 127 {
			return nil, true, errors.New("the note is 0 to 127 and the velocity 1 to 127")
		}
		if path == "drum" {
			return nil, true, m.DrumHit(int(note), int(vel))
		}
		dur := noteDurDefault
		if len(args) > 2 {
			d, ok := argNumber(args[2])
			if !ok || d <= 0 || d > noteDurMax || math.IsNaN(d) {
				return nil, true, fmt.Errorf("the duration is over 0 and at most %d seconds", noteDurMax)
			}
			dur = d
		}
		return nil, true, m.NotePlay(0, int(note), int(vel), dur)
	case "midi/play":
		if len(args) == 0 {
			return nil, true, s.rack.Set("mp-play", "1")
		}
		data, ok := args[0].([]byte)
		if !ok {
			return nil, true, errors.New("midi/play takes the file as a blob, or nothing to play the one loaded")
		}
		length, err := m.MIDIPlay("osc.mid", data)
		if err != nil {
			return nil, true, err
		}
		return []Message{{Address: Prefix + "/midi/length", Args: []any{float32(length)}}}, true, nil
	default:
		return nil, true, m.MIDIStop()
	}
}
