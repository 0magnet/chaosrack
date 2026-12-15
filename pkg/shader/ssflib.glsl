// The functions SSF gives every scene, written for the rack from their
// descriptions at https://app.synesthesia.live/docs/ssf/functions.html.

vec4 _rack_tex1d(sampler2D s, float x) { return texture(s, vec2(x, 0.5)); }
vec4 _rack_tex1d(sampler2D s, vec2 p) { return texture(s, p); }

// Math

float _scale(float v, float lo, float hi) { return lo + v * (hi - lo); }
float _map(float v, float a, float b, float c, float d) { return c + (v - a) / (b - a) * (d - c); }
vec2 _map(vec2 v, vec2 a, vec2 b, vec2 c, vec2 d) { return c + (v - a) / (b - a) * (d - c); }
vec3 _map(vec3 v, vec3 a, vec3 b, vec3 c, vec3 d) { return c + (v - a) / (b - a) * (d - c); }
vec4 _map(vec4 v, vec4 a, vec4 b, vec4 c, vec4 d) { return c + (v - a) / (b - a) * (d - c); }

// The polynomial smooth minimum, after Inigo Quilez,
// https://iquilezles.org/articles/smin/
float _smin(float a, float b, float k) {
	float h = clamp(0.5 + 0.5 * (b - a) / k, 0.0, 1.0);
	return mix(b, a, h) - k * h * (1.0 - h);
}

// Hashes after Dave Hoskins' "Hash without Sine" (MIT),
// https://www.shadertoy.com/view/4djSRW
float _hash11(float p) { p = fract(p * 0.1031); p *= p + 33.33; p *= p + p; return fract(p); }
float _hash12(vec2 p) { vec3 q = fract(vec3(p.xyx) * 0.1031); q += dot(q, q.yzx + 33.33); return fract((q.x + q.y) * q.z); }
float _hash13(vec3 p) { p = fract(p * 0.1031); p += dot(p, p.zyx + 31.32); return fract((p.x + p.y) * p.z); }
vec2 _hash21(float p) { vec3 q = fract(vec3(p) * vec3(0.1031, 0.1030, 0.0973)); q += dot(q, q.yzx + 33.33); return fract((q.xx + q.yz) * q.zy); }
vec2 _hash22(vec2 p) { vec3 q = fract(vec3(p.xyx) * vec3(0.1031, 0.1030, 0.0973)); q += dot(q, q.yzx + 33.33); return fract((q.xx + q.yz) * q.zy); }
vec2 _hash23(vec3 p) { vec3 q = fract(p * vec3(0.1031, 0.1030, 0.0973)); q += dot(q, q.yzx + 33.33); return fract((q.xx + q.yz) * q.zy); }
vec3 _hash31(float p) { vec3 q = fract(vec3(p) * vec3(0.1031, 0.1030, 0.0973)); q += dot(q, q.yzx + 33.33); return fract((q.xxy + q.yzz) * q.zyx); }
vec3 _hash32(vec2 p) { vec3 q = fract(vec3(p.xyx) * vec3(0.1031, 0.1030, 0.0973)); q += dot(q, q.yxz + 33.33); return fract((q.xxy + q.yzz) * q.zyx); }
vec3 _hash33(vec3 p) { p = fract(p * vec3(0.1031, 0.1030, 0.0973)); p += dot(p, p.yxz + 33.33); return fract((p.xxy + p.yxx) * p.zyx); }
vec4 _hash41(float p) { vec4 q = fract(vec4(p) * vec4(0.1031, 0.1030, 0.0973, 0.1099)); q += dot(q, q.wzxy + 33.33); return fract((q.xxyz + q.yzzw) * q.zywx); }
vec4 _hash42(vec2 p) { vec4 q = fract(vec4(p.xyxy) * vec4(0.1031, 0.1030, 0.0973, 0.1099)); q += dot(q, q.wzxy + 33.33); return fract((q.xxyz + q.yzzw) * q.zywx); }
vec4 _hash43(vec3 p) { vec4 q = fract(vec4(p.xyzx) * vec4(0.1031, 0.1030, 0.0973, 0.1099)); q += dot(q, q.wzxy + 33.33); return fract((q.xxyz + q.yzzw) * q.zywx); }
vec4 _hash44(vec4 p) { p = fract(p * vec4(0.1031, 0.1030, 0.0973, 0.1099)); p += dot(p, p.wzxy + 33.33); return fract((p.xxyz + p.yzzw) * p.zywx); }

float _rand(float seed) { return _hash11(seed); }
float _rand(vec2 seed) { return _hash12(seed); }

