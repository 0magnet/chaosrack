package scene

import (
	"math"
	"sync"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/scenemask"
)

// TransitionBlend draws step over px, a w by h RGB frame: the new
// picture, with old, the picture held from before, given up over it. It
// keeps nothing between frames, so a slit scan has only this frame's
// columns and a mask names no image; TransitionCanvas keeps both.
func TransitionBlend(px, old []byte, w, h int, step TransitionStep) {
	var tc TransitionCanvas
	tc.Blend(px, old, w, h, step)
}

// TransitionCanvas draws transitions on the CPU, as the page's pass draws
// them from the same TransitionUniforms, and keeps what they need between
// frames: the slit scan's frozen columns and the mask's levels.
type TransitionCanvas struct {
	// Images are the scene's mask images, nil for none.
	Images *MaskImages
	scan   []byte
	// scanned is how many columns from the left scan holds, and
	// scanProgress the progress it was filled to.
	scanned      int
	scanProgress float64
	levels       MaskLevels
}

// Blend draws step over px, a w by h RGB frame, with old the picture
// held from before the switch.
func (tc *TransitionCanvas) Blend(px, old []byte, w, h int, step TransitionStep) {
	if step.Kind == "" || step.Kind == scenekit.TransitionMorph || len(old) != len(px) || len(px) < w*h*3 {
		return
	}
	u := TransitionUniforms(step, w, h)
	f := float64(u.Mix)
	switch u.Kind {
	case linedraw.TransitionKindFade:
		for i, n := range px {
			c := float64(step.Color[i%3])
			if f < 0.5 {
				px[i] = byte(float64(old[i])*(1-2*f) + c*2*f + 0.5)
			} else {
				px[i] = byte(c*(2-2*f) + float64(n)*(2*f-1) + 0.5)
			}
		}
	case linedraw.TransitionKindZoom:
		grown := warpFrame(nil, old, w, h, float64(u.Zoom), 0)
		for i, n := range px {
			px[i] = max(n, byte((1-f)*float64(grown[i])+0.5))
		}
	case linedraw.TransitionKindWipe:
		dx, dy := float64(u.Dir[0]), float64(u.Dir[1])
		edge, soft := float64(u.Edge), float64(u.Soft)
		for y := range h {
			py := float64(y) + 0.5 - float64(h)/2
			for x := range w {
				d := (float64(x)+0.5-float64(w)/2)*dx + py*dy
				m := linedraw.TransitionSmoothstep(edge-soft, edge+soft, d)
				mixPixel(px, old, (y*w+x)*3, m)
			}
		}
	case linedraw.TransitionKindMask:
		levels := tc.levels.Of(step.Mask, w, h, tc.Images)
		for i, l := range levels {
			mixPixel(px, old, i*3, float64(scenemask.Lit(l, u.MaskThreshold, u.Mask.Soft)))
		}
	case linedraw.TransitionKindPixelate:
		src := old
		if f >= 0.5 {
			src = append([]byte(nil), px...)
		}
		pixelate(px, src, w, h, u.Block)
	case linedraw.TransitionKindRipple:
		newer := append([]byte(nil), px...)
		ripple(px, old, newer, w, h, u)
	case linedraw.TransitionKindGlitch:
		newer := append([]byte(nil), px...)
		glitch(px, old, newer, w, h, u)
	case linedraw.TransitionKindSlitscan:
		tc.slitscan(px, old, w, h, u, step.Progress)
	default:
		for i, n := range px {
			px[i] = byte(float64(old[i])*(1-f) + float64(n)*f + 0.5)
		}
	}
}

// mixPixel lays old over the new pixel at o in px by m, 0 to 1.
func mixPixel(px, old []byte, o int, m float64) {
	for c := range 3 {
		px[o+c] = byte(float64(px[o+c])*(1-m) + float64(old[o+c])*m + 0.5)
	}
}

// fetchAt is the pixel of src at x, y, in pixels with y down, held to the
// frame, as GLSL's fetchAt.
func fetchAt(src []byte, w, h int, x, y float64) []byte {
	i := min(max(int(math.Floor(x)), 0), w-1)
	j := min(max(int(math.Floor(y)), 0), h-1)
	o := (j*w + i) * 3
	return src[o : o+3]
}

