//go:build gio && ((cgo && unix) || js)

package scenegl

import (
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/0magnet/gio/gpu/glimage"
)

// persistQueue is model persistence's pushes since the last GL frame: Gio
// may skip a frame the rack made, and its lines are kept all the same.
type persistQueue struct {
	push  []float32
	mode  linedraw.Mode
	clear bool
	look  *linedraw.Uniforms
}

// persistQueueAdd queues f's model persistence. Called with l.mu held.
func (l *Layer) persistQueueAdd(f *sceneframe.Frame) {
	p := f.ModelPersist
	q := &l.persistQ
	if p == nil {
		q.look = nil
		return
	}
	if p.Clear || p.Mode != q.mode {
		q.push, q.clear = q.push[:0], true
	}
	q.push, q.mode = append(q.push, p.Push...), p.Mode
	u := p.Uniforms
	q.look = &u
}

// persistDraw adds what model persistence keeps to the bound framebuffer,
// whose viewport is the first cell's.
func (l *Layer) persistDraw(f *glimage.Functions) {
	l.mu.Lock()
	q := &l.persistQ
	look, fresh, mode := q.look, q.clear, q.mode
	l.persistPush = append(l.persistPush[:0], q.push...)
	push := l.persistPush
	q.push, q.clear = q.push[:0], false
	l.mu.Unlock()
	if look == nil || l.modelsOff.Load() || l.lines3D == nil {
		if look == nil && l.ring.Len() > 0 {
			l.ring.Clear()
		}
		return
	}
	if fresh {
		l.ring.Clear()
	}
	g := l.lgl
	g.f = f
	if len(push) > 0 {
		l.ring.Push(g, mode, push)
	}
	l.persistKeptDraw(f, look)
}

// persistKeptDraw adds what is kept, as look has it, to the bound framebuffer.
func (l *Layer) persistKeptDraw(f *glimage.Functions, look *linedraw.Uniforms) {
	if l.modelsOff.Load() || l.lines3D == nil || l.ring.Len() == 0 {
		return
	}
	g := l.lgl
	g.f = f
	l.lines3D.UniformsSet(look)
	g.BlendAdd(true)
	l.ring.Draw(g, look.Now-look.Life)
	g.BlendAdd(false)
}
