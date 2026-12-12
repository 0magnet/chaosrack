// WebGL type bindings + slice-to-typed-array helpers.

package stlview

import (
	"syscall/js"
)

// GLTypes provides WebGL bindings.
type GLTypes struct {
	StaticDraw          js.Value
	ArrayBuffer         js.Value
	ElementArrayBuffer  js.Value
	VertexShader        js.Value
	FragmentShader      js.Value
	Float               js.Value
	DepthTest           js.Value
	ColorBufferBit      js.Value
	DepthBufferBit      js.Value
	ColorDepthBufferBit js.Value
	Triangles           js.Value
	UnsignedShort       js.Value
	UnsignedInt         js.Value
	LEqual              js.Value
	LineLoop            js.Value
	Line                js.Value
}

// New grabs the WebGL bindings from a WebGL 2 context. It returns null:
// 32-bit indices, the one thing it once had to ask for, are core in WebGL 2.
func (types *GLTypes) New(gl js.Value) js.Value {
	types.StaticDraw = gl.Get("STATIC_DRAW")
	types.ArrayBuffer = gl.Get("ARRAY_BUFFER")
	types.ElementArrayBuffer = gl.Get("ELEMENT_ARRAY_BUFFER")
	types.VertexShader = gl.Get("VERTEX_SHADER")
	types.FragmentShader = gl.Get("FRAGMENT_SHADER")
	types.Float = gl.Get("FLOAT")
	types.DepthTest = gl.Get("DEPTH_TEST")
	types.ColorBufferBit = gl.Get("COLOR_BUFFER_BIT")
	types.Triangles = gl.Get("TRIANGLES")
	types.UnsignedShort = gl.Get("UNSIGNED_SHORT")
	types.LEqual = gl.Get("LEQUAL")
	types.DepthBufferBit = gl.Get("DEPTH_BUFFER_BIT")
	types.ColorDepthBufferBit = js.ValueOf(types.ColorBufferBit.Int() | types.DepthBufferBit.Int())
	types.LineLoop = gl.Get("LINE_LOOP")
	types.Line = gl.Get("LINES")
	types.UnsignedInt = gl.Get("UNSIGNED_INT")
	return js.Null()
}
