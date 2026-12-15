package shader

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// isfHeader is an ISF file's JSON header, or a chaosrack shader's, which
// is the same with a CHAOSRACK key (https://github.com/mrRay/ISF_Spec).
type isfHeader struct {
	Chaosrack         json.RawMessage `json:"CHAOSRACK"`
	ISFVSN            json.RawMessage `json:"ISFVSN"`
	Title             string          `json:"TITLE"`
	Description       string          `json:"DESCRIPTION"`
	Credit            string          `json:"CREDIT"`
	Categories        []string        `json:"CATEGORIES"`
	Inputs            []isfInput      `json:"INPUTS"`
	Passes            []isfPass       `json:"PASSES"`
	Imported          json.RawMessage `json:"IMPORTED"`
	PersistentBuffers json.RawMessage `json:"PERSISTENT_BUFFERS"`
	// line is the line the header ends on, for the body's line numbers.
	line int
}

func (h *isfHeader) native() bool { return len(h.Chaosrack) > 0 }

type isfInput struct {
	Name    string          `json:"NAME"`
	Type    string          `json:"TYPE"`
	Label   string          `json:"LABEL"`
	Default json.RawMessage `json:"DEFAULT"`
	Min     json.RawMessage `json:"MIN"`
	Max     json.RawMessage `json:"MAX"`
	Values  []json.RawMessage
	Labels  []string `json:"LABELS"`
}

type isfPass struct {
	Target     string          `json:"TARGET"`
	Persistent json.RawMessage `json:"PERSISTENT"`
	Float      json.RawMessage `json:"FLOAT"`
	Width      json.RawMessage `json:"WIDTH"`
	Height     json.RawMessage `json:"HEIGHT"`
}

// trailingComma is a comma before a closing bracket, which some ISF files
// have and JSON does not allow.
var trailingComma = regexp.MustCompile(`,(\s*[}\]])`)

// splitHeader finds an ISF style header, a JSON object in the file's first
// comment. The body keeps the header's lines as blank ones, so its line
// numbers are the file's.
func splitHeader(text string) (*isfHeader, string, bool, error) {
	start := strings.Index(text, "/*")
	if start < 0 || strings.TrimSpace(text[:start]) != "" {
		return nil, text, false, nil
	}
	end := strings.Index(text[start:], "*/")
	if end < 0 {
		return nil, text, false, nil
	}
	end += start
	inner := strings.TrimSpace(text[start+2 : end])
	if !strings.HasPrefix(inner, "{") {
		return nil, text, false, nil
	}
	h := &isfHeader{}
	if err := json.Unmarshal([]byte(trailingComma.ReplaceAllString(inner, "$1")), h); err != nil {
		return nil, text, false, fmt.Errorf("the JSON header: %w", err)
	}
	h.line = strings.Count(text[:end], "\n") + 1
	body := strings.Repeat("\n", strings.Count(text[:end+2], "\n")) + text[end+2:]
	return h, body, true, nil
}

// number reads a JSON number, or a string or bool holding one.
func number(raw json.RawMessage, def float64) float64 {
	if len(raw) == 0 {
		return def
	}
	var f float64
	if json.Unmarshal(raw, &f) == nil {
		return f
	}
	var b bool
	if json.Unmarshal(raw, &b) == nil {
		if b {
			return 1
		}
		return 0
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		switch strings.ToLower(s) {
		case "true", "yes":
			return 1
		case "false", "no":
			return 0
		}
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			return v
		}
	}
	return def
}

// numbers reads a JSON array of numbers into out, leaving what is missing.
func numbers(raw json.RawMessage, out []float64) {
	var fs []float64
	if json.Unmarshal(raw, &fs) == nil {
		copy(out, fs)
	}
}

// sizeOf reads a WIDTH or HEIGHT, a number or an expression.
func sizeOf(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	return strconv.FormatFloat(number(raw, 0), 'g', -1, 64)
}

