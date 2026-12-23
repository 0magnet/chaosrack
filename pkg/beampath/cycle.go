package beampath

// Cycle is a figure's own signal, for one that is a waveform and not only a
// drawing: places evenly in time, gone round and round.
type Cycle struct {
	// Places are X, Y and Z, each from -1 to 1. The last runs on into the first.
	Places []Point
	// Hz is how often a second it goes round at Model Out's SPD 0.
	Hz float64
}

// At is where it is at a part of the way round, from 0 to 1.
func (c Cycle) At(part float64) (out Point) {
	n := len(c.Places)
	if n == 0 {
		return out
	}
	at := part * float64(n)
	i := int(at)
	at -= float64(i)
	a, b := c.Places[i%n], c.Places[(i+1)%n]
	for k := range out {
		out[k] = a[k] + (b[k]-a[k])*at
	}
	return out
}

// Fitted moves the places to swing evenly about 0 and scales them to reach 1,
// all three alike so that the figure keeps its shape on a scope.
func (c Cycle) Fitted() Cycle {
	if len(c.Places) == 0 {
		return c
	}
	low, high := c.Places[0], c.Places[0]
	for _, p := range c.Places {
		for k := range p {
			low[k], high[k] = min(low[k], p[k]), max(high[k], p[k])
		}
	}
	wide := 1e-12
	for k := range low {
		wide = max(wide, (high[k]-low[k])/2)
	}
	for i := range c.Places {
		for k := range low {
			c.Places[i][k] = (c.Places[i][k] - (high[k]+low[k])/2) / wide
		}
	}
	return c
}
