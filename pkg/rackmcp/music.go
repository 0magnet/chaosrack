package rackmcp

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/notesched"
)

// MusicPlayer is a rack that plays notes, MIDI files and drums:
// *rackhost.Rack and PageRack are. Channel 10 (9 counted from zero) plays
// the Drums, the rest the Keys.
type MusicPlayer interface {
	NotesPlay(notes []notesched.Note) error
	NotesStop() error
	MIDIPlay(name string, data []byte) (float64, error)
	MIDIStop() error
	DrumHit(note, vel int) error
}

// What one notes_play or midi_play may carry.
const (
	notesMax        = 4096
	notesSpanMax    = 600 // seconds
	midiBytesMax    = 1 << 20
	tempoDefault    = 120
	velocityDefault = 100
	durationDefault = 1 // beat
	channelsCount   = 16
)

// musicTools adds the tools that play music.
func musicTools(s *mcp.Server, p player) {
	mcp.AddTool(s, &mcp.Tool{Name: "notes_play", Description: "Play notes on the rack from now: each a MIDI note (60 is middle C), a velocity 1 to 127 (100 unless given), " +
		"a start in beats at tempo (start_beats) or in milliseconds (start_ms), a duration in beats (duration) or milliseconds (duration_ms), and a channel 1 to 16 (1 unless given). " +
		"Channel 10 plays the Drums on General MIDI's drum map (36 kick, 38 snare, 42 closed hat, 46 open hat, 49 crash, 51 ride), the rest the Keys. " +
		"tempo is beats per minute, 120 unless given. Notes sent replace those sent before that have not sounded yet."}, p.notesPlay)
	mcp.AddTool(s, &mcp.Tool{Name: "notes_stop", Description: "Stop the notes sent by notes_play that have not sounded yet."}, p.notesStop)
	mcp.AddTool(s, &mcp.Tool{Name: "midi_play", Description: "Play a Standard MIDI File (format 0 or 1, up to 1 MiB) in the rack's Player from its start, given as one of: base64 in data, a path on the machine the MCP server runs on, or an http or https url: channel 10 on the Drums, the rest on the Keys. Says how long it is."}, p.midiPlay)
	mcp.AddTool(s, &mcp.Tool{Name: "midi_stop", Description: "Stop the Player and put it back at the file's start, and stop the notes sent."}, p.midiStop)
	mcp.AddTool(s, &mcp.Tool{Name: "drum_hit", Description: "Strike one drum now: a General MIDI percussion note (35 to 81: 36 kick, 38 snare, 42 closed hat, 49 crash) at a velocity 1 to 127 (100 unless given)."}, p.drumHit)
}

// NoteSent is one note of notes_play.
type NoteSent struct {
	Note       int      `json:"note" jsonschema:"the MIDI note, 0 to 127; 60 is middle C"`
	Velocity   int      `json:"velocity,omitempty" jsonschema:"1 to 127, 100 unless given"`
	StartBeats *float64 `json:"start_beats,omitempty" jsonschema:"when it starts, in beats from now at tempo"`
	StartMS    *float64 `json:"start_ms,omitempty" jsonschema:"when it starts, in milliseconds from now"`
	Duration   *float64 `json:"duration,omitempty" jsonschema:"how long it is held, in beats; 1 unless given"`
	DurationMS *float64 `json:"duration_ms,omitempty" jsonschema:"how long it is held, in milliseconds"`
	Channel    int      `json:"channel,omitempty" jsonschema:"1 to 16, 1 unless given; 10 is the Drums"`
}

// NotesPlayArgs is notes_play's input.
type NotesPlayArgs struct {
	Tempo float64    `json:"tempo,omitempty" jsonschema:"beats per minute, 120 unless given"`
	Notes []NoteSent `json:"notes"`
}

// NotesPlayed is notes_play's answer.
type NotesPlayed struct {
	Notes   int     `json:"notes"`
	Seconds float64 `json:"seconds"`
}

