package linedraw

// A playing scene's transition (scenekit.Transition) as one GPU pass, as
// pkg/scene's TransitionBlend draws it in a render. It is drawn with
// EffectsQuadVertex over the finished frame, after the effects.

// TransitionFragment gives up uOld, the picture held from before the
// switch, over uNew, the frame as drawn, by uMix: 0 all old, 1 all new.
const TransitionFragment = `#version 300 es
precision highp float;
out vec4 fragColor;
uniform sampler2D uOld;
uniform sampler2D uNew;
uniform float uMix;
in vec2 vUV;
void main(){
  vec3 o = texture(uOld, vUV).rgb;
  vec3 n = texture(uNew, vUV).rgb;
  fragColor = vec4(mix(o, n, clamp(uMix, 0.0, 1.0)), 1.0);
}`
