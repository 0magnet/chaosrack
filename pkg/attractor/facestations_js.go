//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"
	"time"

	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// The stations of facestations.go. Each plays unheard in an element of its own, in the
// smallest version that its stream has, as a face is small.

type faceStation struct {
	station videoStation
	film    js.Value // what faceStationOpen made, or undefined
	still   js.Value // a film from before, whose last picture is on meanwhile
	asked   float64  // when film was
	wanted  float64  // when its face was last among those that play
}

type faceStationRack struct {
	pool   []videoStation // those to choose from, and what they are of
	poolOf int
	next   int
	on     []*faceStation
	dead   videodeck.DeadList
	at     float64 // the frame that they were last of
}

var faceStations faceStationRack

const (
	// faceStationsLive is how many play at once.
	faceStationsLive = 48
	// faceStationsComing is how many may be without a picture yet.
	faceStationsComing = 10
	// faceStationsUploads is how many new pictures the card is given in a frame.
	faceStationsUploads = 10
	// How long one may take to come, and plays on out of sight, in ms.
	faceStationWait = 14_000
	faceStationLeft = 6_000
)

// faceStationOpen asks for the stream at url. What it answers has its element, and state 0
// until there is a picture, then 1, or 2 if it will not play.
var faceStationOpen = videoJS("url", `
const v = document.createElement("video"), e = {v, state: 0, fresh: false, texture: null, wide: 0, high: 0};
v.muted = true; v.playsInline = true; v.disableRemotePlayback = true; v.crossOrigin = "anonymous";
v.addEventListener("error", () => { if (v.error) e.state = 2; });
v.addEventListener("ended", () => { e.state = 2; });
const seen = () => { e.fresh = true; if (!e.state) e.state = 1; if (!e.gone) v.requestVideoFrameCallback(seen); };
v.requestVideoFrameCallback(seen);
fetch(url, {credentials: "omit", referrerPolicy: "no-referrer", signal: AbortSignal.timeout(9000)}).then(async r => {
	if (!r.ok) throw new Error(r.status);
	const lines = (await r.text()).split(/\r?\n/);
	let best = null;
	lines.forEach((line, i) => {
		const size = /^#EXT-X-STREAM-INF:.*RESOLUTION=(\d+)x(\d+)/i.exec(line);
		if (!size) return;
		const at = lines.slice(i + 1).find(l => l && l[0] !== "#"), high = +size[2];
		const worse = h => h < 200 ? 10000 - h : h; // the lowest that is not too low
		if (at && (!best || worse(high) < worse(best.high))) best = {at, high};
	});
	if (e.gone) return;
	v.src = best ? new URL(best.at, r.url).href : r.url;
	v.play().catch(() => {});
}).catch(() => { e.state = 2; });
return e;`)

// faceStationShut lets go of a film's stream. Its last picture stays.
var faceStationShut = videoJS("e", `
e.gone = true; e.fresh = false;
e.v.pause(); e.v.removeAttribute("src"); e.v.load();`)

// faceStationsUpload gives the card the new pictures of some of films, going on next time
// where it left off.
var faceStationsUpload = videoJS("gl, films, most", `
const n = films.length;
if (!n) return;
const from = (films.from || 0) % n;
gl.pixelStorei(gl.UNPACK_FLIP_Y_WEBGL, true);
for (let k = 0; k < n && most > 0; k++) {
	const e = films[(from + k) % n], v = e.v;
	if (!e.fresh || v.readyState < 2 || !v.videoWidth) continue;
	e.fresh = false; most--;
	films.from = from + k + 1;
	const had = e.texture;
	gl.bindTexture(gl.TEXTURE_2D, e.texture || (e.texture = gl.createTexture()));
	if (!had) {
		gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
		gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
		gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR_MIPMAP_LINEAR);
	}
	try { gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, v); } catch (_) { e.state = 2; continue; }
	gl.generateMipmap(gl.TEXTURE_2D);
	e.wide = v.videoWidth; e.high = v.videoHeight;
}
gl.pixelStorei(gl.UNPACK_FLIP_Y_WEBGL, false);`)

// fill has the stations that COUNTRY, KIND, FIND and ALL of the Video bay let on.
func (r *faceStationRack) fill() {
	t := &video.tv
	if len(t.list) == 0 {
		t.ask(&video)
		return
	}
	if len(t.shown) == 0 {
		t.pick(&video)
	}
	if r.poolOf == len(t.shown) {
		return
	}
	r.poolOf, r.next = len(t.shown), 0
	all := make([]videoStation, len(t.shown))
	for i, c := range t.shown {
		all[i] = videoStation{c.name, c.url}
	}
	r.pool = faceStationsMixed(all)
}

// follow has those at near, the nearest first, play, and the others stand still.
func (r *faceStationRack) follow(near []int, count int) {
	r.at = frameNowMs
	r.fill()
	for len(r.on) > count {
		r.shut(r.on[len(r.on)-1])
		r.on = r.on[:len(r.on)-1]
	}
	for len(r.on) < count {
		r.on = append(r.on, &faceStation{})
	}
	for _, at := range near[:min(len(near), faceStationsLive)] {
		r.on[at].wanted = frameNowMs
	}
	coming := 0
	films := js.Global().Get("Array").New()
	for _, s := range r.on {
		if !s.film.Truthy() {
			continue
		}
		switch state := s.film.Get("state").Int(); {
		case state == 2 || state == 0 && frameNowMs-s.asked > faceStationWait:
			if s.station.url != "" {
				r.dead.Refused(s.station.url, time.Now())
			}
			r.shut(s)
			s.station = videoStation{}
		case frameNowMs-s.wanted > faceStationLeft:
			r.shut(s)
		default:
			if state == 0 {
				coming++
			}
			films.Call("push", s.film)
		}
	}
	for _, at := range near[:min(len(near), faceStationsLive)] {
		s := r.on[at]
		if coming >= faceStationsComing || len(r.pool) == 0 {
			break
		}
		if s.film.Truthy() {
			continue
		}
		if s.station.url == "" {
			s.station = r.another()
		}
		s.film, s.asked = faceStationOpen(s.station.url), frameNowMs
		coming++
	}
	faceStationsUpload(glctx.GL, films, faceStationsUploads)
}

// another is the next of the pool that is not known to fail.
func (r *faceStationRack) another() (s videoStation) {
	for range r.pool {
		s = r.pool[r.next%len(r.pool)]
		r.next++
		if !r.dead.Has(s.url, time.Now()) {
			break
		}
	}
	return s
}

// shut stops s, whose last picture stays on.
func (r *faceStationRack) shut(s *faceStation) {
	if !s.film.Truthy() {
		return
	}
	faceStationShut(s.film)
	if s.film.Get("texture").Truthy() {
		s.forget()
		s.still = s.film
	}
	s.film = js.Undefined()
}

// forget lets go of the picture from before.
func (s *faceStation) forget() {
	if s.still.Truthy() {
		glctx.GL.Call("deleteTexture", s.still.Get("texture"))
	}
	s.still = js.Undefined()
}

// picture is the film whose picture is on, or undefined.
func (s *faceStation) picture() js.Value {
	if s.film.Truthy() && s.film.Get("texture").Truthy() {
		s.forget()
		return s.film
	}
	return s.still
}

// rest stops them all once no frame has had them for a while.
func (r *faceStationRack) rest() {
	if len(r.on) > 0 && frameNowMs-r.at > faceStationLeft/4 {
		r.off()
	}
}

// off stops them all.
func (r *faceStationRack) off() {
	for _, s := range r.on {
		r.shut(s)
		s.forget()
	}
	r.on = nil
}