// headerControls are the header's INPUTS as controls, and its image and
// audio inputs as bindings.
func headerControls(h *isfHeader, notes *[]string) ([]Control, []Binding) {
	var cs []Control
	var bs []Binding
	for _, in := range h.Inputs {
		if in.Name == "" {
			continue
		}
		label := in.Label
		if label == "" {
			label = in.Name
		}
		c := Control{Name: in.Name, Label: label}
		switch strings.ToLower(in.Type) {
		case "float":
			c.Kind = ControlFloat
			c.Min, c.Max = number(in.Min, 0), number(in.Max, 1)
			c.Default = number(in.Default, c.Min)
		case "bool":
			c.Kind, c.Max, c.Default = ControlBool, 1, number(in.Default, 0)
		case "event":
			c.Kind, c.Max = ControlEvent, 1
		case "long":
			c.Kind = ControlChoice
			for _, v := range in.Values {
				c.Values = append(c.Values, int(number(v, 0)))
			}
			if len(c.Values) == 0 {
				lo, hi := int(number(in.Min, 0)), int(number(in.Max, 0))
				for v := lo; v <= hi && v-lo < 64; v++ {
					c.Values = append(c.Values, v)
				}
			}
			for i, v := range c.Values {
				name := strconv.Itoa(v)
				if i < len(in.Labels) {
					name = in.Labels[i]
				}
				c.Choices = append(c.Choices, name)
			}
			c.Default = number(in.Default, 0)
			if len(c.Values) > 0 {
				c.Min, c.Max = float64(c.Values[0]), float64(c.Values[len(c.Values)-1])
			}
		case "color":
			c.Kind = ControlColor
			c.Color = [4]float64{1, 1, 1, 1}
			numbers(in.Default, c.Color[:])
		case "point2d":
			c.Kind = ControlPoint
			c.PointMax = [2]float64{1, 1}
			numbers(in.Min, c.PointMin[:])
			numbers(in.Max, c.PointMax[:])
			numbers(in.Default, c.Point[:])
		case "image":
			bs = append(bs, Binding{Uniform: UniformName(in.Name), Texture: TextureCamera, Fallback: TextureHistory, Channel: -1})
			*notes = append(*notes, fmt.Sprintf("image input %q shows the camera while CAM is on, and the rack's spectrum history while it is off", in.Name))
			continue
		case "audio":
			bs = append(bs, Binding{Uniform: UniformName(in.Name), Texture: TextureWave, Channel: -1})
			continue
		case "audiofft":
			bs = append(bs, Binding{Uniform: UniformName(in.Name), Texture: TextureSpectrum, Channel: -1})
			continue
		default:
			*notes = append(*notes, fmt.Sprintf("input %q has type %q, which the rack does not have: left out", in.Name, in.Type))
			continue
		}
		cs = append(cs, c)
	}
	if len(h.Imported) > 0 && string(h.Imported) != "{}" && string(h.Imported) != "[]" {
		var imp map[string]json.RawMessage
		if json.Unmarshal(h.Imported, &imp) == nil {
			names := make([]string, 0, len(imp))
			for k := range imp {
				names = append(names, k)
			}
			sort.Strings(names)
			for _, n := range names {
				bs = append(bs, Binding{Uniform: UniformName(n), Texture: TextureHistory, Channel: -1})
				*notes = append(*notes, fmt.Sprintf("imported image %q is not loaded: it shows the rack's spectrum history", n))
			}
		}
	}
	return cs, bs
}

// headerBuffers are the header's PASSES as buffers and passes without
// their text, and the persistent buffers ISF 1 lists apart.
func headerBuffers(h *isfHeader) ([]Buffer, []Pass) {
	persistent := map[string]bool{}
	var names []string
	if json.Unmarshal(h.PersistentBuffers, &names) != nil {
		var m map[string]json.RawMessage
		if json.Unmarshal(h.PersistentBuffers, &m) == nil {
			for k := range m {
				names = append(names, k)
			}
		}
	}
	for _, n := range names {
		persistent[n] = true
	}
	var bufs []Buffer
	var passes []Pass
	seen := map[string]bool{}
	for i, p := range h.Passes {
		if p.Target != "" && !seen[p.Target] {
			seen[p.Target] = true
			bufs = append(bufs, Buffer{
				Name:       p.Target,
				Persistent: persistent[p.Target] || number(p.Persistent, 0) != 0,
				Float:      number(p.Float, 0) != 0,
				Width:      sizeOf(p.Width),
				Height:     sizeOf(p.Height),
			})
		}
		passes = append(passes, Pass{Name: fmt.Sprintf("pass %d", i), Target: p.Target, Index: i})
	}
	if len(passes) == 0 {
		passes = []Pass{{Name: "pass 0"}}
	}
	return bufs, passes
}

