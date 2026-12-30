package rackhost

import (
	"fmt"
	"io"
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/smf"
)

// The MIDI file player: a song's notes handed to the Keys and the Drums as
// the samples are made, each on the sample it falls on (pkg/notesched).
// Channel 10 is the Drums, every other channel the Keys. Notes sent one at a
// time (NotesPlay, NotePlay) play on a second transport of their own, so an
// agent can play over a song.

// playerControls are the Player module's controls.
const (
	playerPlay = "mp-play"
	playerLoop = "mp-loop"
	playerRate = "mp-rate"
	playerStop = "mp-stop"
	playerPos  = "mp-pos-led"
)

// player is the song and the notes sent, and the clock both run on.
type player struct {
	song  *notesched.Transport
	notes *notesched.Transport
	name  string
	file  []byte // the song as it was read
	clock int64  // samples made since the rack started
}

// now is the player's clock in seconds.
func (p *player) now() float64 { return float64(p.clock) / sampleRate }

// playing reports whether either transport plays.
func (p *player) playing() bool {
	return p.song != nil && p.song.Playing() || p.notes != nil && p.notes.Playing()
}

// due starts every note due in the next n samples on the Keys and the
// Drums, and moves the clock past them. Called with the sound's lock held.
func (s *sound) due(n int) {
	p := &s.player
	now := p.now()
	until := now + float64(n)/sampleRate
	for _, t := range []*notesched.Transport{p.song, p.notes} {
		if t == nil {
			continue
		}
		for _, d := range t.Due(until) {
			wait := max(int(math.Round((d.At-now)*sampleRate)), 0)
			at := p.clock + int64(wait)
			if d.Channel == notesched.DrumChannel {
				ok := s.drumStruck(d.Key, d.Velocity, wait, false)
				why := ""
				if !ok {
					why = "the kit has no sound for note " + strconv.Itoa(d.Key)
				}
				s.observed.voiceLogged(d, at, ok, why)
				continue
			}
			s.keys.stolen = s.keys.stolen[:0]
			s.keys.play(d.Key, d.Velocity, wait, int(math.Round(d.Dur*sampleRate)))
			for _, m := range s.keys.stolen {
				s.observed.voiceStolen(m, at)
			}
			s.observed.voiceLogged(d, at, true, "")
		}
	}
	p.clock += int64(n)
}

// songNotes is a parsed file's notes for a transport.
func songNotes(s smf.Song) []notesched.Note {
	out := make([]notesched.Note, len(s.Notes))
	for i, n := range s.Notes {
		out[i] = notesched.Note{Start: n.Start, Dur: n.Dur, Channel: n.Channel, Key: n.Key, Velocity: n.Velocity}
	}
	return out
}

