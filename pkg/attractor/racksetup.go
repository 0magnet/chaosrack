package attractor

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/0magnet/chaosrack/pkg/rackedit"
)

// A setup of the rack: in what order its bays stand and which of them are put away, as the
// rack editor leaves it, and the setups that were saved under a name. The record of the
// order is the one the screws write (bayorder.go), with a mark before a bay that is away.
// Such a bay goes on working.

// bayAwayMark is before the name of a bay that is put away.
const bayAwayMark = "-"

// RackSetupsKey is where the named setups are kept.
const RackSetupsKey = "wasmstuff-racksetups"

// RackSetup is one: the record of the bays, and that of the modules as they were dragged
// (racklayout.Layout). Both are empty for the standard rack.
type RackSetup struct {
	Name    string `json:"name"`
	Bays    string `json:"bays"`
	Modules string `json:"modules,omitempty"`
}

// RackSetups are the named ones, by name.
type RackSetups []RackSetup

// RackSetupsRead are the setups kept as record. What is no record has none.
func RackSetupsRead(record string) (out RackSetups) {
	if json.Unmarshal([]byte(record), &out) != nil {
		return nil
	}
	return out
}

// Record is how they are kept.
func (s RackSetups) Record() string {
	b, err := json.Marshal(s)
	if err != nil {
		return ""
	}
	return string(b)
}

// With is s with one more, in the place of the one of its name. One without a name is not
// taken.
func (s RackSetups) With(one RackSetup) RackSetups {
	one.Name = strings.Join(strings.Fields(one.Name), " ")
	if one.Name == "" {
		return s
	}
	out := append(s.Without(one.Name), one)
	slices.SortFunc(out, func(a, b RackSetup) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}

// Without is s but for the one called name.
func (s RackSetups) Without(name string) RackSetups {
	return slices.DeleteFunc(slices.Clone(s), func(o RackSetup) bool { return o.Name == name })
}

// Named is the one called name.
func (s RackSetups) Named(name string) (one RackSetup, ok bool) {
	i := slices.IndexFunc(s, func(o RackSetup) bool { return o.Name == name })
	if i < 0 {
		return RackSetup{}, false
	}
	return s[i], true
}

// Edited is what a hand doing what in the editor makes of the setup s, whose bays are e, and
// of the named ones.
func (s RackSetup) Edited(e BayEdit, named RackSetups, what, key, to string) (RackSetup, RackSetups) {
	switch what {
	case rackedit.Put:
		e.Put(key, to)
		s.Bays = e.Record()
	case rackedit.Away, rackedit.Back:
		if e.PutAway(key, what == rackedit.Away) {
			s.Bays = e.Record()
		}
	case rackedit.Standard:
		s = RackSetup{}
	case rackedit.Load:
		if one, ok := named.Named(key); ok {
			s = one
		}
	case rackedit.Save:
		one := s
		one.Name = key
		named = named.With(one)
	case rackedit.Forget:
		named = named.Without(key)
	}
	s.Name = ""
	return s, named
}

// Stated has st say which of the named setups s is, and what they are called.
func (s RackSetup) Stated(st *rackedit.State, named RackSetups) {
	st.Setups, st.Standard = []string{}, s == RackSetup{}
	for _, one := range named {
		st.Setups = append(st.Setups, one.Name)
		if one.Bays == s.Bays && one.Modules == s.Modules {
			st.Name = one.Name
		}
	}
}

// BayEdit is the order of the bays as the editor has it.
type BayEdit struct {
	// Keys are the bays, the top one first, and Away those of them that are put away.
	Keys []string
	Away map[string]bool
}

// bayEditOf is the order that the decoded record saved asks for.
func bayEditOf(saved []string) BayEdit {
	e := BayEdit{Away: map[string]bool{}}
	for _, k := range saved {
		name, away := strings.CutPrefix(k, bayAwayMark)
		e.Keys = append(e.Keys, name)
		if away {
			e.Away[name] = true
		}
	}
	return e
}

// Record is how the order is kept.
func (e BayEdit) Record() string {
	out := []string{bayOrderMark}
	for _, k := range e.Keys {
		if e.Away[k] {
			k = bayAwayMark + k
		}
		out = append(out, k)
	}
	return strings.Join(out, ",")
}

// Put has the bay key stand before the bay before, or last where that is none.
func (e *BayEdit) Put(key, before string) {
	if key == before || !slices.Contains(e.Keys, key) {
		return
	}
	keys := slices.DeleteFunc(slices.Clone(e.Keys), func(k string) bool { return k == key })
	at := slices.Index(keys, before)
	if at < 0 {
		at = len(keys)
	}
	e.Keys = slices.Insert(keys, at, key)
}

// PutAway has the bay key put away, or back. The last one on the rack stays.
func (e *BayEdit) PutAway(key string, away bool) bool {
	if !slices.Contains(e.Keys, key) || e.Away[key] == away {
		return false
	}
	if away && e.Shown() < 2 {
		return false
	}
	next := map[string]bool{}
	for k, v := range e.Away {
		if v && k != key {
			next[k] = true
		}
	}
	if away {
		next[key] = true
	}
	e.Away = next
	return true
}

// Shown is how many bays are on the rack.
func (e *BayEdit) Shown() (n int) {
	for _, k := range e.Keys {
		if !e.Away[k] {
			n++
		}
	}
	return n
}

// AsMade reports whether the bays that are put away are those that a rack as it is made
// has away.
func (e *BayEdit) AsMade() bool {
	for _, k := range e.Keys {
		if e.Away[k] != bayAwayAtFirst(k) {
			return false
		}
	}
	return true
}

// Turned is e with the bay key moved by a screw: a place up for dir < 0 and down for
// dir > 0, past any that are put away.
func (e BayEdit) Turned(key string, dir int) BayEdit {
	if !slices.Contains(e.Keys, key) {
		return e
	}
	for range e.Keys {
		at := slices.Index(e.Keys, key)
		passed := e.Keys[(at+max(min(dir, 1), -1)+len(e.Keys))%len(e.Keys)]
		e.Keys = moveBay(e.Keys, at, dir)
		if !e.Away[passed] {
			break
		}
	}
	return e
}
