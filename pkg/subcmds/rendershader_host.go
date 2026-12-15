//go:build !js

package subcmds

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/0magnet/chaosrack/pkg/shader"
	"github.com/0magnet/chaosrack/pkg/shaderegl"
)

// renderShader is render's --shader: a shader file or Synesthesia scene
// for the Shader model.
var renderShader string

// renderPainter is the GPU render draws shaders on, started the first
// time a rack may need it.
var renderPainter struct {
	once sync.Once
	p    *shaderegl.Painter
	err  error
}

// renderShaderWanted reports whether this render may draw a shader: the
// Shader model, BEHIND's shader, --shader or a scene.
func renderShaderWanted() bool {
	if renderShader != "" || renderModel == "shader" || len(renderScenes) > 0 {
		return true
	}
	for _, s := range renderSet {
		if strings.Contains(s, "shader") {
			return true
		}
	}
	return false
}

// renderShaderPaint is a painter for one rack's shader, or nil where the
// build or the machine has no GPU to draw on, said once.
func renderShaderPaint() func(s *sceneframe.Shader, w, h int) (*image.RGBA, error) {
	if !renderShaderWanted() {
		return nil
	}
	renderPainter.once.Do(func() {
		renderPainter.p, renderPainter.err = shaderegl.PainterNew()
		if renderPainter.err != nil {
			fmt.Fprintf(os.Stderr, "chaosrack render: shaders draw black: %v\n", renderPainter.err)
		}
	})
	if renderPainter.p == nil {
		return nil
	}
	return renderPainter.p.Canvas().Paint
}

// renderShaderSetUp loads --shader on o and has o draw shaders on the GPU.
func renderShaderSetUp(o *rackhost.Offline) error {
	if paint := renderShaderPaint(); paint != nil {
		o.ShaderPaintSet(paint)
	}
	if renderShader == "" {
		return nil
	}
	file := shader.SSFFolderMain(renderShader)
	src, err := os.ReadFile(file) //nolint:gosec // the file the operator named
	if err != nil {
		return err
	}
	beside := func(name string) ([]byte, error) {
		return os.ReadFile(filepath.Join(filepath.Dir(file), filepath.Base(name))) //nolint:gosec // beside the file the operator named
	}
	return o.ShaderLoad(filepath.Base(file), src, beside)
}
