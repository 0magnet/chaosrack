package linedraw

import "math"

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
)

// TransitionFragment gives up uOld, the picture held from before the
// switch, over uNew, the frame as drawn. Image coordinates run down, so
// GL's y is turned over for the wipe.
const TransitionFragment = `#version 300 es
precision highp float;
out vec4 fragColor;
uniform sampler2D uOld;
uniform sampler2D uNew;
uniform int uKind;
uniform float uMix;
uniform vec3 uColor;
uniform float uZoom;
uniform vec2 uRes;
uniform vec2 uDir;
uniform float uEdge;
uniform float uSoft;
in vec2 vUV;
void main(){
  vec3 n = texture(uNew, vUV).rgb;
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
    vec2 p = (vUV - 0.5) * uRes;
    p.y = -p.y;
    float m = smoothstep(uEdge - uSoft, uEdge + uSoft, dot(p, uDir));
    c = mix(n, o, m);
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
	// pixels of blur either side.
	Dir        [2]float32
	Edge, Soft float32
}

// TransitionWipeSoft is how soft a wipe's edge is, as a share of the
// frame's longer side.
const TransitionWipeSoft = 0.04

// TransitionUniformsOf is the pass for kind at progress, 0 to 1, on a w by
// h frame: through color (0 to 255 a channel) for a fade, at angle radians
// for a wipe, growing to zoom for a zoom.
func TransitionUniformsOf(kind int32, progress float64, w, h int, color [3]byte, angle, zoom float64) TransitionUniforms {
	f := math.Min(math.Max(progress, 0), 1)
	u := TransitionUniforms{Kind: kind, Mix: float32(f), Zoom: 1}
	for i, c := range color {
		u.Color[i] = float32(c) / 255
	}
	switch kind {
	case TransitionKindZoom:
		if zoom <= 0 {
			zoom = 1
		}
		u.Zoom = float32(math.Pow(zoom, f))
	case TransitionKindWipe:
		dx, dy := math.Cos(angle), math.Sin(angle)
		half := (float64(w)*math.Abs(dx) + float64(h)*math.Abs(dy)) / 2
		soft := TransitionWipeSoft * float64(max(w, h))
		u.Dir = [2]float32{float32(dx), float32(dy)}
		u.Soft = float32(soft)
		// From wholly before the frame to wholly past it, soft edge and all.
		u.Edge = float32(-half - soft + f*(2*half+2*soft))
	}
	return u
}

// TransitionSmoothstep is GLSL's smoothstep, for a CPU drawing the same
// edge.
func TransitionSmoothstep(a, b, x float64) float64 {
	t := math.Min(math.Max((x-a)/(b-a), 0), 1)
	return t * t * (3 - 2*t)
}