// sampleAt is src at x, y between its pixels, as a GPU's linear sampling
// with clamped edges reads it, into c.
func sampleAt(c *[3]float64, src []byte, w, h int, x, y float64) {
	x, y = x-0.5, y-0.5
	x0, y0 := math.Floor(x), math.Floor(y)
	fx, fy := x-x0, y-y0
	i, j := int(x0), int(y0)
	at := func(i, j, ch int) float64 {
		i, j = min(max(i, 0), w-1), min(max(j, 0), h-1)
		return float64(src[(j*w+i)*3+ch])
	}
	for ch := range 3 {
		top := at(i, j, ch)*(1-fx) + at(i+1, j, ch)*fx
		bot := at(i, j+1, ch)*(1-fx) + at(i+1, j+1, ch)*fx
		c[ch] = top*(1-fy) + bot*fy
	}
}

// pixelate draws src into px in blocks of block pixels from the frame's
// middle, each the brightest of sixteen samples in it mixed with their
// mean, so thin lines stay lit, as GLSL's pixelated.
func pixelate(px, src []byte, w, h int, block float32) {
	b := float64(block)
	cx, cy := float64(w)/2, float64(h)/2
	var cache [3]byte
	for y := range h {
		by := math.Floor((float64(y)+0.5-cy)/b)*b + cy
		lastX := math.NaN()
		for x := range w {
			bx := math.Floor((float64(x)+0.5-cx)/b)*b + cx
			if bx != lastX {
				lastX = bx
				var sum, top [3]float64
				for j := range 4 {
					for i := range 4 {
						s := fetchAt(src, w, h, bx+(float64(i)+0.5)*b*0.25, by+(float64(j)+0.5)*b*0.25)
						for c := range 3 {
							sum[c] += float64(s[c])
							top[c] = max(top[c], float64(s[c]))
						}
					}
				}
				for c := range 3 {
					cache[c] = byte(sum[c]/16*0.3 + top[c]*0.7 + 0.5)
				}
			}
			copy(px[(y*w+x)*3:], cache[:])
		}
	}
}

// ripple draws both pictures pushed outward and back from the middle by
// a ring wave, the new dissolving in, as GLSL's ripple.
func ripple(px, old, newer []byte, w, h int, u linedraw.TransitionUniforms) {
	m := linedraw.TransitionSmoothstep(0.25, 0.75, float64(u.Mix))
	amp, wave, phase := float64(u.Amp), float64(u.Wave), float64(u.Phase)
	var a, b [3]float64
	for y := range h {
		for x := range w {
			px0, py0 := float64(x)+0.5, float64(y)+0.5
			dx, dy := px0-float64(w)/2, py0-float64(h)/2
			r := math.Hypot(dx, dy)
			qx, qy := px0, py0
			if r > 0 {
				s := amp * math.Sin(r/wave*2*math.Pi-phase)
				qx, qy = px0+dx/r*s, py0+dy/r*s
			}
			sampleAt(&a, old, w, h, qx, qy)
			sampleAt(&b, newer, w, h, qx, qy)
			o := (y*w + x) * 3
			for c := range 3 {
				px[o+c] = byte(a[c]*(1-m) + b[c]*m + 0.5)
			}
		}
	}
}

// glitchBands is how many bands a glitch slides.
const glitchBands = 24

// glitch splits the colors and slides bands sideways, each band turning
// to the new picture at its own moment, as GLSL's glitched.
func glitch(px, old, newer []byte, w, h int, u linedraw.TransitionUniforms) {
	split := math.Floor(float64(u.Amp) * 0.012 * float64(w))
	for y := range h {
		py := float64(y) + 0.5
		band := int32(math.Floor(py / float64(h) * glitchBands))
		shift := 0.0
		if scenemask.Hash01(band, u.Step, 1) > 0.55 {
			shift = math.Floor((float64(scenemask.Hash01(band, u.Step, 2)) - 0.5) * 2 * float64(u.Amp) * 0.15 * float64(w))
		}
		src := old
		if float64(u.Mix) > 0.2+0.6*float64(scenemask.Hash01(band, 0, 3)) {
			src = newer
		}
		for x := range w {
			qx := float64(x) + 0.5 - shift
			o := (y*w + x) * 3
			px[o] = fetchAt(src, w, h, qx+split, py)[0]
			px[o+1] = fetchAt(src, w, h, qx, py)[1]
			px[o+2] = fetchAt(src, w, h, qx-split, py)[2]
		}
	}
}

