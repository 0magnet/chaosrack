package shader

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// shadertoyWrapper calls mainImage for each pixel, as Shadertoy does.
const shadertoyWrapper = `void main() {
	vec4 c = vec4(0.0, 0.0, 0.0, 1.0);
	mainImage(c, gl_FragCoord.xy);
	rackFragColor = c;
}
`

// shadertoyUniformDecl is a shader's own declaration of one of Shadertoy's
// uniforms, which some files carry from other hosts. The prelude declares
// them, so the line goes.
var shadertoyUniformDecl = regexp.MustCompile(`(?m)^[ \t]*uniform\s+\w+\s+(iResolution|iTime|iGlobalTime|iTimeDelta|iFrame|iFrameRate|iMouse|iDate|iSampleRate|iChannelTime|iChannelResolution|iChannel[0-3])\b[^;]*;`)

// vscodeDirective is a line of the VS Code Shadertoy extension's own, such
// as #iChannel0 "file://song.mp3" or #include, which GLSL does not take.
var vscodeDirective = regexp.MustCompile(`(?m)^[ \t]*#(iChannel\d|iKeyboard|iUniform|iVertex|iFirstPersonControls|StrictCompatibility|include)\b[^\n]*`)

// shadertoyLegacy is a Shadertoy shader from before mainImage: a main that
// writes gl_FragColor.
var shadertoyLegacy = regexp.MustCompile(`\b(iResolution|iGlobalTime|iTime|iMouse)\b`)

// vscodeDirectives blanks the VS Code extension's lines, keeping line
// numbers, and notes what each asked for.
func vscodeDirectives(code string, notes *[]string) string {
	return vscodeDirective.ReplaceAllStringFunc(code, func(line string) string {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#include") {
			*notes = append(*notes, line+" is not read: paste the file in")
		} else if strings.HasPrefix(line, "#iChannel") {
			*notes = append(*notes, line+" is not loaded: the channel hears the rack's sound")
		}
		return ""
	})
}

// shadertoyChannels are the four channel samplers.
var shadertoyChannels = []string{"iChannel0", "iChannel1", "iChannel2", "iChannel3"}

// shadertoyClean takes out what the prelude declares itself.
func shadertoyClean(code string) string {
	code = versionLine.ReplaceAllString(code, "")
	return shadertoyUniformDecl.ReplaceAllStringFunc(code, func(string) string { return "" })
}

// vscodeSelf is the VS Code extension's line giving a channel the pass's
// own last frame, for feedback.
var vscodeSelf = regexp.MustCompile(`(?m)^[ \t]*#iChannel([0-3])[ \t]+"(?:file://)?self"`)

// parseShadertoy reads a single pass written for Shadertoy: a mainImage.
// Each channel hears the rack's sound, as Shadertoy's audio input, but a
// channel the VS Code extension names "self", which reads the last frame.
func parseShadertoy(name, code string) *Program {
	p := &Program{Format: FormatShadertoy}
	if strings.Contains(code, "mainSound") {
		p.Notes = append(p.Notes, "mainSound makes sound on Shadertoy, which the rack does not play")
	}
	var bs []Binding
	for i, ch := range shadertoyChannels {
		bs = append(bs, Binding{Uniform: ch, Texture: TextureSound, Channel: i})
	}
	for _, m := range vscodeSelf.FindAllStringSubmatch(code, -1) {
		bs[m[1][0]-'0'].Texture = TextureLastFrame
	}
	var sound []string
	for _, b := range bs {
		if b.Texture == TextureSound {
			sound = append(sound, b.Uniform)
		}
	}
	if len(sound) > 0 {
		p.Notes = append(p.Notes, strings.Join(sound, ", ")+" hear the rack's sound, as Shadertoy's audio input")
	}
	code = vscodeSelf.ReplaceAllString(code, "")
	code = vscodeDirectives(code, &p.Notes)
	// GLSL 1.x names: a main of its own, as Shadertoy once took, or
	// texture2D, which the VS Code extension takes.
	for _, r := range isfRewrites {
		code = r.from.ReplaceAllString(code, r.to)
	}
	p.Passes = []Pass{{Name: "image", Fragment: shadertoyClean(code), Bindings: bs}}
	shadertoyFinish(p, name, nil)
	return p
}

// shadertoyFinish puts each pass's text, which its Fragment holds, after
// the prelude and common and before mainImage's caller.
func shadertoyFinish(p *Program, name string, common *string) {
	pre := prelude(FormatShadertoy, nil, shadertoyChannels)
	for i := range p.Passes {
		ps := &p.Passes[i]
		ps.Sources = map[int]string{sourcePrelude: "prelude", sourceBody: name, sourceWrapper: "mainImage's caller"}
		if len(p.Passes) > 1 {
			ps.Sources[sourceBody] = name + " " + ps.Name
		}
		var parts []linePart
		if common != nil {
			parts = append(parts, linePart{sourceCommon, *common})
			ps.Sources[sourceCommon] = name + " common"
		}
		parts = append(parts, linePart{sourceBody, ps.Fragment})
		if strings.Contains(ps.Fragment, "mainImage") {
			parts = append(parts, linePart{sourceWrapper, shadertoyWrapper})
		}
		ps.Fragment = assemble(pre, parts...)
	}
}

// The JSON Shadertoy's API and its export give a shader in.
type (
	shadertoyExport struct {
		Shader *shadertoyShader `json:"Shader"`
	}
	shadertoyShader struct {
		Info struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			Username    string `json:"username"`
		} `json:"info"`
		RenderPass []shadertoyPass `json:"renderpass"`
	}
	shadertoyPass struct {
		Inputs  []shadertoyInput `json:"inputs"`
		Outputs []struct {
			ID      json.RawMessage `json:"id"`
			Channel int             `json:"channel"`
		} `json:"outputs"`
		Code string `json:"code"`
		Name string `json:"name"`
		Type string `json:"type"`
	}
	shadertoyInput struct {
		ID      json.RawMessage `json:"id"`
		Channel int             `json:"channel"`
		CType   string          `json:"ctype"`
		Type    string          `json:"type"`
		Src     string          `json:"src"`
	}
)

