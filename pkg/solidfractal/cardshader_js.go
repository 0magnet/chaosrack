//go:build js && wasm && !canvasonly

package solidfractal

import (
	"fmt"

	"github.com/0magnet/chaosrack/pkg/cardwork"
)

// The graphics card's twin of Picture.find, in single precision. card_js_test.go
// holds the two together.

const cardHead = cardwork.Head + `
uniform vec3 across, up, toward;
uniform vec2 eye;     // how far off, 0 for very, and half the sheet's side
uniform float ball, cut, slice;
uniform int detail;
uniform vec4 k;       // the solid's own numbers
`

// cardEstimates are Law.Estimate for each kind.
var cardEstimates = [...]string{
	Mandelbulb: `
float estimate(vec3 p, out float place) {
  vec3 v = p;
  float spread = 1.0, least = dot(v, v), r = sqrt(least);
  for (int i = 0; i < detail && r <= 4.0; i++) {
    float grown = pow(r, k.x - 1.0), a = k.x * atan(length(v.xz), v.y), b = v.x == 0.0 && v.z == 0.0 ? 0.0 : k.x * atan(v.z, v.x);
    spread = spread * k.x * grown + 1.0;
    float off = k.y * sin(a);
    v = grown * r * vec3(off * cos(b), cos(a), off * k.y * sin(b)) + p;
    float r2 = dot(v, v);
    least = min(least, r2);
    r = sqrt(r2);
  }
  place = min(least / (ball * ball), 1.0);
  return r > ball ? 0.5 * log(r) * r / spread : 0.0;
}`,
	Mandelbox: `
float estimate(vec3 p, out float place) {
  vec3 v = p;
  float spread = 1.0, least = 1e30, r2 = dot(v, v);
  for (int i = 0; i < detail && r2 <= 16.0 * ball * ball; i++) {
    v = clamp(v, -k.z, k.z) * 2.0 - v;
    float by = k.x / clamp(dot(v, v), k.y, 1.0);
    v = v * by + p;
    spread = spread * abs(by) + 1.0;
    r2 = dot(v, v);
    least = min(least, r2);
  }
  place = min(sqrt(least) / (4.5 * k.z), 1.0);
  return max(sqrt(r2) - ball, 0.0) / spread;
}`,
	QuaternionJulia: `
float estimate(vec3 p, out float place) {
  vec4 v = vec4(p, slice);
  float spread = 1.0, r2 = dot(v, v), least = r2;
  for (int i = 0; i < detail && r2 <= 256.0; i++) {
    spread *= 2.0 * sqrt(r2);
    v = vec4(v.x * v.x - dot(v.yzw, v.yzw), 2.0 * v.x * v.yzw) + k;
    r2 = dot(v, v);
    least = min(least, r2);
  }
  float r = sqrt(r2);
  place = min(sqrt(least) / ball, 1.0);
  return r > ball ? 0.5 * r * log(r) / spread : 0.0;
}`,
}

