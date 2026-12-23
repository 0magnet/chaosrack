package linedraw

import "math"

// Persistence decides what a frame adds to a Ring: the model's lines put
// through the sweep (the model's turn inside the persistence frame), at
// most a budget of them a frame, taken in turn round the figure. A frame
// whose figure and sweep are the ones last pushed adds nothing, so a still
// model is not stacked on itself. It runs on the CPU: the page and the
// native rack both decide with it, and push what it gives to their Ring.
type Persistence struct {
	cursor  int
	key     uint64
	sweep   [16]float32
	pushed  bool
	staging []float32
	// kept are the pushes the ring holds, for Kept: keptN vertices in all,
	// at most the ring's size.
	kept  []KeptPush
	keptN int
	mode  Mode
}

// KeptPush is one push a Ring holds: when it was traced, the sweep it was
// put through, and its positions in the kept frame, x, y and z a vertex,
// two vertices a line or one a point.
type KeptPush struct {
	Birth     float32
	Sweep     [16]float32
	Positions []float32
}

// PersistGain is how strongly a kept line is added to what is under it.
const PersistGain = 0.55

// Reset forgets what was pushed: the next frame is pushed whole.
func (p *Persistence) Reset() { *p = Persistence{staging: p.staging[:0]} }

// Next is what to push for m posed by sweep at now (seconds), for a ring
// of ringCap vertices whose lines live life seconds at frame seconds a
// frame; nil when nothing is new. The mode is Points for a mesh of points.
func (p *Persistence) Next(m *Mesh, sweep [16]float32, now float32, ringCap int, life, frame float64) ([]float32, Mode) {
	mode := Lines
	if m.Indices == nil && !m.Strip {
		mode = Points
	}
	key := meshKey(m)
	if p.pushed && key == p.key && sweep == p.sweep {
		return nil, mode
	}
	p.key, p.sweep, p.pushed = key, sweep, true
	budget := PushBudget(ringCap, life, frame)
	p.staging, p.cursor = SegmentsAppend(p.staging[:0], m, sweep, now, p.cursor, budget)
	p.keep(mode, sweep, now, ringCap)
	return p.staging, mode
}

// keep notes the push just staged for Kept, dropping the oldest pushes
// past what a ring of ringCap vertices holds.
func (p *Persistence) keep(mode Mode, sweep [16]float32, now float32, ringCap int) {
	if mode != p.mode {
		p.kept, p.keptN, p.mode = p.kept[:0], 0, mode
	}
	n := len(p.staging) / MeshVertex
	if n == 0 {
		return
	}
	xyz := make([]float32, 0, 3*n)
	light := func(i int) float32 { return p.staging[i*MeshVertex+4] }
	for i := range n {
		// A line that a blanked beam went is not drawn, nor kept.
		if first := i &^ 1; mode == Lines && first+1 < n && light(first) <= 0 && light(first+1) <= 0 {
			continue
		}
		xyz = append(xyz, p.staging[i*MeshVertex:i*MeshVertex+3]...)
	}
	if n = len(xyz) / 3; n == 0 {
		return
	}
	p.kept = append(p.kept, KeptPush{Birth: now, Sweep: sweep, Positions: xyz})
	p.keptN += n
	drop := 0
	for drop < len(p.kept)-1 && p.keptN > max(ringCap, 1) {
		p.keptN -= len(p.kept[drop].Positions) / 3
		drop++
	}
	if drop > 0 {
		p.kept = append(p.kept[:0], p.kept[drop:]...)
	}
}

// Kept is what was pushed after since (seconds, as Next's now), oldest
// first, and whether those are lines or points: the lines a front end's
// Ring draws, for an export (pkg/linemesh). The pushes are the
// Persistence's own until the next Next or Reset.
func (p *Persistence) Kept(since float32) (Mode, []KeptPush) {
	i := len(p.kept)
	for i > 0 && p.kept[i-1].Birth > since {
		i--
	}
	return p.mode, p.kept[i:]
}

// meshKey tells figures apart cheaply: their size and a sample of their
// vertices.
func meshKey(m *Mesh) uint64 {
	h := uint64(14695981039346656037)
	mix := func(v uint64) {
		h ^= v
		h *= 1099511628211
	}
	mix(uint64(len(m.Vertices)))
	mix(uint64(len(m.Indices)))
	mix(uint64(m.Points[0])<<32 | uint64(uint32(m.Points[1]))) //nolint:gosec // a hash, wrapping is fine
	for i, light := range m.Lights {
		if light != 0 {
			mix(uint64(i)<<32 | uint64(math.Float32bits(light)))
		}
	}
	n := len(m.Vertices)
	if n == 0 {
		return h
	}
	for _, i := range [...]int{0, 1, 2, n / 3, n / 2, 2 * n / 3, n - 3, n - 2, n - 1} {
		mix(uint64(math.Float32bits(m.Vertices[min(max(i, 0), n-1)])))
	}
	return h
}
