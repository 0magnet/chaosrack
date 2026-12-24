//go:build js && wasm && !canvasonly

package audiosrc

import (
	"syscall/js"
	"time"
	"unsafe"
)

// nodeReader reads what a Web Audio node plays, sample by sample, when asked.
//
// It reads AnalyserNodes, one a channel, on the main thread. A worklet
// posting its samples was tried and is late: the browser hands a page its
// messages after rendering and input, and a page that draws all the time got
// them 50 to 230 ms after they were played, against 12 to 24 ms this way.
type nodeReader struct {
	in, split js.Value
	node      js.Value // what in listens to
	read      js.Value // JS: packs what is new, answers how many samples
	stage     js.Value // the Uint8Array it packs into
	buf       []byte
	last      time.Time
}

// nodeReaderWindow is the longest an analyser remembers (fftSize's most), in
// samples: 0.68 s at 48 kHz. A page stalled for longer loses what is older.
const nodeReaderWindow = 32768

// nodeReaderNear is what the analysers read at most frames remember: 41 ms of
// sound at 48 kHz, and as far past it as a read looks for the last one's end.
const nodeReaderNear = 4096

// nodeReaderJS makes a reader. An analyser gives its last window of samples
// and not how many of them are new. The context's clock says that to within a
// few render quanta (128 samples), and the end of the last read, found again
// in this one, says it exactly. The two channels are read one after the
// other, so the second may be a quantum ahead: what both have is taken.
//
// Silence has no end to find, and two channels that began to sound out of it
// a quantum apart would stay so, their phase and correlation wrong. So the
// first channel is read again after the second, until it has not moved on
// meanwhile, and a channel that was silent takes the other's count.
//
// Reading an analyser copies all it remembers. far are the ones that remember
// size samples, for a page that has stalled, and near the same channels in
// nearSize, which is all that most frames need.
const nodeReaderJS = `return function(ctx, far, size, near, nearSize) {
	const keep = 64, quantum = 128;
	const ears = (nodes, size) => ({ nodes, size,
		wins: nodes.map(() => new Float32Array(size)), again: new Float32Array(size) });
	const farEars = ears(far, size), nearEars = ears(near, nearSize);
	const tails = far.map(() => null);
	const out = new Float32Array(size * far.length);
	let at = Math.round(ctx.currentTime * ctx.sampleRate);
	const fresh = (win, size, tail, want) => {
		if (!tail || !tail.some((v) => v !== 0)) return -1;
		const found = (n) => {
			const from = size - n - keep;
			if (n < 0 || from < 0) return false;
			for (let i = 0; i < keep; i++) if (win[from + i] !== tail[i]) return false;
			return true;
		};
		for (let d = 0; d <= 16 * quantum; d += quantum) {
			if (found(want + d)) return want + d;
			if (d && found(want - d)) return want - d;
		}
		return -1;
	};
	const windows = ({ nodes, size, wins, again }) => {
		for (let tries = 0; tries < 4; tries++) {
			nodes.forEach((n, i) => n.getFloatTimeDomainData(wins[i]));
			if (nodes.length < 2) return;
			nodes[0].getFloatTimeDomainData(again);
			let k = size - 2 * quantum;
			while (k < size && again[k] === wins[0][k]) k++;
			if (k === size) return;
		}
	};
	return {
		stage: new Uint8Array(out.buffer),
		read: () => {
			const now = Math.round(ctx.currentTime * ctx.sampleRate);
			if (now <= at) return 0;
			const want = Math.min(now - at, size - keep);
			// As far back as fresh looks.
			const e = want + 16 * quantum + keep <= nearSize ? nearEars : farEars;
			windows(e);
			const found = tails.map((tail, i) => fresh(e.wins[i], e.size, tail, want));
			const known = Math.max(...found);
			const news = found.map((n) => n >= 0 ? n : known >= 0 ? known : want);
			const n = Math.min(...news);
			if (n <= 0) return 0;
			e.wins.forEach((win, i) => {
				const end = e.size - (news[i] - n);
				out.set(win.subarray(end - n, end), i * n);
				tails[i] = win.slice(end - keep, end);
			});
			at = now - at > size - keep ? now : at + n;
			return n;
		},
	};
};`

var nodeReaderNew js.Value

// newNodeReader reads node, in the context ctx, as channels channels: a mono
// node read as two is in both.
func newNodeReader(ctx, node js.Value, channels int) *nodeReader {
	if nodeReaderNew.IsUndefined() {
		nodeReaderNew = js.Global().Get("Function").New(nodeReaderJS).Invoke()
	}
	r := &nodeReader{node: node, in: ctx.Call("createGain")}
	r.in.Set("channelCount", channels)
	r.in.Set("channelCountMode", "explicit")
	node.Call("connect", r.in)
	if channels == 2 {
		r.split = ctx.Call("createChannelSplitter", 2)
		r.in.Call("connect", r.split)
	}
	analysers := func(window int) []any {
		nodes := make([]any, channels)
		for side := range nodes {
			a := ctx.Call("createAnalyser")
			a.Set("fftSize", window)
			if channels == 2 {
				r.split.Call("connect", a, side)
			} else {
				r.in.Call("connect", a)
			}
			nodes[side] = a
		}
		return nodes
	}
	v := nodeReaderNew.Invoke(ctx, analysers(nodeReaderWindow), nodeReaderWindow, analysers(nodeReaderNear), nodeReaderNear)
	r.read, r.stage = v.Get("read"), v.Get("stage")
	r.buf = make([]byte, nodeReaderWindow*4*channels)
	return r
}

// pump writes what has played since the last call into left and right, which
// is nil for a reader of one channel. Readers of the rings ask a few dozen
// times a frame, so one within a millisecond of the last takes nothing.
func (r *nodeReader) pump(left, right *ring) {
	if time.Since(r.last) < time.Millisecond {
		return
	}
	r.last = time.Now()
	n := r.read.Invoke().Int()
	if n <= 0 {
		return
	}
	channels := len(r.buf) / (nodeReaderWindow * 4)
	js.CopyBytesToGo(r.buf[:n*4*channels], r.stage)
	x := unsafe.Slice((*float32)(unsafe.Pointer(&r.buf[0])), n*channels) //nolint:gosec // wasm and a Float32Array are both little-endian
	left.write(x[:n])
	if right != nil && channels == 2 {
		right.write(x[n:])
	}
}

// close lets go of the node.
func (r *nodeReader) close() {
	r.node.Call("disconnect", r.in)
	r.in.Call("disconnect")
	if r.split.Truthy() {
		r.split.Call("disconnect")
	}
}