float _pulse(float x, float center, float size) {
	float d = abs(x - center) / max(size * 0.5, 1e-6);
	return 1.0 - smoothstep(0.0, 1.0, d);
}
float _sqPulse(float x, float center, float size) { return step(abs(x - center), size * 0.5); }

float _inRange(float v, float lo, float hi) { return step(lo, v) * step(v, hi); }
float _inRange(float v) { return _inRange(v, 0.0, 1.0); }
float _inRange(vec2 v, float lo, float hi) { return _inRange(v.x, lo, hi) * _inRange(v.y, lo, hi); }
float _inRange(vec2 v) { return _inRange(v, 0.0, 1.0); }
float _inRange(vec3 v, float lo, float hi) { return _inRange(v.xy, lo, hi) * _inRange(v.z, lo, hi); }
float _inRange(vec3 v) { return _inRange(v, 0.0, 1.0); }
float _inRange(vec4 v, float lo, float hi) { return _inRange(v.xy, lo, hi) * _inRange(v.zw, lo, hi); }
float _inRange(vec4 v) { return _inRange(v, 0.0, 1.0); }

float _triWave(float x, float period) { return abs(fract(x / period) - 0.5) - 0.5; }

float _pixelate(float v, float n) { return floor(v * n) / n; }
vec2 _pixelate(vec2 v, float n) { return floor(v * n) / n; }
vec3 _pixelate(vec3 v, float n) { return floor(v * n) / n; }

float _mix3(float a, float b, float c, float t) { t = clamp(t, 0.0, 1.0) * 2.0; return t < 1.0 ? mix(a, b, t) : mix(b, c, t - 1.0); }
vec2 _mix3(vec2 a, vec2 b, vec2 c, float t) { t = clamp(t, 0.0, 1.0) * 2.0; return t < 1.0 ? mix(a, b, t) : mix(b, c, t - 1.0); }
vec3 _mix3(vec3 a, vec3 b, vec3 c, float t) { t = clamp(t, 0.0, 1.0) * 2.0; return t < 1.0 ? mix(a, b, t) : mix(b, c, t - 1.0); }
vec4 _mix3(vec4 a, vec4 b, vec4 c, float t) { t = clamp(t, 0.0, 1.0) * 2.0; return t < 1.0 ? mix(a, b, t) : mix(b, c, t - 1.0); }
float _mix4(float a, float b, float c, float d, float t) { t = clamp(t, 0.0, 1.0) * 3.0; return t < 1.0 ? mix(a, b, t) : t < 2.0 ? mix(b, c, t - 1.0) : mix(c, d, t - 2.0); }
vec2 _mix4(vec2 a, vec2 b, vec2 c, vec2 d, float t) { t = clamp(t, 0.0, 1.0) * 3.0; return t < 1.0 ? mix(a, b, t) : t < 2.0 ? mix(b, c, t - 1.0) : mix(c, d, t - 2.0); }
vec3 _mix4(vec3 a, vec3 b, vec3 c, vec3 d, float t) { t = clamp(t, 0.0, 1.0) * 3.0; return t < 1.0 ? mix(a, b, t) : t < 2.0 ? mix(b, c, t - 1.0) : mix(c, d, t - 2.0); }
vec4 _mix4(vec4 a, vec4 b, vec4 c, vec4 d, float t) { t = clamp(t, 0.0, 1.0) * 3.0; return t < 1.0 ? mix(a, b, t) : t < 2.0 ? mix(b, c, t - 1.0) : mix(c, d, t - 2.0); }
float _mix5(float a, float b, float c, float d, float e, float t) { t = clamp(t, 0.0, 1.0); return t < 0.5 ? _mix3(a, b, c, t * 2.0) : _mix3(c, d, e, t * 2.0 - 1.0); }
vec2 _mix5(vec2 a, vec2 b, vec2 c, vec2 d, vec2 e, float t) { t = clamp(t, 0.0, 1.0); return t < 0.5 ? _mix3(a, b, c, t * 2.0) : _mix3(c, d, e, t * 2.0 - 1.0); }
vec3 _mix5(vec3 a, vec3 b, vec3 c, vec3 d, vec3 e, float t) { t = clamp(t, 0.0, 1.0); return t < 0.5 ? _mix3(a, b, c, t * 2.0) : _mix3(c, d, e, t * 2.0 - 1.0); }
vec4 _mix5(vec4 a, vec4 b, vec4 c, vec4 d, vec4 e, float t) { t = clamp(t, 0.0, 1.0); return t < 0.5 ? _mix3(a, b, c, t * 2.0) : _mix3(c, d, e, t * 2.0 - 1.0); }

