//go:build js && wasm

package glctx

import "syscall/js"

// GLTypes holds WebGL constant values.
//
// Read off the context once. Each gl.Get("NAME") is a call into JS, and a
// frame used to make dozens of them for constants that never change.
type GLTypes struct {
	StaticDraw         js.Value
	ArrayBuffer        js.Value
	ElementArrayBuffer js.Value
	VertexShader       js.Value
	FragmentShader     js.Value
	Float              js.Value
	DepthTest          js.Value
	ColorBufferBit     js.Value
	DepthBufferBit     js.Value
	// ColorDepthBufferBit clears both buffers in one call.
	ColorDepthBufferBit js.Value
	Triangles           js.Value
	UnsignedShort       js.Value
	LEqual              js.Value
	LineLoop            js.Value
	Line                js.Value
	LineStrip           js.Value
	Lines               js.Value
	Points              js.Value
	DynamicDraw         js.Value

	TriangleStrip       js.Value
	Blend               js.Value
	ScissorTest         js.Value
	Zero                js.Value
	One                 js.Value
	SrcAlpha            js.Value
	OneMinusSrcAlpha    js.Value
	SrcColor            js.Value
	ConstantColor       js.Value
	FuncAdd             js.Value
	FuncReverseSubtract js.Value

	Texture2D        js.Value
	Texture0         js.Value
	Texture1         js.Value
	TextureMinFilter js.Value
	TextureMagFilter js.Value
	TextureWrapS     js.Value
	TextureWrapT     js.Value
	ClampToEdge      js.Value
	Linear           js.Value
	Nearest          js.Value
	RGBA             js.Value
	Luminance        js.Value
	UnsignedByte     js.Value
	UnpackFlipYWebGL js.Value

	Framebuffer      js.Value
	ColorAttachment0 js.Value
	Viewport         js.Value
	CompileStatus    js.Value
	LinkStatus       js.Value
}

// New reads the GL constants off a context.
func (types *GLTypes) New(gl js.Value) {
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
	types.LineStrip = gl.Get("LINE_STRIP")
	types.Lines = gl.Get("LINES")
	types.Points = gl.Get("POINTS")
	types.DynamicDraw = gl.Get("DYNAMIC_DRAW")

	types.TriangleStrip = gl.Get("TRIANGLE_STRIP")
	types.Blend = gl.Get("BLEND")
	types.ScissorTest = gl.Get("SCISSOR_TEST")
	types.Zero = gl.Get("ZERO")
	types.One = gl.Get("ONE")
	types.SrcAlpha = gl.Get("SRC_ALPHA")
	types.OneMinusSrcAlpha = gl.Get("ONE_MINUS_SRC_ALPHA")
	types.SrcColor = gl.Get("SRC_COLOR")
	types.ConstantColor = gl.Get("CONSTANT_COLOR")
	types.FuncAdd = gl.Get("FUNC_ADD")
	types.FuncReverseSubtract = gl.Get("FUNC_REVERSE_SUBTRACT")

	types.Texture2D = gl.Get("TEXTURE_2D")
	types.Texture0 = gl.Get("TEXTURE0")
	types.Texture1 = gl.Get("TEXTURE1")
	types.TextureMinFilter = gl.Get("TEXTURE_MIN_FILTER")
	types.TextureMagFilter = gl.Get("TEXTURE_MAG_FILTER")
	types.TextureWrapS = gl.Get("TEXTURE_WRAP_S")
	types.TextureWrapT = gl.Get("TEXTURE_WRAP_T")
	types.ClampToEdge = gl.Get("CLAMP_TO_EDGE")
	types.Linear = gl.Get("LINEAR")
	types.Nearest = gl.Get("NEAREST")
	types.RGBA = gl.Get("RGBA")
	types.Luminance = gl.Get("LUMINANCE")
	types.UnsignedByte = gl.Get("UNSIGNED_BYTE")
	types.UnpackFlipYWebGL = gl.Get("UNPACK_FLIP_Y_WEBGL")

	types.Framebuffer = gl.Get("FRAMEBUFFER")
	types.ColorAttachment0 = gl.Get("COLOR_ATTACHMENT0")
	types.Viewport = gl.Get("VIEWPORT")
	types.CompileStatus = gl.Get("COMPILE_STATUS")
	types.LinkStatus = gl.Get("LINK_STATUS")
}

// updateGradientRange scans vertices and sets min/max uniforms for x, y, and z.
// Stride is gradientStride floats per vertex: 4 for interleaved
// attractor data (x,y,z,t), 3 for packed indexed geometry (x,y,z).
// Only called on mode/param change, NOT per frame.
