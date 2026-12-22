//go:build js && wasm && !canvasonly

package audiosrc

// What an agent observing the page hears when it asks for a point the bus
// makes rather than the speakers (pkg/rackmcp's listen with a source): the
// bus keeps that point as it is drained, each frame, with the audio clock's
// sample of the first one kept.

// BusPoint is a point inside the rack the bus can keep.
type BusPoint int

// The points. A generator's is BusPointGen plus its index, and the
// model's BusPointModel plus its coordinate.
const (
	BusPointNone BusPoint = iota
	BusPointRack
	BusPointMod
	BusPointCapture
	BusPointGen
	BusPointModel = BusPointGen + OscCount
)

// busRecordMax is the most a recording keeps, in samples: longer than any
// observation at the highest rate a capture brings.
const busRecordMax = 20 * 96000

// busRecord is a point being kept: both sides, and the audio clock's
// sample of the first.
type busRecord struct {
	point   BusPoint
	l, r    []float32
	start   int64
	started bool
	mix     mixGains // what the bus makes while it keeps the point
	a, b    []float32
}

// RecordStart has the bus keep point from its next drain on.
func (b *Bus) RecordStart(p BusPoint) { b.rec = busRecord{point: p} }

// RecordStop stops keeping and answers what was kept, the audio clock's
// sample of the first, and the rate it was kept at.
func (b *Bus) RecordStop() (l, r []float32, start int64, rate int) {
	rc := b.rec
	b.rec = busRecord{}
	return rc.l, rc.r, rc.start, b.SampleRate()
}

// recordingCapture reports whether the point kept needs the capture drained
// although the rack's mix leaves it out.
func (b *Bus) recordingCapture() bool {
	switch b.rec.point {
	case BusPointCapture:
		return true
	case BusPointMod:
		return uses(&b.ModMix, InCaptureL) || uses(&b.ModMix, InCaptureR)
	}
	return false
}

// preparedMix is the mix the generators and the model are made for: the
// rack's, and while a point is kept that the rack's mix leaves out, that
// point's sources too.
func (b *Bus) preparedMix() *mixGains {
	p := b.rec.point
	switch {
	case p == BusPointMod:
		b.rec.mix = b.Mix
		for side := range b.rec.mix {
			for in := range InCount {
				if b.rec.mix[side][in] == 0 {
					b.rec.mix[side][in] = b.ModMix[side][in]
				}
			}
		}
	case p >= BusPointGen && p < BusPointModel:
		b.rec.mix = b.Mix
		b.rec.mix[0][InGen+In(p-BusPointGen)] = 1
	case p >= BusPointModel && p < BusPointModel+3:
		b.rec.mix = b.Mix
		b.rec.mix[0][InModelX+In(p-BusPointModel)] = 1
	default:
		return &b.Mix
	}
	return &b.rec.mix
}

// recordKeep keeps n samples of the point, just drained into l and r.
func (b *Bus) recordKeep(l, r []float32, n int) {
	rc := &b.rec
	if rc.point == BusPointNone || n <= 0 || len(rc.l) >= busRecordMax {
		return
	}
	if !rc.started {
		// The newest sample drained is the last made (pacedMade), or the
		// newest heard when a clock of the mix's own runs ahead of it.
		rc.start = b.pace.made + int64(b.hist.back) - int64(n)
		rc.started = true
	}
	var sl, sr []float32
	switch p := rc.point; {
	case p == BusPointRack:
		sl, sr = l, r
	case p == BusPointCapture:
		sl, sr = b.capL, b.capR
	case p == BusPointMod:
		retOn := false
		if ret := ready(b.ModReturn); ret != nil && b.ModReturnOn {
			b.fillFrom(ret, n, true, &b.mrtL, &b.mrtR)
			retOn = true
		}
		rc.a, rc.b = grow(rc.a, n), grow(rc.b, n)
		b.mixInto(rc.a, rc.b, n, &b.ModMix, b.mrtL, b.mrtR, retOn)
		sl, sr = rc.a, rc.b
	case p < BusPointModel:
		sl = b.genRaw[p-BusPointGen]
		sr = sl
	default:
		sl = b.model[p-BusPointModel]
		sr = sl
	}
	n = min(n, busRecordMax-len(rc.l))
	rc.l = appendPadded(rc.l, sl, n)
	rc.r = appendPadded(rc.r, sr, n)
}

// appendPadded is dst with n samples of src after it, silence for any src
// does not have.
func appendPadded(dst, src []float32, n int) []float32 {
	k := min(len(src), n)
	dst = append(dst, src[:k]...)
	for range n - k {
		dst = append(dst, 0)
	}
	return dst
}