float _nsin(float x) { return 0.5 + 0.5 * sin(x); }
float _ncos(float x) { return 0.5 + 0.5 * cos(x); }
float _nclamp(float v) { return clamp(v, 0.0, 1.0); }
vec2 _nclamp(vec2 v) { return clamp(v, 0.0, 1.0); }
vec3 _nclamp(vec3 v) { return clamp(v, 0.0, 1.0); }
vec4 _nclamp(vec4 v) { return clamp(v, 0.0, 1.0); }

// Noise

float _noise(float x) {
	float i = floor(x), f = fract(x);
	return mix(_hash11(i), _hash11(i + 1.0), f * f * (3.0 - 2.0 * f));
}
float _noise(vec2 x) {
	vec2 i = floor(x), f = fract(x);
	vec2 u = f * f * (3.0 - 2.0 * f);
	return mix(mix(_hash12(i), _hash12(i + vec2(1.0, 0.0)), u.x),
		mix(_hash12(i + vec2(0.0, 1.0)), _hash12(i + vec2(1.0, 1.0)), u.x), u.y);
}
float _noise(vec3 x) {
	vec3 i = floor(x), f = fract(x);
	vec3 u = f * f * (3.0 - 2.0 * f);
	return mix(
		mix(mix(_hash13(i), _hash13(i + vec3(1, 0, 0)), u.x), mix(_hash13(i + vec3(0, 1, 0)), _hash13(i + vec3(1, 1, 0)), u.x), u.y),
		mix(mix(_hash13(i + vec3(0, 0, 1)), _hash13(i + vec3(1, 0, 1)), u.x), mix(_hash13(i + vec3(0, 1, 1)), _hash13(i + vec3(1, 1, 1)), u.x), u.y),
		u.z);
}
float _fbm(float x, float octaves) {
	float v = 0.0, a = 0.5, s = 0.0;
	for (int i = 0; i < 12; i++) {
		if (float(i) >= octaves) break;
		v += a * _noise(x); s += a; x *= 2.0; a *= 0.5;
	}
	return v / max(s, 1e-6);
}
float _fbm(vec2 x, float octaves) {
	float v = 0.0, a = 0.5, s = 0.0;
	for (int i = 0; i < 12; i++) {
		if (float(i) >= octaves) break;
		v += a * _noise(x); s += a; x = x * 2.0 + 17.0; a *= 0.5;
	}
	return v / max(s, 1e-6);
}
float _fbm(vec3 x, float octaves) {
	float v = 0.0, a = 0.5, s = 0.0;
	for (int i = 0; i < 12; i++) {
		if (float(i) >= octaves) break;
		v += a * _noise(x); s += a; x = x * 2.0 + 17.0; a *= 0.5;
	}
	return v / max(s, 1e-6);
}
float _fbm(float x) { return _fbm(x, 5.0); }
float _fbm(vec2 x) { return _fbm(x, 5.0); }
float _fbm(vec3 x) { return _fbm(x, 5.0); }

float _statelessContinuousChaotic(float t) {
	return 0.5 * sin(t) + 0.3 * sin(t * 1.618 + 1.3) + 0.2 * sin(t * 2.718 + 2.1);
}

// Coordinates

void _uv2uvc(inout vec2 p) { p = (p - 0.5) * vec2(rackResolution.x / rackResolution.y, 1.0); }
void _uvc2uv(inout vec2 p) { p = p / vec2(rackResolution.x / rackResolution.y, 1.0) + 0.5; }
vec2 _rotate(vec2 v, float theta) { float c = cos(theta), s = sin(theta); return vec2(c * v.x - s * v.y, s * v.x + c * v.y); }
float _mirror(float v) { return 1.0 - abs(mod(v, 2.0) - 1.0); }
vec2 _mirror(vec2 v) { return 1.0 - abs(mod(v, 2.0) - 1.0); }
vec3 _mirror(vec3 v) { return 1.0 - abs(mod(v, 2.0) - 1.0); }
vec4 _mirror(vec4 v) { return 1.0 - abs(mod(v, 2.0) - 1.0); }
vec2 _toPolar(vec2 p) { return vec2(length(p), atan(p.y / p.x)); }
vec2 _toPolarTrue(vec2 p) { return vec2(length(p), atan(p.y, p.x)); }
vec2 _toRect(vec2 rt) { return rt.x * vec2(cos(rt.y), sin(rt.y)); }

// Color

