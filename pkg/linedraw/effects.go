package linedraw

import "math"

// A playing scene's frame effects (scenekit.Effects) as GPU passes, in
// the order pkg/scene draws them in a render: feedback and mirror in one
// composite pass, then bloom. Each pass is a full-screen quad drawn with
// EffectsQuadVertex and one of the fragment shaders below.

// EffectsGlowScale is how much smaller than the frame the bloom is worked
// at, as pkg/scene's bloomScale.
const EffectsGlowScale = 4

// EffectsBlurRounds is how many times the bloom is blurred each way.
const EffectsBlurRounds = 3

// EffectsQuadVertex draws a full-screen quad from aPos, -1 to 1.
const EffectsQuadVertex = `#version 300 es
in vec2 aPos; out vec2 vUV;
void main(){ vUV = aPos*0.5 + 0.5; gl_Position = vec4(aPos,0.0,1.0); }`

// EffectsCompositeFragment folds the frame and lays the warped last frame
// under it by lighten. GL's y runs up, so the top half is above 0.5 and a
// turn the render makes clockwise is a turn by +uTurn here.
const EffectsCompositeFragment = `#version 300 es
precision highp float;
out vec4 fragColor;
uniform sampler2D uScene;
uniform sampler2D uLast;
uniform vec2 uRes;
uniform float uKeep;
uniform float uZoom;
uniform float uTurn;
uniform vec2 uFold;
in vec2 vUV;
void main(){
  vec2 uv = vUV;
  if (uFold.x > 0.5 && uv.x > 0.5) uv.x = 1.0 - uv.x;
  if (uFold.y > 0.5 && uv.y < 0.5) uv.y = 1.0 - uv.y;
  vec3 c = texture(uScene, uv).rgb;
  if (uKeep > 0.0) {
    vec2 p = (uv - 0.5) * uRes;
    float cs = cos(uTurn) / uZoom, sn = sin(uTurn) / uZoom;
    vec2 q = vec2(cs*p.x - sn*p.y, sn*p.x + cs*p.y) / uRes + 0.5;
    if (q.x >= 0.0 && q.y >= 0.0 && q.x <= 1.0 && q.y <= 1.0) {
      c = max(c, uKeep * texture(uLast, q).rgb);
    }
  }
  fragColor = vec4(c, 1.0);
}`

// EffectsBrightFragment is the frame's bright part, four bilinear taps to
// a glow pixel, so each stands for a 4 by 4 block, as pkg/scene's bloom
// averages.
const EffectsBrightFragment = `#version 300 es
precision highp float;
out vec4 fragColor;
uniform sampler2D uFrame;
uniform vec2 uTexel;
in vec2 vUV;
vec3 bright(vec2 at){
  vec3 c = texture(uFrame, at).rgb;
  float l = dot(c, vec3(0.2126, 0.7152, 0.0722));
  return max(l - 0.45, 0.0) / 0.55 * c;
}
void main(){
  vec3 s = bright(vUV + uTexel*vec2(-1.0,-1.0)) + bright(vUV + uTexel*vec2(1.0,-1.0))
         + bright(vUV + uTexel*vec2(-1.0, 1.0)) + bright(vUV + uTexel*vec2(1.0, 1.0));
  fragColor = vec4(s * 0.25, 1.0);
}`

// EffectsBlurFragment is a box blur three glow pixels either side along
// uStep.
const EffectsBlurFragment = `#version 300 es
precision highp float;
out vec4 fragColor;
uniform sampler2D uGlow;
uniform vec2 uStep;
in vec2 vUV;
void main(){
  vec3 s = vec3(0.0);
  for (int i = -3; i <= 3; i++) { s += texture(uGlow, vUV + float(i)*uStep).rgb; }
  fragColor = vec4(s / 7.0, 1.0);
}`

// EffectsAddFragment is the glow, to be added over the frame.
const EffectsAddFragment = `#version 300 es
precision highp float;
out vec4 fragColor;
uniform sampler2D uGlow;
uniform float uStrength;
in vec2 vUV;
void main(){ fragColor = vec4(uStrength * texture(uGlow, vUV).rgb, 1.0); }`

// EffectsComposite is the composite pass's uniforms.
type EffectsComposite struct {
	Keep, Zoom, Turn float32
	Fold             [2]float32
}

// EffectsCompositeOf is the composite pass for feedback kept under the
// frame, the last frame grown by zoom and turned by turn radians, and the
// folds across X and Y. kept says whether there is a last frame to keep.
func EffectsCompositeOf(feedback, zoom, turn float64, foldX, foldY, kept bool) EffectsComposite {
	c := EffectsComposite{Zoom: 1, Turn: float32(turn)}
	if feedback > 0 && kept {
		c.Keep = float32(math.Min(feedback, 1))
	}
	if zoom > 0 {
		c.Zoom = float32(zoom)
	}
	if foldX {
		c.Fold[0] = 1
	}
	if foldY {
		c.Fold[1] = 1
	}
	return c
}

// EffectsGlowSize is the bloom's size for a w by h frame.
func EffectsGlowSize(w, h int) (int, int) {
	return max((w+EffectsGlowScale-1)/EffectsGlowScale, 1), max((h+EffectsGlowScale-1)/EffectsGlowScale, 1)
}
