//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// Frequency for the generators: the knob's hidden slider is in semitones
// above A0 (27.5 Hz, the lowest key on a piano), ONE UNIT PER SEMITONE, and
// frequency maps exponentially from it, so every detent lands on a
// concert-pitch note. A0 to A10 (28160 Hz) is the piano's range and more;
// below A0 the knob goes on down to genKnobLo, where a generator is too slow
// to hear and is a modulator, a figure the model can trace (pitch.go).

// genFreqKnob is a generator's FREQ: an encoder, as a bank position's knob
// is, that turns once an octave (genFreqTurns) with a click a semitone. The
// ring is the octave's twelve notes, C at the top as on the piano strip
// under it, and lights in the octave's own color, the rack's LED color for
// C3 to C4: where on the ring is the note, and the color is which octave.
// Without stops the low octaves cost the piano's nothing; with them, all of
// it shared one 270° sweep, 27° an octave.
func genFreqKnob(freq js.Value) js.Value {
	id := freq.Get("id").String()
	turnSpecs[id] = genFreqTurns
	knobDetents[id] = genFreqDetent
	freq.Set("min", strconv.Itoa(genKnobLo))
	freq.Set("max", strconv.Itoa(genKnobHi))
	k := makeKnob(freq, js.Undefined(), true, false, true)
	// An LED ring, as a bank position's (panel.css, "THE LED RING"): lit to
	// the note in the octave's color, and no pointer on the cap.
	k.Get("classList").Call("add", "ledring")
	if dial := k.Call("querySelector", ".value-dial"); dial.Truthy() {
		fullRing(dial, genFreqTurns)
	}
	if f := knobRefresh[id]; f != nil {
		f()
	}
	return k
}

