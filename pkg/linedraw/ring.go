package linedraw

// Ring is model persistence: the latest lines traced, kept on the GPU in
// the coordinates of the frame they persist in, each with the time it was
// traced. Drawn every frame with the current view, faded by age and added
// to what is there, so a trace builds up into the shape it moves through,
// and turning the view turns all of it rigidly. Memory is bounded: the
// newest Cap vertices overwrite the oldest.
type Ring struct {
	// Cap is how many vertices the ring holds, set before the first Push:
	// two a line, or one a point.
	Cap int
	// Mode is Lines or Points; a Push in the other mode empties the ring.
	Mode Mode

	head    int // the slot the next vertex goes in
	filled  int // slots written, up to Cap
	pushes  []ringPush
	va, buf any
	made    bool
}

// ringPush is one Push: how many vertices, traced when.
type ringPush struct {
	n     int
	birth float32
}

// RingCapDefault is the ring's size where a front end does not choose one:
// 262144 lines, 12 MB of vertices, about a second of a 20000 point trail
// pushed whole, or minutes of a budgeted one (PushBudget).
const RingCapDefault = 2 * 262144

// Len is how many vertices the ring holds now.
func (r *Ring) Len() int { return r.filled }

// Clear empties the ring.
func (r *Ring) Clear() {
	r.head, r.filled, r.pushes = 0, 0, r.pushes[:0]
}

// Spans are the slots written by the pushes traced after since, newest
// last, as at most two runs of [first, first+count) slots: the part
// before the wrap, then the part after it.
func (r *Ring) Spans(since float32) [][2]int {
	n := 0
	for i := len(r.pushes) - 1; i >= 0 && r.pushes[i].birth > since; i-- {
		n += r.pushes[i].n
	}
	n = min(n, r.filled)
	if n <= 0 {
		return nil
	}
	start := r.head - n
	if start >= 0 {
		return [][2]int{{start, n}}
	}
	return [][2]int{{start + r.Cap, -start}, {0, r.head}}
}

// slots places n vertices from the head, wrapping, and moves the head
// past them: the runs of [first, count) they go in.
func (r *Ring) slots(n int) [][2]int {
	if n <= 0 || r.Cap <= 0 {
		return nil
	}
	n = min(n, r.Cap)
	var out [][2]int
	for n > 0 {
		k := min(n, r.Cap-r.head)
		out = append(out, [2]int{r.head, k})
		r.head = (r.head + k) % r.Cap
		r.filled = min(r.filled+k, r.Cap)
		n -= k
	}
	return out
}

// record notes a push of n vertices at birth, dropping notes for what the
// ring no longer holds.
func (r *Ring) record(n int, birth float32) {
	r.pushes = append(r.pushes, ringPush{n: n, birth: birth})
	held := 0
	for i := len(r.pushes) - 1; i >= 0; i-- {
		held += r.pushes[i].n
		if held >= r.Cap {
			r.pushes = append(r.pushes[:0], r.pushes[i:]...)
			return
		}
	}
}

// Push adds vertices, MeshVertex floats each (SegmentsAppend makes them),
// in mode m, to the ring on gl.
func (r *Ring) Push(gl GL, m Mode, vertices []float32) {
	if r.Cap <= 0 {
		r.Cap = RingCapDefault
	}
	if m == Lines && r.Cap%2 == 1 {
		r.Cap--
	}
	if !r.made {
		r.va, r.buf, r.made = gl.VertexArrayNew(), gl.BufferNew(), true
		gl.VertexArrayBind(r.va)
		gl.ArrayAlloc(r.buf, r.Cap*MeshVertex)
		meshAttribs(gl)
		gl.VertexArrayBind(nil)
	}
	if m != r.Mode {
		r.Mode = m
		r.Clear()
	}
	n := len(vertices) / MeshVertex
	if n > r.Cap {
		vertices = vertices[(n-r.Cap)*MeshVertex:]
		n = r.Cap
	}
	if n == 0 {
		return
	}
	birth := vertices[5]
	at := 0
	for _, s := range r.slots(n) {
		gl.ArraySubData(r.buf, s[0]*MeshVertex, vertices[at*MeshVertex:(at+s[1])*MeshVertex])
		at += s[1]
	}
	r.record(n, birth)
}