// shadertoyBufferIDs are the output ids Shadertoy gives buffers A to D.
var shadertoyBufferIDs = map[string]string{
	"4dXGR8": "A", "XsXGR8": "B", "4sXGR8": "C", "XdfGR8": "D",
	"257": "A", "258": "B", "259": "C", "260": "D",
}

// shadertoySrcBuffer is a buffer's picture in an input's src.
var shadertoySrcBuffer = regexp.MustCompile(`buffer0([0-3])\.png`)

func rawID(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	return strings.Trim(string(raw), `"`)
}

// parseShadertoyJSON reads a shader as Shadertoy's API or its export gives
// it: buffers A to D, a common text and the image, with their channels.
func parseShadertoyJSON(name string, src []byte) (*Program, error) {
	var sh *shadertoyShader
	var ex shadertoyExport
	if json.Unmarshal(src, &ex) == nil && ex.Shader != nil {
		sh = ex.Shader
	}
	if sh == nil {
		var list []json.RawMessage
		if json.Unmarshal(src, &list) == nil && len(list) > 0 {
			src = list[0]
			if json.Unmarshal(src, &ex) == nil && ex.Shader != nil {
				sh = ex.Shader
			}
		}
	}
	if sh == nil {
		sh = &shadertoyShader{}
		if err := json.Unmarshal(src, sh); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	if len(sh.RenderPass) == 0 {
		return nil, fmt.Errorf("%s: %w", name, ErrNotShader)
	}
	p := &Program{Format: FormatShadertoy, Name: sh.Info.Name, Description: sh.Info.Description, Credit: sh.Info.Username}
	ids := map[string]string{}
	for k, v := range shadertoyBufferIDs {
		ids[k] = v
	}
	var common *string
	var image *shadertoyPass
	var buffers []*shadertoyPass
	for i := range sh.RenderPass {
		rp := &sh.RenderPass[i]
		switch rp.Type {
		case "common":
			c := shadertoyClean(rp.Code)
			common = &c
		case "image":
			image = rp
		case "buffer":
			buffers = append(buffers, rp)
			for _, o := range rp.Outputs {
				if n := strings.TrimPrefix(rp.Name, "Buffer "); len(n) == 1 {
					ids[rawID(o.ID)] = n
				}
			}
		default:
			p.Notes = append(p.Notes, fmt.Sprintf("%s pass %q is not drawn: the rack has buffers, common and image", rp.Type, rp.Name))
		}
	}
	if image == nil {
		return nil, fmt.Errorf("%s: %w", name, errors.New("no image pass"))
	}
	add := func(rp *shadertoyPass, pass Pass) {
		var bs []Binding
		for _, in := range rp.Inputs {
			if in.Channel < 0 || in.Channel > 3 {
				continue
			}
			bs = append(bs, shadertoyBinding(in, ids, &p.Notes, pass.Name))
		}
		pass.Fragment, pass.Bindings = shadertoyClean(rp.Code), bs
		p.Passes = append(p.Passes, pass)
	}
	for _, rp := range buffers {
		b := ids[rawID(firstOutput(rp))]
		if b == "" {
			b = strings.TrimPrefix(rp.Name, "Buffer ")
		}
		p.Buffers = append(p.Buffers, Buffer{Name: "buffer" + b, Persistent: true, Float: true})
		add(rp, Pass{Name: "buffer " + b, Target: "buffer" + b, Index: len(p.Passes)})
	}
	add(image, Pass{Name: "image", Index: len(p.Passes)})
	shadertoyFinish(p, name, common)
	return p, nil
}

func firstOutput(rp *shadertoyPass) json.RawMessage {
	if len(rp.Outputs) == 0 {
		return nil
	}
	return rp.Outputs[0].ID
}

// shadertoyBinding is what a pass's channel input is bound to.
func shadertoyBinding(in shadertoyInput, ids map[string]string, notes *[]string, pass string) Binding {
	b := Binding{Uniform: shadertoyChannels[in.Channel], Channel: in.Channel}
	kind := in.CType
	if kind == "" {
		kind = in.Type
	}
	switch kind {
	case "buffer":
		n := ids[rawID(in.ID)]
		if m := shadertoySrcBuffer.FindStringSubmatch(in.Src); n == "" && m != nil {
			n = string(rune('A' + m[1][0] - '0'))
		}
		if n == "" {
			*notes = append(*notes, fmt.Sprintf("%s iChannel%d reads a buffer it cannot name: black", pass, in.Channel))
			return b
		}
		b.Texture, b.Buffer = TextureBuffer, "buffer"+n
	case "music", "musicstream", "mic":
		b.Texture = TextureSound
	case "texture":
		b.Texture = TextureHistory
		*notes = append(*notes, fmt.Sprintf("%s iChannel%d is a picture (%s) the rack does not load: it shows the spectrum history", pass, in.Channel, in.Src))
	case "webcam", "video":
		b.Texture = TextureCamera
		*notes = append(*notes, fmt.Sprintf("%s iChannel%d is a %s: the camera while CAM is on, black while it is off", pass, in.Channel, kind))
	case "keyboard":
		*notes = append(*notes, fmt.Sprintf("%s iChannel%d is the keyboard: black", pass, in.Channel))
	default:
		*notes = append(*notes, fmt.Sprintf("%s iChannel%d is a %s, which the rack does not have: black", pass, in.Channel, kind))
	}
	return b
}