// addPianoKeys builds a one-octave piano strip under the frequency knob and
// lights the key of the note the knob is currently on (pitch class, A=0 to match
// semitones above A0). Clicking a key sets that note in the octave currently
// shown. It's a live note indicator for the semitone-stepped log knob.
func addPianoKeys(freq js.Value) js.Value {
	// Key tooltips carry the owning oscillator so the three keyboards (and
	// their twelve notes each) stay globally unique.
	owner := "Gen"
	if id := freq.Get("id").String(); len(id) > 4 && id[:4] == "gen-" {
		owner = "Gen " + strings.ToUpper(id[4:5])
	}
	wrap := dom.Doc.Call("createElement", "span")
	wrap.Set("className", "gen-piano")
	wrap.Call("setAttribute", "data-no-drag", "")
	whites := dom.Doc.Call("createElement", "span")
	whites.Set("className", "pk-whites")
	blacks := dom.Doc.Call("createElement", "span")
	blacks.Set("className", "pk-blacks")

	// Pitch classes with A=0 (0=A,1=A#,2=B,3=C,…). White keys C..B left→right;
	// black keys sit on the white-key boundaries that have them.
	whitePC := []int{3, 5, 7, 8, 10, 0, 2}
	whiteName := []string{"C", "D", "E", "F", "G", "A", "B"}
	blackPC := []int{4, 6, 9, 11, 1}
	blackName := []string{"C#", "D#", "F#", "G#", "A#"}
	blackCenter := []float64{1.0 / 7, 2.0 / 7, 4.0 / 7, 5.0 / 7, 6.0 / 7} // white-boundary fractions
	const blackW = 9.0                                                    // % of strip width

	var keyEls []js.Value
	mk := func(pc int, name string, black bool, leftPct float64) js.Value {
		el := dom.Doc.Call("createElement", "span")
		if black {
			el.Set("className", "pk-key pk-black")
			el.Get("style").Set("left", strconv.FormatFloat(leftPct, 'f', 2, 64)+"%")
		} else {
			el.Set("className", "pk-key pk-white")
		}
		el.Call("setAttribute", "data-pc", strconv.Itoa(pc))
		el.Set("title", owner+" — set note "+name+" (in the octave currently shown)")
		dom.On(el, "click", func(this js.Value, a []js.Value) any {
			// Set this note in the octave currently shown on the keyboard (the C..B
			// register the current note is in), snapping out any detune.
			cur := math.Round(fgFloat(freq))           // current note, semitones above A0
			off := ((pc-3)%12 + 12) % 12               // this key's offset above the register's C
			regC := 3 + 12*int(math.Floor((cur-3)/12)) // C of the current note's octave
			s := float64(regC + off)
			for s < genKnobLo {
				s += 12
			}
			for s > genKnobHi {
				s -= 12
			}
			freq.Set("value", strconv.FormatFloat(s, 'f', 0, 64))
			dom.Fire(freq, "input")
			return nil
		})
		keyEls = append(keyEls, el)
		return el
	}
	for i, pc := range whitePC {
		whites.Call("appendChild", mk(pc, whiteName[i], false, 0))
	}
	for i, pc := range blackPC {
		blacks.Call("appendChild", mk(pc, blackName[i], true, blackCenter[i]*100-blackW/2))
	}
	wrap.Call("appendChild", whites)
	wrap.Call("appendChild", blacks)

	highlight := func() {
		// The hidden slider is in semitones, so the fractional part IS the detune:
		// off ∈ [-0.5,+0.5] semitone = ∓50…+50 cents from the nearest note.
		sv := fgFloat(freq)
		nearest := math.Round(sv)
		off := sv - nearest
		pc := ((int(nearest) % 12) + 12) % 12
		want := strconv.Itoa(pc)
		// Tuning gradient: full green at dead-center; as you detune, red grows on
		// the side you're heading toward — right when sharp (off>0), left when flat
		// (off<0) — flipping at the ±50¢ boundary where the next note takes over.
		a := math.Min(1, math.Abs(off)*2) // 0 in-tune … 1 at the boundary
		var grad string
		if off >= 0 { // sharp → green left, red grows right
			grad = "linear-gradient(90deg,#16f06a 0%,#16f06a " + strconv.FormatFloat((1-a)*100, 'f', 0, 64) + "%,#ff2410 100%)"
		} else { // flat → red grows left, green right
			grad = "linear-gradient(90deg,#ff2410 0%,#16f06a " + strconv.FormatFloat(a*100, 'f', 0, 64) + "%,#16f06a 100%)"
		}
		for _, el := range keyEls {
			lit := el.Call("getAttribute", "data-pc").String() == want
			el.Get("classList").Call("toggle", "lit", lit)
			if lit {
				el.Get("style").Call("setProperty", "--tuned", grad)
			} else {
				el.Get("style").Call("removeProperty", "--tuned")
			}
		}
	}
	highlight()
	dom.On(freq, "input", func(this js.Value, a []js.Value) any {
		highlight()
		return nil
	})
	return wrap
}

// The Generator modules: four independent oscillators, Gen 1 to 4, each a
// frequency knob with a Hz LED, a level with its envelope, and a waveform
// knob with buttons 1 to 4 for the channels it is patched to, and inv. Each
// drives the shared FuncGen, which the bus patches into the rack's signal, and
// a parallel Web Audio graph for the speakers.

// genOscSpec is one oscillator of the signal generator: which DOM ids belong to it,
// which slot of the function generator it drives, and where its two knobs sit
// when nothing has been touched.
//
// One type because the same three oscillators were written out three times —
// genOscIDs for the ids, genOscIdx for the index, and an anonymous struct
// inside onResetAll carrying the defaults that the markup also carries. Three
// places to keep in step, and the defaults were already stated twice: once as
// the range input's value attribute and once in the reset. A ControlDesc's Def
// is now the only copy, and Reset All restores through the control rather than
// by writing remembered numbers back into the DOM.
type genOscSpec struct {
	id   string  // DOM id prefix: "gen-x" → gen-x-freq, gen-x-lvl, gen-x-wave…
	idx  int     // slot in the function generator
	freq float64 // default frequency knob position, in semitones above A0
	lvl  float64 // default level, 0..100
	wave string  // where its waveform knob starts: "0", a sine, or "off"
}

