package framegl

import (
	"image"

	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// crossfade is the crossfade of a drawer's frames, and what it needs of the frame before.
type crossfade struct {
	pass    *TransitionPass
	off     bool // its programs did not build
	number  int
	last    *sceneframe.Frame // the frame shown last, and whether it went through the passes
	passed  bool
	picture any // as the crossfade has it now
}

// draw shows f with its crossfade over it, and reports whether it could.
func (x *crossfade) draw(d *Drawer, size image.Point, pane image.Rectangle, f *sceneframe.Frame, fresh bool) bool {
	if x.off {
		return false
	}
	if x.pass == nil {
		var err error
		if x.pass, err = TransitionPassNew(d.gl); err != nil {
			x.off = true
			return false
		}
		x.pass.TopFirst = true
	}
	p := &d.passes
	sized := f.Size
	if f.Image != nil {
		sized = image.Pt(f.Image.W, f.Image.H)
	}
	x.pass.Sized(sized)
	if f.Crossfade.Number != x.number {
		x.number = f.Crossfade.Number
		if x.last != nil {
			if !x.passed {
				p.frameStep(d, x.last)
			}
			if p.drawn {
				x.pass.Hold(p.out[p.cur].tex)
			}
			if !x.passed {
				p.forget()
			}
		}
	}
	if fresh || !p.drawn || x.picture == nil {
		p.frameStep(d, f)
		if !p.drawn {
			return false
		}
		x.picture = x.pass.Draw(p.out[p.cur].tex, f.Crossfade.Uniforms, nil)
	}
	p.show(d, size, pane, x.picture, sized)
	return true
}

// frameStep is step for any frame: one that is a picture is the finished one as it is.
func (p *framePasses) frameStep(d *Drawer, f *sceneframe.Frame) {
	m := f.Image
	if m == nil {
		p.step(d, f)
		return
	}
	p.forget()
	if m.W <= 0 || m.H <= 0 || len(m.Px) < 3*m.W*m.H {
		return
	}
	t := &p.out[p.cur]
	t.ensure(d.gl, image.Pt(m.W, m.H))
	d.gl.TextureSubUpload(t.tex, 0, 0, m.W, m.H, d.pictureBytes(m))
	p.drawn = true
}