// isfRewrites turn GLSL 1.x names into GLSL ES 3.00's, whole words only.
var isfRewrites = []struct {
	from *regexp.Regexp
	to   string
}{
	{regexp.MustCompile(`\bgl_FragColor\b`), "rackFragColor"},
	{regexp.MustCompile(`\bgl_FragData\s*\[\s*0\s*\]`), "rackFragColor"},
	{regexp.MustCompile(`\btexture2DRect\b`), "texture"},
	{regexp.MustCompile(`\btexture2DProj\b`), "textureProj"},
	{regexp.MustCompile(`\btexture2DLod\b`), "textureLod"},
	{regexp.MustCompile(`\btexture2D\b`), "texture"},
	{regexp.MustCompile(`\bsampler2DRect\b`), "sampler2D"},
}

// versionLine is a #version directive, which the prelude has its own of.
var versionLine = regexp.MustCompile(`(?m)^[ \t]*#version[^\n]*`)

// varyingDecl is a varying, or its ES 3.00 form, an in: what ISF's own
// vertex shaders write.
var varyingDecl = regexp.MustCompile(`(?m)^([ \t]*)(?:varying|in)\b`)

// parseISF reads an ISF file, and vertex, the vertex shader beside it, ""
// for none.
func parseISF(name string, h *isfHeader, body, vertex string) *Program {
	p := &Program{Format: FormatISF, Name: h.Title, Description: h.Description, Credit: h.Credit}
	controls, bindings := headerControls(h, &p.Notes)
	p.Controls = controls
	p.Buffers, p.Passes = headerBuffers(h)
	body = versionLine.ReplaceAllString(body, "")
	var inputs, floatInputs []string
	for _, in := range h.Inputs {
		inputs = append(inputs, in.Name)
		if strings.EqualFold(in.Type, "float") {
			floatInputs = append(floatInputs, in.Name)
		}
	}
	varyings := map[string]bool{}
	for _, m := range varyingName.FindAllStringSubmatch(body, -1) {
		varyings[m[1]] = true
	}
	if vertex != "" && len(varyings) > 0 {
		vertex = isfVertex(vertex, inputs, floatInputs, varyings, &p.Notes)
		if m := mainOpen.FindStringIndex(body); m != nil {
			body = body[:m[1]] + " rack_vertexMain();" + body[m[1]:]
		}
	} else {
		vertex = ""
	}
	body = isfGLSL1(body, inputs, floatInputs)
	if len(varyings) > 0 {
		body = varyingDecl.ReplaceAllString(body, "$1")
		if vertex == "" {
			p.VertexWanted = true
			p.Notes = append(p.Notes, "its varyings come from a vertex shader (.vs) the rack was not given: they read as 0")
		}
	}
	if strings.Contains(body, "gl_FragData") {
		p.Notes = append(p.Notes, "writes gl_FragData beyond [0], which has one output here")
	}
	finish(p, name, body, bindings, vertex)
	return p
}

// isfGLSL1 turns an ISF file's GLSL 1.x into ES 3.00.
func isfGLSL1(body string, inputs, floatInputs []string) string {
	body = glsl1Casts(body, floatInputs)
	body = glsl1Globals(glsl1Names(body, inputs))
	for _, r := range isfRewrites {
		body = r.from.ReplaceAllString(body, r.to)
	}
	return body
}