// genOscs are the oscillators, by their index in the function generator
// (genOscs[i].idx == i: the audio graph looks them up by index).
var genOscs = []genOscSpec{
	// Gen 1 and 2 start off: Scopes 1 and 2 beside them start on the rack's
	// signal. Gen 3 plays from the start, patched nowhere, so Scope 3 beside
	// it shows it, and nothing reaches the channels until its OUT is turned.
	{id: "gen-x", idx: 0, freq: 34, lvl: 80, wave: "off"},
	{id: "gen-y", idx: 1, freq: 41, lvl: 80, wave: "off"},
	{id: "gen-z", idx: 2, freq: 29, lvl: 80, wave: "0"},
	// V starts silent (audiosrc.NewFuncGen says why), on B3: with X, Y and
	// Z, a G-major chord.
	{id: "gen-v", idx: 3, freq: 38, lvl: 0, wave: "off"},
}

// key is the link key of the generator's part named p: g1f is Gen 1's
// frequency.
func (o genOscSpec) key(p string) string { return "g" + o.letter() + p }

// letter is the oscillator's name on the panel, "1" for gen-x: the generators
// are Gen 1 to 4, by their index, and keep their old letters in their ids.
func (o genOscSpec) letter() string { return strconv.Itoa(o.idx + 1) }

// genWaveOff is which generators have their waveform knob at OFF: playing
// nothing, which a scope probing one of them shows (rackScope.feed).
var genWaveOff [audiosrc.OscCount]bool

// genWaves are the waveform ring's positions, index = audiosrc.Wave*: the
// short name on the readout and what each is. The four stimuli's say what
// the library says they are for (audiosrc.TestSignalDescs).
var genWaves = func() []struct{ name, help string } {
	w := []struct{ name, help string }{
		{"sine", doc("gen-wave=sine")},
		{"tri", doc("gen-wave=tri")},
		{"sqr", doc("gen-wave=sqr")},
		{"saw", doc("gen-wave=saw")},
		{"noise", doc("gen-wave=noise")},
		{"white", ""}, {"pink", ""}, {"swp", ""}, {"pulse", ""},
	}
	for i := range w {
		if sig, ok := audiosrc.WaveStim(i); ok {
			w[i].help = audiosrc.TestSignalDescs[sig] + ". The freq knob does not change it"
		}
	}
	return w
}()

// fillSelect gives a hidden select its options.
func fillSelect(sel js.Value, def string, vals, texts, titles []string) {
	for i, v := range vals {
		opt := dom.Doc.Call("createElement", "option")
		opt.Set("value", v)
		opt.Set("textContent", texts[i])
		opt.Set("title", titles[i])
		if v == def {
			opt.Set("selected", true)
		}
		sel.Call("appendChild", opt)
	}
	sel.Set("value", def)
}

// waveSVG holds a tiny glyph per waveform (index = audiosrc.Wave*: sine,
// triangle, square, saw, shift-register noise, then the stimuli white, pink,
// sweep and pulse), stroked in currentColor so CSS can dim the ring and light
// the active one.
var waveSVG = []string{
	`<svg viewBox="0 0 24 12"><path d="M1,6 C3.2,1 5.8,1 8,6 C10.2,11 12.8,11 15,6 C17.2,1 19.8,1 22,6" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>`,
	`<svg viewBox="0 0 24 12"><path d="M2,10 L7,2 L12,10 L17,2 L22,10" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>`,
	`<svg viewBox="0 0 24 12"><path d="M2,10 L2,3 L8.5,3 L8.5,10 L15,10 L15,3 L21.5,3 L21.5,10" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>`,
	`<svg viewBox="0 0 24 12"><path d="M2,10 L8,3 L8,10 L14,3 L14,10 L20,3 L20,10" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>`,
	`<svg viewBox="0 0 24 12"><path d="M1,7 L3,7 L3,3 L5,3 L5,9 L8,9 L8,4 L10,4 L10,2 L13,2 L13,8 L15,8 L15,5 L18,5 L18,10 L20,10 L20,6 L23,6" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"/></svg>`,
	// white: dense and even
	`<svg viewBox="0 0 24 12"><path d="M1,6 L2,3 L3,9 L4,2 L5,8 L6,4 L7,10 L8,3 L9,7 L10,1 L11,9 L12,5 L13,11 L14,2 L15,8 L16,4 L17,9 L18,3 L19,7 L20,2 L21,10 L22,5 L23,6" fill="none" stroke="currentColor" stroke-width="1" stroke-linejoin="round"/></svg>`,
	// pink: the same, its highs rolled off
	`<svg viewBox="0 0 24 12"><path d="M1,7 C3,2 4,10 6,5 S9,2 11,7 S14,10 16,6 S19,1 21,5 S22,8 23,6" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"/></svg>`,
	// sweep: a sine rising in pitch
	`<svg viewBox="0 0 24 12"><path d="M1,6 C2.5,0 5,0 7,6 C8.5,12 10,12 11,6 C12,1 13,1 14,6 C14.8,11 15.6,11 16.3,6 C16.9,2 17.5,2 18,6 C18.4,10 18.9,10 19.3,6 C19.7,3 20.1,3 20.4,6 C20.7,9 21,9 21.3,6 C21.6,4 21.9,4 22.2,6" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/></svg>`,
	// pulse: a spike one way, a long shallow recovery the other
	`<svg viewBox="0 0 24 12"><path d="M1,8 L4,8 L5,1 L6,8 Q9,11 12,8 L13,8 L14,1 L15,8 Q18,11 21,8 L23,8" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"/></svg>`,
}

