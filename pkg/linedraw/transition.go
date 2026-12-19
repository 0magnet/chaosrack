package linedraw

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/scenemask"
)

// A playing scene's transition (scenekit.Transition) as one GPU pass, as
// pkg/scene's TransitionBlend draws it in a render, from the same
// TransitionUniforms. It is drawn with EffectsQuadVertex over the finished
// frame, after the effects.

// The kinds TransitionFragment draws, as TransitionUniforms.Kind.
const (
	TransitionKindDissolve int32 = iota
	TransitionKindFade
	TransitionKindZoom
	TransitionKindWipe
	TransitionKindMask
	TransitionKindPixelate
	TransitionKindRipple
	TransitionKindGlitch
	TransitionKindSlitscan
)

// TransitionSamplers are TransitionFragment's textures, in the order a
// host gives them units: the picture held from before the switch, the
// frame as drawn, the slit scan's columns and a mask's image.
var TransitionSamplers = []string{"uOld", "uNew", "uScan", "uMaskImage"}

// TransitionUniformNames are TransitionFragment's other uniforms.
var TransitionUniformNames = append([]string{
	"uKind", "uMix", "uColor", "uZoom", "uRes", "uDir", "uEdge", "uSoft",
	"uBlock", "uAmp", "uWave", "uPhase", "uStep",
}, scenemask.UniformNames...)

// TransitionFragment gives up uOld, the picture held from before the
// switch, over uNew, the frame as drawn. Image coordinates run down, so
// GL's y is turned over: p is the pixel with y down, as render counts it.
const TransitionFragment = `#version 300 es
precision highp float;
precision highp int;
out vec4 fragColor;
uniform sampler2D uOld;
uniform sampler2D uNew;
uniform sampler2D uScan;
uniform int uKind;
uniform float uMix;
uniform vec3 uColor;
uniform float uZoom;
uniform vec2 uRes;
uniform vec2 uDir;
uniform float uEdge;
uniform float uSoft;
uniform float uBlock;
uniform float uAmp;
uniform float uWave;
uniform float uPhase;
uniform int uStep;
in vec2 vUV;
` + scenemask.GLSL + `
vec3 fetchAt(sampler2D t, vec2 p) {
  ivec2 q = ivec2(int(clamp(floor(p.x), 0.0, uRes.x - 1.0)), int(clamp(uRes.y - 1.0 - floor(p.y), 0.0, uRes.y - 1.0)));
  return texelFetch(t, q, 0).rgb;
}
vec3 sampleAt(sampler2D t, vec2 p) {
  return texture(t, vec2(p.x / uRes.x, 1.0 - p.y / uRes.y)).rgb;
}
vec3 pixelated(sampler2D t, vec2 base) {
  vec3 sum = vec3(0.0), top = vec3(0.0);
  for (int j = 0; j < 4; j++) {
    for (int i = 0; i < 4; i++) {
      vec3 s = fetchAt(t, base + (vec2(float(i), float(j)) + 0.5) * uBlock * 0.25);
      sum += s;
      top = max(top, s);
    }
  }
  return mix(sum / 16.0, top, 0.7);
}
vec3 glitched(sampler2D t, vec2 q, float split) {
  return vec3(fetchAt(t, q + vec2(split, 0.0)).r, fetchAt(t, q).g, fetchAt(t, q - vec2(split, 0.0)).b);
}
void main(){
  vec3 n = texture(uNew, vUV).rgb;
  vec2 p = vec2(vUV.x * uRes.x, (1.0 - vUV.y) * uRes.y);
  vec3 c;
  if (uKind == 1) {
    vec3 o = texture(uOld, vUV).rgb;
    c = uMix < 0.5 ? mix(o, uColor, uMix*2.0) : mix(uColor, n, uMix*2.0 - 1.0);
  } else if (uKind == 2) {
    vec2 q = (vUV - 0.5) / uZoom + 0.5;
    vec3 o = texture(uOld, q).rgb;
    c = max(n, (1.0 - uMix) * o);
  } else if (uKind == 3) {
    vec3 o = texture(uOld, vUV).rgb;
    vec2 w = (vUV - 0.5) * uRes;
    w.y = -w.y;
    float m = smoothstep(uEdge - uSoft, uEdge + uSoft, dot(w, uDir));
    c = mix(n, o, m);
  } else if (uKind == 4) {
    vec3 o = texture(uOld, vUV).rgb;
    c = mix(n, o, maskLit(maskLevel(p)));
  } else if (uKind == 5) {
    vec2 base = floor((p - uRes * 0.5) / uBlock) * uBlock + uRes * 0.5;
    c = uMix < 0.5 ? pixelated(uOld, base) : pixelated(uNew, base);
  } else if (uKind == 6) {
    vec2 d = p - uRes * 0.5;
    float r = length(d);
    vec2 dir = r > 0.0 ? d / r : vec2(0.0);
    vec2 q = p + dir * uAmp * sin(r / uWave * 6.2831853 - uPhase);
    c = mix(sampleAt(uOld, q), sampleAt(uNew, q), smoothstep(0.25, 0.75, uMix));
  } else if (uKind == 7) {
    int band = int(floor(p.y / uRes.y * 24.0));
    float shift = 0.0;
    if (maskHash3(band, uStep, 1) > 0.55) {
      shift = floor((maskHash3(band, uStep, 2) - 0.5) * 2.0 * uAmp * 0.15 * uRes.x);
    }
    float split = floor(uAmp * 0.012 * uRes.x);
    vec2 q = vec2(p.x - shift, p.y);
    c = uMix > 0.2 + 0.6 * maskHash3(band, 0, 3) ? glitched(uNew, q, split) : glitched(uOld, q, split);
  } else if (uKind == 8) {
    if (uMix < 0.8) {
      c = p.x < uEdge ? fetchAt(uScan, p) : texture(uOld, vUV).rgb;
      c += vec3(0.5) * exp(-abs(p.x - uEdge) / 3.0);
    } else {
      c = mix(fetchAt(uScan, p), n, (uMix - 0.8) / 0.2);
    }
  } else {
    vec3 o = texture(uOld, vUV).rgb;
    c = mix(o, n, uMix);
  }
  fragColor = vec4(c, 1.0);
}`

