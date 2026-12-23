package attractor

// StrikeLog is the keys struck lately, so that a reader once a frame misses
// none that is let go before it looks.
type StrikeLog struct {
	notes [64]int
	count int // struck since the start
}

// Add has MIDI key midi struck.
func (l *StrikeLog) Add(midi int) {
	l.notes[l.count%len(l.notes)] = midi
	l.count++
}

// Count is where a reader that is to miss what came before starts.
func (l *StrikeLog) Count() int { return l.count }

// Since is what was struck since *read, which it moves on.
func (l *StrikeLog) Since(read *int) (out []int) {
	for i := max(*read, l.count-len(l.notes)); i < l.count; i++ {
		out = append(out, l.notes[i%len(l.notes)])
	}
	*read = l.count
	return out
}