// addSelectorWaveDial adds a ring of waveform glyphs around a selector stack
// (one per option, at the knob's detent angles, all the way round for an
// endless one), lighting the active one and clickable to select — a graphic
// counterpart to addSelectorLabels for a waveform knob.
func addSelectorWaveDial(stack, sel js.Value, off float64) {
	// One glyph per OPTION (not per known waveform) — a select offering only
	// the periodic waves must not grow a phantom noise detent. An option that
	// is not a waveform (OFF) is its name in type.
	opts := sel.Get("options")
	n := min(opts.Get("length").Int(), len(waveSVG)+1)
	dial := dom.Doc.Call("createElement", "span")
	dial.Set("className", "knob-dial")
	circle := dom.Doc.Call("createElement", "span")
	circle.Set("className", "knob-ring-circle")
	dia := strconv.FormatFloat(2*off, 'f', 1, 64) + "%"
	circle.Get("style").Set("width", dia)
	circle.Get("style").Set("height", dia)
	dial.Call("appendChild", circle)
	els := make([]js.Value, n)
	for i := range n {
		l, t := dialLabelPos(labelDeg(sel, i, n), off)
		ic := dom.Doc.Call("createElement", "span")
		if w, err := strconv.Atoi(opts.Index(i).Get("value").String()); err == nil && w >= 0 && w < len(waveSVG) {
			ic.Set("className", "knob-dial-wave clickable")
			ic.Set("innerHTML", waveSVG[w])
		} else {
			ic.Set("className", "knob-dial-lab clickable")
			ic.Set("textContent", opts.Index(i).Get("text").String())
		}
		ic.Get("style").Set("left", l)
		ic.Get("style").Set("top", t)
		dialPosTitle(ic, sel, i)
		els[i] = ic
		idx := i
		dom.On(ic, "click", func(this js.Value, a []js.Value) any {
			sel.Set("selectedIndex", idx)
			dom.Fire(sel, "change")
			return nil
		})
		dial.Call("appendChild", ic)
	}
	hi := func() {
		ci := sel.Get("selectedIndex").Int()
		for j, e := range els {
			e.Get("classList").Call("toggle", "wave-active", j == ci)
			e.Get("classList").Call("toggle", "lab-active", j == ci)
		}
	}
	dom.On(sel, "change", func(this js.Value, a []js.Value) any { hi(); return nil })
	hi()
	stack.Call("insertBefore", dial, stack.Get("firstChild"))
	stack.Get("classList").Call("add", "has-dial")
}

// waveTypeName maps our waveform index to the Web Audio OscillatorNode type.
func waveTypeName(w int) string {
	switch w {
	case 1:
		return "triangle"
	case 2:
		return "square"
	case 3:
		return "sawtooth"
	default:
		return "sine"
	}
}