// slitscan freezes each column of the new picture as the slit passes it
// and shows the old picture ahead of the slit, then dissolves the frozen
// columns into the live picture, as GLSL's slit scan.
func (tc *TransitionCanvas) slitscan(px, old []byte, w, h int, u linedraw.TransitionUniforms, progress float64) {
	if len(tc.scan) != len(px) || progress < tc.scanProgress {
		tc.scan = make([]byte, len(px))
		tc.scanned = 0
	}
	tc.scanProgress = progress
	edge := float64(u.Edge)
	upTo := min(int(math.Ceil(edge-0.5)), w)
	for y := range h {
		o := y * w * 3
		copy(tc.scan[o+tc.scanned*3:o+upTo*3], px[o+tc.scanned*3:o+upTo*3])
	}
	tc.scanned = max(tc.scanned, upTo)
	f := float64(u.Mix)
	for y := range h {
		for x := range w {
			o := (y*w + x) * 3
			for c := range 3 {
				var v float64
				if f < linedraw.TransitionSlitEnd {
					if float64(x)+0.5 < edge {
						v = float64(tc.scan[o+c])
					} else {
						v = float64(old[o+c])
					}
					v += 127.5 * math.Exp(-math.Abs(float64(x)+0.5-edge)/3)
				} else {
					k := (f - linedraw.TransitionSlitEnd) / (1 - linedraw.TransitionSlitEnd)
					v = float64(tc.scan[o+c])*(1-k) + float64(px[o+c])*k
				}
				px[o+c] = byte(min(v, 255) + 0.5)
			}
		}
	}
}

// MaskLevels keeps a mask's levels over a frame, worked out again only
// when the mask, other than its Phase, or the frame's size changes.
type MaskLevels struct {
	mask   scenekit.Mask
	w, h   int
	img    *scenemask.Image
	levels []float32
}

// Of is m's level at each pixel of a w by h frame, row 0 the top.
func (ml *MaskLevels) Of(m scenekit.Mask, w, h int, images *MaskImages) []float32 {
	var img *scenemask.Image
	if m.Shape == scenekit.MaskImage && images != nil {
		img, _ = images.Image(m.Image) //nolint:errcheck // a missing image is said where it is loaded, and draws as level 0
	}
	key := m
	key.Phase = 0
	if ml.levels != nil && ml.mask == key && ml.w == w && ml.h == h && ml.img == img {
		return ml.levels
	}
	ml.mask, ml.w, ml.h, ml.img = key, w, h, img
	u := scenemask.UniformsOf(m, w, h)
	if cap(ml.levels) < w*h {
		ml.levels = make([]float32, w*h)
	}
	ml.levels = ml.levels[:w*h]
	for y := range h {
		for x := range w {
			ml.levels[y*w+x] = u.Level(float32(x)+0.5, float32(y)+0.5, img)
		}
	}
	return ml.levels
}

// MaskImages are a scene's mask images, decoded from its assets once each.
// It is safe for more than one goroutine.
type MaskImages struct {
	load   func(name string) ([]byte, error)
	mu     sync.Mutex
	byName map[string]*scenemask.Image
	failed map[string]error
}

// MaskImagesNew reads mask images with load, which gives a scene asset's
// bytes by name.
func MaskImagesNew(load func(name string) ([]byte, error)) *MaskImages {
	return &MaskImages{load: load, byName: map[string]*scenemask.Image{}, failed: map[string]error{}}
}

// Image is the mask image named name, loaded the first time it is asked
// for.
func (mi *MaskImages) Image(name string) (*scenemask.Image, error) {
	mi.mu.Lock()
	defer mi.mu.Unlock()
	if img, ok := mi.byName[name]; ok {
		return img, nil
	}
	if err, ok := mi.failed[name]; ok {
		return nil, err
	}
	b, err := mi.load(name)
	var img *scenemask.Image
	if err == nil {
		img, err = scenemask.ImageDecode(b)
	}
	if err != nil {
		mi.failed[name] = err
		return nil, err
	}
	mi.byName[name] = img
	return img, nil
}

// Load reads every mask image out names, the layers' and the
// transition's, so a host drawing on another goroutine finds them ready.
// It answers the first that fails.
func (mi *MaskImages) Load(out scenekit.Out) error {
	var first error
	try := func(m *scenekit.Mask) {
		if m == nil || m.Shape != scenekit.MaskImage || m.Image == "" {
			return
		}
		if _, err := mi.Image(m.Image); err != nil && first == nil {
			first = err
		}
	}
	for i := range out.Layers {
		try(out.Layers[i].Mask)
	}
	if out.Transition != nil {
		try(out.Transition.Mask)
	}
	return first
}
