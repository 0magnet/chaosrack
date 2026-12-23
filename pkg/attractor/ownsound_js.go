//go:build js && wasm && !canvasonly

package attractor

import (
	"fmt"
	"math"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/dom"
)

// The page's own sound and the server's capture of the machine. The server
// leaves the page's own out of what it sends (audiocap.Feed), so that it is
// drawn once and at once, and finds which of the browser's streams is this
// page's from when it stops and starts. The page says when its audio does
// (audiosrc.OwnWord), and where that has not settled it, stops its audio for a
// moment while it makes no sound.

// ownFeed is what the capture is where a server sends it.
type ownFeed interface {
	audiosrc.OwnTalker
	PageQuiet() float64
	PageSounded(seconds float64) bool
	HoldSet(seconds float64)
	LoopsSet(on bool)
}

// ownSound is what has been said, and the next trial.
type ownSound struct {
	keep     bool // ECHO: the page's own sound comes back with the rest
	feed     ownFeed
	session  int
	told     audiosrc.OwnWord
	tries    int
	nextMs   float64 // the frame time of the next trial
	trying   bool
	resumeFn js.Func
	label    js.Value // the text of ECHO
	ahead    float64  // how much sooner than it is heard a sound is drawn, in seconds
}

var own ownSound

const (
	// ownQuiet is how long the page must have made no sound to stop its audio
	// for a trial, in seconds.
	ownQuiet = 1.0
	// ownSilence is the shortest silence that may have stopped its stream by
	// itself: Brave stopped one after 30 s of zeros.
	ownSilence = 20.0
	// ownTrialMs is how long a trial stops the audio. The stream stops some
	// 15 ms after it is asked to.
	ownTrialMs = 60
	// ownTriesMost is how many trials are made for one start of the audio.
	ownTriesMost = 8
)

// feedNow is the capture as a server's feed, or nil.
func (o *ownSound) feedNow() ownFeed {
	f, ok := aud.source.(ownFeed)
	if !ok || aud.micOn {
		return nil
	}
	return f
}

// playing reports whether the page's audio runs.
func (o *ownSound) playing() bool {
	return sharedAudioCtx.Truthy() && sharedAudioCtx.Get("state").String() == "running"
}

// say tells the server w.
func (o *ownSound) say(w audiosrc.OwnWord) {
	if f := o.feedNow(); f != nil {
		f.Say(w)
	}
}

// watch follows ctx, the page's audio, just made.
func (o *ownSound) watch(ctx js.Value) {
	ctx.Call("addEventListener", "statechange", js.FuncOf(func(js.Value, []js.Value) any {
		switch ctx.Get("state").String() {
		case "running":
			o.say(audiosrc.OwnStarted)
		case "suspended":
			o.say(audiosrc.OwnStopped)
		}
		return nil
	}))
}

// frame looks once a frame, at rAF time ms: a new connection is told all
// again, a sound after a long silence is said, and a trial made if the server
// does not know which stream is the page's.
func (o *ownSound) frame(ms float64) {
	f := o.feedNow()
	if f == nil {
		o.feed, o.told = nil, ""
		return
	}
	if o.feed != f || o.session != f.Sessions() {
		o.feed, o.session = f, f.Sessions()
		o.tries, o.nextMs = 0, ms
		if o.session > 0 {
			if o.keep {
				f.Say(audiosrc.OwnKeep)
			}
			if o.playing() {
				f.Say(audiosrc.OwnPlaying)
			} else {
				f.Say(audiosrc.OwnIdle)
			}
		}
	}
	f.LoopsSet(tapPumpUpstream() == tapFromFVF)
	if f.PageSounded(ownSilence) {
		f.Say(audiosrc.OwnSounding)
	}
	if t := f.Told(); t != o.told {
		o.told = t
		mixWholeSync()
		o.labelSet()
		if t == audiosrc.OwnOut {
			o.tries = 0
		}
	}
	if o.told == audiosrc.OwnUnclear && !o.trying && !o.keep && o.tries < ownTriesMost &&
		ms >= o.nextMs && f.PageQuiet() >= ownQuiet && o.playing() && !recActive() {
		o.trial(ms)
	}
}

