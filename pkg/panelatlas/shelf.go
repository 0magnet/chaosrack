package panelatlas

import "image"

// shelf packs rectangles into rows of a fixed width, left to right, starting
// a new row under the tallest one so far when a row runs out of room.
type shelf struct {
	width     int
	next      image.Point
	rowBottom int
}

// alloc is room for a rectangle of size.
func (s *shelf) alloc(size image.Point) image.Rectangle {
	if s.next.X+size.X > s.width {
		s.next = image.Pt(0, s.rowBottom)
	}
	r := image.Rectangle{Min: s.next, Max: s.next.Add(size)}
	s.next.X = r.Max.X
	s.rowBottom = max(s.rowBottom, r.Max.Y)
	return r
}

// imageGrownTo is img with at least height rows, the new ones transparent.
// It doubles, so a sheet filled one sprite at a time is copied a few times
// and not once per sprite.
func imageGrownTo(img *image.RGBA, height int) *image.RGBA {
	b := img.Bounds()
	if height <= b.Max.Y {
		return img
	}
	grown := image.NewRGBA(image.Rect(0, 0, b.Max.X, max(height, 2*b.Max.Y)))
	copy(grown.Pix, img.Pix)
	return grown
}