// buildGeneratorModule wires the per-oscillator modules. Each fills its
// 1-unit module with three cells: a frequency knob (log, equal turn per octave)
// with a Hz LED, a level knob with a % LED, and the waveform knob with the
// channel buttons and inv under it and solo, to hear only it, beside it.
func buildGeneratorModule() {
	for _, osc := range genOscs {
		id, idx := osc.id, osc.idx
		freq := dom.Doc.Call("getElementById", id+"-freq")
		wave := dom.Doc.Call("getElementById", id+"-wave")
		fstack := dom.Doc.Call("getElementById", id+"-fstack")
		lvl := dom.Doc.Call("getElementById", id+"-lvl")
		lstack := dom.Doc.Call("getElementById", id+"-lstack")
		ostack := dom.Doc.Call("getElementById", id+"-ostack")
		if !freq.Truthy() || !fstack.Truthy() {
			continue
		}

		// Freq cell: the FREQ encoder (genFreqKnob), a click a semitone and a
		// turn an octave, so scrolling the knob or the LED steps note by note
		// and the fine disc trims under a semitone. The LED reads hertz to
		// three figures, at the width of the widest value (so 20480 never
		// clips to "2048") — all of which the descriptor below sets up, along
		// with the typed entry and the wheel nudge.
		fknob := genFreqKnob(freq)
		fstack.Call("appendChild", fknob)
		// One-octave piano strip under the knob, lighting the current note.
		fstack.Get("parentNode").Get("parentNode").Call("appendChild", addPianoKeys(freq))

		// Level cell: the level, its envelope's ATTACK and DECAY minis under it
		// (genLevelStack), and between the two the env button that repeats it.
		lstack.Call("appendChild", genLevelStack(osc, lvl))
		lcell := lstack.Get("parentNode").Get("parentNode")
		lcell.Get("classList").Call("add", "gen-lvl-cell")
		ecol := trioColumn(trioPrograms[id+"-env"].legends())
		ecol.Call("setAttribute", "data-param", id+"-env")
		if row := lcell.Call("querySelector", ".minirow"); row.Truthy() {
			row.Call("insertBefore", ecol, row.Get("lastChild"))
		}

		// Out cell: the waveform on one knob, OFF at the bottom and the
		// waves round the ring as glyphs, and beside it solo. Under it OUT,
		// where it goes (mixSetGenOut), which the cell's display, the
		// wave's, reads while it turns.
		wv, wt := []string{"off"}, []string{"off"}
		wh := []string{"OFF — Gen " + osc.letter() + " plays nothing"}
		for i, w := range genWaves {
			wv, wt, wh = append(wv, strconv.Itoa(i)), append(wt, w.name), append(wh, w.help)
		}
		fillSelect(wave, osc.wave, wv, wt, wh)
		ostk := soloKnob(wave)
		addSelectorWaveDial(ostk, wave, 44)
		ostack.Call("appendChild", ostk)
		cell := ostack.Get("parentNode").Get("parentNode")
		col := trioColumn(trioPrograms[id+"-solo"].legends())
		col.Call("setAttribute", "data-param", id+"-solo")
		cell.Call("appendChild", col)
		genOutCell(osc, cell, wave, col)

		// The two value knobs go through the descriptor path, which is what
		// gives them their LED formatting, typed entry, wheel nudge, reset and
		// the Control that Reset All drives — rather than each re-implementing
		// all of it beside the next one. Everything specific to an oscillator
		// is the Apply closure; the rest is the same machinery every parameter
		// cell in the rack already used.
		//
		// The frequency mapping is the one sonify_js.go already defines and,
		// until now, used exactly once: the slider is in semitones and the LED
		// is in hertz, which is precisely what SliderToVal / ValToSlider are
		// for.
		adoptDescControl(ControlDesc{
			ID: id + "-freq", Label: "freq", Min: genKnobLo, Max: genKnobHi, Step: 1, Def: osc.freq,
			LEDID: id + "-led", ResetID: "rst-" + id + "-freq",
			PermaKey: osc.key("f"),
			Apply: func(v float64) {
				aud.fg().SetFreq(idx, FreqFromKnob(v))
				gen.audioUpdate(idx)
			},
			SliderToVal: sonifyFreqFromSlider,
			ValToSlider: sonifySliderFromFreq,
			LEDMin:      genFreqLo, LEDMax: genFreqHi, LEDStep: 1, LEDFloat: true,
		})
		adoptDescControl(ControlDesc{
			ID: id + "-lvl", Label: "lvl", Min: 0, Max: 100, Step: 1, Def: osc.lvl,
			LEDID: id + "-lvl-led", ResetID: "rst-" + id + "-lvl",
			PermaKey: osc.key("l"),
			Apply: func(v float64) {
				aud.fg().SetAmp(idx, v/100)
				gen.audioUpdate(idx)
			},
		})
		// The waveform knob goes through the descriptor path for the same
		// reason the two knobs above do. It has no reset of its own: OFF is
		// a position on its ring, at the bottom, and Reset All still puts it
		// back.
		adoptDescControl(ControlDesc{
			ID: id + "-wave", Label: "wave", IsSelect: true, SelectDef: osc.wave,
			PermaKey: osc.key("w"),
			SelectApply: func(v string) {
				genWaveOff[idx] = v == "off"
				aud.fg().SetOn(idx, v != "off")
				if w, err := strconv.Atoi(v); err == nil {
					aud.fg().SetWave(idx, w)
				}
				gen.audioSync()
				genShowWave(osc)
			},
		})
		// Push the markup's defaults into the generator.
		aud.fg().SetFreq(idx, FreqFromKnob(fgFloat(freq)))
		aud.fg().SetAmp(idx, fgFloat(lvl)/100)
	}
	adoptDescControl(ControlDesc{
		ID: "gen-solo", Label: "solo", IsSelect: true, SelectDef: "",
		PermaKey: "gso",
		SelectApply: func(v string) {
			solo := -1
			for _, o := range genOscs {
				if o.id == "gen-"+v {
					solo = o.idx
				}
			}
			aud.fg().SetSolo(solo)
			gen.audioSync()
			for _, o := range genOscs {
				lightTrios(o.id + "-solo")
			}
		},
	})
	syncTrios()
}

