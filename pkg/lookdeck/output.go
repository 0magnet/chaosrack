package lookdeck

import "math"

// Shapes are the shapes a projector's picture can have, by SHAPE's positions, as wide
// for a height of one. ShapeScene is the scene's own, whatever it is.
var shapes = map[string]float64{"16:9": 16. / 9, "16:10": 1.6, "4:3": 4. / 3, "1:1": 1, "9:16": 9. / 16}

// ShapeScene has the projector get the scene whole.
const ShapeScene = "scene"

// ShapeNames are SHAPE's positions, in order.
var ShapeNames = []string{"16:9", "16:10", "4:3", "1:1", "9:16", ShapeScene}

// Frame is the part of a scene wide by high that has shape. A model is framed to the
// scene's middle square, so that is always in it whole, and the frame may reach past the
// scene, where there is only black.
func Frame(wide, high float64, shape string) (x, y, w, h float64) {
	k, ok := shapes[shape]
	if !ok || wide <= 0 || high <= 0 {
		return 0, 0, wide, high
	}
	side := min(wide, high)
	w, h = side*max(k, 1), side/min(k, 1)
	// As much more of the scene as is there both ways.
	if grown := min(wide/w, high/h); grown > 1 {
		w, h = w*grown, h*grown
	}
	return (wide - w) / 2, (high - h) / 2, w, h
}

// Fit is the largest size of w by h's shape within wide by high, in whole pixels.
func Fit(w, h, wide, high float64) (fw, fh int) {
	if w <= 0 || h <= 0 || wide <= 0 || high <= 0 {
		return 0, 0
	}
	k := min(wide/w, high/h)
	return max(1, int(math.Round(k*w))), max(1, int(math.Round(k*h)))
}