vec3 _rgb2hsv(vec3 c) {
	vec4 k = vec4(0.0, -1.0 / 3.0, 2.0 / 3.0, -1.0);
	vec4 p = mix(vec4(c.bg, k.wz), vec4(c.gb, k.xy), step(c.b, c.g));
	vec4 q = mix(vec4(p.xyw, c.r), vec4(c.r, p.yzx), step(p.x, c.r));
	float d = q.x - min(q.w, q.y);
	return vec3(abs(q.z + (q.w - q.y) / (6.0 * d + 1e-10)), d / (q.x + 1e-10), q.x);
}
vec3 _hsv2rgb(vec3 c) {
	vec3 p = abs(fract(c.xxx + vec3(1.0, 2.0 / 3.0, 1.0 / 3.0)) * 6.0 - 3.0);
	return c.z * mix(vec3(1.0), clamp(p - 1.0, 0.0, 1.0), c.y);
}
vec3 _normalizeRGB(float r, float g, float b) { return vec3(r, g, b) / 255.0; }
// The cosine palette, after Inigo Quilez, https://iquilezles.org/articles/palettes/
vec3 _palette(float t, vec3 a, vec3 b, vec3 c, vec3 d) { return a + b * cos(6.28318530718 * (c * t + d)); }
vec3 _brightness(vec3 c, float b) { return c * b; }
vec4 _brightness(vec4 c, float b) { return vec4(c.rgb * b, c.a); }
vec3 _gamma(vec3 c, float g) { return pow(max(c, 0.0), vec3(1.0 / max(g, 1e-6))); }
vec4 _gamma(vec4 c, float g) { return vec4(_gamma(c.rgb, g), c.a); }
vec3 _contrast(vec3 c, float k) { return (c - 0.5) * k + 0.5; }
vec4 _contrast(vec4 c, float k) { return vec4(_contrast(c.rgb, k), c.a); }
float _luminance(vec3 c) { return dot(c, vec3(0.2126, 0.7152, 0.0722)); }
float _luminance(vec4 c) { return _luminance(c.rgb); }
vec3 _saturation(vec3 c, float s) { return mix(vec3(_luminance(c)), c, s); }
vec4 _saturation(vec4 c, float s) { return vec4(_saturation(c.rgb, s), c.a); }
vec3 _hueRotate(vec3 c, float deg) { vec3 h = _rgb2hsv(c); h.x = fract(h.x + deg / 360.0); return _hsv2rgb(h); }
vec4 _hueRotate(vec4 c, float deg) { return vec4(_hueRotate(c.rgb, deg), c.a); }
vec3 _invert(vec3 c, float k) { return mix(c, 1.0 - c, k); }
vec4 _invert(vec4 c, float k) { return vec4(_invert(c.rgb, k), c.a); }
vec3 _grayscale(vec3 c, float k) { return mix(c, vec3(_luminance(c)), k); }
vec4 _grayscale(vec4 c, float k) { return vec4(_grayscale(c.rgb, k), c.a); }
vec3 _grayscale(vec3 c) { return _grayscale(c, 1.0); }
vec4 _grayscale(vec4 c) { return _grayscale(c, 1.0); }
vec3 _dichrome(vec3 c, vec3 dark, vec3 light) { return mix(dark, light, _luminance(c)); }
vec4 _dichrome(vec4 c, vec3 dark, vec3 light) { return vec4(_dichrome(c.rgb, dark, light), c.a); }
#define _diChrome _dichrome

// Media: syn_Media is the camera while CAM is on (rackCamera), and black
// while it is off.

vec2 _correctMediaCoords(vec2 uv) {
	vec2 ms = vec2(textureSize(syn_Media, 0));
	float a = (rackResolution.x / rackResolution.y) / (ms.x / ms.y);
	return a > 1.0 ? vec2(uv.x, (uv.y - 0.5) / a + 0.5) : vec2((uv.x - 0.5) * a + 0.5, uv.y);
}
vec2 _correctMediaCoords() { return _correctMediaCoords(gl_FragCoord.xy / rackResolution); }
vec4 _textureMedia(vec2 uv, float lod) { return textureLod(syn_Media, _correctMediaCoords(uv), lod); }
vec4 _textureMedia(vec2 uv) { return texture(syn_Media, _correctMediaCoords(uv)); }
vec4 _loadMedia(vec2 off, float lod) { return _textureMedia(gl_FragCoord.xy / rackResolution + off, lod); }
vec4 _loadMedia(vec2 off) { return _textureMedia(gl_FragCoord.xy / rackResolution + off); }
vec4 _loadMedia(float lod) { return _loadMedia(vec2(0.0), lod); }
vec4 _loadMedia() { return _loadMedia(vec2(0.0)); }
vec4 _textureMediaAsMask(vec2 uv) { return vec4(step(0.5, _luminance(_textureMedia(uv)))); }
vec4 _loadMediaAsMask(vec2 off) { return _textureMediaAsMask(gl_FragCoord.xy / rackResolution + off); }
vec4 _loadMediaAsMask() { return _loadMediaAsMask(vec2(0.0)); }
bool _isMediaActive() { return rackCameraOn > 0.5; }

