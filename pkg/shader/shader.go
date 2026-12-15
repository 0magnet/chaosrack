// Package shader reads the full-screen fragment shaders the rack draws as
// a model: its own format, ISF (https://github.com/mrRay/ISF_Spec) and
// Shadertoy's. Each is turned into GLSL ES 3.00 passes with one set of
// uniforms (Prelude), and pkg/shaderdraw draws them on WebGL 2 or GL ES 3.
package shader

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"strings"
)

// Format is the dialect a shader was written in.
type Format int

// The formats.
const (
	FormatNative    Format = iota // chaosrack's own, GLSL ES 3.00 with an ISF style header
	FormatISF                     // ISF, a JSON header and GLSL 1.x or 3.x
	FormatShadertoy               // mainImage, alone or as Shadertoy's JSON export
	FormatSSF                     // Synesthesia's scene: main.glsl, scene.json and script.js
)

func (f Format) String() string {
	switch f {
	case FormatISF:
		return "ISF"
	case FormatShadertoy:
		return "Shadertoy"
	case FormatSSF:
		return "Synesthesia"
	}
	return "chaosrack"
}

// ControlKind is what a control's value is.
type ControlKind int

// The kinds of control.
const (
	ControlFloat  ControlKind = iota
	ControlBool               // on or off
	ControlChoice             // one of Choices, its value the matching Values entry
	ControlColor              // an RGBA color
	ControlPoint              // a 2-D point, which takes two knobs
	ControlEvent              // true for one frame
)

func (k ControlKind) String() string {
	return [...]string{"float", "bool", "choice", "color", "point", "event"}[k]
}

// Control is one of a shader's controls: a uniform the rack sets from a knob.
type Control struct {
	Name    string // the uniform
	Label   string
	Kind    ControlKind
	Min     float64
	Max     float64
	Default float64
	// Choices and Values are a choice's names and the ints its uniform
	// takes for them.
	Choices []string
	Values  []int
	// Color is a color's default, Point a point's, with PointMin and
	// PointMax its range.
	Color              [4]float64
	Point              [2]float64
	PointMin, PointMax [2]float64
	// Type is the GLSL type of the uniform where it is not the kind's
	// own, as an SSF control's float, vec2 or vec3.
	Type string
	// Levels are the floats an SSF dropdown gives for its Choices.
	Levels []float64
	// Motion is how an SSF control's value follows its knob, and Rate
	// its PARAMS, the share of the way it moves each frame.
	Motion Motion
	Rate   float64
	// Group is an SSF control's UI_GROUP, which a script.js can set whole.
	Group string
}

// Motion is how a control's value follows its knob from frame to frame
// (ControlMotion), as SSF's control variants do.
type Motion int

// The motions, after SSF's control types
// (https://app.synesthesia.live/docs/ssf/json.html, Control Types).
const (
	MotionNone          Motion = iota
	MotionSmooth               // eases toward the knob
	MotionSpeed                // the knob is a speed, the value what it has run
	MotionBang                 // Max for the one frame the knob turns on
	MotionBangSmooth           // rises to Max and falls back when the knob turns on
	MotionCounter              // counts each time the knob turns on
	MotionCounterSmooth        // the count, eased
)

// Extra is a uniform an SSF scene reads that no control has: one its
// script.js sets, or a transition.
type Extra struct {
	Name    string
	Size    int // 1 to 4 floats
	Default [4]float32
}

// Texture is what a sampler a shader reads is bound to.
type Texture int

// The textures the rack can bind to a sampler.
const (
	TextureNone       Texture = iota // black
	TextureBuffer                    // a pass's target, by Binding.Buffer
	TextureSound                     // 512 by 2: the spectrum in row 0, the waveform in row 1
	TextureWave                      // 512 by 1, the waveform in red
	TextureSpectrum                  // 512 by 1: raw, juiced and smooth spectrum and the waveform
	TextureHistory                   // 256 by 128, the spectrum over the last frames, newest at the top
	TextureLevelTrail                // 256 by 1, the levels over the last frames, newest at x 0
	TextureLastFrame                 // the last frame the shader drew
	TextureCamera                    // the camera, Binding.Fallback while there is none
)

func (t Texture) String() string {
	return [...]string{"black", "buffer", "sound", "wave", "spectrum", "history", "level trail", "last frame", "camera"}[t]
}

// FixedBindings are the samplers Prelude declares for every shader and
// what they are bound to.
var FixedBindings = []Binding{
	{Uniform: "soundTexture", Texture: TextureSound, Channel: -1},
	{Uniform: "soundSpectrum", Texture: TextureSpectrum, Channel: -1},
	{Uniform: "soundLevelTrail", Texture: TextureLevelTrail, Channel: -1},
	{Uniform: "soundHistory", Texture: TextureHistory, Channel: -1},
	{Uniform: "rackLastFrame", Texture: TextureLastFrame, Channel: -1},
	{Uniform: "rackCamera", Texture: TextureCamera, Channel: -1},
}

// Binding binds a sampler uniform to a texture.
type Binding struct {
	Uniform string
	Texture Texture
	Buffer  string // the buffer, for TextureBuffer
	// Fallback is what TextureCamera reads while there is no camera.
	Fallback Texture
	// Channel, 0 to 3, is the iChannelResolution entry a Shadertoy
	// channel reports its size in, and -1 for any other sampler.
	Channel int
}

// Buffer is a pass's target: a texture the passes after it, or the next
// frame's, read.
type Buffer struct {
	Name       string
	Persistent bool // kept from frame to frame, not cleared
	Float      bool // 16 bit float channels where the GPU has them
	// Width and Height are ISF size expressions over $WIDTH and $HEIGHT
	// and the float controls, "" for the frame's size.
	Width, Height string
}

