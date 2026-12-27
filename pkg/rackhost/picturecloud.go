package rackhost

import (
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// pictureClouds are the Color Cloud and the Waveform 3-D (attractor/picturecloud.go).
type pictureClouds struct {
	shared map[string]*attractor.PictureCloud
	// cells have the shared model at knobs of their own.
	cells   [attractor.GridMax]*attractor.PictureCloud
	cellsOf [attractor.GridMax]string
	last    time.Time
	seconds float64 // the frame's, at most a quarter
}

// frameNow is the time that has gone by since the last frame, none while the rack is paused.
func (c *pictureClouds) frameNow(now time.Time, runs bool) {
	c.seconds = 0
	if runs {
		c.seconds = min(max(now.Sub(c.last).Seconds(), 0), 0.25)
	}
	c.last = now
}

// pictureCloudFigure is key's points at the knobs, of c. Called with r.mu held.
func (r *Rack) pictureCloudFigure(c *attractor.PictureCloud, key string) attractor.Figure {
	for _, k := range attractor.ModelOf(key).Knobs {
		c.Set(k.ID, float32(r.number(k.ID)))
	}
	c.Take(r.camPicture(), r.cam.clouds.seconds)
	f := c.Figure()
	for i := range f.Colors {
		for k, back := range [3]uint8{sceneBack.R, sceneBack.G, sceneBack.B} {
			f.Colors[i][k] = max(f.Colors[i][k], (float32(back)+0.5)/255) // a beam only adds light
		}
	}
	brightestLast(&f)
	return f
}

// pictureCloudHeard is key's points this frame. Called with r.mu held.
func (r *Rack) pictureCloudHeard(key string, runs bool) (attractor.Figure, [][3]float64) {
	c := &r.cam.clouds
	c.frameNow(r.sound.now(), runs)
	if c.shared == nil {
		c.shared = map[string]*attractor.PictureCloud{}
	}
	if c.shared[key] == nil {
		c.shared[key] = attractor.NewPictureCloud(key)
	}
	return r.pictureCloudFigure(c.shared[key], key), attractor.PictureCloudOutline(key)
}

// pictureCloudCell is cell i's, with its own knobs in force. Called with r.mu held.
func (r *Rack) pictureCloudCell(key string, i int) attractor.Figure {
	c := &r.cam.clouds
	if c.cells[i] == nil || c.cellsOf[i] != key {
		c.cells[i], c.cellsOf[i] = attractor.NewPictureCloud(key), key
	}
	return r.pictureCloudFigure(c.cells[i], key)
}

// brightnessSteps is how many brightnesses brightestLast tells apart.
const brightnessSteps = 64

// brightestLast orders f's points by how bright they are, as what is drawn later is over
// what was there, and a dim point does not hide a bright one.
func brightestLast(f *attractor.Figure) {
	step := func(c [3]float32) int { return min(int(max(c[0], c[1], c[2])*brightnessSteps), brightnessSteps-1) }
	var from [brightnessSteps + 1]int
	for _, c := range f.Colors {
		from[step(c)+1]++
	}
	for i := range brightnessSteps {
		from[i+1] += from[i]
	}
	points, colors := make([][3]float64, len(f.Points)), make([][3]float32, len(f.Colors))
	for i, c := range f.Colors {
		at := &from[step(c)]
		points[*at], colors[*at] = f.Points[i], c
		*at++
	}
	f.Points, f.Colors = points, colors
}
