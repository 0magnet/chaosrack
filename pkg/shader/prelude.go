package shader

import (
	"fmt"
	"strings"
)

// Uniform is one of the uniforms every shader may read, as the manual
// lists it.
type Uniform struct {
	Name string
	Type string
	What string
	// Synesthesia is the SSF audio uniform it stands for, for a later SSF
	// importer (https://app.synesthesia.live/docs/ssf/audio_uniforms.html).
	Synesthesia string
}

// Uniforms are the uniforms the rack sets for every pass, whatever its
// format. A shader declares none of them: Prelude does.
var Uniforms = []Uniform{
	{"rackTime", "float", "seconds since the shader started, times the speed knob", "TIME"},
	{"rackTimeDelta", "float", "seconds since the last frame", ""},
	{"rackFrame", "int", "frames since the shader started", "FRAMECOUNT"},
	{"rackResolution", "vec2", "the pass's size in pixels", "RENDERSIZE"},
	{"rackPassIndex", "int", "which pass this is, from 0", "PASSINDEX"},
	{"rackDate", "vec4", "year, month (0 to 11), day, seconds into the day", ""},
	{"rackMouse", "vec4", "Shadertoy's iMouse: the pointer while pressed, in pixels", ""},
	{"rackSampleRate", "float", "the sound's sample rate", ""},
	{"soundLevel", "float", "loudness of the whole sound against its recent peak, 0 to 1", "syn_Level"},
	{"soundHits", "float", "jumps toward 1 on a sudden rise of the whole sound and falls quickly", "syn_Hits"},
	{"soundPresence", "float", "slow, high while the sound has been strong for a few seconds", "syn_Presence"},
	{"soundTime", "float", "seconds that pass faster the louder the sound, and stop in silence", "syn_Time"},
	{"soundBassLevel", "float", "level of 30 to 160 Hz", "syn_BassLevel"},
	{"soundBassHits", "float", "hits of 30 to 160 Hz: a kick", "syn_BassHits"},
	{"soundBassPresence", "float", "presence of 30 to 160 Hz", "syn_BassPresence"},
	{"soundBassTime", "float", "a clock driven by 30 to 160 Hz", "syn_BassTime"},
	{"soundMidLevel", "float", "level of 160 to 840 Hz", "syn_MidLevel"},
	{"soundMidHits", "float", "hits of 160 to 840 Hz", "syn_MidHits"},
	{"soundMidPresence", "float", "presence of 160 to 840 Hz", "syn_MidPresence"},
	{"soundMidTime", "float", "a clock driven by 160 to 840 Hz", "syn_MidTime"},
	{"soundMidHighLevel", "float", "level of 840 Hz to 4.4 kHz", "syn_MidHighLevel"},
	{"soundMidHighHits", "float", "hits of 840 Hz to 4.4 kHz: a snare, a voice", "syn_MidHighHits"},
	{"soundMidHighPresence", "float", "presence of 840 Hz to 4.4 kHz", "syn_MidHighPresence"},
	{"soundMidHighTime", "float", "a clock driven by 840 Hz to 4.4 kHz", "syn_MidHighTime"},
	{"soundHighLevel", "float", "level above 4.4 kHz", "syn_HighLevel"},
	{"soundHighHits", "float", "hits above 4.4 kHz: a hat", "syn_HighHits"},
	{"soundHighPresence", "float", "presence above 4.4 kHz", "syn_HighPresence"},
	{"soundHighTime", "float", "a clock driven above 4.4 kHz", "syn_HighTime"},
	{"beatTime", "float", "beats counted, with the fraction: 1 more each beat", "syn_BeatTime"},
	{"beatPhase", "float", "how far into the beat, 0 up to 1", "fract(syn_BeatTime)"},
	{"beatBar", "float", "how far into a bar of four beats, 0 up to 1", "fract(syn_BeatTime / 4.0)"},
	{"beatTwitch", "float", "beats counted, easing from one whole beat to the next just after each beat", "syn_BPMTwitcher"},
	{"beatSin", "vec4", "0 to 1 sines over 1, 2, 4 and 8 beats, 1 on the beat", "syn_BPMSin, syn_BPMSin2, syn_BPMSin4, syn_BPMSin8"},
	{"beatTri", "vec4", "0 to 1 triangles over 1, 2, 4 and 8 beats, 1 on the beat", "syn_BPMTri, syn_BPMTri2, syn_BPMTri4, syn_BPMTri8"},
	{"beatBPM", "float", "the tempo, 0 until one is found", "syn_BPM"},
	{"beatConfidence", "float", "how sure the tempo is, 0 to 1", "syn_BPMConfidence"},
	{"beatOn", "float", "1 on a beat, falling quickly to 0", "syn_OnBeat"},
	{"beatToggle", "float", "0 and 1 in turn on each beat, eased", "syn_ToggleOnBeat"},
	{"beatRandom", "float", "a new random 0 to 1 on each beat, eased", "syn_RandomOnBeat"},
	{"soundCurvedTime", "float", "like soundTime, much faster as the sound grows louder", "syn_CurvedTime"},
	{"soundFade", "float", "rises over seconds while there is sound and falls in silence", "syn_FadeInOut"},
	{"soundIntensity", "float", "builds toward 1 while the sound stays loud and busy, slowly", "syn_Intensity"},
	{"soundTexture", "sampler2D", "512 by 2: the spectrum in row 0 (y 0.25), the waveform in row 1 (y 0.75), in red, as Shadertoy's audio", ""},
	{"soundSpectrum", "sampler2D", "512 by 1: red the raw spectrum, green juiced (log frequency, smoothed, highs lifted), blue smooth, alpha the waveform", "syn_Spectrum"},
	{"soundLevelTrail", "sampler2D", "256 by 1, the last 256 frames, newest at x 0: red the level, green bass, blue mid, alpha high", "syn_LevelTrail"},
	{"soundHistory", "sampler2D", "256 by 128: the juiced spectrum over the last 128 frames, newest at the top (y 1)", ""},
	{"rackLastFrame", "sampler2D", "the last frame this shader drew, for feedback", "syn_FinalPass"},
	{"rackCamera", "sampler2D", "the camera while CAM is on (docs/camera.md), row 0 its bottom; black while it is off", "syn_Media"},
	{"rackCameraOn", "float", "1 while CAM shows the camera, 0 while it is off", "syn_MediaType"},
}

