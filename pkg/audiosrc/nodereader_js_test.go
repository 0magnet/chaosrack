//go:build js && wasm && !canvasonly

package audiosrc

import (
	"syscall/js"
	"testing"
	"time"
)

// fakeAudioClockJS is a context whose nodes play the count of samples, 1, 2,
// 3 and on, and its negative on the right. A step moves the clock on; the
// analysers may be some quanta past it, the right one further, as in a page.
const fakeAudioClockJS = `
const ctx = { sampleRate: 48000, frame: 0, ahead: [0, 0], silent: 0, moves: 0,
	get currentTime() { return this.frame / this.sampleRate; },
	createGain: () => ({ connect() {}, disconnect() {} }),
	createChannelSplitter: () => ({ connect(node, side) { node.side = side; }, disconnect() {} }),
	longest: 0,
	createAnalyser() {
		return { side: 0, fftSize: 2048, getFloatTimeDomainData(dst) {
			const size = this.fftSize, side = this.side;
			ctx.longest = Math.max(ctx.longest, size);
			const end = ctx.frame + 128 * ctx.ahead[side];
			for (let i = 0; i < size; i++) {
				const k = end - size + i + 1;
				dst[i] = k > ctx.silent ? (side ? -k : k) / 1048576 : 0;
			}
			if (ctx.moves > 0) { ctx.moves--; ctx.frame += 128; }
		} };
	},
	step(n, l, r) { this.frame += n * 128; this.ahead = [l, r]; } };
return ctx;`

// Every sample is read once, in order and with its channels together,
// however far the analysers are past the clock.
func TestNodeReaderReadsEverySampleOnce(t *testing.T) {
	ctx := js.Global().Get("Function").New(fakeAudioClockJS).Invoke()
	r := newNodeReader(ctx, ctx.Call("createGain"), 2)
	left, right := newRing(DefaultRingSize), newRing(DefaultRingSize)
	next := 1
	l, rr := make([]float32, DefaultRingSize), make([]float32, DefaultRingSize)
	for i, s := range [][3]int{{6, 0, 0}, {5, 2, 3}, {7, 0, 1}, {1, 4, 4}, {9, 1, 0}, {0, 0, 0}, {40, 3, 5}, {4, 0, 0}} {
		ctx.Call("step", s[0], s[1], s[2])
		r.last = time.Time{}
		r.pump(left, right)
		n := left.drain(l)
		if m := right.drain(rr); m != n {
			t.Fatalf("step %d: %d samples on the left, %d on the right", i, n, m)
		}
		for k := range n {
			if want := float32(next) / 1048576; l[k] != want || rr[k] != -want {
				t.Fatalf("step %d: sample %d is %v and %v, want %v", i, next, l[k]*1048576, rr[k]*1048576, next)
			}
			next++
		}
	}
	if want := 72 * 128; next-1 < want || next-1 > want+5*128 {
		t.Errorf("read %d samples of the %d played", next-1, want)
	}
}

// Only a page that has stalled reads all that the analysers remember.
func TestNodeReaderReadsLittleAtMostFrames(t *testing.T) {
	ctx := js.Global().Get("Function").New(fakeAudioClockJS).Invoke()
	r := newNodeReader(ctx, ctx.Call("createGain"), 2)
	left, right := newRing(DefaultRingSize), newRing(DefaultRingSize)
	for _, c := range []struct{ quanta, longest int }{{6, nodeReaderNear}, {15, nodeReaderNear}, {60, nodeReaderWindow}, {6, nodeReaderNear}} {
		ctx.Call("step", c.quanta, 0, 0)
		ctx.Set("longest", 0)
		r.last = time.Time{}
		r.pump(left, right)
		if got := ctx.Get("longest").Int(); got != c.longest {
			t.Errorf("after %d quanta %d samples were read, want %d", c.quanta, got, c.longest)
		}
	}
}

// Two channels that start out of silence stay together, though the sound goes
// on between reading the one and the other.
func TestNodeReaderKeepsTheChannelsTogetherOutOfSilence(t *testing.T) {
	ctx := js.Global().Get("Function").New(fakeAudioClockJS).Invoke()
	ctx.Set("silent", 1000)
	r := newNodeReader(ctx, ctx.Call("createGain"), 2)
	left, right := newRing(DefaultRingSize), newRing(DefaultRingSize)
	l, rr := make([]float32, DefaultRingSize), make([]float32, DefaultRingSize)
	for i := range 8 {
		ctx.Call("step", 5, 0, 0)
		ctx.Set("moves", 1)
		r.last = time.Time{}
		r.pump(left, right)
		n := left.drain(l)
		right.drain(rr)
		for k := range n {
			if l[k] != -rr[k] {
				t.Fatalf("step %d: %v on the left with %v on the right", i, l[k]*1048576, rr[k]*1048576)
			}
		}
	}
}

// A page stalled past what the analysers remember goes on from now.
func TestNodeReaderAfterALongStall(t *testing.T) {
	ctx := js.Global().Get("Function").New(fakeAudioClockJS).Invoke()
	r := newNodeReader(ctx, ctx.Call("createGain"), 1)
	ring := newRing(DefaultRingSize)
	for _, quanta := range []int{10, 5000, 3} {
		ctx.Call("step", quanta, 0, 0)
		r.last = time.Time{}
		r.pump(ring, nil)
	}
	got := make([]float32, 1000)
	ring.latest(got)
	for k, v := range got {
		if want := float32(5013*128-999+k) / 1048576; v != want {
			t.Fatalf("sample %d of the newest is %v, want %v", k, v*1048576, want*1048576)
		}
	}
}
