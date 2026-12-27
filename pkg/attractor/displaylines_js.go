//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// linePair is two character displays one over the other that say one thing.
type linePair struct {
	first, second js.Value
	chars         int
}

func linePairByID(first, second string, chars int) linePair {
	byID := func(id string) js.Value { return dom.Doc.Call("getElementById", id) }
	return linePair{byID(first), byID(second), chars}
}

// write puts text on the two, with tip as what a mouse over either says.
func (p linePair) write(text, tip string) {
	first, second := DisplayLines(text, p.chars)
	setDotText(p.first, first)
	setDotText(p.second, second)
	p.first.Set("title", tip)
	p.second.Set("title", tip)
}

// failShow has both be in the color of what went wrong, or not.
func (p linePair) failShow(failed bool) {
	for _, line := range []js.Value{p.first, p.second} {
		line.Get("classList").Call("toggle", "fail", failed)
	}
}