// trial stops the page's audio for a moment. Another page may do so at the
// same time, so each trial waits longer than the last, and by chance.
func (o *ownSound) trial(ms float64) {
	o.trying = true
	o.tries++
	o.nextMs = ms + 1000*math.Exp2(float64(o.tries-1))*(1+js.Global().Get("Math").Call("random").Float())
	if o.resumeFn.IsUndefined() {
		o.resumeFn = js.FuncOf(func(js.Value, []js.Value) any {
			o.trying = false
			if len(audioCtxUsers) > 0 && sharedAudioCtx.Get("state").String() == "suspended" {
				o.say(audiosrc.OwnStarting)
				sharedAudioCtx.Call("resume")
			}
			return nil
		})
	}
	o.say(audiosrc.OwnStopping)
	sharedAudioCtx.Call("suspend")
	js.Global().Call("setTimeout", o.resumeFn, ownTrialMs)
}

// labelSet marks ECHO while the server cannot tell the page's own sound.
func (o *ownSound) labelSet() {
	if !o.label.Truthy() {
		return
	}
	text := " Echo"
	if o.told == audiosrc.OwnUnclear {
		text = " Echo?"
	}
	o.label.Set("textContent", text)
}

// state is what CAP has now and how the picture keeps with the sound, for
// ECHO's tooltip.
func (o *ownSound) state() string {
	s := "Now: "
	switch {
	case o.feedNow() == nil:
		s += "no server sends CAP"
	case o.told == audiosrc.OwnOut:
		s += "this page's own sound is left out of CAP"
	case o.told == audiosrc.OwnUnclear:
		s += "which sound is this page's is not known yet, so CAP has everything"
	default:
		s += "CAP has everything, this page's own sound too"
	}
	if o.playing() {
		s += fmt.Sprintf(". A sound of this page's is drawn %.0f ms before you hear it", o.ahead*1000)
	}
	return s
}

// echoSet is ECHO switched.
func (o *ownSound) echoSet(on bool) {
	o.keep = on
	if on {
		o.say(audiosrc.OwnKeep)
	} else {
		o.say(audiosrc.OwnLeave)
		o.tries, o.nextMs = 0, 0
	}
}

// ownEchoAsked reports whether the address asks for ECHO on (?own=keep).
func ownEchoAsked() bool { return queryParam("own") == "keep" }

// mixEchoCell is ECHO, whether what the page plays comes back to it with what
// the server captures.
func mixEchoCell() js.Value {
	c := dom.Doc.Call("createElement", "span")
	c.Set("className", "pcell axcol vmcell")
	lab := dom.Doc.Call("createElement", "label")
	lab.Set("className", "grp")
	lab.Get("style").Set("cursor", "pointer")
	lab.Call("setAttribute", "data-doc", MixEchoID)
	lab.Set("title", doc(MixEchoID))
	sw := dom.Doc.Call("createElement", "input")
	sw.Set("type", "checkbox")
	sw.Set("className", "sw")
	sw.Set("id", MixEchoID)
	own.keep = ownEchoAsked()
	sw.Set("checked", own.keep)
	lab.Call("appendChild", sw)
	own.label = dom.Doc.Call("createTextNode", " Echo")
	lab.Call("appendChild", own.label)
	c.Call("appendChild", lab)
	dom.On(lab, "pointerenter", func(js.Value, []js.Value) any {
		lab.Set("title", doc(MixEchoID)+"\n\n"+own.state())
		return nil
	})
	dom.On(sw, "change", func(js.Value, []js.Value) any {
		own.echoSet(sw.Get("checked").Bool())
		return nil
	})
	return c
}
