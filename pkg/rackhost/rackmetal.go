package rackhost

import (
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/manual"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/rackspec"
	"github.com/0magnet/chaosrack/pkg/racksurface"
)

// The metalwork of the 19-inch frame round the modules (the page's panel.css .with-bay):
// the ears with their handles, their screws and the bay's number, the rails behind the
// modules, and the blanks. Only paint: the modules stand where they do without it.

// Its colors, light side first.
const (
	earLight, earDark       = 0x41464c, 0x2a2e33
	railTop, railMiddle     = 0x2a2e33, 0x23272b
	railBottom, railEdge    = 0x1b1e22, 0x101315
	blankTop, blankBottom   = 0x30353a, 0x1a1d21
	blankLit, metalShadow   = 0x3a3f44, 0x0b0d0f
	footLight, footDark     = 0x6c757e, 0x2b323a
	gripLight, gripDark     = 0x7d868f, 0x2f363e
	screwLight, screwDark   = 0xaab3bb, 0x343b42
	screwSlot, bayNumberInk = 0x15191d, 0xc9d3dc
)

// earStrips is how many flat strips a shade across is drawn in: an Item shades down.
const earStrips = 16

// bayFrame is where one bay's metalwork is, in the picture's pixels.
type bayFrame struct {
	x, y, w, h float64 // the frame
	ear        float64 // how wide each ear is
	px         float64 // the page's pixel in the picture's
}

// bayFrame is bay b's.
func (r *Rack) bayFrame(b int) bayFrame {
	first, w := r.stand.modules[0].plate, r.cat.Picture.W
	return bayFrame{y: r.stand.bayTop(b) - plateInset, w: w, h: first[3] + 2*plateInset, ear: first[0], px: w / rackspec.Px(rackspec.PanelWidth19)}
}

// screw is the middle of an ear's screw: the left or the right ear's, top or bottom.
func (f bayFrame) screw(right, bottom bool) (x, y float64) {
	// An ear's screws and its handle stand with as much room round each.
	room := (f.h - 2*f.px - 10*f.px) * (1 - handleHigh)
	x, y = f.x+f.ear/2, f.y+6*f.px+(room-2*f.screwSize())/6+f.screwSize()/2
	if right {
		x = f.x + f.w - f.ear/2
	}
	if bottom {
		y = 2*f.y + f.h - y
	}
	return x, y
}

func (f bayFrame) screwSize() float64 { return 0.2 * f.ear }

// handleHigh and handleWide are a handle's shares of its ear.
const handleHigh, handleWide = 0.64, 0.58

// screwAt is the bay whose screw is at x, y and which way it moves it, or -1: nothing
// without the frame drawn.
func (r *Rack) screwAt(x, y float64) (bay, dir int) {
	s := &r.stand
	if len(s.modules) == 0 || r.value(rackBaySwitch) != "1" {
		return -1, 0
	}
	for b := range s.now.Bays {
		f := r.bayFrame(b)
		for i := range 4 {
			sx, sy := f.screw(i&1 != 0, i&2 != 0)
			if math.Hypot(x-sx, y-sy) <= f.screwSize()/2 {
				return b, i&2 - 1
			}
		}
	}
	return -1, 0
}

// metalMake makes the rack's own items: the empty places, which are there to be pointed
// at, and with Rack bay on the metalwork.
func (r *Rack) metalMake() {
	s := &r.stand
	s.metal = nil
	if len(s.modules) == 0 {
		return
	}
	framed := r.value(rackBaySwitch) == "1"
	slot := (s.modules[0].plate[2] + moduleGapPicture) / float64(s.modules[0].slots)
	for b, bay := range s.now.Bays {
		f, used := r.bayFrame(b), 0
		x := f.x + f.ear
		if framed {
			s.metal = append(s.metal, f.ears(b+1)...)
			s.metal = append(s.metal, f.rails()...)
		}
		for _, it := range bay {
			m := s.module(it.Key)
			x = m.plateNow()[0] + m.plate[2] + moduleGapPicture
			used += it.Slots
			if framed && used < racksurface.UnitCapacity() {
				s.metal = append(s.metal, f.behind(x-moduleGapPicture, moduleGapPicture)...)
			}
		}
		for ; used < racksurface.UnitCapacity(); used++ {
			if framed {
				s.metal = append(s.metal, f.blank(x, slot-moduleGapPicture)...)
				if used < racksurface.UnitCapacity()-1 {
					s.metal = append(s.metal, f.behind(x+slot-moduleGapPicture, moduleGapPicture)...)
				}
			}
			if s.moved {
				s.metal = append(s.metal, f.places(b+1, used+1, x, slot-moduleGapPicture)...)
			}
			x += slot
		}
	}
}

func metalBox(x, y, w, h float64, fill int) *rackpic.Item {
	return &rackpic.Item{X: x, Y: y, W: w, H: h, Fill: &fill}
}

func metalShade(x, y, w, h float64, top, bottom int) *rackpic.Item {
	it := metalBox(x, y, w, h, bottom)
	it.Gradient = []int{top, bottom}
	return it
}

// metalAcross is a box shaded from left to right.
func metalAcross(x, y, w, h float64, left, right, strips int) (out []*rackpic.Item) {
	for i := range strips {
		out = append(out, metalBox(x+w*float64(i)/float64(strips), y, w/float64(strips), h,
			colorBetween(left, right, (float64(i)+0.5)/float64(strips))))
	}
	return out
}