// MIDILoad loads a Standard MIDI File into the player, stopped at its start,
// and says how long it is.
func (r *Rack) MIDILoad(name string, data []byte) (float64, error) {
	f, err := smf.Parse(data)
	if err != nil {
		return 0, err
	}
	song := f.Song()
	if len(song.Notes) == 0 {
		return 0, fmt.Errorf("%s has no notes", name)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.sound
	s.mu.Lock()
	t := notesched.New(songNotes(song), song.Length)
	t.LoopSet(r.value(playerLoop) == "1")
	if rate := r.number(playerRate); rate > 0 {
		t.ScaleSet(rate/100, s.player.now())
	}
	s.player.song, s.player.name, s.player.file = t, name, data
	s.mu.Unlock()
	if _, ok := r.byID[playerPlay]; ok {
		_ = r.set(playerPlay, "0") //nolint:errcheck // the switch is the rack's own
	}
	return t.Length(), nil
}

// MIDIPlay loads a Standard MIDI File and plays it from the start.
func (r *Rack) MIDIPlay(name string, data []byte) (float64, error) {
	length, err := r.MIDILoad(name, data)
	if err != nil {
		return 0, err
	}
	if !r.poweredNow() {
		return 0, errUnpowered
	}
	r.playerStart()
	return length, nil
}

// playerStart starts the song, through the Play switch where the rack has
// one, as a hand would.
func (r *Rack) playerStart() {
	s := r.sound
	r.mu.Lock()
	if _, ok := r.byID[playerPlay]; ok {
		_ = r.set(playerPlay, "1") //nolint:errcheck // the switch is the rack's own
	} else {
		s.mu.Lock()
		if s.player.song != nil {
			s.player.song.Play(s.player.now())
		}
		s.mu.Unlock()
	}
	r.mu.Unlock()
	s.mu.Lock()
	s.touched = true
	s.mu.Unlock()
	s.tell()
}

// MIDIStop stops the song and puts it back at its start, and stops the
// notes sent.
func (r *Rack) MIDIStop() error {
	r.mu.Lock()
	r.playerHalt()
	r.mu.Unlock()
	r.sound.tell()
	return nil
}

// playerHalt stops both transports. Called with r.mu held.
func (r *Rack) playerHalt() {
	s := r.sound
	s.mu.Lock()
	if s.player.song != nil {
		s.player.song.Stop()
	}
	if s.player.notes != nil {
		s.player.notes.Stop()
	}
	s.mu.Unlock()
	if _, ok := r.byID[playerPlay]; ok {
		_ = r.set(playerPlay, "0") //nolint:errcheck // the switch is the rack's own
	}
}

// NotesPlay plays notes, their times in seconds from now, over whatever the
// song is doing: channel 10 (9 counted from zero) on the Drums, the rest on
// the Keys. It replaces notes sent before that have not yet sounded.
func (r *Rack) NotesPlay(notes []notesched.Note) error {
	if !r.poweredNow() {
		return errUnpowered
	}
	s := r.sound
	s.mu.Lock()
	t := notesched.New(notes, 0)
	t.Play(s.player.now())
	s.player.notes = t
	s.touched = true
	s.mu.Unlock()
	s.tell()
	return nil
}

// NotesStop stops the notes sent that have not yet sounded.
func (r *Rack) NotesStop() error {
	s := r.sound
	s.mu.Lock()
	if s.player.notes != nil {
		s.player.notes.Stop()
	}
	s.mu.Unlock()
	s.tell()
	return nil
}

// PlayerState is the song loaded and where it is.
type PlayerState struct {
	Name     string
	Playing  bool
	Loop     bool
	Position float64 // seconds as written
	Length   float64
	Scale    float64
}

// Player is the song loaded and where it is.
func (r *Rack) Player() PlayerState {
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.player.song
	if t == nil {
		return PlayerState{}
	}
	return PlayerState{Name: s.player.name, Playing: t.Playing(), Loop: t.Loop(),
		Position: t.Position(s.player.now()), Length: t.Length(), Scale: t.Scale()}
}

// isPlayerControl reports whether id is one of the Player module's.
func isPlayerControl(id string) bool { return strings.HasPrefix(id, "mp-") }

// playerSet reads one of the Player's controls. Called with r.mu and the
// sound's lock held.
func (r *Rack) playerSet(id string) (more [][2]string) {
	s := r.sound
	p := &s.player
	switch id {
	case playerPlay:
		on := r.value(id) == "1"
		if p.song == nil || s.unpowered {
			if on {
				return [][2]string{{playerPlay, "0"}}
			}
			return nil
		}
		if on {
			p.song.Play(p.now())
			s.touched = true
		} else {
			p.song.Pause(p.now())
		}
	case playerLoop:
		if p.song != nil {
			p.song.LoopSet(r.value(id) == "1")
		}
	case playerRate:
		if p.song != nil {
			p.song.ScaleSet(r.number(id)/100, p.now())
		}
	}
	return nil
}

// showPlayer writes where the song is, and puts the Play switch back once
// the song has ended. Called with r.mu held.
func (r *Rack) showPlayer() {
	st := r.Player()
	if i, ok := r.meters.item[playerPos]; ok {
		r.write(i, notesched.Clock(st.Position))
	}
	if st.Name != "" && !st.Playing && r.value(playerPlay) == "1" {
		_ = r.set(playerPlay, "0") //nolint:errcheck // the switch is the rack's own
	}
}

// NotePlay plays one note now, held dur seconds: channel 10 (9 counted from
// zero) on the Drums, the rest on the Keys. Unlike NotesPlay, it leaves the
// notes sent before it alone, so a chord can come a note at a time.
func (r *Rack) NotePlay(channel, note, vel int, dur float64) error {
	if note < 0 || note > 127 {
		return fmt.Errorf("note %d is not 0 to 127", note)
	}
	if !r.poweredNow() {
		return errUnpowered
	}
	if channel == notesched.DrumChannel {
		return r.DrumHit(note, vel)
	}
	s := r.sound
	s.mu.Lock()
	s.touched = true
	s.keys.play(note, min(max(vel, 1), 127), 0, max(int(math.Round(dur*sampleRate)), 1))
	s.mu.Unlock()
	s.tell()
	return nil
}

// playerLoad is the Player's LOAD, and midiPath this rack's own control for the file,
// which the page asks for with a file picker.
const (
	playerLoad = "mp-load"
	midiPath   = "midi-path"
)

// midiFileMost is the largest MIDI file read.
const midiFileMost = 16 << 20

// midiFileSet is Set for midiPath: the file is read with no lock held.
func (r *Rack) midiFileSet(path string) error {
	if path == "" {
		return nil
	}
	f, err := fileOpen(path)
	if err != nil {
		return fmt.Errorf("%s: %w", midiPath, err)
	}
	defer f.Close() //nolint:errcheck // only read
	data, err := io.ReadAll(io.LimitReader(f, midiFileMost))
	if err != nil {
		return fmt.Errorf("%s: %w", midiPath, err)
	}
	if _, err := r.MIDILoad(filepath.Base(path), data); err != nil {
		return fmt.Errorf("%s: %w", midiPath, err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.set(midiPath, path)
}
