package reveal

import "strconv"

// The passes of Shader.
const (
	PassOpen   = iota // the lines into what is open
	PassGather        // what is open into cells
	PassCells         // the cells of the frame before with those, grown
	PassRelief        // the surface through the lines, in four passes
	PassKeep          // the first picture, to be kept
	PassPaint         // the lines into the paint
	PassShow          // the picture
	PassCount
)

// Shader is the fragment shader of a pass, as Raster does it. It is drawn with a triangle
// over the viewport whose vUV is 0 to 1.
func Shader(pass int) string {
	return "#version 300 es\n#define PASS " + strconv.Itoa(pass) + "\n" + shaderBody
}

const shaderBody = `
precision highp float;
precision highp int;
precision highp sampler2DArray;
uniform sampler2D uNow, uOpen, uCells, uFirst, uSecond, uPaint;
uniform sampler2DArray uKept;
uniform vec4 uFirstMap, uSecondMap; // where in a picture a pixel of the frame is: p * xy + zw
uniform ivec2 uCount;               // the cells
uniform ivec2 uParts;               // how many pictures there are, across and up
uniform int uCell;                  // a cell's pixels across
uniform bool uClear, uCoarse, uFull, uNegative;
uniform float uFade, uRise, uCut, uGate, uDry, uHold, uBend;
uniform int uWidth, uGrow, uStage, uReach;
uniform ivec2 uRing;  // the newest of the kept, and how many there are
uniform vec3 uAges;   // since the newest, from one to the next, and how they go over
uniform float uHigh;  // of the frame, in pixels
in vec2 vUV;
out vec4 color;

vec3 first(vec2 p) { return texture(uFirst, p * uFirstMap.xy + uFirstMap.zw).rgb; }

#if PASS == 0
float gated(float light, vec2 p) {
	if (uGate < 0.0) return light;
	return light * smoothstep(uGate - 0.04, uGate + 0.04, dot(first(p), vec3(0.299, 0.587, 0.114)));
}
void main() {
	ivec2 p = ivec2(gl_FragCoord.xy);
	vec4 o = uClear ? vec4(0.0) : texelFetch(uOpen, p, 0);
	o.rg = max(o.rg - uFade, 0.0);
	vec3 m = texelFetch(uNow, p, 0).rgb;
	float light = max(m.r, m.g);
	if (light > 0.0) {
		float near = min(m.b / light, 1.0);
		light = gated(light, gl_FragCoord.xy);
		if (light > 0.0) {
			if (near >= uCut) { o.r = max(o.r, light); } else { o.g = max(o.g, light); }
			o.b = near;
		}
	}
	o.a = max(o.r, o.g) > 0.0 ? min(o.a + uRise, 1.0) : 0.0;
	color = o;
}
#endif

#if PASS == 1
void main() {
	ivec2 from = ivec2(gl_FragCoord.xy) * uCell, most = textureSize(uOpen, 0);
	vec3 c = vec3(0.0);
	for (int y = 0; y < uCell; y++) for (int x = 0; x < uCell; x++) {
		ivec2 p = from + ivec2(x, y);
		if (p.x >= most.x || p.y >= most.y) continue;
		vec3 o = texelFetch(uOpen, p, 0).rgb;
		if (max(o.r, o.g) > 0.0) c = max(c, o);
	}
	color = vec4(c, 1.0);
}
#endif

#if PASS == 2
vec3 around(sampler2D of, int by, float less) {
	ivec2 at = ivec2(gl_FragCoord.xy);
	vec3 c = vec3(0.0);
	for (int y = -by; y <= by; y++) for (int x = -by; x <= by; x++) {
		ivec2 p = at + ivec2(x, y);
		if (x * x + y * y > by * by || any(lessThan(p, ivec2(0))) || any(greaterThanEqual(p, uCount))) continue;
		vec3 o = texelFetch(of, p, 0).rgb;
		o.rg = max(o.rg - less, 0.0);
		if (max(o.r, o.g) > 0.0) c = max(c, o);
	}
	return c;
}
void main() {
	vec3 c = uClear ? vec3(0.0) : around(uCells, uGrow, uFade);
	if (uWidth >= 0) c = max(c, around(uNow, uWidth, 0.0));
	if (uFull) c.r = 1.0;
	float a = uClear ? 0.0 : texelFetch(uCells, ivec2(gl_FragCoord.xy), 0).a;
	color = vec4(c, max(c.r, c.g) > 0.0 ? min(a + uRise, 1.0) : 0.0);
}
#endif

#if PASS == 3
vec3 cell(ivec2 p) {
	vec4 c = texelFetch(uCells, p, 0);
	if (uStage > 0) return c.rgb;
	float light = max(c.r, c.g);
	float w = light * exp2(8.0 * (c.b - 1.0));
	return vec3(w * c.b, w, light);
}
// lit is the light a cell k away, or 0 outside of the part from low to before high.
float lit(ivec2 at, ivec2 way, int k, int low, int high) {
	int place = at.x * way.x + at.y * way.y + k;
	return place < low || place >= high ? 0.0 : cell(at + k * way).b;
}
void main() {
	ivec2 at = ivec2(gl_FragCoord.xy), way = uStage % 2 == 0 ? ivec2(1, 0) : ivec2(0, 1);
	int place = at.x * way.x + at.y * way.y, size = uCount.x * way.x + uCount.y * way.y;
	int parts = uParts.x * way.x + uParts.y * way.y, part = place * parts / size;
	int low = (part * size + parts - 1) / parts, high = ((part + 1) * size + parts - 1) / parts;
	vec3 sum = vec3(0.0, 0.0, cell(at).b);
	for (int k = max(-uReach, low - place); k <= min(uReach, high - 1 - place); k++) {
		float d = 2.0 * float(k) / float(uReach);
		sum.rg += exp(-0.5 * d * d) * cell(at + k * way).rg;
	}
	if (uStage < 2) { // the lines that it is between, if they are near enough
		int gap = 2 * uReach;
		float behind[33], most = 0.0;
		for (int k = 0; k <= gap; k++) { most = max(most, lit(at, way, -k, low, high)); behind[k] = most; }
		most = 0.0;
		for (int k = 0; k <= gap; k++) {
			most = max(most, lit(at, way, k, low, high));
			sum.b = max(sum.b, min(most, behind[gap - k]));
		}
	}
	color = vec4(sum, 1.0);
}
#endif

#if PASS == 4
void main() { color = vec4(texture(uFirst, vUV).rgb, 1.0); }
#endif

#if PASS >= 5
vec4 opened(vec2 at) {
	vec4 o = texelFetch(uOpen, ivec2(at), 0);
	if (!uCoarse) return o;
	vec2 p = max(at / float(uCell) - 0.5, 0.0);
	ivec2 a = min(ivec2(p), uCount - 1), b = min(a + 1, uCount - 1);
	vec4 lt = texelFetch(uCells, a, 0), rt = texelFetch(uCells, ivec2(b.x, a.y), 0);
	vec4 lb = texelFetch(uCells, ivec2(a.x, b.y), 0), rb = texelFetch(uCells, b, 0);
	p -= vec2(a);
	vec4 c = mix(mix(lt, rt, p.x), mix(lb, rb, p.x), p.y);
	if (max(c.r, c.g) > max(o.r, o.g)) o.b = max(max(lt.b, rt.b), max(lb.b, rb.b));
	return vec4(max(o.rg, c.rg), o.b, max(o.a, c.a));
}
#endif

#if PASS == 5
void main() {
	vec4 o = opened(gl_FragCoord.xy), p = uClear ? vec4(0.0) : texelFetch(uPaint, ivec2(gl_FragCoord.xy), 0);
	float light = max(o.r, o.g);
	if (light > 0.0) p.rgb = mix(p.rgb, first(gl_FragCoord.xy), p.a == 0.0 ? 1.0 : light);
	color = vec4(p.rgb, max(p.a - uDry, light));
}
#endif

#if PASS == 6
uniform int uEffect;
vec3 keptAt(int k, vec2 at) {
	k = min(k, uRing.y - 1);
	if (k < 0) return first(at);
	int layers = textureSize(uKept, 0).z;
	return texture(uKept, vec3(at * uFirstMap.xy + uFirstMap.zw, float((uRing.x - k + layers) % layers))).rgb;
}
vec3 older(float age, vec2 at) {
	if (uAges.y <= 0.0) return first(at);
	int k = -1;
	float part = age / max(uAges.x, 1e-6);
	if (age >= uAges.x) {
		part = (age - uAges.x) / uAges.y;
		k = int(part);
		part -= float(k);
	}
	part = clamp((part - 0.5) / max(uAges.z, 0.02) + 0.5, 0.0, 1.0);
	return mix(keptAt(k, at), keptAt(k + 1, at), part);
}
// The relief is in uCells here, and not what is open.
float nearAt(vec2 at) {
	vec2 p = clamp(at, vec2(0.0), vec2(uCount - 1));
	ivec2 a = min(ivec2(p), max(uCount - 2, 0)), b = min(a + 1, uCount - 1);
	p -= vec2(a);
	vec2 c = mix(mix(texelFetch(uCells, a, 0).rg, texelFetch(uCells, ivec2(b.x, a.y), 0).rg, p.x),
		mix(texelFetch(uCells, ivec2(a.x, b.y), 0).rg, texelFetch(uCells, b, 0).rg, p.x), p.y);
	return c.y < 1e-6 ? 0.0 : c.x / c.y;
}
vec2 bent(vec2 at) {
	vec2 p = at / float(uCell) - 0.5;
	vec2 slope = vec2(nearAt(p + vec2(2.0, 0.0)) - nearAt(p - vec2(2.0, 0.0)), nearAt(p + vec2(0.0, 2.0)) - nearAt(p - vec2(0.0, 2.0)));
	slope *= 0.25 * 0.8 * float(uCount.y);
	return slope * uBend * 0.5 * uHigh / sqrt(1.0 + dot(slope, slope));
}
void main() {
	vec2 at = gl_FragCoord.xy;
	if (uEffect == 0) { color = vec4(first(at), 1.0); return; }
	if (uEffect == 7) {
		vec4 p = texelFetch(uPaint, ivec2(at), 0);
		float part = min(p.a / (1.0 - uHold), 1.0);
		color = vec4(p.rgb * part, part);
		return;
	}
	vec3 front, back;
	float f, b;
	if (uEffect == 6) {
		f = texelFetch(uCells, min(ivec2(at) / uCell, uCount - 1), 0).b;
		b = 0.0;
		if (f <= 0.0) { color = vec4(0.0); return; }
		vec2 uv = clamp((at + bent(at)) * uFirstMap.xy + uFirstMap.zw, 0.0, 1.0);
		front = back = texture(uFirst, uv).rgb;
	} else {
		vec4 o = opened(at);
		if (uEffect == 1) {
			color = vec4(mix(first(at), texture(uSecond, at * uSecondMap.xy + uSecondMap.zw).rgb, o.a), 1.0);
			return;
		}
		f = o.r;
		b = o.g * (1.0 - f);
		if (f + b <= 0.0) { color = vec4(0.0); return; }
		front = uEffect == 3 ? older((1.0 - o.b) * uAges.y * float(textureSize(uKept, 0).z - 1), at) : first(at);
		back = uEffect == 2 ? texture(uSecond, at * uSecondMap.xy + uSecondMap.zw).rgb : front;
	}
	if (uNegative) back = 1.0 - back;
	color = vec4(front * f + back * b, f + b);
}
#endif
`