// cardMarch is Law.March, square, light and shadow, and Picture.sight: the place,
// the light and how high, or -2 where nothing is.
const cardMarch = `
float solid(vec3 p, out float place) {
  float far = estimate(p * ball, place) / ball;
  return max(far, p.z - cut);
}
float shadow(vec3 p) {
  float seen = 1.0, at = SHADEFROM, place;
  for (int i = 0; i < SHADEMOST; i++) {
    vec3 q = p + at * LAMP;
    if (dot(q, q) > 1.0 || q.z > cut) break;
    float far = solid(q, place);
    if (far < 1e-4) return 0.0;
    seen = min(seen, SHADESHARP * far / at);
    at += clamp(far, 0.01, 0.15);
  }
  return seen;
}
float light(vec3 p, vec3 square, float fine) {
  float shut = 0.0, share = 1.0, place;
  for (int i = 0; i < CAVITIES; i++) {
    float high = 2.0 * fine + 0.028 * float(i * i + 1);
    shut += max(high - solid(p + high * square, place), 0.0) / high * share;
    share *= 0.72;
  }
  float open = max(1.0 - 0.3 * shut, 0.0), facing = max(dot(square, LAMP), 0.0);
  if (facing > 0.0) facing *= shadow(p + 3.0 * fine * square);
  float sky = 0.5 + 0.5 * square.y, back = max(-0.6 * square.x - 0.8 * square.z, 0.0);
  return 1.0 - exp(-2.4 * pow(open, 1.3) * (0.16 + 0.28 * sky + 0.3 * back + 0.85 * facing));
}
vec3 sight(vec2 on, float fine) {
  vec3 none = vec3(0.0, 0.0, -2.0), from = eye.y * (on.x * across + on.y * up), way = -toward;
  if (eye.x == 0.0) from += toward;
  else {
    way = normalize(from - eye.x * toward);
    from = eye.x * toward;
  }
  float along = dot(from, way), off = along * along - dot(from, from) + 1.0;
  if (off <= 0.0) return none;
  off = sqrt(off);
  float at = max(-along - off, 0.0), end = off - along, front = from.z + at * way.z - cut;
  bool face = false;
  if (front > 0.0) {
    if (way.z >= 0.0) return none;
    at -= front / way.z;
    face = true;
  } else if (way.z > 0.0) end = min(end, (cut - from.z) / way.z);
  for (int i = 0; i < MARCHMOST && at <= end; i++) {
    vec3 p = from + at * way;
    float place, other, far = solid(p, place);
    if (far < fine) {
      vec3 square = vec3(0.0, 0.0, 1.0);
      if (!face || i > 0) {
        const vec2 e = vec2(1.0, -1.0);
        square = e.xyy * solid(p + fine * e.xyy, other) + e.yyx * solid(p + fine * e.yyx, other) +
          e.yxy * solid(p + fine * e.yxy, other) + e.xxx * solid(p + fine * e.xxx, other);
        square = dot(square, square) < 1e-24 ? -way : normalize(square);
      }
      return vec3(place, light(p, square, fine), dot(p, toward));
    }
    at += far * MARCHSHARE;
  }
  return none;
}
vec4 told(vec2 lit, float high) {
  float under = 1.0 + floor(clamp((1.0 - high) / 2.0, 0.0, 1.0) * 65534.0 + 0.5);
  return vec4(floor(255.0 * lit + 0.5), floor(under / 256.0), mod(under, 256.0)) / 255.0;
}
void main() {
  float a = 2.0 / grid.x, near = 0.5 * a * eye.y;
  vec2 on = (at() + 0.5) * a - 1.0;
  on.y = -on.y;
  color = vec4(0.0);
`

// cardOnce is one line of sight for a pixel, and cardFine several.
const (
	cardOnce = `
  vec3 h = sight(on, near);
  if (h.z > -2.0) color = told(h.xy, h.z);
}`
	cardFine = `
  vec2 ways[4] = vec2[4](vec2(-0.375, -0.125), vec2(0.125, -0.375), vec2(0.375, 0.125), vec2(-0.125, 0.375));
  float place = 0.0, lit = 0.0, hits = 0.0, high = 0.0;
  for (int i = 0; i < 4; i++) {
    vec3 h = sight(on + a * ways[i], 0.7 * near);
    if (h.z <= -2.0) continue;
    if (hits == 0.0) high = h.z;
    hits += 1.0;
    place += h.x;
    lit += h.y;
  }
  if (hits > 0.0) color = told(vec2(place / hits, lit / 4.0), high);
}`
)

// cardProgram is the whole shader for a kind.
func cardProgram(kind Kind, fine bool) string {
	last := cardOnce
	if fine {
		last = cardFine
	}
	return cardHead + fmt.Sprintf(`
const vec3 LAMP = vec3(%.9f, %.9f, %.9f);
const float SHADEFROM = %.4f, SHADESHARP = %.4f, MARCHSHARE = %.4f;
const int SHADEMOST = %d, CAVITIES = %d, MARCHMOST = %d;`,
		lamp[0], lamp[1], lamp[2], shadeFrom, shadeSharp, marchShare, shadeMost, cavities, marchMost) + cardEstimates[kind] + cardMarch + last
}