// Multipass

vec4 _edgeDetect(sampler2D t, vec2 uv) {
	vec2 px = 1.0 / vec2(textureSize(t, 0));
	vec4 c = texture(t, uv);
	return abs(c - texture(t, uv + vec2(px.x, 0.0))) + abs(c - texture(t, uv + vec2(0.0, px.y)));
}
vec4 _edgeDetect(sampler2D t) { return _edgeDetect(t, gl_FragCoord.xy / rackResolution); }
vec4 _edgeDetectSobel(sampler2D t, vec2 uv) {
	vec2 px = 1.0 / vec2(textureSize(t, 0));
	vec4 a = texture(t, uv + px * vec2(-1, 1)), b = texture(t, uv + px * vec2(0, 1)), c = texture(t, uv + px * vec2(1, 1));
	vec4 d = texture(t, uv + px * vec2(-1, 0)), f = texture(t, uv + px * vec2(1, 0));
	vec4 g = texture(t, uv + px * vec2(-1, -1)), h = texture(t, uv + px * vec2(0, -1)), i = texture(t, uv + px * vec2(1, -1));
	vec4 gx = -a - 2.0 * d - g + c + 2.0 * f + i;
	vec4 gy = -a - 2.0 * b - c + g + 2.0 * h + i;
	return sqrt(gx * gx + gy * gy);
}
vec4 _edgeDetectSobel(sampler2D t) { return _edgeDetectSobel(t, gl_FragCoord.xy / rackResolution); }
vec4 _edgeDetectMedia() { return _edgeDetect(syn_Media); }
vec4 _edgeDetectSobelMedia() { return _edgeDetectSobel(syn_Media); }

// The tilt shift blur, a Gaussian along one axis that grows away from loc.
vec4 _rackBlurTiltShift(sampler2D t, vec2 uv, float amt, float loc, vec2 axis) {
	vec2 px = axis / vec2(textureSize(t, 0));
	float spread = amt * abs(uv.y - loc) * 2.0;
	vec4 sum = vec4(0.0);
	float wsum = 0.0;
	for (int i = -12; i <= 12; i++) {
		float x = float(i);
		if (abs(x) > amt) continue;
		float w = exp(-x * x / max(2.0 * amt * amt / 4.0, 1e-4));
		sum += w * texture(t, uv + px * x * spread);
		wsum += w;
	}
	return sum / max(wsum, 1e-6);
}
vec4 _hBlurTiltShift(sampler2D t, vec2 uv, float amt, float loc) { return _rackBlurTiltShift(t, uv, amt, loc, vec2(1.0, 0.0)); }
vec4 _hBlurTiltShift(sampler2D t, vec2 uv, float amt) { return _hBlurTiltShift(t, uv, amt, 0.5); }
vec4 _hBlurTiltShift(sampler2D t, vec2 uv) { return _hBlurTiltShift(t, uv, 5.0, 0.5); }
vec4 _hBlurTiltShift(sampler2D t) { return _hBlurTiltShift(t, gl_FragCoord.xy / rackResolution); }
vec4 _vBlurTiltShift(sampler2D t, vec2 uv, float amt, float loc) { return _rackBlurTiltShift(t, uv, amt, loc, vec2(0.0, 1.0)); }
vec4 _vBlurTiltShift(sampler2D t, vec2 uv, float amt) { return _vBlurTiltShift(t, uv, amt, 0.5); }
vec4 _vBlurTiltShift(sampler2D t, vec2 uv) { return _vBlurTiltShift(t, uv, 5.0, 0.5); }
vec4 _vBlurTiltShift(sampler2D t) { return _vBlurTiltShift(t, gl_FragCoord.xy / rackResolution); }

// An older SSF name, which scenes from before the media functions call.
vec4 _invertImage(vec4 c) { return vec4(1.0 - c.rgb, c.a); }

// An older SSF name: whether a texture is there, which the rack's black
// stand-in, one pixel, is not.
bool _exists(sampler2D s) { return textureSize(s, 0).x > 1; }
