//go:build !(linux && !android && cgo && gio)

// Package shaderegl draws shaders (pkg/shader) on the GPU with no window,
// for chaosrack render. Only the Gio build on Linux has it.
package shaderegl

import (
	"errors"
	"image"

	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

var errNone = errors.New("this build draws no shaders headless: the Gio build of chaosrack on Linux does (go build -tags gio)")

// Painter is never made here.
type Painter struct{}

// Canvas is never made here.
type Canvas struct{}

// PainterNew says this build has no headless GL.
func PainterNew() (*Painter, error) { return nil, errNone }

// Canvas is never called here.
func (p *Painter) Canvas() *Canvas { return &Canvas{} }

// Paint is never called here.
func (c *Canvas) Paint(*sceneframe.Shader, int, int) (*image.RGBA, error) { return nil, errNone }

// Close does nothing here.
func (c *Canvas) Close() {}

// Close does nothing here.
func (p *Painter) Close() {}