// notesOf turns notes_play's notes into the rack's, in seconds.
func notesOf(a NotesPlayArgs) ([]notesched.Note, float64, error) {
	if len(a.Notes) == 0 {
		return nil, 0, errors.New("no notes")
	}
	if len(a.Notes) > notesMax {
		return nil, 0, fmt.Errorf("%d notes; at most %d at once", len(a.Notes), notesMax)
	}
	tempo := a.Tempo
	if tempo == 0 {
		tempo = tempoDefault
	}
	if tempo < 1 || tempo > 1000 {
		return nil, 0, fmt.Errorf("tempo %g is not 1 to 1000 beats per minute", tempo)
	}
	beat := 60 / tempo
	out := make([]notesched.Note, len(a.Notes))
	end := 0.0
	for i, n := range a.Notes {
		if n.Note < 0 || n.Note > 127 {
			return nil, 0, fmt.Errorf("note %d: %d is not 0 to 127", i, n.Note)
		}
		vel := n.Velocity
		if vel == 0 {
			vel = velocityDefault
		}
		if vel < 1 || vel > 127 {
			return nil, 0, fmt.Errorf("note %d: velocity %d is not 1 to 127", i, vel)
		}
		ch := n.Channel
		if ch == 0 {
			ch = 1
		}
		if ch < 1 || ch > channelsCount {
			return nil, 0, fmt.Errorf("note %d: channel %d is not 1 to 16", i, ch)
		}
		var start float64
		switch {
		case n.StartBeats != nil && n.StartMS != nil:
			return nil, 0, fmt.Errorf("note %d: give start_beats or start_ms, not both", i)
		case n.StartBeats != nil:
			start = *n.StartBeats * beat
		case n.StartMS != nil:
			start = *n.StartMS / 1000
		}
		dur := durationDefault * beat
		switch {
		case n.Duration != nil && n.DurationMS != nil:
			return nil, 0, fmt.Errorf("note %d: give duration or duration_ms, not both", i)
		case n.Duration != nil:
			dur = *n.Duration * beat
		case n.DurationMS != nil:
			dur = *n.DurationMS / 1000
		}
		if start < 0 || dur <= 0 || start+dur > notesSpanMax {
			return nil, 0, fmt.Errorf("note %d: it must start from now and end within %d seconds", i, notesSpanMax)
		}
		end = max(end, start+dur)
		out[i] = notesched.Note{Start: start, Dur: dur, Channel: ch - 1, Key: n.Note, Velocity: vel}
	}
	return out, end, nil
}

func (p player) music() (MusicPlayer, error) {
	m, ok := p.r.(MusicPlayer)
	if !ok {
		return nil, errors.New("this rack does not play notes")
	}
	return m, nil
}

func (p player) notesPlay(_ context.Context, _ *mcp.CallToolRequest, a NotesPlayArgs) (*mcp.CallToolResult, NotesPlayed, error) {
	m, err := p.music()
	if err != nil {
		return nil, NotesPlayed{}, err
	}
	notes, end, err := notesOf(a)
	if err != nil {
		return nil, NotesPlayed{}, err
	}
	sent := time.Now()
	if err := m.NotesPlay(notes); err != nil {
		return nil, NotesPlayed{}, err
	}
	p.heard.set(sent, notes)
	return nil, NotesPlayed{Notes: len(notes), Seconds: end}, nil
}

func (p player) notesStop(context.Context, *mcp.CallToolRequest, None) (*mcp.CallToolResult, Done, error) {
	m, err := p.music()
	if err != nil {
		return nil, Done{}, err
	}
	return nil, Done{Done: true}, m.NotesStop()
}

// MIDIPlayArgs is midi_play's input: exactly one of data, path and url.
type MIDIPlayArgs struct {
	Data string `json:"data,omitempty" jsonschema:"the Standard MIDI File, base64"`
	Path string `json:"path,omitempty" jsonschema:"a Standard MIDI File on the machine the MCP server runs on"`
	URL  string `json:"url,omitempty" jsonschema:"an http or https address of a Standard MIDI File, up to 1 MiB"`
	Name string `json:"name,omitempty" jsonschema:"what to call it on the Player; the file's own name for a path or url"`
}

// midiFetchTimeout is how long midi_play waits for a url.
const midiFetchTimeout = 20 * time.Second

// midiBytes is the file a's data, path or url names, and the name it goes by.
func midiBytes(ctx context.Context, a MIDIPlayArgs) ([]byte, string, error) {
	given := 0
	for _, s := range []string{a.Data, a.Path, a.URL} {
		if s != "" {
			given++
		}
	}
	if given != 1 {
		return nil, "", errors.New("give exactly one of data, path and url")
	}
	switch {
	case a.Path != "":
		f, err := os.Open(a.Path)
		if err != nil {
			return nil, "", err
		}
		defer f.Close() //nolint:errcheck // read only
		b, err := readMost(f)
		return b, filepath.Base(a.Path), err
	case a.URL != "":
		u, err := url.Parse(a.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			return nil, "", fmt.Errorf("url %q is not http or https", a.URL)
		}
		ctx, cancel := context.WithTimeout(ctx, midiFetchTimeout)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
		if err != nil {
			return nil, "", err
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, "", err
		}
		defer resp.Body.Close() //nolint:errcheck // read only
		if resp.StatusCode != http.StatusOK {
			return nil, "", fmt.Errorf("%s answered %s", u.Host, resp.Status)
		}
		b, err := readMost(resp.Body)
		return b, path.Base(u.Path), err
	}
	if base64.StdEncoding.DecodedLen(len(a.Data)) > midiBytesMax {
		return nil, "", fmt.Errorf("the file is over %d bytes", midiBytesMax)
	}
	b, err := base64.StdEncoding.DecodeString(a.Data)
	if err != nil {
		return nil, "", fmt.Errorf("data is not base64: %w", err)
	}
	return b, "agent.mid", nil
}