// Pass is one draw of a full-screen fragment shader.
type Pass struct {
	Name     string
	Fragment string // GLSL ES 3.00
	Target   string // the buffer drawn into, "" for none
	Index    int    // ISF's PASSINDEX
	Bindings []Binding
	// Sources names each source string number the compiler reports an
	// error at (the n in "ERROR: n:line"), for ErrorLines.
	Sources map[int]string
}

// Program is a shader made ready to draw: its passes in order, the last
// one drawn to the frame.
type Program struct {
	Name        string
	Format      Format
	Description string
	Credit      string
	Controls    []Control
	Buffers     []Buffer
	Passes      []Pass
	// Notes say what was not taken in as written: a feature the rack does
	// not have, and what it does instead.
	Notes []string
	// VertexWanted is set for an ISF file whose varyings a vertex shader
	// writes and which was read without one: ParseWithVertex takes the
	// .vs beside it (VertexName).
	VertexWanted bool
	// Extras are the uniforms an SSF scene reads that its script.js sets
	// or its transitions hold, and Script is its script.js, "" for none.
	Extras []Extra
	Script string
}

// ErrNotShader is a file none of the formats reads.
var ErrNotShader = errors.New("not a shader: no ISF or chaosrack header, no mainImage and no Shadertoy export")

// Extensions are the file extensions Parse reads.
var Extensions = []string{".fs", ".frag", ".glsl", ".isf", ".json", ".zip", ".synscene"}

// Known reports whether name has one of Extensions.
func Known(name string) bool {
	ext := strings.ToLower(path.Ext(name))
	for _, e := range Extensions {
		if e == ext {
			return true
		}
	}
	return false
}

// Parse reads a shader, whose file is called name, in whichever format it
// is written in.
func Parse(name string, src []byte) (*Program, error) {
	return ParseWithVertex(name, src, nil)
}

// VertexName is the ISF vertex shader that goes with the file name: the
// same name ending in .vs.
func VertexName(name string) string {
	return strings.TrimSuffix(name, path.Ext(name)) + ".vs"
}

// ParseReadingVertex is Parse, and for an ISF file that wants its vertex
// shader, ParseWithVertex with what read gives for VertexName(name). A file
// read cannot give is drawn without it, as Parse does.
func ParseReadingVertex(name string, src []byte, read func(name string) ([]byte, error)) (*Program, error) {
	switch {
	case ssfArchive(name, src):
		return ParseSSFArchive(name, src)
	case path.Base(name) == ssfSceneFile:
		main, err := read(ssfBeside(name, ssfMainFile))
		if err != nil {
			return nil, fmt.Errorf("%s: an SSF scene needs its %s beside it: %w", name, ssfMainFile, err)
		}
		return parseSSF(ssfBeside(name, ssfMainFile), main, read)
	case ssfMain(src):
		return parseSSF(name, src, read)
	}
	p, err := Parse(name, src)
	if err != nil || !p.VertexWanted {
		return p, err
	}
	vertex, rerr := read(VertexName(name))
	if rerr != nil {
		return p, nil //nolint:nilerr // without its vertex shader it still draws
	}
	return ParseWithVertex(name, src, vertex)
}

// ParseWithVertex is Parse for an ISF file and vertex, the vertex shader
// beside it (VertexName), nil for none. Other formats leave vertex out.
func ParseWithVertex(name string, src, vertex []byte) (*Program, error) {
	src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))
	vertex = bytes.ReplaceAll(vertex, []byte("\r\n"), []byte("\n"))
	text := string(src)
	base := strings.TrimSuffix(path.Base(name), path.Ext(name))
	var p *Program
	var err error
	switch {
	case ssfArchive(name, src):
		return ParseSSFArchive(name, src)
	case path.Base(name) == ssfSceneFile:
		return nil, fmt.Errorf("%s: an SSF scene loads from its folder, a .zip of it, or its %s", name, ssfMainFile)
	case ssfMain(src):
		return parseSSF(name, src, nil)
	case strings.HasPrefix(strings.TrimSpace(text), "{"):
		p, err = parseShadertoyJSON(name, src)
	default:
		hdr, body, ok, herr := splitHeader(text)
		switch {
		case herr != nil:
			return nil, fmt.Errorf("%s: %w", name, herr)
		case ok && hdr.native():
			p = parseNative(name, hdr, body)
		case ok:
			p = parseISF(name, hdr, body, string(vertex))
		case strings.Contains(text, "mainImage") || (strings.Contains(text, "void main") && shadertoyLegacy.MatchString(text)):
			p = parseShadertoy(name, text)
		default:
			return nil, fmt.Errorf("%s: %w", name, ErrNotShader)
		}
	}
	if err != nil {
		return nil, err
	}
	if p.Name == "" {
		p.Name = base
	}
	return p, nil
}

// controlUniform is the declaration of a control's uniform.
func controlUniform(c Control) string {
	if c.Type != "" {
		return "uniform " + c.Type + " " + UniformName(c.Name) + ";"
	}
	switch c.Kind {
	case ControlBool, ControlEvent:
		return "uniform bool " + UniformName(c.Name) + ";"
	case ControlChoice:
		return "uniform int " + UniformName(c.Name) + ";"
	case ControlColor:
		return "uniform vec4 " + UniformName(c.Name) + ";"
	case ControlPoint:
		return "uniform vec2 " + UniformName(c.Name) + ";"
	}
	return "uniform float " + UniformName(c.Name) + ";"
}