// TransitionUniforms are a transition's pass on one frame.
type TransitionUniforms struct {
	Kind int32
	// Mix is how far along it is, 0 to 1.
	Mix float32
	// Color is what a fade goes through, 0 to 1 a channel.
	Color [3]float32
	// Zoom is how much a zoom has grown the old picture by now.
	Zoom float32
	// Dir is the way a wipe's edge travels, in image coordinates (y down),
	// and Edge where it is along Dir from the center, in pixels, with Soft
	// pixels of blur either side. A slit scan's slit is Edge pixels from
	// the left.
	Dir        [2]float32
	Edge, Soft float32
	// Block is a pixelate's block, in pixels.
	Block float32
	// Amp is a ripple's reach in pixels, or a glitch's strength 0 to 1,
	// Wave the ripple's wavelength in pixels and Phase its phase in
	// radians. Step is the glitch's pattern, a new one each step.
	Amp, Wave, Phase float32
	Step             int32
	// Mask and MaskThreshold are a mask transition's mask and where it
	// cuts now.
	Mask          scenemask.Uniforms
	MaskThreshold float32
}

// TransitionWipeSoft is how soft a wipe's edge is, as a share of the
// frame's longer side.
const TransitionWipeSoft = 0.04

// TransitionSlitEnd is how far along a slit scan its slit reaches the
// right edge; it dissolves into the live picture after.
const TransitionSlitEnd = 0.8

// TransitionUniformsOf is the pass for kind at progress, 0 to 1, on a w by
// h frame: through color (0 to 255 a channel) for a fade, at angle radians
// for a wipe, growing to zoom for a zoom. A mask transition's mask is set
// by its caller.
func TransitionUniformsOf(kind int32, progress float64, w, h int, color [3]byte, angle, zoom float64) TransitionUniforms {
	f := math.Min(math.Max(progress, 0), 1)
	u := TransitionUniforms{Kind: kind, Mix: float32(f), Zoom: 1, Block: 1}
	for i, c := range color {
		u.Color[i] = float32(c) / 255
	}
	long := float64(max(w, h))
	peak := math.Sin(math.Pi * f)
	switch kind {
	case TransitionKindZoom:
		if zoom <= 0 {
			zoom = 1
		}
		u.Zoom = float32(math.Pow(zoom, f))
	case TransitionKindWipe:
		dx, dy := math.Cos(angle), math.Sin(angle)
		half := (float64(w)*math.Abs(dx) + float64(h)*math.Abs(dy)) / 2
		soft := TransitionWipeSoft * long
		u.Dir = [2]float32{float32(dx), float32(dy)}
		u.Soft = float32(soft)
		// From wholly before the frame to wholly past it, soft edge and all.
		u.Edge = float32(-half - soft + f*(2*half+2*soft))
	case TransitionKindPixelate:
		u.Block = float32(1 + (long/20-1)*(1-math.Abs(2*f-1)))
	case TransitionKindRipple:
		u.Amp = float32(0.03 * long * peak)
		u.Wave = float32(0.08 * long)
		u.Phase = float32(4 * math.Pi * f)
	case TransitionKindGlitch:
		u.Amp = float32(peak)
		u.Step = int32(math.Floor(f * 14))
	case TransitionKindSlitscan:
		u.Edge = float32(math.Min(f/TransitionSlitEnd, 1) * float64(w))
	}
	return u
}

// TransitionSmoothstep is GLSL's smoothstep, for a CPU drawing the same
// edge.
func TransitionSmoothstep(a, b, x float64) float64 {
	t := math.Min(math.Max((x-a)/(b-a), 0), 1)
	return t * t * (3 - 2*t)
}
