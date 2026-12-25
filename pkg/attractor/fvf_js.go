//go:build js && wasm && !canvasonly

package attractor

import (
	"strings"
	"syscall/js"
)

// The FVF wobbulator (wobbulator.go) on the page: its knobs, which the Mod
// matrix can turn, and the switch that routes the machine's sound here.

// wobbulator is the wobbulator as its knobs are, before the Mod matrix.
type wobbulator struct {
	Wobbulator

	// routed is where the machine's audio routing stands, as the server last
	// said, and here whether this page is on that machine. The routing is not
	// this page's state to remember: another tab, the --wobbulate flag, or the
	// operator's own pactl can all have changed it.
	routed, here bool
}

var fvf = wobbulator{Wobbulator: *NewWobbulator()}

// modParams are its knobs, for the Mod matrix.
func (w *wobbulator) modParams() []paramDef {
	out := make([]paramDef, len(wobbulatorKnobs))
	for i, k := range wobbulatorKnobs {
		out[i] = paramDef{ID: k.ID, Label: k.Label, Value: w.knob(k.ID), Def: k.Def, Min: k.Min, Max: k.Max, Step: k.Step}
	}
	return out
}

// modDests are they while there is something for a route to turn: it is on, or
// a route to one is there already.
func (w *wobbulator) modDests() []paramDef {
	ps := w.modParams()
	if !w.bypass {
		return ps
	}
	for _, p := range ps {
		if m := pmod.params[p.ID]; m.channel != "" && m.level != 0 {
			return ps
		}
	}
	return nil
}

// modulated is the wobbulator with the routes to it as they are now.
func (w *wobbulator) modulated() Wobbulator {
	out := w.Wobbulator
	if !audioMod || w.bypass {
		return out
	}
	for _, p := range w.modParams() {
		if m := pmod.params[p.ID]; m.channel != "" && m.level != 0 {
			*out.knob(p.ID) = ModTarget(*p.Value, m.level, pmod.signal(p.ID, m), p.Min, p.Max, p.Step, 0, false)
		}
	}
	return out
}

// ── the routing switch ───────────────────────────────────────────────────
// Hearing the wobbulator on SPEAKERS (rather than headphones) needs the
// machine's audio re-routed, because the processed output would otherwise be
// captured and wobbulated again, one buffer later, forever. The server does
// that with a null sink (pkg/audioroute); this is the switch for it.
//
// It used to be a flag on a different binary, which meant switching it meant
// stopping one server, starting another and reloading the tab -- for a change
// that takes about as long as a click. The server's half is a POST; this is the
// click.

const fvfRouteURL = "/audio/wobbulate"

// fvfRouteOffered reports whether the server the page is from can do it.
func fvfRouteOffered() bool { return js.Global().Get("__crWobbulate").Truthy() }

// setFVFRoute asks the server to install or remove the routing.
func setFVFRoute(on bool) {
	if on == fvf.routed || !fvfRouteOffered() {
		return // the switch was moved to where the machine is
	}
	body := `{"on":false}`
	if on {
		body = `{"on":true}`
	}
	headers := js.Global().Get("Object").New()
	// Not decoration: an application/json body is what makes this a request the
	// browser has to ask permission for before sending it cross-site. The server
	// answers no preflight, so no other page can flip the machine's audio.
	headers.Set("Content-Type", "application/json")
	opts := js.Global().Get("Object").New()
	opts.Set("method", "POST")
	opts.Set("headers", headers)
	opts.Set("body", body)
	fetchJSONOnce(fvfRouteURL, opts, fvf.applyFVFRoute)
}

// syncFVFRoute puts the switch where the machine actually is, at boot and as
// it is turned on.
func syncFVFRoute() {
	if !fvfRouteOffered() {
		// A server that cannot route has no switch to set, and one that has
		// routed all the same says so in the page.
		if js.Global().Get("__crRouted").Truthy() {
			host := js.Global().Get("location").Get("hostname").String()
			fvf.routed, fvf.here = true, host == "localhost" || host == "[::1]" || strings.HasPrefix(host, "127.")
			setSwitch(WobbulatorRoute, true)
		}
		return
	}
	fetchJSONOnce(fvfRouteURL, js.Undefined(), fvf.applyFVFRoute)
}

// applyFVFRoute moves the switch to whatever the server reports, and puts it
// BACK when a request was refused.
//
// Back matters. A switch that stays where the click left it claims a routing
// that was never installed, and the symptom of believing that is silence with
// no explanation -- the exact failure this whole feature exists to avoid.
func (w *wobbulator) applyFVFRoute(ok bool, body js.Value) {
	defer func() { setSwitch(WobbulatorRoute, w.routed) }()
	if ok && body.Truthy() {
		w.routed, w.here = body.Get("on").Bool(), body.Get("here").Truthy()
		return
	}
	msg := "no answer from the server"
	if body.Truthy() && body.Get("error").Truthy() {
		msg = body.Get("error").String()
	}
	aud.showAudioStatus("The machine's sound was not routed: " + msg)
	js.Global().Get("console").Call("warn", "[chaosrack] audio routing: "+msg)
}

// fetchJSONOnce runs one fetch and calls done exactly once with the decoded
// body, whichever way the promise settles.
//
// The callbacks are released by hand rather than through trackedFuncOf because
// a promise settles on its own schedule: the panel can be rebuilt (and every
// tracked func released) between the request and the answer, and a released func
// that JavaScript then calls is a runtime error, not a no-op. Releasing in the
// handler that fires ties their lifetime to the request instead of the panel.
func fetchJSONOnce(url string, opts js.Value, done func(ok bool, body js.Value)) {
	var onResp, onJSON, onErr js.Func
	released := false
	settle := func(ok bool, body js.Value) {
		if released {
			return
		}
		released = true
		onResp.Release()
		onJSON.Release()
		onErr.Release()
		done(ok, body)
	}
	respOK := false
	onErr = js.FuncOf(func(js.Value, []js.Value) any {
		settle(false, js.Undefined())
		return nil
	})
	onJSON = js.FuncOf(func(_ js.Value, args []js.Value) any {
		body := js.Undefined()
		if len(args) > 0 {
			body = args[0]
		}
		settle(respOK, body)
		return nil
	})
	onResp = js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) == 0 {
			settle(false, js.Undefined())
			return nil
		}
		// A refusal still carries JSON saying why, so the body is read either
		// way and "ok" is remembered rather than inferred from it.
		respOK = args[0].Get("ok").Bool()
		args[0].Call("json").Call("then", onJSON).Call("catch", onErr)
		return nil
	})
	js.Global().Call("fetch", url, opts).Call("then", onResp).Call("catch", onErr)
}