// soundBands are the four bands the sound uniforms are named for, in order.
var soundBands = []string{"Bass", "Mid", "MidHigh", "High"}

// Source string numbers, as #line names them, so a compiler's error says
// which text it is in.
const (
	sourcePrelude = 0
	sourceCommon  = 1
	sourceBody    = 2
	sourceVertex  = 3
	sourceWrapper = 9
)

// outName is the fragment output for each format: native shaders write
// fragColor, and the others' fragColor is a name the rack chooses so it
// cannot meet one of theirs.
func outName(f Format) string {
	if f == FormatNative {
		return "fragColor"
	}
	return "rackFragColor"
}

// prelude is what goes before a pass's own text: the version, the
// precisions, the rack's uniforms, the format's names for them, and the
// controls and samplers this program declares.
func prelude(f Format, controls []Control, samplers []string) string {
	var b strings.Builder
	b.WriteString("#version 300 es\nprecision highp float;\nprecision highp int;\nprecision highp sampler2D;\n")
	for _, u := range Uniforms {
		fmt.Fprintf(&b, "uniform %s %s;\n", u.Type, u.Name)
	}
	fmt.Fprintf(&b, "out vec4 %s;\n", outName(f))
	switch f {
	case FormatISF:
		b.WriteString(isfMacros)
	case FormatShadertoy:
		b.WriteString(shadertoyMacros)
	}
	for _, c := range controls {
		b.WriteString(controlUniform(c))
		b.WriteByte('\n')
	}
	for _, s := range samplers {
		fmt.Fprintf(&b, "uniform sampler2D %s;\n", s)
		if f == FormatISF {
			// What ISF hosts give each image (VDMX's _NAME_imgRect and _imgSize).
			fmt.Fprintf(&b, "#define _%s_imgSize vec2(textureSize(%s, 0))\n#define _%s_imgRect vec4(0.0, 0.0, _%s_imgSize)\n", s, s, s, s)
		}
	}
	return b.String()
}

// isfMacros are ISF's built in names, in the rack's uniforms.
const isfMacros = `#define TIME rackTime
#define TIMEDELTA rackTimeDelta
#define RENDERSIZE rackResolution
#define FRAMEINDEX rackFrame
#define PASSINDEX rackPassIndex
#define DATE rackDate
#define isf_FragNormCoord (gl_FragCoord.xy / rackResolution)
#define vv_FragNormCoord isf_FragNormCoord
#define IMG_SIZE(i) vec2(textureSize(i, 0))
#define IMG_NORM_PIXEL(i, c) texture(i, c)
#define IMG_PIXEL(i, c) texture(i, (c) / IMG_SIZE(i))
#define IMG_THIS_NORM_PIXEL(i) texture(i, isf_FragNormCoord)
#define IMG_THIS_PIXEL(i) texture(i, isf_FragNormCoord)
`

// shadertoyMacros are Shadertoy's uniforms, in the rack's.
const shadertoyMacros = `#define iTime rackTime
#define iGlobalTime rackTime
#define iTimeDelta rackTimeDelta
#define iFrame rackFrame
#define iFrameRate (1.0 / max(rackTimeDelta, 0.001))
#define iResolution vec3(rackResolution, 1.0)
#define iMouse rackMouse
#define iDate rackDate
#define iSampleRate rackSampleRate
#define iChannelTime float[4](rackTime, rackTime, rackTime, rackTime)
uniform vec3 iChannelResolution[4];
`

// assemble is a pass's whole text: the prelude, then each part after a
// #line that numbers its lines from 1 in its own source string, so a
// compiler's error names the line in the file.
func assemble(pre string, parts ...linePart) string {
	var b strings.Builder
	b.WriteString(pre)
	for _, p := range parts {
		fmt.Fprintf(&b, "#line 1 %d\n", p.source)
		b.WriteString(p.text)
		if !strings.HasSuffix(p.text, "\n") {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// linePart is a text and the source string number its lines are counted in.
type linePart struct {
	source int
	text   string
}
