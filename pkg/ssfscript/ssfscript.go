// Package ssfscript runs a Synesthesia scene's script.js once a frame
// (https://app.synesthesia.live/docs/ssf/script.html): the script reads
// the scene's inputs as globals and sets uniforms and controls through
// the SSF script API (api.js), and nothing else. On the page it runs in a
// Web Worker, the browser's own JavaScript with no DOM and no network;
// natively in goja, a JavaScript engine written in Go.
package ssfscript

import (
	_ "embed" // api.js
	"math"
	"sort"
	"strconv"
	"strings"
)

// api is the SSF script API, run before the scene's script.
//
//go:embed api.js
var api string

// Result is what one frame of a script asked for.
type Result struct {
	// Uniforms are the uniforms it set, each 1 to 4 floats.
	Uniforms map[string][]float64
	// Controls are the changes to the scene's controls, in order.
	Controls []Change
	// Prints are what it printed, and its errors.
	Prints []string
}

// Change is a change a script asks of a control (setControl and the
// functions beside it).
type Change struct {
	// Op is set, norm (set with values 0 to 1), random, default,
	// randomGroup or defaultGroup.
	Op   string
	Name string // the control, or the group for the group ops
	// Values are the new values, and Dimension the one of them it sets,
	// -1 for all.
	Values    []float64
	Dimension int
	// Bank is "meta" for one of Synesthesia's meta controls.
	Bank string
}

// Script is a scene's script.js, running.
type Script struct {
	eng engine
}

// engine runs the API and a script: the page's Worker or goja.
type engine interface {
	// step runs a frame, giving the result of the newest frame finished
	// since the last step, ok false for none yet.
	step(dt float64, globals string) (r Result, ok bool, err error)
	close()
}

// New starts src, a scene's script.js.
func New(src string) (*Script, error) {
	e, err := newEngine(src)
	if err != nil {
		return nil, err
	}
	return &Script{eng: e}, nil
}

// Step runs one frame dt seconds after the last, with the scene's inputs
// by name: a float, or a vector as 2 to 4 floats. ok is false where no
// frame finished since the last step, as on the page, where the script
// runs beside the frame and its result comes a frame late.
func (s *Script) Step(dt float64, inputs map[string][]float64) (Result, bool, error) {
	return s.eng.step(dt, inputsJSON(inputs))
}

// Close stops the script.
func (s *Script) Close() { s.eng.close() }

// inputsJSON writes inputs as a JSON object, a float alone and a vector as
// an array, without encoding/json, which TinyGo's reflection makes slow.
func inputsJSON(in map[string][]float64) string {
	names := make([]string, 0, len(in))
	for n := range in {
		names = append(names, n)
	}
	sort.Strings(names)
	var b strings.Builder
	b.WriteByte('{')
	for i, n := range names {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Quote(n))
		b.WriteByte(':')
		v := in[n]
		if len(v) == 1 {
			b.WriteString(number(v[0]))
			continue
		}
		b.WriteByte('[')
		for k, x := range v {
			if k > 0 {
				b.WriteByte(',')
			}
			b.WriteString(number(x))
		}
		b.WriteByte(']')
	}
	b.WriteByte('}')
	return b.String()
}

// number is x as JSON takes it, 0 for what JSON has no number for.
func number(x float64) string {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return "0"
	}
	return strconv.FormatFloat(x, 'g', -1, 64)
}

// glue keeps the API's step function under a name of its own, before the
// scene's script runs.
const glue = `
var __ssfStepBound = __ssfStep;
`

// source is the whole program an engine runs: the API, then the scene's
// script.
func source(script string) string {
	return api + "\n" + glue + "\n" + script + "\n"
}
