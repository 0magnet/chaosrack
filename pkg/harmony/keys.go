package harmony

import "github.com/0magnet/chaosrack/pkg/acoustics"

// The keys of the rack's own Keys, which need no hearing: a key pressed is a
// note at once, however short the press, and the chord is the keys held.

const (
	keysJoin = 0.25 // seconds within which another key joins the chord struck
	keysRing = 0.6  // after the last key, what still rings is no new chord
)

// keysPressed is what a Listener was told of the Keys.
type keysPressed struct {
	held, struck map[int]bool // MIDI keys: down now, and gone down since the last Advance
	down         bool         // any of them, in the last Advance
	since        float64      // seconds since a key was down
	stood        float64      // and since the newest was struck
	joined       bool
}

// Press tells the Listener which of the rack's keys are down, as MIDI keys:
// once a frame. A key let go again between two frames is in struck.
func (l *Listener) Press(held, struck []int) {
	k := &l.keys
	was := k.held
	k.held = make(map[int]bool, len(held))
	if k.struck == nil {
		k.struck = map[int]bool{}
	}
	for _, m := range held {
		k.held[m] = true
		if !was[m] {
			k.struck[m] = true
		}
	}
	for _, m := range struck {
		k.struck[m] = true
	}
}

// Joined reports whether the chord that settled last only added to the one
// before, quickly: a chord rolled, not two.
func (l *Listener) Joined() bool { return l.keys.joined }

// Keyed reports whether the chord now is of keys pressed.
func (l *Listener) Keyed() bool { return l.keys.down || l.keys.since < keysRing }

// keysTake puts the keys down among the notes heard, and reports whether one
// was struck.
func (l *Listener) keysTake(dt float64, target *[Classes]float64, doubt *[Classes]bool, lowest *int) bool {
	k := &l.keys
	k.since += dt
	k.stood += dt
	if len(k.held)+len(k.struck) == 0 {
		k.down = false
		return false
	}
	low := 1 << 30
	press := func(m int) {
		c := (m%Classes + Classes) % Classes
		target[c], doubt[c], l.proven[c], l.Level[c] = 1, false, proofTime, 1
		if i := m - acoustics.NoteLow; i >= 0 && i < KeyCount {
			l.heard[i], l.Keys[i] = 1, 1
		}
		low = min(low, m)
	}
	for m := range k.held {
		press(m)
	}
	fresh := len(k.struck) > 0
	for m := range k.struck {
		press(m)
	}
	for low < acoustics.NoteLow {
		low += Classes
	}
	*lowest = low - acoustics.NoteLow
	k.down, k.since = true, 0
	return fresh
}

// keysChord is the chord of the keys down, and whether keys are what the chord
// is of now. fresh is that one was just struck.
func (l *Listener) keysChord(fresh bool) (settled, keyed bool) {
	k := &l.keys
	if !k.down {
		if k.since >= keysRing {
			return false, false
		}
		// Let go: what rings on is the chord that was, dying away.
		for c := range l.on {
			l.on[c] = l.on[c] && l.chord[c]
		}
		l.pending, l.held = l.on, 0
		if l.on == ([Classes]bool{}) {
			l.chord, l.Lowest, l.LowestKey = l.on, -1, -1
			k.since = keysRing
		}
		return false, true
	}
	if !fresh {
		return false, true
	}
	var now [Classes]bool
	for m := range k.held {
		now[(m%Classes+Classes)%Classes] = true
	}
	for m := range k.struck {
		now[(m%Classes+Classes)%Classes] = true
	}
	clear(k.struck)
	k.joined = k.stood < keysJoin
	for c, on := range l.chord {
		k.joined = k.joined && (!on || now[c])
	}
	k.stood = 0
	l.chord, l.on, l.pending, l.held = now, now, now, 0
	return true, true
}

// passed reports whether the chord before the one that has just settled, which
// stood so long, was only on the way to it.
func (l *Listener) passed(stood float64) bool {
	if l.keys.down {
		return l.keys.joined
	}
	return stood < passingTime
}

// Press tells the torus which of the rack's keys are down (Listener.Press).
func (t *Torus) Press(held, struck []int) { t.Listener.Press(held, struck) }

// Press tells the sphere the same.
func (s *Sphere) Press(held, struck []int) { s.Listener.Press(held, struck) }
