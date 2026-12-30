package linedraw

// The passes over a whole frame of the model that follow its lines: the
// CPU scene's afterglow, backdrop, tint, water and tube, as shaders. The Gio
// window (gio/scenegl) and the canvas-only rack (pkg/canvasrack) draw with
// these, so the two look the same.

// FrameVertex is the vertex shader of the passes over the whole frame: one
// triangle covering it, from gl_VertexID alone.
const FrameVertex = `#version 300 es
void main() {
	vec2 p = vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2));
	gl_Position = vec4(p * 2.0 - 1.0, 0.0, 1.0);
}
`

// FrameComposeFragment is the CPU scene's afterglow
// (rackhost.scene.afterglow): the last frame faded by uKeep added over the
// background, and with Persist kept where this one shows only the
// background.
const FrameComposeFragment = `#version 300 es
precision highp float;
uniform sampler2D uLines;
uniform sampler2D uOld;
uniform vec3 uBack;
uniform float uKeep;
uniform int uPersist;
uniform int uOldOK;
uniform int uAdd;
out vec4 fragColor;
bool isBack(vec3 c) { return all(lessThan(abs(c - uBack), vec3(0.5 / 255.0))); }
// down is c in whole bytes, rounded down as the CPU scene stores a fading
// pixel: a texture would round it up and leave a glow that never fades.
vec3 down(vec3 c) { return floor(c * 255.0 + 1e-3) / 255.0; }
void main() {
	ivec2 p = ivec2(gl_FragCoord.xy);
	vec4 l = texelFetch(uLines, p, 0);
	vec3 m = uBack;
	if (l.a > 0.0) {
		m = uAdd == 1 ? min(uBack + l.rgb, 1.0) : l.rgb;
	}
	if (uOldOK == 1) {
		vec3 old = texelFetch(uOld, p, 0).rgb;
		if (uKeep > 0.0) {
			m = clamp(m + down(uKeep * (old - uBack)), 0.0, 1.0);
		}
		if (uPersist == 1 && isBack(m)) {
			m = old;
		}
	}
	fragColor = vec4(m, 1.0);
}
`

// FrameFrontFragment is a finished picture with its background left out, for what is
// in front of the panel and of the water. uLinear decodes it for an sRGB target, and
// uFlip draws row 0 at the target's top rather than its bottom.
const FrameFrontFragment = `#version 300 es
precision highp float;
uniform sampler2D uPic;
uniform vec3 uBack;
uniform vec3 uSize;
uniform vec3 uOrigin;
uniform int uLinear;
uniform int uFlip;
out vec4 fragColor;
vec3 linear(vec3 c) {
	return mix(c / 12.92, pow((c + 0.055) / 1.055, vec3(2.4)), step(0.04045, c));
}
void main() {
	ivec2 p = ivec2(gl_FragCoord.xy - uOrigin.xy);
	if (uFlip == 1) { p.y = int(uSize.y) - 1 - p.y; }
	vec3 c = texelFetch(uPic, p, 0).rgb;
	if (all(lessThan(abs(c - uBack), vec3(0.5 / 255.0)))) { discard; }
	fragColor = vec4(uLinear == 1 ? linear(c) : c, 1.0);
}
`

// FrameDisplayFragment is the CPU scene's backdrop and tint (rackhost's
// withBackdrop and toPixels), its water (rackhost's refract, as the page's water_js.go bends its frame:
// the height packed in R and G, sampled smoothly) and its tube
// (rackhost.crtState.crt).
const FrameDisplayFragment = `#version 300 es
precision highp float;
uniform sampler2D uM;
uniform sampler2D uBackdrop;
uniform sampler2D uCrtOld;
uniform sampler2D uHeight;
uniform sampler2D uAbove;
uniform sampler2D uFoam;
uniform float uFoamBend;
uniform float uMirror;
uniform float uMirrorScale;
uniform vec2 uAboveAt;
uniform int uBackdropOK;
uniform vec3 uBack;
uniform vec3 uTint;
uniform vec2 uSize;
uniform int uWater;
uniform float uAmount;
uniform float uAspect2;
uniform float uTexel;
uniform int uCrt;
uniform int uCrtOldOK;
uniform vec3 uPhColor;
uniform vec3 uPhKeep;
out vec4 fragColor;
bool isBack(vec3 c) { return all(lessThan(abs(c - uBack), vec3(0.5 / 255.0))); }
// down is c in whole bytes, rounded down as the CPU scene stores a fading
// pixel: a texture would round it up and leave a glow that never fades.
vec3 down(vec3 c) { return floor(c * 255.0 + 1e-3) / 255.0; }
float h(vec2 uv) {
	vec4 t = texture(uHeight, uv);
	return (t.r + t.g / 255.0) * 2.0 - 1.0;
}
vec3 shown(ivec2 q) {
	vec3 c = texelFetch(uM, q, 0).rgb;
	if (uBackdropOK == 1 && isBack(c)) {
		vec3 b = texelFetch(uBackdrop, q, 0).rgb;
		if (!isBack(b)) {
			c = b;
		}
	}
	if (isBack(c)) {
		c += min(uTint, 1.0 - c);
	}
	return c;
}
void main() {
	ivec2 p = ivec2(gl_FragCoord.xy);
	ivec2 q = p;
	vec3 mirrored = vec3(0.0);
	if (uWater == 1) {
		// Central differences: the slope, which is what bends light.
		vec2 uv = gl_FragCoord.xy / uSize;
		float hx = h(uv + vec2(uTexel, 0.0)) - h(uv - vec2(uTexel, 0.0));
		float hy = h(uv + vec2(0.0, uTexel)) - h(uv - vec2(0.0, uTexel));
		vec2 off = vec2(hx / uAspect2, hy) * uAmount;
		if (uFoamBend > 0.0) {
			vec4 bent = texelFetch(uFoam, p, 0);
			off += vec2(bent.r - bent.g, bent.b - bent.a) * uFoamBend;
		}
		q = clamp(ivec2(floor(gl_FragCoord.xy + off * uSize)), ivec2(0), ivec2(uSize) - 1);
		// What is over the water, mirrored in it as the page's water_js.go does.
		vec2 r = 0.5 + (uv - 0.5) / max(uMirrorScale, 1e-3) - 2.0 * off;
		if (uMirror > 0.0 && all(greaterThanEqual(r, vec2(0.0))) && all(lessThan(r, vec2(1.0)))) {
			vec3 a = texelFetch(uAbove, ivec2(r * uSize + uAboveAt), 0).rgb;
			mirrored = isBack(a) ? vec3(0.0) : a * uMirror;
		}
	}
	vec3 c = shown(q);
	if (mirrored != vec3(0.0)) {
		c = min(c + mirrored, 1.0);
	}
	if (uCrt == 1) {
		float lum = isBack(c) ? 0.0 : max(c.r, max(c.g, c.b));
		vec2 d = (floor(gl_FragCoord.xy) - uSize * 0.5) / (uSize * 0.5);
		float vignette = 1.0 - 0.35 * min(dot(d, d), 1.0);
		vec3 v = uPhColor * lum * vignette;
		if (uCrtOldOK == 1) {
			v = max(v, down(texelFetch(uCrtOld, p, 0).rgb * uPhKeep));
		}
		c = max(v, uBack * vignette);
	}
	fragColor = vec4(c, 1.0);
}
`