// genHeard reports whether generator i reaches the speakers: pinned to one
// on the Mixer, switched on, and not silenced by another's solo.
func genHeard(i int) bool {
	if genWaveOff[i] || !aud.fg().Audible(i) {
		return false
	}
	return mixOnSpeakers(mixSrcIndex("g" + strconv.Itoa(i+1)))
}

// setSelect sets a hidden select the way its knob or button would.
func setSelect(id, v string) {
	if s := dom.Doc.Call("getElementById", id); s.Truthy() {
		s.Set("value", v)
		dom.Fire(s, "change")
	}
}

// The solo button, a column of its own (trioColumn).
func init() {
	for _, o := range genOscs {
		letter := o.id[len("gen-"):] // the solo select's value
		trioPrograms[o.id+"-solo"] = trioProgram{
			keys: []string{"solo"},
			help: []string{docf("gen-solo-btn", "gen", o.letter())},
			press: func(int) {
				v := letter
				if s := dom.Doc.Call("getElementById", "gen-solo"); s.Truthy() && s.Get("value").String() == letter {
					v = ""
				}
				setSelect("gen-solo", v)
			},
			lit: func() int {
				if s := dom.Doc.Call("getElementById", "gen-solo"); s.Truthy() && s.Get("value").String() == letter {
					return 0
				}
				return -1
			},
		}
	}
}

// generator is the signal generator's audio graph: the speakers' copy of the
// generators. The rack's own signal is audiosrc.Bus's; this plays the same
// parameters out loud, each generator into its column of the Mixer, which
// puts it on the speakers its pins say.
type generator struct {
	ctx      js.Value
	osc      [audiosrc.OscCount]js.Value
	fade     [audiosrc.OscCount]js.Value // each node's own, for one going over to another
	kind     [audiosrc.OscCount]int      // the wave gen.osc[i] is for, -1 for none
	gain     [audiosrc.OscCount]js.Value
	env      [audiosrc.OscCount]js.Value // each one's envelope (genEnvTick), level → env → the Mixer
	noiseBuf js.Value                    // shared 2-s LFSR noise loop
	stimBufs map[int]js.Value            // one loop per stimulus wave, made on first use
	// startedAt is when each node started on the audio clock: a stimulus
	// loop is at its start then, and the latency probe times its pulses
	// from it.
	startedAt [audiosrc.OscCount]float64
	running   bool
}

