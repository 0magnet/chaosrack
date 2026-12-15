//go:build linux && !android && cgo && gio

package shaderegl

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/0magnet/chaosrack/pkg/shader"
)

func TestPaintIsTheRightWayUp(t *testing.T) {
	p, err := PainterNew()
	if err != nil {
		t.Skip(err) // no EGL or no GL ES 3 driver here
	}
	defer p.Close()
	prog, err := shader.Parse("main.glsl", []byte("vec4 renderMain() { return vec4(_uv.y, 0.0, _uv.x, 1.0); }\n"))
	if err != nil {
		t.Fatal(err)
	}
	c := p.Canvas()
	defer c.Close()
	m, err := c.Paint(&sceneframe.Shader{Program: prog, Fade: 1}, 32, 32)
	if err != nil {
		t.Fatal(err)
	}
	top, bottom := m.RGBAAt(1, 1), m.RGBAAt(30, 30)
	if top.R < 200 || top.B > 50 || bottom.R > 50 || bottom.B < 200 {
		t.Errorf("top left %v and bottom right %v: want red at the top, blue at the right", top, bottom)
	}
}
