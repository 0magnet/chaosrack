package listen

import (
	"math"
	"sort"
)

// Comparison is the notes sent against what was heard: each sent note
// matched to the onset heard for it, how late it was, and whether its pitch
// was heard; the notes with no onset; and the onsets no note was sent for.
type Comparison struct {
	Matched []Match `json:"matched"`
	Missing []Sent  `json:"missing"`
	Extra   []Onset `json:"extra"`
	// LateMeanMS is the mean of the matched notes' lateness, and LateMaxMS
	// the largest by size, in milliseconds; early is negative.
	LateMeanMS float64 `json:"late_mean_ms"`
	LateMaxMS  float64 `json:"late_max_ms"`
	// PitchMissed counts the matched notes, drums aside, whose pitch class
	// was not among the pitches heard at their onset.
	PitchMissed int `json:"pitch_missed"`
}

// Match is a sent note and the onset heard for it.
type Match struct {
	Key    int     `json:"key"`
	Sent   float64 `json:"sent"`
	Heard  float64 `json:"heard"`
	LateMS float64 `json:"late_ms"`
	// PitchHeard is whether the note's pitch class was heard at the onset;
	// nil for a drum.
	PitchHeard *bool `json:"pitch_heard,omitempty"`
}

// chordSpread is how far apart notes sent together may be and still share
// one onset.
const chordSpread = 0.005

// Compare matches each note sent to the nearest onset heard within
// matchWindow, notes sent together sharing one, each onset taken once.
func Compare(sent []Sent, onsets []Onset, notes []Note) Comparison {
	out := Comparison{Matched: []Match{}, Missing: []Sent{}, Extra: []Onset{}}
	ss := append([]Sent(nil), sent...)
	sort.SliceStable(ss, func(i, j int) bool { return ss[i].At < ss[j].At })
	used := make([]bool, len(onsets))
	var lateSum float64
	for i := 0; i < len(ss); {
		j := i + 1
		for j < len(ss) && ss[j].At-ss[i].At <= chordSpread {
			j++
		}
		group := ss[i:j]
		best, bestD := -1, matchWindow
		for k, o := range onsets {
			if d := math.Abs(o.At - group[0].At); !used[k] && d <= bestD {
				best, bestD = k, d
			}
		}
		if best < 0 {
			out.Missing = append(out.Missing, group...)
			i = j
			continue
		}
		used[best] = true
		heard := onsets[best].At
		for _, s := range group {
			m := Match{Key: s.Key, Sent: s.At, Heard: heard, LateMS: (heard - s.At) * 1000}
			if !s.Drum {
				ok := pitchClassHeard(notes, heard, s.Key)
				m.PitchHeard = &ok
				if !ok {
					out.PitchMissed++
				}
			}
			lateSum += m.LateMS
			if math.Abs(m.LateMS) > math.Abs(out.LateMaxMS) {
				out.LateMaxMS = m.LateMS
			}
			out.Matched = append(out.Matched, m)
		}
		i = j
	}
	if len(out.Matched) > 0 {
		out.LateMeanMS = lateSum / float64(len(out.Matched))
	}
	for k, o := range onsets {
		if !used[k] {
			out.Extra = append(out.Extra, o)
		}
	}
	return out
}

// pitchClassHeard reports whether a note heard from the onset at at has
// key's pitch class.
func pitchClassHeard(notes []Note, at float64, key int) bool {
	for _, n := range notes {
		if math.Abs(n.At-at) < 1e-6 && ((n.Key-key)%12+12)%12 == 0 {
			return true
		}
	}
	return false
}
