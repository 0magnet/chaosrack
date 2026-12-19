package linedraw

import "github.com/0magnet/chaosrack/pkg/scenemask"

// A scene's layer laid on those below it, as render's blend lays it: the
// layer's frame at uAlpha, its mask's lit share where it has one, drawn
// with blend factors that make render's add, screen or over (LayerBlend).

// LayerSamplers are LayerFragment's textures, in the order a host gives
// them units.
var LayerSamplers = []string{"uLayer", "uMaskImage"}

// LayerUniformNames are LayerFragment's other uniforms.
var LayerUniformNames = append([]string{"uAlpha", "uOver", "uMasked"}, scenemask.UniformNames...)

// LayerFragment draws a layer's frame premultiplied by its strength, and
// for over its alpha, the brightest channel, as render keys it.
const LayerFragment = `#version 300 es
precision highp float;
precision highp int;
out vec4 fragColor;
uniform sampler2D uLayer;
uniform float uAlpha;
uniform int uOver;
uniform int uMasked;
in vec2 vUV;
` + scenemask.GLSL + `
void main() {
  vec3 s = texture(uLayer, vUV).rgb;
  float a = uAlpha;
  if (uMasked == 1) {
    a *= maskLit(maskLevel(vec2(vUV.x * uMaskSize.x, (1.0 - vUV.y) * uMaskSize.y)));
  }
  float k = uOver == 1 ? a * max(s.r, max(s.g, s.b)) : 1.0;
  fragColor = vec4(a * s, k);
}`

// LayerBlend is the blend factors that lay LayerFragment's output on what
// is there as render's blend does: add, screen, or over.
func LayerBlend(mode string) (src, dst BlendFactor, over bool) {
	switch mode {
	case "screen":
		return BlendOneMinusDstColor, BlendOne, false
	case "over":
		return BlendOne, BlendOneMinusSrcAlpha, true
	}
	return BlendOne, BlendOne, false
}
