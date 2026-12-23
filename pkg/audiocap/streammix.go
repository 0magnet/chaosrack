//go:build !js

package audiocap

// streamMix is the machine's sound put together from its streams, each
// recorded by itself, so that one can be left out. The recording of the whole
// output beside them keeps the time: for every stretch of it that comes, as
// much of each stream is taken. All of them are cut from the output's own
// cycles, so they keep step, but a cycle's pieces come one after another, and
// a stream may be a piece behind when the whole's comes.
//
// Samples are interleaved stereo.
type streamMix struct {
	streams map[uint32]*streamQueue
	left    float32 // how much of the output is the whole, 1, and the streams, 0
	sum     []float32
}

// streamQueue is one stream's samples not yet used.
type streamQueue struct {
	wait []float32
	// flows is whether it is being taken. It is not until it holds enough
	// that a piece that comes late leaves no hole.
	flows bool
	last  [2]float32 // the last frame used
	// spare is how many frames were over each time lately, and since for how
	// many frames that is counted. What is always over is delay for nothing.
	spare, since int
	calm         int // frames to count before spare ones are dropped
}

const (
	// mixFade is over how many frames the whole and the streams are faded
	// into each other, 5 ms at 48 kHz.
	mixFade = 240
	// mixEdge is over how many frames a stream comes in or goes when it does
	// so in the middle of a sound.
	mixEdge = 48
	// mixCalm is how long a stream must have had frames over before they are
	// dropped, and mixCalmMost the longest that grows to with each hole.
	mixCalm     = 48000
	mixCalmMost = 60 * 48000
)

// open starts a queue for stream index.
func (m *streamMix) open(index uint32) {
	if m.streams == nil {
		m.streams = map[uint32]*streamQueue{}
	}
	m.streams[index] = &streamQueue{calm: mixCalm}
}

func (m *streamMix) close(index uint32) { delete(m.streams, index) }

// add takes samples of stream index.
func (m *streamMix) add(index uint32, p []float32) {
	if q := m.streams[index]; q != nil {
		q.wait = append(q.wait, p...)
	}
}

// next is the output for a stretch of the whole, in place: the streams but
// out, or while whole is set the whole as it came. The one is faded into the
// other when that changes.
func (m *streamMix) next(p []float32, out uint32, whole bool) {
	m.sum = append(m.sum[:0], make([]float32, len(p))...)
	for index, q := range m.streams {
		q.take(m.sum, len(p)/2, index != out)
	}
	to := float32(0)
	if whole {
		to = 1
	}
	if m.left == 1 && whole {
		return
	}
	for i := 0; i+1 < len(p); i += 2 {
		if m.left < to {
			m.left = min(m.left+1.0/mixFade, to)
		} else if m.left > to {
			m.left = max(m.left-1.0/mixFade, to)
		}
		p[i] = m.left*p[i] + (1-m.left)*m.sum[i]
		p[i+1] = m.left*p[i+1] + (1-m.left)*m.sum[i+1]
	}
}

// take uses n frames, adding them to dst if they are wanted.
func (q *streamQueue) take(dst []float32, n int, wanted bool) {
	have := len(q.wait) / 2
	starts := false
	if !q.flows {
		if have < 2*n {
			return
		}
		q.flows, starts = true, true
		q.spare, q.since = have, 0
		// What piled up before it could be used is past.
		q.drop(have - 2*n)
		have = 2 * n
	}
	k := min(have, n)
	if wanted {
		for i := range k {
			g := float32(1)
			if starts && i < mixEdge {
				g = float32(i+1) / mixEdge
			}
			dst[2*i] += g * q.wait[2*i]
			dst[2*i+1] += g * q.wait[2*i+1]
		}
	}
	if k > 0 {
		q.last = [2]float32{q.wait[2*k-2], q.wait[2*k-1]}
	}
	q.drop(k)
	if k < n {
		// Its last sample fades, where to stop dead would click.
		for i := 0; wanted && i < min(n-k, mixEdge); i++ {
			g := 1 - float32(i+1)/mixEdge
			dst[2*(k+i)] += g * q.last[0]
			dst[2*(k+i)+1] += g * q.last[1]
		}
		// It ended, or is behind: it waits for enough again.
		q.flows = false
		q.calm = min(2*q.calm, mixCalmMost)
		return
	}
	q.spare = min(q.spare, have-n)
	if q.since += n; q.since >= q.calm {
		if q.spare >= 2*mixEdge {
			q.skip(q.spare - mixEdge)
		}
		q.spare, q.since = len(q.wait)/2, 0
	}
}

func (q *streamQueue) drop(frames int) {
	q.wait = q.wait[:copy(q.wait, q.wait[2*max(frames, 0):])]
}

// skip drops frames, fading over the cut.
func (q *streamQueue) skip(frames int) {
	if frames <= 0 || len(q.wait)/2 < frames+mixEdge {
		return
	}
	for i := range 2 * mixEdge {
		g := float32(i/2+1) / (mixEdge + 1)
		q.wait[2*frames+i] = (1-g)*q.wait[i] + g*q.wait[2*frames+i]
	}
	q.drop(frames)
}
