package wander

// Player runs a source for a rack: a sample at a time while its sound uses it,
// and by the clock while only the picture does. It keeps the last second, so
// a picture shows the source as it is heard, though the samples are made
// ahead.
type Player struct {
	*Source
	// made is how many seconds of it have been made, and set how far the
	// clock is behind that.
	made, set float64
	looking   bool
	kept      [keptMost]keptPlace
	count     int
	since     float64 // seconds since the last place kept
}

type keptPlace struct {
	at float64
	v  [3]float64
}

const (
	keptEvery = 1.0 / 750
	keptMost  = 1024
	// awayMost is the longest the clock may have run on without a look and be
	// followed. After more, a tab was hidden or a machine asleep, and the
	// source goes on from where it was.
	awayMost = 0.5
)

// NewPlayer is a player at the first flow's start.
func NewPlayer() *Player { return &Player{Source: NewSource()} }

func (p *Player) keep() {
	p.kept[p.count%keptMost] = keptPlace{p.made, p.Now()}
	p.count++
}

// Render makes the next n samples for the sound, rate samples a second.
func (p *Player) Render(out *[3][]float32, n int, rate float64) {
	if p.count == 0 {
		p.keep()
	}
	p.Source.Render(out, n, rate)
	each := 1 / rate
	for i := range n {
		p.made += each
		if p.since += each; p.since >= keptEvery {
			p.since = 0
			p.kept[p.count%keptMost] = keptPlace{p.made, [3]float64{float64(out[0][i]), float64(out[1][i]), float64(out[2][i])}}
			p.count++
		}
	}
}

// Look is the outputs at clock, in seconds. While the sound makes the source
// (sounding), what is heard now is ahead seconds before the last sample made;
// otherwise the source is moved on to the clock.
func (p *Player) Look(clock, ahead float64, sounding bool) [3]float64 {
	if p.count == 0 {
		p.keep()
	}
	switch {
	case sounding:
		p.set = p.made - ahead - clock
	case !p.looking || clock+p.set > p.made+awayMost || clock+p.set < p.made-1:
		p.set = p.made - clock
	case clock+p.set > p.made:
		by := clock + p.set - p.made
		p.Advance(by)
		p.made += by
		p.keep()
	}
	p.looking = true
	return p.when(clock + p.set)
}

// Rest is nothing using the source: it stands until something looks again.
func (p *Player) Rest() { p.looking = false }

// when is the outputs at second at of what was made.
func (p *Player) when(at float64) [3]float64 {
	last := p.kept[(p.count-1)%keptMost]
	if at >= last.at {
		if at >= p.made {
			return p.Now()
		}
		return last.v
	}
	for i := p.count - 2; i >= 0 && i > p.count-keptMost; i-- {
		k := p.kept[i%keptMost]
		if k.at > at {
			last = k
			continue
		}
		s := (at - k.at) / (last.at - k.at)
		o := k.v
		for c := range o {
			o[c] += float64(s * (last.v[c] - k.v[c]))
		}
		return o
	}
	return last.v
}