var (
	// varyingName is a varying the fragment shader reads, by its name.
	varyingName = regexp.MustCompile(`(?m)^[ \t]*(?:varying|in)\s+(?:(?:highp|mediump|lowp)\s+)?\w+\s+([A-Za-z_]\w*)`)
	// vertexVarying is a varying a vertex shader writes.
	vertexVarying = regexp.MustCompile(`(?m)^([ \t]*)(?:varying|out)\s+((?:(?:highp|mediump|lowp)\s+)?\w+\s+([A-Za-z_]\w*)[^;\n]*;)`)
	vertexInit    = regexp.MustCompile(`\bisf_vertShaderInit\s*\(\s*\)\s*;`)
	vertexMain    = regexp.MustCompile(`\bvoid\s+main\s*\(`)
	vertexMoves   = regexp.MustCompile(`\bgl_Position\s*=[^=]`)
	vertexPos     = regexp.MustCompile(`\bgl_Position\b`)
)

// isfVertex makes an ISF vertex shader a function the fragment shader
// calls first, rack_vertexMain. A varying is then worked out at each pixel
// rather than at the corners, which is the same for the offsets ISF's
// vertex shaders compute, as they are linear in the position.
func isfVertex(vertex string, inputs, floatInputs []string, varyings map[string]bool, notes *[]string) string {
	vertex = versionLine.ReplaceAllString(vertex, "")
	vertex = vertexVarying.ReplaceAllStringFunc(vertex, func(decl string) string {
		m := vertexVarying.FindStringSubmatch(decl)
		if varyings[m[3]] {
			return m[1]
		}
		return m[1] + m[2]
	})
	vertex = vertexInit.ReplaceAllString(vertex, "")
	if vertexMoves.MatchString(vertex) {
		*notes = append(*notes, "its vertex shader moves the corners (gl_Position), which the rack does not: drawn flat")
	}
	vertex = vertexPos.ReplaceAllString(vertex, "rack_vertexPosition")
	vertex = isfGLSL1(vertex, inputs, floatInputs)
	return vertexMain.ReplaceAllString(vertex, "void rack_vertexMain(")
}

// parseNative reads a chaosrack shader: GLSL ES 3.00 with an ISF style
// header, written against Uniforms and writing fragColor.
func parseNative(name string, h *isfHeader, body string) *Program {
	p := &Program{Format: FormatNative, Name: h.Title, Description: h.Description, Credit: h.Credit}
	controls, bindings := headerControls(h, &p.Notes)
	p.Controls = controls
	p.Buffers, p.Passes = headerBuffers(h)
	body = versionLine.ReplaceAllString(body, "")
	finish(p, name, body, bindings, "")
	return p
}

// vertexPrelude goes before an ISF file whose vertex shader is run as
// rack_vertexMain.
const vertexPrelude = "void rack_vertexMain();\nvec4 rack_vertexPosition;\n"

// finish gives each of p's passes its text and its samplers: the controls
// and the image inputs in bindings, and every buffer. vertex is an ISF
// vertex shader made a function (isfVertex), "" for none.
func finish(p *Program, name, body string, bindings []Binding, vertex string) {
	var samplers []string
	for _, b := range bindings {
		samplers = append(samplers, b.Uniform)
	}
	for _, b := range p.Buffers {
		samplers = append(samplers, b.Name)
		bindings = append(bindings, Binding{Uniform: b.Name, Texture: TextureBuffer, Buffer: b.Name, Channel: -1})
	}
	pre := prelude(p.Format, p.Controls, samplers)
	if vertex != "" {
		pre += vertexPrelude
	}
	for i := range p.Passes {
		ps := &p.Passes[i]
		ps.Sources = map[int]string{sourcePrelude: "prelude", sourceBody: name}
		parts := []linePart{{sourceBody, body}}
		if vertex != "" {
			parts = append(parts, linePart{sourceVertex, vertex})
			ps.Sources[sourceVertex] = VertexName(name)
		}
		ps.Fragment = assemble(pre, parts...)
		ps.Bindings = bindings
	}
}