// Draw draws what was traced after since with the uniforms last set: the
// caller sets Now, Life and Gain and the view in M.
func (r *Ring) Draw(gl GL, since float32) {
	if !r.made {
		return
	}
	gl.VertexArrayBind(r.va)
	for _, s := range r.Spans(since) {
		first, count := s[0], s[1]
		if r.Mode == Lines {
			// Whole lines: a run starts and ends on a pair.
			first += first % 2
			count -= count % 2
		}
		if count > 0 {
			gl.DrawArrays(r.Mode, first, count)
		}
	}
	gl.VertexArrayBind(nil)
}

// Close deletes what the ring made on gl.
func (r *Ring) Close(gl GL) {
	if r.made {
		gl.VertexArrayDelete(r.va)
		gl.BufferDelete(r.buf)
	}
	*r = Ring{Cap: r.Cap}
}

// SegmentsAppend appends to dst the ring vertices of up to most of m's
// lines, or of its points when it has no indices, starting at the from'th
// and wrapping round: each position put through xf, traced at birth. It
// returns dst and where the next call should start.
func SegmentsAppend(dst []float32, m *Mesh, xf [16]float32, birth float32, from, most int) ([]float32, int) {
	st := m.stride()
	n := len(m.Vertices) / st
	vertex := func(i int) {
		x, y, z := Apply(xf, m.Vertices[st*i], m.Vertices[st*i+1], m.Vertices[st*i+2])
		age := float32(0)
		switch {
		case len(m.Ages) == n:
			age = m.Ages[i]
		case st >= 4:
			age = m.Vertices[st*i+3]
		case n > 1:
			age = float32(i) / float32(n-1)
		}
		light := float32(1)
		switch {
		case len(m.Lights) == n:
			light = LightDwell(m.Lights[i])
		case len(m.Dwells) == n:
			light = m.Dwells[i]
		}
		dst = append(dst, x, y, z, age, light, birth)
	}
	if m.Indices != nil {
		lines := len(m.Indices) / 2
		if lines == 0 {
			return dst, 0
		}
		from %= lines
		for k := range min(most, lines) {
			j := (from + k) % lines
			a, b := int(m.Indices[2*j]), int(m.Indices[2*j+1])
			if a >= n || b >= n {
				continue
			}
			vertex(a)
			vertex(b)
		}
		return dst, (from + min(most, lines)) % lines
	}
	lo, hi := max(m.Points[0], 0), min(m.Points[1], n)
	count := hi - lo
	if m.Strip {
		// count-1 lines, each a vertex and the next. A run is contiguous,
		// so the wrap back to the strip's start is not a line.
		lines := count - 1
		if lines <= 0 {
			return dst, 0
		}
		from %= lines
		k := min(most, lines-from)
		for j := from; j < from+k; j++ {
			vertex(lo + j)
			vertex(lo + j + 1)
		}
		return dst, (from + k) % lines
	}
	if count <= 0 {
		return dst, 0
	}
	from %= count
	for k := range min(most, count) {
		vertex(lo + (from+k)%count)
	}
	return dst, (from + min(most, count)) % count
}

// PushBudget is how many lines (or points) a frame may push so the ring
// holds life seconds of them at frame seconds a frame: Cap shared out
// over the frames a line lives, at least 64.
func PushBudget(ringCap int, life, frame float64) int {
	if life <= 0 || frame <= 0 {
		return ringCap / 2
	}
	frames := life / frame
	return max(int(float64(ringCap/2)/frames), 64)
}