// readMost reads r whole, failing past midiBytesMax.
func readMost(r io.Reader) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, midiBytesMax+1))
	if err == nil && len(b) > midiBytesMax {
		err = fmt.Errorf("the file is over %d bytes", midiBytesMax)
	}
	return b, err
}

// MIDIPlayed is midi_play's answer.
type MIDIPlayed struct {
	Seconds float64 `json:"seconds"`
}

func (p player) midiPlay(ctx context.Context, _ *mcp.CallToolRequest, a MIDIPlayArgs) (*mcp.CallToolResult, MIDIPlayed, error) {
	m, err := p.music()
	if err != nil {
		return nil, MIDIPlayed{}, err
	}
	data, name, err := midiBytes(ctx, a)
	if err != nil {
		return nil, MIDIPlayed{}, err
	}
	if a.Name != "" {
		name = a.Name
	}
	length, err := m.MIDIPlay(name, data)
	if err != nil {
		return nil, MIDIPlayed{}, err
	}
	return nil, MIDIPlayed{Seconds: length}, nil
}

func (p player) midiStop(context.Context, *mcp.CallToolRequest, None) (*mcp.CallToolResult, Done, error) {
	m, err := p.music()
	if err != nil {
		return nil, Done{}, err
	}
	return nil, Done{Done: true}, m.MIDIStop()
}

// DrumHitArgs is drum_hit's input.
type DrumHitArgs struct {
	Note     int `json:"note" jsonschema:"a General MIDI percussion note, 35 to 81"`
	Velocity int `json:"velocity,omitempty" jsonschema:"1 to 127, 100 unless given"`
}

func (p player) drumHit(_ context.Context, _ *mcp.CallToolRequest, a DrumHitArgs) (*mcp.CallToolResult, Done, error) {
	m, err := p.music()
	if err != nil {
		return nil, Done{}, err
	}
	vel := a.Velocity
	if vel == 0 {
		vel = velocityDefault
	}
	if vel < 1 || vel > 127 {
		return nil, Done{}, fmt.Errorf("velocity %d is not 1 to 127", vel)
	}
	return nil, Done{Done: true}, m.DrumHit(a.Note, vel)
}

// Done is the answer of a tool that only acts.
type Done struct {
	Done bool `json:"done"`
}

// Music played in a page, over the rack link.

// NotesPlay plays notes in the page.
func (p PageRack) NotesPlay(notes []notesched.Note) error { return p.Link.NotesPlay(notes) }

// NotesStop stops the notes sent to the page.
func (p PageRack) NotesStop() error { return p.Link.NotesStop() }

// MIDIPlay plays a MIDI file in the page's Player.
func (p PageRack) MIDIPlay(name string, data []byte) (float64, error) {
	return p.Link.MIDIPlay(name, data)
}

// MIDIStop stops the page's Player.
func (p PageRack) MIDIStop() error { return p.Link.MIDIStop() }

// DrumHit strikes a drum on the page's Drums.
func (p PageRack) DrumHit(note, vel int) error { return p.Link.DrumHit(note, vel) }

// noteHeardAfter is how long after its start a note sent is on screen: the
// page's lead on the audio clock (playerStartAhead), its output latency and
// a frame or two.
const noteHeardAfter = 150 * time.Millisecond

// noteHeardWaitMost is the longest a screenshot waits for a note.
const noteHeardWaitMost = 2 * time.Second

// noteHeard is when the first of the notes sent last is heard, so that a
// screenshot taken right after notes_play shows it rather than the frame
// before it.
type noteHeard struct {
	mu sync.Mutex
	at time.Time
}

func (h *noteHeard) set(sent time.Time, notes []notesched.Note) {
	first := notes[0].Start
	for _, n := range notes {
		first = min(first, n.Start)
	}
	h.mu.Lock()
	h.at = sent.Add(time.Duration(first*float64(time.Second)) + noteHeardAfter)
	h.mu.Unlock()
}

// wait waits until that note is heard, at most noteHeardWaitMost.
func (h *noteHeard) wait(ctx context.Context) {
	if h == nil {
		return
	}
	h.mu.Lock()
	d := min(time.Until(h.at), noteHeardWaitMost)
	h.mu.Unlock()
	if d <= 0 {
		return
	}
	select {
	case <-time.After(d):
	case <-ctx.Done():
	}
}
