// Command embedding-grid is a scene of sixteen embeddings of the one sound it
// is fed, each with settings of its own that never change: Takens, the polar
// and the stereo embedding, short windows and long, near delays and far, lines
// and points. The way to see other settings is to look at another cell.
//
// The cells light up one a beat of a track at 142 BPM. The rack turns once, in
// its quiet middle, to show the other side of them all.
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o embedding-grid.wasm .
//	chaosrack render --scene embedding-grid.wasm --audio-file song.mp3 -o song.mp4
package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

const (
	across  = 4
	bpm     = 142
	start   = 0.3 // the first downbeat, in seconds
	opened  = 0.6 // when there is sound for the camera of Takens to fit itself to
	seconds = 145.8
)

var _ = scenekit.Use(scenekit.Scene{
	Init: setup, Frame: frame,
	Assets: map[string][]byte{"lines.png": maskOf(false), "points.png": maskOf(true)},
})

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{
		Title:       "Embedding grid",
		Description: "Sixteen embeddings of the one sound it is fed, each with settings of its own.",
		Categories:  []string{"reactive"},
		Seconds:     seconds,
		BPM:         bpm,
		BeatOffset:  start,
	}
}

// cell is one embedding: what it draws and at which settings, and whether as
// points.
type cell struct {
	points   bool
	settings string
}

// cells are the grid's, from the top left. The first is the rack's own Takens.
// .gs is the color source, 4 the sound's brightness, 12 its pitch, 6 its
// level, 13 its place in the stereo field; .rf and .ps are the hues' period
// and shift.
var cells = [across * across]cell{
	{false, "win:85,tau:218"},
	{true, ".m:polar,win:140,drive:3,.gs:4,.gc:4,.ps:0.15"},
	{false, "win:18,tau:120,smooth:12,.ps:0.3"},
	{true, "win:200,tau:300,.gs:12,.ps:0.1"},

	{true, "win:60,tau:40,smooth:10,.rf:2"},
	{false, ".m:stereo,axes:0,gain:26,win:60,.gs:13,.gc:4"},
	{false, "win:120,tau:480,.gs:12,.rf:1.5"},
	{false, ".m:polar,win:40,map:3,.gs:4,.gc:4,.ps:0.5"},

	{false, ".m:polar,win:85,drive:8,.gs:12,.gc:4"},
	{true, "win:85,tau:150,dim:5,axes:5,.ps:0.6"},
	{true, ".m:stereo,axes:2,gain:26,win:120,.gs:4,.gc:4"},
	{false, "win:35,tau:260,smooth:10,.gs:6,.ps:0.2"},

	{true, "win:300,tau:218,.gs:4,.rf:3"},
	{false, "win:50,tau:360,dim:5,axes:8,.gs:12,.ps:0.7"},
	{false, "win:85,tau:90,chan:4,gain:38,.ps:0.4"},
	{true, ".m:polar,win:220,map:2,drive:2,.gs:12,.gc:4,.ps:0.3"},
}

// order is the beat each cell lights up on. The rack's own model comes first:
// a cell with another one takes a few seconds of sound to frame itself.
var order = func() (beats [len(cells)]int) {
	next := 0
	for _, apart := range []bool{false, true} {
		for i := range cells {
			// Down the columns, so that neighbors do not follow one another.
			c := i%across*across + i/across
			if strings.HasPrefix(cells[c].settings, ".m:") == apart {
				beats[c], next = next, next+1
			}
		}
	}
	return beats
}()

func frame(in scenekit.In) scenekit.Out {
	var text []string
	for i, c := range cells {
		text = append(text, string(rune('A'+i))+":"+c.settings)
	}
	beat := (in.T - start) * bpm / 60
	lit := math.Floor(beat) + 1
	turned := math.Pi * scenekit.Keys(beat/16, scenekit.Key{At: 10.25, V: 0}, scenekit.Key{At: 11.75, V: 1})
	fade := scenekit.Keys(in.T, scenekit.Key{At: 142, V: 0}, scenekit.Key{At: 144.5, V: 1})
	grid := func(points int, mask string) scenekit.Layer {
		return scenekit.Layer{
			Model: "takens", Pose: &[3]float64{0.62, 0.4 + turned, 0}, Fade: fade,
			Mask: &scenekit.Mask{Shape: scenekit.MaskImage, Image: mask, Phase: min(max(1-(lit+0.5)/unlit, 0.5/unlit), 1), Soft: -1},
			Set: map[string]any{
				"use-points": points, "line-width": 1, "gradient-source": 4, "gradient-colors": 4,
				"view-n": 4, "grid-cells": strings.Join(text, ";"), "camera-zoom": 0,
				"takens-win": 85, "takens-tau": 218, "takens-gain": 15,
			},
		}
	}
	if in.T < opened {
		return scenekit.Out{Layers: []scenekit.Layer{{Model: "polar", Fade: 1}, {Model: "polar", Fade: 1}}}
	}
	return scenekit.Out{Layers: []scenekit.Layer{grid(0, "lines.png"), grid(1, "points.png")}}
}

// unlit is the steps the masks' levels are in: one for each cell, and none.
const unlit = across*across + 1

// maskOf is a square for each cell drawn as points, or as lines, the brighter
// the sooner it lights up, and black for the others.
func maskOf(points bool) []byte {
	const side = 40
	img := image.NewGray(image.Rect(0, 0, side*across, side*across))
	for y := range side * across {
		for x := range side * across {
			if i := y/side*across + x/side; cells[i].points == points {
				img.SetGray(x, y, color.Gray{Y: uint8(255 * (unlit - order[i]) / unlit)}) //nolint:gosec // at most 255
			}
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		panic(err)
	}
	return b.Bytes()
}

func main() {}
