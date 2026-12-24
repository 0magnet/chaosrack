//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/glctx"
)

// keysFrozenSound is the frozen sound SHP's frozen position plays. A note goes
// on with the one it was struck with.
type keysFrozenSound struct {
	sound  *FrozenSound
	buffer js.Value
}

var keysFrozen keysFrozenSound

// bufferOf is the sound for the browser to play, undefined while there is none.
func (k *keysFrozenSound) bufferOf(ctx js.Value) js.Value {
	if k.sound != nil && !k.buffer.Truthy() {
		k.buffer = ctx.Call("createBuffer", 1, len(k.sound.Loop), k.sound.Rate)
		k.buffer.Call("copyToChannel", glctx.SliceToTypedArray(k.sound.Loop), 0)
	}
	return k.buffer
}

// press freezes the newest moment of the rack's sound, or lets go of the one
// there is.
func (k *keysFrozenSound) press() error {
	was := k.sound
	*k = keysFrozenSound{}
	if was != nil {
		return nil
	}
	rate := takensSourceRate()
	n := int(FrozenHeardSeconds * float64(rate))
	l, r := make([]float32, n), make([]float32, n)
	cursor := max(tap.head()-n, 0)
	n = tap.readStereo(&cursor, l, r)
	var err error
	k.sound, err = FrozenSoundOf(l[:n], r[:n], rate)
	return err
}