// colorBetween is the color a share t of the way from a to b.
func colorBetween(a, b int, t float64) (out int) {
	for _, shift := range []int{16, 8, 0} {
		from, to := float64(a>>shift&0xff), float64(b>>shift&0xff)
		out |= int(math.Round(from+(to-from)*t)) << shift
	}
	return out
}

// ears are both ears of bay n.
func (f bayFrame) ears(n int) (out []*rackpic.Item) {
	for _, right := range []bool{false, true} {
		x, light, dark := f.x, earLight, earDark
		edge := x + f.ear - 2*f.px
		if right {
			x, light, dark = f.x+f.w-f.ear, earDark, earLight
			edge = x + f.px
		}
		out = append(out, metalAcross(x, f.y, f.ear, f.h, light, dark, earStrips)...)
		out = append(out, metalBox(edge, f.y, f.px, f.h, metalShadow))
		out = append(out, f.handle(x+f.ear/2)...)
		for _, bottom := range []bool{false, true} {
			sx, sy := f.screw(right, bottom)
			out = append(out, f.screwItems(sx, sy)...)
		}
	}
	ink := bayNumberInk
	size := 12 * f.px
	return append(out, &rackpic.Item{X: f.x + 5*f.px, Y: f.y + 3*f.px, W: f.ear / 2, H: size, Text: strconv.Itoa(n), Ink: &ink,
		FontFace: "chakra", FontSize: size, FontBold: 1, LetterSpacing: 0.04 * size})
}

// handle is the grab handle of an ear whose middle is at x: two feet and a grip.
func (f bayFrame) handle(x float64) []*rackpic.Item {
	w, h, foot := handleWide*f.ear, handleHigh*(f.h-12*f.px), 7*f.px
	top := f.y + (f.h-h)/2
	inset := 0.24 * w
	out := metalAcross(x-w/2+inset, top+foot-f.px, w-2*inset, h-2*foot+2*f.px, gripLight, gripDark, earStrips)
	for _, y := range []float64{top, top + h - foot} {
		it := metalShade(x-w/2, y, w, foot, footLight, footDark)
		it.CornerRadius = 2 * f.px
		out = append(out, it)
	}
	return out
}

// screwItems is the screw at x, y: a slotted head in its hole.
func (f bayFrame) screwItems(x, y float64) []*rackpic.Item {
	size := f.screwSize()
	hole := metalBox(x-size/2-f.px, y-size/2-f.px, size+2*f.px, size+2*f.px, metalShadow)
	// A disc has one color, so the light on the head is a second one.
	head := metalBox(x-size/2, y-size/2, size, size, screwDark)
	lit := metalBox(x-size/2, y-size/2, 0.88*size, 0.88*size, colorBetween(screwLight, screwDark, 0.4))
	hole.Round, head.Round, lit.Round = 1, 1, 1
	slot := metalBox(x-0.12*size, y-size/2, 0.24*size, size, screwSlot)
	slot.Turn = -45
	return []*rackpic.Item{hole, head, lit, slot}
}

// rails are the frame's members over and under the modules, and beside the outer ones.
func (f bayFrame) rails() []*rackpic.Item {
	x, w := f.x+f.ear, f.w-2*f.ear
	return []*rackpic.Item{
		metalBox(x, f.y, w, plateInset, railTop),
		metalBox(x, f.y+f.h-plateInset, w, plateInset, railEdge),
	}
}

// behind is what of the frame shows through a gap w wide at x.
func (f bayFrame) behind(x, w float64) []*rackpic.Item {
	return []*rackpic.Item{
		metalShade(x, f.y, w, f.h/2, railTop, railMiddle),
		metalShade(x, f.y+f.h/2, w, f.h/2, railMiddle, railBottom),
	}
}

// blank is the blank panel in a slot at x, w wide, with the two screws that hold it.
func (f bayFrame) blank(x, w float64) []*rackpic.Item {
	face := metalShade(x, f.y+plateInset, w, f.h-2*plateInset, blankTop, blankBottom)
	edge, lit := metalShadow, blankLit
	face.Border, face.Highlight, face.CornerRadius = &edge, &lit, f.px
	out := []*rackpic.Item{face}
	size := 5 * f.px
	for _, y := range []float64{f.y + 7*f.px, f.y + f.h - 7*f.px - size} {
		hole := metalBox(x+w/2-size/2, y, size, size, metalShadow)
		hole.Round = 1
		out = append(out, hole)
	}
	return out
}

// emptyPlaceHead is how much higher the first place is than the others, for the headers.
const emptyPlaceHead = 24

// places are the empty places of the slot at x of bay n, for their tooltips.
func (f bayFrame) places(n, column int, x, w float64) (out []*rackpic.Item) {
	rows := rackspec.RowsPerPanel()
	high := (f.h - 2*plateInset - emptyPlaceHead*f.px) / float64(rows)
	y := f.y + plateInset
	for row := range rows {
		h := high
		if row == 0 {
			h += emptyPlaceHead * f.px
		}
		at := strconv.Itoa(n) + "." + strconv.Itoa(column) + "." + strconv.Itoa(row+1)
		out = append(out, &rackpic.Item{X: x, Y: y, W: w, H: h, Title: at + " · " + manual.Text("empty-place")})
		y += h
	}
	return out
}
