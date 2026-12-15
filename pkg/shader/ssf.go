package shader

import (
	"archive/zip"
	"bytes"
	_ "embed" // ssflib.glsl
	"encoding/json"
	"fmt"
	"io"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Synesthesia's scene format, SSF: a folder (NAME.synScene) holding
// main.glsl, whose renderMain returns each pixel's color, scene.json with
// its controls and passes, and an optional script.js run every frame
// (https://app.synesthesia.live/docs/ssf/ssf.html). The rack reads the
// folder, a .zip of it, or its main.glsl with the others beside it.

// The files of an SSF scene.
const (
	ssfMainFile   = "main.glsl"
	ssfSceneFile  = "scene.json"
	ssfScriptFile = "script.js"
)

// ssfFileMax is the most of one file the rack reads from an SSF archive.
const ssfFileMax = 16 << 20

// ssfLibrary is the rack's own writing of the functions SSF documents
// (https://app.synesthesia.live/docs/ssf/functions.html).
//
//go:embed ssflib.glsl
var ssfLibrary string

// sourceLibrary numbers ssfLibrary's lines in a compiler's errors.
const sourceLibrary = 4

// ssfScene is scene.json (https://app.synesthesia.live/docs/ssf/json.html).
type ssfScene struct {
	Title             string          `json:"TITLE"`
	Credit            string          `json:"CREDIT"`
	Description       string          `json:"DESCRIPTION"`
	Controls          []ssfControl    `json:"CONTROLS"`
	Passes            []ssfPass       `json:"PASSES"`
	HardTransitions   []ssfHard       `json:"HARD_TRANSITIONS"`
	SmoothTransitions []ssfSmooth     `json:"SMOOTH_TRANSITIONS"`
	Images            []ssfImage      `json:"IMAGES"`
	Cubemaps          []ssfImage      `json:"CUBEMAPS"`
	Media             json.RawMessage `json:"MEDIA"`
}

type ssfControl struct {
	Type     string          `json:"TYPE"`
	Name     string          `json:"NAME"`
	Default  json.RawMessage `json:"DEFAULT"`
	DefColor json.RawMessage `json:"DEF_COLOR"`
	Min      json.RawMessage `json:"MIN"`
	Max      json.RawMessage `json:"MAX"`
	Params   json.RawMessage `json:"PARAMS"`
	Group    string          `json:"UI_GROUP"`
	Labels   []string        `json:"LABELS"`
	Values   []float64       `json:"VALUES"`
}

type ssfPass struct {
	Target string          `json:"TARGET"`
	Width  json.RawMessage `json:"WIDTH"`
	Height json.RawMessage `json:"HEIGHT"`
	Float  json.RawMessage `json:"FLOAT"`
	Wrap   string          `json:"WRAP"`
	Filter string          `json:"FILTER"`
}

type ssfHard struct {
	Uniform string    `json:"UNIFORM"`
	Values  []float64 `json:"VALUES"`
}

type ssfSmooth struct {
	Uniforms []string `json:"UNIFORMS"`
}

type ssfImage struct {
	Name string `json:"NAME"`
}

// renderMainDecl is SSF's entry, renderMain, which a main.glsl has and no
// other format does.
var renderMainDecl = regexp.MustCompile(`\bvec4\s+renderMain\s*\(\s*(?:void\s*)?\)`)

// renderMainOpen finds renderMain's opening brace.
var renderMainOpen = regexp.MustCompile(`\bvec4\s+renderMain\s*\(\s*(?:void\s*)?\)\s*\{`)

// ssfMain reports whether src is an SSF main.glsl: a renderMain and no ISF
// style header.
func ssfMain(src []byte) bool {
	if !renderMainDecl.Match(src) {
		return false
	}
	_, _, ok, err := splitHeader(string(src))
	if err != nil {
		return false // a broken ISF header: read as ISF, which says what is wrong
	}
	return !ok
}

// ssfArchive reports whether the file name holding src is a zip, as a
// scene folder packed into one is.
func ssfArchive(name string, src []byte) bool {
	ext := strings.ToLower(path.Ext(name))
	return bytes.HasPrefix(src, []byte("PK\x03\x04")) && (ext == ".zip" || ext == ".synscene")
}

// ssfBeside is the file called file in the folder name is in, as a read
// function given to ParseReadingVertex takes it.
func ssfBeside(name, file string) string {
	if d := path.Dir(name); d != "." {
		return path.Join(d, file)
	}
	return file
}

// ParseSSFArchive reads an SSF scene from a zip of its folder: the
// main.glsl nearest the top, and the files beside it.
func ParseSSFArchive(name string, data []byte) (*Program, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	files := map[string]*zip.File{}
	mainAt := ""
	for _, f := range zr.File {
		n := path.Clean(strings.ReplaceAll(f.Name, "\\", "/"))
		if strings.HasPrefix(n, "__MACOSX/") || f.FileInfo().IsDir() {
			continue
		}
		files[n] = f
		if path.Base(n) == ssfMainFile && (mainAt == "" || strings.Count(n, "/") < strings.Count(mainAt, "/")) {
			mainAt = n
		}
	}
	if mainAt == "" {
		return nil, fmt.Errorf("%s: no %s in it, which an SSF scene has", name, ssfMainFile)
	}
	read := func(n string) ([]byte, error) {
		f := files[path.Clean(n)]
		if f == nil {
			return nil, fmt.Errorf("%s: no %s in it", name, n)
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close() //nolint:errcheck // read only
		b, err := io.ReadAll(io.LimitReader(rc, ssfFileMax+1))
		if err == nil && len(b) > ssfFileMax {
			err = fmt.Errorf("%s: %s is over %d bytes", name, n, ssfFileMax)
		}
		return b, err
	}
	src, err := read(mainAt)
	if err != nil {
		return nil, err
	}
	p, err := parseSSF(mainAt, src, read)
	if err != nil {
		return nil, err
	}
	if path.Dir(mainAt) == "." {
		p.Name = ssfTitle(p.Name, name)
	}
	return p, nil
}

// ssfTitle is a scene's name: its TITLE, or else its folder's, without
// .synScene.
func ssfTitle(title, folder string) string {
	if title != "" {
		return title
	}
	b := path.Base(folder)
	for _, ext := range []string{".zip", ".synScene", ".synscene"} {
		b = strings.TrimSuffix(b, ext)
	}
	return b
}

// parseSSF reads an SSF scene from its main.glsl, called name, and the
// scene.json and script.js read gives from beside it. read may be nil,
// and a file it cannot give is left out.
func parseSSF(name string, src []byte, read func(string) ([]byte, error)) (*Program, error) {
	beside := func(file string) []byte {
		if read == nil {
			return nil
		}
		b, err := read(ssfBeside(name, file))
		if err != nil {
			return nil
		}
		return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	}
	var sc ssfScene
	if js := beside(ssfSceneFile); len(js) > 0 {
		if err := json.Unmarshal([]byte(ssfJSONFix(string(js))), &sc); err != nil {
			return nil, fmt.Errorf("%s: %w", ssfBeside(name, ssfSceneFile), err)
		}
	}
	p := &Program{Format: FormatSSF, Description: sc.Description, Credit: sc.Credit, Script: string(beside(ssfScriptFile))}
	p.Name = ssfTitle(sc.Title, path.Dir(name))
	if path.Dir(name) == "." && sc.Title == "" {
		p.Name = "scene"
	}
	body := string(bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n")))
	for _, c := range sc.Controls {
		if ct, ok := ssfControlOf(c, &p.Notes); ok {
			p.Controls = append(p.Controls, ct)
		}
	}
	var bindings []Binding
	bindings = append(bindings, Binding{Uniform: "syn_Media", Texture: TextureNone, Channel: -1})
	if strings.Contains(body, "syn_Media") || strings.Contains(body, "Media(") || len(sc.Media) > 0 {
		p.Notes = append(p.Notes, "syn_Media, the picture or video the user picks, is black: the rack loads none")
	}
	for _, im := range sc.Images {
		if im.Name == "" {
			continue
		}
		bindings = append(bindings, Binding{Uniform: im.Name, Texture: TextureHistory, Channel: -1})
		p.Notes = append(p.Notes, fmt.Sprintf("image %q is not loaded: it shows the rack's spectrum history", im.Name))
	}
	for _, cm := range sc.Cubemaps {
		p.Notes = append(p.Notes, fmt.Sprintf("cubemap %q is not loaded, as the rack has none: the scene does not compile while it reads it", cm.Name))
	}
	ssfPasses(p, sc.Passes)
	ssfTransitions(p, sc)
	ssfScriptExtras(p, body)
	body = ssfBody(p, body)
	ssfFinish(p, name, body, bindings)
	return p, nil
}

// ssfControlOf is an SSF control as the rack's (Control Types and
// Control Options in https://app.synesthesia.live/docs/ssf/json.html).
func ssfControlOf(in ssfControl, notes *[]string) (Control, bool) {
	if in.Name == "" {
		return Control{}, false
	}
	words := strings.Fields(strings.ToLower(in.Type))
	if len(words) == 0 {
		words = []string{"slider"}
	}
	has := func(w string) bool {
		for _, x := range words[1:] {
			if x == w {
				return true
			}
		}
		return false
	}
	c := Control{Name: in.Name, Label: strings.ReplaceAll(in.Name, "_", " "), Type: "float", Rate: number(in.Params, 0), Group: in.Group}
	if has("smooth") {
		c.Motion = MotionSmooth
	}
	if has("speed") {
		c.Motion = MotionSpeed
	}
	switch words[0] {
	case "slider", "knob":
		c.Kind = ControlFloat
		c.Min, c.Max = number(in.Min, 0), number(in.Max, 1)
		c.Default = number(in.Default, c.Min)
	case "toggle":
		c.Kind = ControlBool
		c.Min, c.Max = number(in.Min, 0), number(in.Max, 1)
		c.Default = 0
		if number(in.Default, c.Min) > (c.Min+c.Max)/2 {
			c.Default = 1
		}
	case "bang":
		c.Kind = ControlEvent
		c.Min, c.Max = number(in.Min, 0), number(in.Max, 1)
		switch {
		case has("counter") && has("smooth"):
			c.Motion = MotionCounterSmooth
		case has("counter"):
			c.Motion = MotionCounter
		case has("smooth"):
			c.Motion = MotionBangSmooth
		default:
			c.Motion = MotionBang
		}
	case "xy":
		c.Kind, c.Type = ControlPoint, "vec2"
		c.PointMin, c.PointMax = pair(in.Min, 0), pair(in.Max, 1)
		c.Point = pair(in.Default, 0)
	case "color":
		c.Kind, c.Type = ControlColor, "vec3"
		c.Color = [4]float64{1, 1, 1, 1}
		numbers(in.Default, c.Color[:3])
		numbers(in.DefColor, c.Color[:3])
		c.Color[3] = 1
	case "dropdown":
		c.Kind = ControlChoice
		n := max(len(in.Labels), len(in.Values))
		for i := range n {
			c.Values = append(c.Values, i)
			lv := float64(i)
			if i < len(in.Values) {
				lv = in.Values[i]
			}
			c.Levels = append(c.Levels, lv)
			lb := "option " + strconv.Itoa(i+1)
			if i < len(in.Labels) {
				lb = in.Labels[i]
			}
			c.Choices = append(c.Choices, lb)
		}
		c.Default = number(in.Default, 0)
		if n > 0 {
			c.Min, c.Max = 0, float64(n-1)
		}
	default:
		*notes = append(*notes, fmt.Sprintf("control %q has type %q, which the rack does not have: left out", in.Name, in.Type))
		return Control{}, false
	}
	return c, true
}

// pair reads a number or an array of two, as an xy control's MIN, MAX
// and DEFAULT may be either.
func pair(raw json.RawMessage, def float64) [2]float64 {
	v := number(raw, def)
	out := [2]float64{v, v}
	numbers(raw, out[:])
	return out
}

// ssfPasses are PASSES as buffers, each kept from frame to frame, and the
// pass that draws the frame after them, whose PASSINDEX is their count.
func ssfPasses(p *Program, passes []ssfPass) {
	seen := map[string]bool{}
	wrap := false
	for i, ps := range passes {
		if ps.Target != "" && !seen[ps.Target] {
			seen[ps.Target] = true
			p.Buffers = append(p.Buffers, Buffer{
				Name:       ps.Target,
				Persistent: true,
				Float:      number(ps.Float, 1) != 0,
				Width:      sizeOf(ps.Width),
				Height:     sizeOf(ps.Height),
			})
		}
		if ps.Wrap != "" && ps.Wrap != "clamp" { // one that asks; most read 0 to 1 only
			wrap = true
		}
		p.Passes = append(p.Passes, Pass{Name: fmt.Sprintf("pass %d", i), Target: ps.Target, Index: i})
	}
	p.Passes = append(p.Passes, Pass{Name: "the frame", Index: len(passes)})
	if wrap && len(passes) > 0 {
		p.Notes = append(p.Notes, "its passes are read clamped at the edges, where SSF repeats or mirrors them")
	}
}

// ssfTransitions are HARD_TRANSITIONS and SMOOTH_TRANSITIONS as uniforms
// holding their first values, as the rack does not hear a song change.
func ssfTransitions(p *Program, sc ssfScene) {
	n := 0
	for _, h := range sc.HardTransitions {
		if h.Uniform == "" {
			continue
		}
		e := Extra{Name: h.Uniform, Size: 1}
		if len(h.Values) > 0 {
			e.Default[0] = float32(h.Values[0])
		}
		p.Extras = append(p.Extras, e)
		n++
	}
	for _, s := range sc.SmoothTransitions {
		for i, u := range s.Uniforms {
			e := Extra{Name: u, Size: 1}
			if i == 0 {
				e.Default[0] = 1
			}
			p.Extras = append(p.Extras, e)
			n++
		}
	}
	if n > 0 {
		p.Notes = append(p.Notes, "transitions hold their first values: the rack does not hear a song change")
	}
}

var (
	// scriptSet is setUniform("name", the rest.
	scriptSet = regexp.MustCompile(`\bsetUniform\s*\(\s*["']([A-Za-z_]\w*)["']\s*,`)
	// scriptAssign is uniforms.name = or uniforms["name"] =.
	scriptAssign = regexp.MustCompile(`\buniforms\s*(?:\.\s*([A-Za-z_]\w*)|\[\s*["']([A-Za-z_]\w*)["']\s*\])\s*=[^=]`)
)

// ssfScriptExtras declares the uniforms script.js sets, as it is read: by
// how many numbers a setUniform gives, or how many components main.glsl
// reads of it. A uniform main.glsl declares itself is left to it.
func ssfScriptExtras(p *Program, body string) {
	if p.Script == "" {
		return
	}
	sizes := map[string]int{}
	var order []string
	note := func(n string, size int) {
		if _, ok := sizes[n]; !ok {
			order = append(order, n)
		}
		sizes[n] = max(sizes[n], size)
	}
	for _, m := range scriptSet.FindAllStringSubmatchIndex(p.Script, -1) {
		n := p.Script[m[2]:m[3]]
		note(n, scriptArgSize(p.Script, m[1]))
	}
	for _, m := range scriptAssign.FindAllStringSubmatch(p.Script, -1) {
		n := m[1] + m[2]
		note(n, 1)
	}
	have := map[string]bool{}
	for _, c := range p.Controls {
		have[c.Name] = true
	}
	for _, e := range p.Extras {
		have[e.Name] = true
	}
	for _, n := range order {
		if have[n] || regexp.MustCompile(`\buniform\s+\w+\s+`+n+`\b`).MatchString(body) {
			continue
		}
		size := max(sizes[n], swizzleSize(body, n))
		p.Extras = append(p.Extras, Extra{Name: n, Size: min(max(size, 1), 4)})
	}
}

// scriptArgSize is how many numbers the setUniform arguments from at
// give: the count of the rest of its arguments, of an array literal's
// items or an object literal's keys, 1 where the text does not say.
func scriptArgSize(src string, at int) int {
	depth, args, start := 0, 1, at
	first := byte(0)
	items := 0
	for i := at; i < len(src); i++ {
		c := src[i]
		switch {
		case c == '(' || c == '[' || c == '{':
			if depth == 0 && first == 0 && strings.TrimSpace(src[start:i]) == "" {
				first = c
			}
			depth++
			if depth == 1 && c != '(' {
				items = 1
			}
		case c == ')' || c == ']' || c == '}':
			if depth == 0 {
				if first == '[' || first == '{' {
					return min(items, 4)
				}
				return min(args, 4)
			}
			depth--
		case c == ',' && depth == 0:
			args++
		case c == ',' && depth == 1 && first != 0 && first != '(':
			items++
		}
	}
	return 1
}

// swizzleSize is how many components body reads of the uniform n: 2 for
// n.y, 3 for n.z or n.b, 4 for n.w or n.a, 0 where it reads none.
func swizzleSize(body, n string) int {
	size := 0
	for _, m := range regexp.MustCompile(`\b`+n+`\s*\.\s*([xyzwrgba]+)\b`).FindAllStringSubmatch(body, -1) {
		for _, ch := range m[1] {
			size = max(size, strings.IndexRune("xyzw", ch)+1, strings.IndexRune("rgba", ch)+1)
		}
	}
	return size
}

var (
	// ssfInclude is an #include line, of lygia, hg_sdf or the user's own
	// library, which the rack does not carry.
	ssfInclude = regexp.MustCompile(`(?m)^[ \t]*#include[^\n]*`)
	// ssfOneD is a texture read of SSF's one-row textures with a float, as
	// a sampler1D takes it.
	ssfOneD = regexp.MustCompile(`\btexture\s*\(\s*(syn_Spectrum|syn_LevelTrail)\s*,`)
	// ssfPIDefined is a main.glsl's own PI.
	ssfPIDefined = regexp.MustCompile(`(?m)(?:^[ \t]*#define[ \t]+PI\b|\bfloat\s+PI\s*=)`)
)

// ssfBody turns main.glsl's desktop GLSL into GLSL ES 3.00.
func ssfBody(p *Program, body string) string {
	body = versionLine.ReplaceAllString(body, "")
	if ssfInclude.MatchString(body) {
		var libs []string
		for _, m := range ssfInclude.FindAllString(body, -1) {
			libs = append(libs, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(m), "#include")))
		}
		p.Notes = append(p.Notes, "#include "+strings.Join(libs, ", ")+" is not read: the rack carries neither lygia, hg_sdf nor the user's library")
		body = ssfInclude.ReplaceAllStringFunc(body, func(s string) string { return "// " + strings.TrimSpace(s) })
	}
	body = ssfOneD.ReplaceAllString(body, "_rack_tex1d($1,")
	var names, floats []string
	for _, c := range p.Controls {
		names = append(names, c.Name)
		if c.Type == "float" {
			floats = append(floats, c.Name)
		}
	}
	for _, e := range p.Extras {
		names = append(names, e.Name)
		if e.Size == 1 {
			floats = append(floats, e.Name)
		}
	}
	floats = append(floats, ssfFloatNames()...)
	body = glsl1Casts(body, floats)
	body = ssfCasts(body, glslTypesOf(body, ssfLibrary, slices.Concat(names, floats, ssfVectorNames)))
	body = glsl1Names(body, names)
	body = glsl1GlobalsIn(body, renderMainOpen)
	for _, r := range isfRewrites {
		body = r.from.ReplaceAllString(body, r.to)
	}
	return ssfRedefines(body)
}

// ssfVectorNames are the vectors SSF gives every scene.
var ssfVectorNames = []string{"RENDERSIZE", "_xy", "_uv", "_uvc", "_mouse", "_click", "_muv", "_muvc"}

// ssfDefine is a #define line and its name and substitution.
var ssfDefine = regexp.MustCompile(`(?m)^[ \t]*#define[ \t]+([A-Za-z_]\w*)\b([^\n]*)$`)

// ssfRedefines lets main.glsl define again a name SSF gives, as desktop
// GLSL lets it where the substitution is the same: the line goes where
// it is the name itself, and the rack's is undefined before it otherwise,
// its line number kept (#line).
func ssfRedefines(body string) string {
	ours := map[string]bool{"PI": true}
	for _, m := range ssfDefine.FindAllStringSubmatch(ssfMacros(false), -1) {
		ours[m[1]] = true
	}
	var b strings.Builder
	last := 0
	for _, m := range ssfDefine.FindAllStringSubmatchIndex(body, -1) {
		name, subst := body[m[2]:m[3]], strings.TrimSpace(body[m[4]:m[5]])
		if !ours[name] || name == "PI" {
			continue
		}
		b.WriteString(body[last:m[0]])
		if subst != name {
			line := strings.Count(body[:m[0]], "\n") + 1
			fmt.Fprintf(&b, "#undef %s\n#line %d %d\n%s", name, line, sourceBody, body[m[0]:m[1]])
		}
		last = m[1]
	}
	b.WriteString(body[last:])
	return b.String()
}

// ssfFloatNames are the float names SSF gives every scene, for the casts
// GLSL ES 3.00 wants written.
func ssfFloatNames() []string {
	names := []string{"TIME", "FRAMECOUNT", "PI", "syn_MediaType"}
	for _, u := range Uniforms {
		if u.Type == "float" && strings.HasPrefix(u.Synesthesia, "syn_") && !strings.ContainsAny(u.Synesthesia, ", ") {
			names = append(names, u.Synesthesia)
		}
	}
	for _, s := range []string{"", "2", "4", "8"} {
		names = append(names, "syn_BPMSin"+s, "syn_BPMTri"+s)
	}
	sort.Strings(names)
	return names
}

// ssfMacros are SSF's built in names in the rack's uniforms
// (https://app.synesthesia.live/docs/ssf/standard_uniforms.html and
// audio_uniforms.html).
func ssfMacros(withPI bool) string {
	var b strings.Builder
	b.WriteString(`#define TIME rackTime
#define FRAMECOUNT float(rackFrame)
#define RENDERSIZE rackResolution
#define PASSINDEX rackPassIndex
#define _xy gl_FragCoord.xy
#define _uv (gl_FragCoord.xy / rackResolution)
#define _uvc ((gl_FragCoord.xy - 0.5 * rackResolution) / rackResolution.y)
#define _mouse vec4(rackMouse.xy, rackMouse.z > 0.0 ? rackMouse.zw : -abs(rackMouse.zw))
#define _click vec3(rackMouse.z > 0.0 ? 1.0 : 0.0, 0.0, 0.0)
#define _muv (rackMouse.xy / rackResolution)
#define _muvc ((rackMouse.xy - 0.5 * rackResolution) / rackResolution.y)
#define syn_FinalPass rackLastFrame
#define syn_Spectrum soundSpectrum
#define syn_LevelTrail soundLevelTrail
#define syn_MediaType 0.0
#define syn_BPMSin beatSin.x
#define syn_BPMSin2 beatSin.y
#define syn_BPMSin4 beatSin.z
#define syn_BPMSin8 beatSin.w
#define syn_BPMTri beatTri.x
#define syn_BPMTri2 beatTri.y
#define syn_BPMTri4 beatTri.z
#define syn_BPMTri8 beatTri.w
#define syn_UserImage syn_Media
#define _loadUserImage _loadMedia
#define _loadUserImageAsMask _loadMediaAsMask
#define _textureUserImage _textureMedia
`)
	if withPI {
		b.WriteString("#define PI 3.14159265359\n")
	}
	for _, u := range Uniforms {
		if u.Type == "float" && strings.HasPrefix(u.Synesthesia, "syn_") && !strings.ContainsAny(u.Synesthesia, ", ") {
			fmt.Fprintf(&b, "#define %s %s\n", u.Synesthesia, u.Name)
		}
	}
	return b.String()
}

// ssfWrapper calls renderMain for each pixel.
const ssfWrapper = "void main() {\n\trackFragColor = renderMain();\n}\n"

// ssfFinish gives each pass its text and samplers: the prelude, SSF's
// names and functions, the extras, main.glsl and the wrapper.
func ssfFinish(p *Program, name, body string, bindings []Binding) {
	var samplers []string
	for _, b := range bindings {
		samplers = append(samplers, b.Uniform)
	}
	for _, b := range p.Buffers {
		samplers = append(samplers, b.Name)
		bindings = append(bindings, Binding{Uniform: b.Name, Texture: TextureBuffer, Buffer: b.Name, Channel: -1})
	}
	pre := prelude(FormatSSF, p.Controls, samplers) + ssfMacros(!ssfPIDefined.MatchString(body))
	for _, e := range p.Extras {
		pre += "uniform " + extraType(e.Size) + " " + UniformName(e.Name) + ";\n"
	}
	for i := range p.Passes {
		ps := &p.Passes[i]
		ps.Sources = map[int]string{sourcePrelude: "prelude", sourceLibrary: "the SSF functions", sourceBody: name, sourceWrapper: "renderMain's caller"}
		ps.Fragment = assemble(pre, linePart{sourceLibrary, ssfLibrary}, linePart{sourceBody, body}, linePart{sourceWrapper, ssfWrapper})
		ps.Bindings = bindings
	}
}

// extraType is the GLSL type of an extra of size floats.
func extraType(size int) string {
	if size <= 1 {
		return "float"
	}
	return "vec" + strconv.Itoa(size)
}

// bareDot is a number ending in its point, as "1." is in some scene.json
// files and JSON does not allow.
var bareDot = regexp.MustCompile(`(\d)\.(\s*[,}\]])`)

// ssfJSONFix mends what scene.json files written by hand have and JSON
// does not allow: trailing commas and numbers ending in a point.
func ssfJSONFix(s string) string {
	return bareDot.ReplaceAllString(trailingComma.ReplaceAllString(s, "$1"), "$1.0$2")
}
