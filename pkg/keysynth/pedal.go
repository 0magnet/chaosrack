package keysynth

import (
	"maps"
	"slices"
)

// Pedal is a MIDI keyboard's sustain pedal: while it is down, a key let go
// sounds on until it is up.
type Pedal struct {
	down bool
	kept map[int]bool // the notes let go since it went down
}

// Down reports whether the pedal is down.
func (p *Pedal) Down() bool { return p.down }

// Set puts the pedal down or up, and gives the notes that are let go by it.
func (p *Pedal) Set(down bool) (release []int) {
	p.down = down
	if down || len(p.kept) == 0 {
		return nil
	}
	release = slices.Sorted(maps.Keys(p.kept))
	clear(p.kept)
	return release
}

// Struck is key midi going down, and reports whether the pedal was keeping its
// last note, which is let go first.
func (p *Pedal) Struck(midi int) (release bool) {
	release = p.kept[midi]
	delete(p.kept, midi)
	return release
}

// Keeps is key midi coming up with its note sounding, and reports whether the
// pedal keeps it.
func (p *Pedal) Keeps(midi int) bool {
	if !p.down {
		return false
	}
	if p.kept == nil {
		p.kept = map[int]bool{}
	}
	p.kept[midi] = true
	return true
}

// Forget is every note let go by something else.
func (p *Pedal) Forget() { clear(p.kept) }
