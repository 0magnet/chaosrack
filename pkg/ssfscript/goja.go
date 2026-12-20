//go:build (!js || canvasonly) && !sceneplayer

package ssfscript

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/dop251/goja"
)

// stepBudget is how long one frame of a script may run before it is
// stopped, so a loop in it cannot hang the rack.
const stepBudget = 250 * time.Millisecond

// gojaEngine runs a script in goja, on the caller's goroutine.
type gojaEngine struct {
	vm   *goja.Runtime
	fn   goja.Callable
	dead error
}

func newEngine(src string) (engine, error) {
	vm := goja.New()
	t := time.AfterFunc(stepBudget, func() { vm.Interrupt("script.js took too long") })
	_, err := vm.RunString(source(src))
	t.Stop()
	if err != nil {
		return nil, err
	}
	fn, ok := goja.AssertFunction(vm.Get("__ssfStepBound"))
	if !ok {
		return nil, errors.New("script.js: the SSF script API did not start")
	}
	e := &gojaEngine{vm: vm, fn: fn}
	return e, nil
}

func (e *gojaEngine) step(dt float64, globals string) (Result, bool, error) {
	if e.dead != nil {
		return Result{}, false, e.dead
	}
	t := time.AfterFunc(stepBudget, func() { e.vm.Interrupt("script.js took too long") })
	defer t.Stop()
	out, err := e.fn(goja.Undefined(), e.vm.ToValue(dt), e.vm.ToValue(globals))
	if err != nil {
		e.dead = err
		return Result{}, false, err
	}
	r, err := resultParse(out.String())
	return r, err == nil, err
}

func (e *gojaEngine) close() { e.vm.Interrupt("closed") }

// resultParse reads a frame's result as api.js writes it.
func resultParse(s string) (Result, error) {
	var w struct {
		U map[string][]float64 `json:"u"`
		C []struct {
			Op string    `json:"op"`
			N  string    `json:"n"`
			V  []float64 `json:"v"`
			D  int       `json:"d"`
			B  string    `json:"b"`
		} `json:"c"`
		P []string `json:"p"`
	}
	if err := json.Unmarshal([]byte(s), &w); err != nil {
		return Result{}, err
	}
	r := Result{Uniforms: w.U, Prints: w.P}
	for _, c := range w.C {
		r.Controls = append(r.Controls, Change{Op: c.Op, Name: c.N, Values: c.V, Dimension: c.D, Bank: c.B})
	}
	return r, nil
}