var gen generator

// audioSync starts the Web Audio graph if any oscillator is heard (genHeard),
// stops it if none is, and otherwise just refreshes the running nodes.
func (g *generator) audioSync() {
	found := false
	for i := range genOscs {
		found = found || genHeard(i)
	}
	switch {
	case found && !g.running:
		g.audioStart()
	case !found && g.running:
		g.audioStop()
	case g.running:
		for i := range audiosrc.OscCount {
			g.audioUpdate(i)
		}
	}
}

func fgFloat(el js.Value) float64 {
	return parseOr0(el.Get("value").String())
}

// ── Web Audio output ──────────────────────────────────────────────────────

// noiseBuffer builds (once) the shift-register noise loop the noise wave
// plays through an AudioBufferSourceNode — the same 15-bit LFSR the FuncGen
// analysis path steps, so what you hear is what the scope sees. The freq
// knob maps to playbackRate, sweeping the noise from rumble to hiss.
func (g *generator) noiseBuffer(ctx js.Value) js.Value {
	if g.noiseBuf.Truthy() {
		return g.noiseBuf
	}
	sr := int(ctx.Get("sampleRate").Float())
	buf := ctx.Call("createBuffer", 1, sr*2, sr)
	data := buf.Call("getChannelData", 0)
	lfsr := uint32(0x4001)
	for i := range sr * 2 {
		bit := (lfsr ^ (lfsr >> 1)) & 1
		lfsr = (lfsr >> 1) | (bit << 14)
		v := -1.0
		if lfsr&1 == 1 {
			v = 1
		}
		data.SetIndex(i, v)
	}
	g.noiseBuf = buf
	return buf
}

// stimBuffer builds (once per wave) a loop of a stimulus wave, synthesized by
// the same library the rack's signal plays it from (audiosrc.StimLoop), so
// the speakers and the scope have the one definition of pink noise.
func (g *generator) stimBuffer(ctx js.Value, w int) js.Value {
	if b, ok := g.stimBufs[w]; ok {
		return b
	}
	sr := int(ctx.Get("sampleRate").Float())
	pts := audiosrc.StimLoop(w, sr)
	buf := ctx.Call("createBuffer", 1, len(pts), sr)
	f32 := js.Global().Get("Float32Array").New(len(pts))
	js.CopyBytesToJS(js.Global().Get("Uint8Array").New(f32.Get("buffer")), glctx.Bytes(pts))
	buf.Call("copyToChannel", f32, 0)
	if g.stimBufs == nil {
		g.stimBufs = map[int]js.Value{}
	}
	g.stimBufs[w] = buf
	return buf
}

// ensureNode makes gen.osc[i] the node for wave w — an OscillatorNode for the
// periodic waves, a looped AudioBufferSourceNode of LFSR noise or of a
// stimulus for the others. The node of the wave before fades out under it:
// one stopped short clicks.
func (g *generator) ensureNode(i, w int) {
	if g.kind[i] == w && g.osc[i].Truthy() {
		return
	}
	// Started a moment ahead, so it starts on the sample asked for and the
	// time is known, and the node it replaces fades from that sample. A
	at := g.ctx.Get("currentTime").Float() + genStartLead
	if g.osc[i].Truthy() {
		g.nodeFade(i, at)
	}
	var node js.Value
	_, stim := audiosrc.WaveStim(w)
	switch {
	case w == audiosrc.WaveLFSR:
		node = g.ctx.Call("createBufferSource")
		node.Set("buffer", g.noiseBuffer(g.ctx))
		node.Set("loop", true)
	case stim:
		node = g.ctx.Call("createBufferSource")
		node.Set("buffer", g.stimBuffer(g.ctx, w))
		node.Set("loop", true)
	default:
		node = g.ctx.Call("createOscillator")
	}
	fade := g.ctx.Call("createGain")
	if g.osc[i].Truthy() {
		fade.Get("gain").Set("value", 0)
		fade.Get("gain").Call("setTargetAtTime", 1, at, keysynth.LevelGlideSeconds)
	}
	node.Call("connect", fade)
	fade.Call("connect", g.gain[i])
	node.Call("start", at)
	g.startedAt[i] = at
	// The rack's signal plays it from its start on the same sample.
	b := aud.rackBus()
	b.Restart(i, int64(math.Round(at*float64(b.SampleRate()))))
	g.osc[i], g.fade[i], g.kind[i] = node, fade, w
}

