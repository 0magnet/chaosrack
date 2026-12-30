package rackhost

import (
	"errors"
	"fmt"
	"image"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/colorspace"
)

// BEHIND's B, the backdrop's own colors (attractor's backlayer.go). With it on,
// the Colors module's controls are the backdrop's palette and the MODEL knob and
// the bank are the backdrop's, while Rack.value goes on saying the model's.

// backLayer is the backdrop's coloring and whether the panel is on it.
type backLayer struct {
	pal     attractor.LayerPalette // while the panel is not on it
	editing bool
	// front is what the model has for the controls that are the backdrop's.
	front map[string]string
	// put is where the controls were put for pal, which has colors no knob does.
	put map[string]string
	// lut is lutOf by brightness.
	lut   [256][3]uint8
	lutOf attractor.LayerPalette
}

// backSwatches are the Palette's knobs a backdrop has its own of.
var backSwatches = [3]string{"ck-color-base", "ck-color-mid", "ck-color-top"}

// backControls is palette p as the Colors module's controls stand for it.
func backControls(p attractor.LayerPalette) map[string]string {
	f := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 32) }
	out := map[string]string{
		"gradient-source": strconv.Itoa(p.Source), "gradient-colors": strconv.Itoa(p.Colors),
		"rainbow-freq": f(float64(p.Freq)), "palette-shift": f(float64(p.Shift)),
	}
	for i, c := range [3][3]float32{p.Base, p.Mid, p.Top} {
		hue, level := attractor.KnobDial(colorspace.Hex(c))
		out[backSwatches[i]+"-hue"] = strconv.FormatFloat(hue, 'f', 2, 64)
		out[backSwatches[i]+"-lvl"] = strconv.FormatFloat(level, 'f', 2, 64)
	}
	return out
}

// backPalette is the backdrop's palette. Called with r.mu held.
func (r *Rack) backPalette() attractor.LayerPalette {
	p := r.back.pal
	if !r.back.editing {
		return p
	}
	at := func(id string) (v float32, moved bool) {
		i, ok := r.byID[id]
		if !ok || r.ctls[i].Value == r.back.put[id] {
			return 0, false
		}
		f, err := strconv.ParseFloat(r.ctls[i].Value, 32)
		return float32(f), err == nil
	}
	if v, moved := at("gradient-source"); moved {
		p.Source = int(v)
	}
	if v, moved := at("gradient-colors"); moved {
		p.Colors = int(v)
	}
	if v, moved := at("rainbow-freq"); moved {
		p.Freq = v
	}
	if v, moved := at("palette-shift"); moved {
		p.Shift = v
	}
	for i, c := range []*[3]float32{&p.Base, &p.Mid, &p.Top} {
		hue, level := backSwatches[i]+"-hue", backSwatches[i]+"-lvl"
		_, turned := at(hue)
		if _, dimmed := at(level); turned || dimmed {
			*c = attractor.KnobColor(r.shownAt(hue), r.shownAt(level))
		}
	}
	return p
}

// backModel is the model B points the panel at, "" where nothing behind or on
// the model has controls of its own. Called with r.mu held.
func (r *Rack) backModel() string {
	return attractor.BackLayerModel(r.value("bg-visual"), r.value("skin-visual"))
}

// backEditSet points the Colors module, MODEL and the bank at the backdrop, or
// back at the model. Called with r.mu held.
func (r *Rack) backEditSet(on bool) {
	b := &r.back
	on = on && r.backModel() != ""
	if on != b.editing {
		if on {
			r.focusAll() // the backdrop is behind every cell
			b.front, b.put = map[string]string{}, map[string]string{}
			for _, id := range r.modelIDs() {
				b.front[id] = r.value(id)
			}
			for id, v := range backControls(b.pal) {
				if i, ok := r.byID[id]; ok {
					b.front[id] = r.ctls[i].Value
					r.standAt(id, v)
					b.put[id] = r.ctls[i].Value
				}
			}
			b.editing = true
		} else {
			b.pal = r.backPalette()
			was := b.front
			b.editing, b.front, b.put = false, nil, nil
			for id, v := range was {
				r.standAt(id, v)
			}
		}
	}
	r.standAt("edit-back", map[bool]string{false: "0", true: "1"}[on])
	r.backFollow()
}

// backFollow has MODEL and the bank show the backdrop there is now, and takes
// the panel off one with no controls. Called with r.mu held.
func (r *Rack) backFollow() {
	if r.back.editing {
		m := r.backModel()
		if m == "" {
			r.backEditSet(false)
			return
		}
		r.standAt(r.selector, m)
	}
	r.panelFollow()
}

// backTakes turns B itself, and MODEL with the panel on the backdrop, which then
// chooses among backdrops and refuses any other model. Called with r.mu held.
func (r *Rack) backTakes(id, v string) (taken bool, err error) {
	if i, ok := r.byID[id]; ok && id == "edit-back" {
		if v, err = r.settled(&r.ctls[i], v); err != nil {
			return true, fmt.Errorf("%s: %w", id, err)
		}
		r.backEditSet(v == "1")
		return true, nil
	}
	if !r.back.editing || id != r.selector && !isFamily(id) {
		return false, nil
	}
	if attractor.BackLayerModel(v, "") != "" && v != r.value("bg-visual") {
		return true, r.set("bg-visual", v)
	}
	return true, nil
}

// backLinkBegin is before a link sets part of a look, or with merge what it
// says alone. Called with r.mu held.
func (r *Rack) backLinkBegin(part attractor.LookPart, merge bool) {
	r.backEditSet(false)
	if part == attractor.LookPartPicture || part == linkWhole && !merge {
		r.back.pal = attractor.DefaultBackPalette
	}
}

// backLinkLoad has v, a link's palette, be the backdrop's.
func (r *Rack) backLinkLoad(v string) error {
	pal, ok := attractor.ParseLayerPalette(v)
	if !ok {
		return errors.New("not a palette")
	}
	r.mu.Lock()
	r.back.pal = pal
	r.mu.Unlock()
	return nil
}

// backRecolored is m, a backdrop of kind on the scene's background, with its
// palette over its own colors by brightness, where it has that. m may be drawn
// into. Called with r.mu held.
func (r *Rack) backRecolored(kind string, m *image.RGBA) *image.RGBA {
	p := r.backPalette()
	if m == nil || kind == "spectrogram" || !attractor.FlatBackdrop(kind) || !attractor.BackdropRecolors(kind, p.Source) {
		return m
	}
	b := &r.back
	if b.lutOf != p {
		b.lutOf = p
		at := p.Map()
		for i := range b.lut {
			c, g, bl, _ := at.At(float64(i) / 255).RGBA()
			b.lut[i] = [3]uint8{uint8(c >> 8), uint8(g >> 8), uint8(bl >> 8)} //nolint:gosec // 16 bits to 8
		}
	}
	for i := 0; i+3 < len(m.Pix); i += 4 {
		px := m.Pix[i : i+3 : i+3]
		if kind != "desk" || !isBack(px) { // the others fill the scene
			l := (299*int(px[0]) + 587*int(px[1]) + 114*int(px[2]) + 500) / 1000
			copy(px, b.lut[l][:])
		}
	}
	return m
}