// nodeFade fades generator i's node out from time at and stops it, silent.
func (g *generator) nodeFade(i int, at float64) {
	g.fade[i].Get("gain").Call("setTargetAtTime", 0, at, keysynth.LevelGlideSeconds)
	g.osc[i].Call("stop", at+genFadeSeconds)
}

// audioStart builds the Web Audio graph (one node per generator → level →
// the Envelope → its column of the Mixer) and starts it, mirroring the
// generators' params.
func (g *generator) audioStart() {
	if g.running {
		return
	}
	// We're inside a user-gesture handler, so the acquire's resume is allowed
	// under the browser autoplay policy.
	g.ctx = mixAcquire()
	if !g.ctx.Truthy() {
		return
	}
	for i := range audiosrc.OscCount {
		gain := g.ctx.Call("createGain")
		env := g.ctx.Call("createGain") // its envelope (genEnvTick)
		gain.Call("connect", env)
		env.Call("connect", mixIn("g"+strconv.Itoa(i+1)))
		g.gain[i], g.env[i] = gain, env
		g.kind[i] = -1
		g.ensureNode(i, aud.fg().Wave(i))
	}
	g.running = true
	for i := range audiosrc.OscCount {
		g.audioUpdate(i)
	}
}

// audioStop fades the generators out, and takes their graph away once they
// are silent.
func (g *generator) audioStop() {
	if !g.running {
		return
	}
	now := g.ctx.Get("currentTime").Float()
	gone := make([]js.Value, 0, 2*audiosrc.OscCount)
	for i := range audiosrc.OscCount {
		if g.osc[i].Truthy() {
			g.nodeFade(i, now)
		}
		gone = append(gone, g.gain[i], g.env[i])
		g.osc[i], g.gain[i], g.env[i] = js.Undefined(), js.Undefined(), js.Undefined()
		g.kind[i] = -1
	}
	g.ctx = js.Undefined()
	g.running = false
	var done js.Func
	done = js.FuncOf(func(js.Value, []js.Value) any {
		done.Release()
		for _, n := range gone {
			if n.Truthy() {
				n.Call("disconnect")
			}
		}
		mixRelease()
		return nil
	})
	js.Global().Call("setTimeout", done, 2*1000*genFadeSeconds)
}

// audioUpdate pushes oscillator i's waveform, frequency and level to its
// Web Audio nodes.
func (g *generator) audioUpdate(i int) {
	if !g.running || !g.osc[i].Truthy() {
		return
	}
	w := aud.fg().Wave(i)
	g.ensureNode(i, w)
	_, stim := audiosrc.WaveStim(w)
	switch {
	case w == audiosrc.WaveLFSR:
		// The LFSR loop's clock tracks the freq knob via playback rate, the
		// same 32× mapping the analysis path uses.
		rate := aud.fg().Freq(i) * 32 / g.ctx.Get("sampleRate").Float()
		g.osc[i].Get("playbackRate").Set("value", rate)
	case stim:
		// A stimulus plays at its own rate.
	default:
		g.osc[i].Set("type", waveTypeName(w))
		g.osc[i].Get("frequency").Set("value", aud.fg().Freq(i))
	}
	level := 0.0
	if genHeard(i) {
		level = aud.fg().Amp(i) * 0.3 // headroom
	}
	gainSet(g.gain[i], level)
}

// genStartLead is how far ahead of the audio clock a generator's node is
// started: more than a render quantum (128 samples), so the start is not
// already past when the audio thread reads it.
const genStartLead = 0.02

// genFadeSeconds is how long a generator's node plays on as it fades out.
const genFadeSeconds = 8 * keysynth.LevelGlideSeconds
