//go:build js && wasm && !canvasonly

package basin

import (
	"strconv"
	"strings"
)

// The graphics card's twin of Settle, a pixel a point, in single precision.
// card_js_test.go holds the two together.

const cardVertex = `#version 300 es
void main() {
  gl_Position = vec4(vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2)) * 2.0 - 1.0, 0.0, 1.0);
}`

// cardPlaces is how many places of rests and cycles there is room for, and
// cardSets how many sets.
const (
	cardPlaces = 64
	cardSets   = 4
)

const cardHead = `#version 300 es
precision highp float;
precision highp int;
precision highp usampler3D;
uniform vec2 grid;    // points a side, and the first of these
uniform vec3 view;    // the middle and half the side
uniform float slice;
uniform vec2 k;       // the constants
uniform int ticks;
uniform vec4 unit;
uniform float far;
uniform int places;
uniform vec4 place[64];
uniform vec2 near[64]; // one over how near, squared, and which end
uniform int sets;
uniform vec3 low[4];
uniform vec3 per[4];
uniform float setEnd[4];
uniform usampler3D boxes;
uniform float drive[97];
out vec4 color;
`

// cardPoint is the state v that the pixel starts from, and cardTold tells its end
// and how long it took.
const (
	cardPoint = `
void main() {
  float at = grid.y + floor(gl_FragCoord.y) * grid.x + floor(gl_FragCoord.x);
  float row = floor((at + 0.5) / grid.x);
  vec2 p = (vec2(at - row * grid.x, row) + 0.5) * 2.0 / grid.x - 1.0;
  vec4 v = start(view.xy + view.z * vec2(p.x, -p.y));`
	cardTold = `
  float part = floor(clamp(took / float(ticks), 0.0, 1.0) * 65535.0 + 0.5);
  color = vec4(end, floor(part / 256.0), mod(part, 256.0), 255.0) / 255.0;
}`
)

const cardSettle = cardPoint + `
  ivec4 stay = ivec4(0);
  float before = -1.0;
  float end = 255.0, took = float(ticks);
  for (int tick = 0; tick < ticks && end == 255.0; tick++) {
    float closest = -1.0;
    for (int i = 0; i < places; i++) {
      vec4 a = (v - place[i]) * unit;
      float d = dot(a, a) * near[i].x;
      if (d < 1.0) {
        end = near[i].y;
        took = float(tick);
        if (before > 1.0 && d > 0.0) took -= clamp(log(d) / log(d / before), 0.0, 1.0);
        break;
      }
      closest = closest < 0.0 ? d : min(closest, d);
    }
    if (end != 255.0) break;
    before = closest;
    for (int i = 0; i < sets; i++) {
      vec3 b = (v.xyz - low[i]) * per[i];
      if (any(lessThan(b, vec3(0.0))) || any(greaterThanEqual(b, vec3(64.0))) ||
          texelFetch(boxes, ivec3(b) + ivec3(0, 0, 64 * i), 0).r == 0u) {
        stay[i] = 0;
      } else if (++stay[i] == 40) {
        end = setEnd[i];
        took = float(tick - 39);
        break;
      }
    }
    if (end != 255.0) break;
    go(v);
    vec4 f = v * unit;
    if (!(dot(f, f) < far)) {
      end = 254.0;
      took = float(tick);
    }
  }` + cardTold

// cardFlow is go for a flow with a field of its own, steps of h a tick.
const cardFlow = `
void go(inout vec4 v) {
  for (int i = 0; i < steps; i++) {
    vec4 a = field(v), b = field(v + h / 2.0 * a), c = field(v + h / 2.0 * b), d = field(v + h * c);
    v += h / 6.0 * (a + 2.0 * b + 2.0 * c + d);
  }
}`

const cardPlain = `
vec4 start(vec2 p) { return vec4(p, 0.0, 0.0); }`

const cardSliced = `
vec4 start(vec2 p) { return vec4(p, slice, 0.0); }`

// cardLaws are the systems, by System.Name.
var cardLaws = map[string]string{
	"magnets": `
const int steps = 2;
const float h = 0.05;
vec4 start(vec2 p) { return vec4(p, slice * vec2(-p.y, p.x)); }
vec2 pull(vec2 at, vec2 magnet) {
  vec2 d = magnet - at;
  float r = dot(d, d) + k.x * k.x;
  return d / (r * sqrt(r));
}
vec4 field(vec4 v) {
  return vec4(v.zw, -0.25 * v.xy - k.y * v.zw + pull(v.xy, vec2(0.57735026919, 0.0)) +
    pull(v.xy, vec2(-0.28867513459, -0.5)) + pull(v.xy, vec2(-0.28867513459, 0.5)));
}` + cardFlow,
	"newton":    cardRoots + "vec2 bend(vec2 l) { return vec2(1.0, 0.0); }" + cardRootsGo,
	"halley":    cardRoots + "vec2 bend(vec2 l) { return over(vec2(1.0, 0.0), vec2(1.0, 0.0) - l / 2.0); }" + cardRootsGo,
	"chebyshev": cardRoots + "vec2 bend(vec2 l) { return vec2(1.0, 0.0) + l / 2.0; }" + cardRootsGo,
	"duffing": cardPlain + `
vec2 field(vec2 v, float push) { return vec2(v.y, v.x - v.x * v.x * v.x - k.y * v.y + push); }
void go(inout vec4 v) {
  const float h = 0.11382583889;
  for (int i = 0; i < 48; i++) {
    vec2 a = field(v.xy, drive[2 * i]), b = field(v.xy + h / 2.0 * a, drive[2 * i + 1]);
    vec2 c = field(v.xy + h / 2.0 * b, drive[2 * i + 1]), d = field(v.xy + h * c, drive[2 * i + 2]);
    v.xy += h / 6.0 * (a + 2.0 * b + 2.0 * c + d);
  }
}`,
	"henon": cardPlain + `
void go(inout vec4 v) { v.xy = vec2(1.0 - k.x * v.x * v.x + v.y, -k.y * v.x); }`,
	"leipnik": cardSliced + `
const int steps = 2;
const float h = 0.05;
vec4 field(vec4 v) {
  return vec4(-k.x * v.x + v.y + 10.0 * v.y * v.z, -v.x - 0.4 * v.y + 5.0 * v.x * v.z, k.y * v.z - 5.0 * v.x * v.y, 0.0);
}` + cardFlow,
	"lorenz": cardSliced + `
const int steps = 5;
const float h = 0.01;
vec4 field(vec4 v) { return vec4(10.0 * (v.y - v.x), v.x * (k.x - v.z) - v.y, v.x * v.y - k.y * v.z, 0.0); }` + cardFlow,
}

// cardComplex is multiplying and dividing complex numbers.
const cardComplex = `
vec2 times(vec2 a, vec2 b) { return vec2(a.x * b.x - a.y * b.y, a.x * b.y + a.y * b.x); }
vec2 over(vec2 a, vec2 b) { return vec2(dot(a, b), a.y * b.x - a.x * b.y) / dot(b, b); }`

const cardRoots = cardPlain + cardComplex + `
`

const cardRootsGo = `
void go(inout vec4 v) {
  vec2 b = vec2(1.0, 0.0);
  for (int i = 1; i < int(k.x); i++) b = times(b, v.xy);
  float s = dot(b, b);
  if (s < 1e-30) {
    v.x = 1e30;
    return;
  }
  b = vec2(b.x, -b.y) / s;
  v.xy -= k.y / k.x * times(v.xy - b, bend((k.x - 1.0) / k.x * (vec2(1.0, 0.0) - over(b, v.xy))));
}`

// cardEscapes are the Escape Map's rules, by System.Name: z, and where a rule
// changes it c, after one step.
var cardEscapes = map[string]string{
	"mandelbrot": `z = times(z, z) + c;`,
	"cubic":      `z = times(times(z, z), z) + c;`,
	"ship":       `z = abs(z); z = times(z, z) + c;`,
	"celtic":     `z = times(z, z); z = vec2(abs(z.x), z.y) + c;`,
	"tricorn":    `z.y = -z.y; z = times(z, z) + c;`,
	"spider":     `z = times(z, z) + c; c = c / 2.0 + z;`,
	"magnet":     `z = over(times(z, z) + c - vec2(1.0, 0.0), 2.0 * z + c - vec2(2.0, 0.0)); z = times(z, z);`,
	"lambda":     `z = times(c, times(z, vec2(1.0, 0.0) - z));`,
	"sine":       `z = times(c, vec2(sin(z.x) * cosh(z.y), cos(z.x) * sinh(z.y)));`,
	"rings": `if (z == vec2(0.0)) { float r = length(c); z = 2.0 * vec2(sqrt((r + c.x) / 2.0), (c.y < 0.0 ? -1.0 : 1.0) * sqrt((r - c.x) / 2.0)); }
  else { z = times(z, z); z += over(c, z); }`,
	"glynn":   `float r = length(z), t = 1.5 * atan(z.y, z.x); z = r * sqrt(r) * vec2(cos(t), sin(t)) + c;`,
	"phoenix": `vec2 to = times(z, z) + vec2(k.x, 0.0) + k.y * c; c = z; z = to;`,
	"buffalo": `z = abs(times(z, z)) + c;`,
	"magnetsquare": `vec2 one = vec2(1.0, 0.0), both = times(c - one, c - 2.0 * one);
  z = over(times(z, times(z, z) + 3.0 * (c - one)) + both, 3.0 * times(z, z + c - 2.0 * one) + both + one); z = times(z, z);
  if (dot(z - one, z - one) < 1e-8) z = vec2(1e6, 0.0);`,
	"nova": `vec2 to = z - (z - over(vec2(1.0, 0.0), times(z, z))) / 3.0 + c;
  z = dot(to - z, to - z) < 1e-8 ? vec2(1e6, 0.0) : to;`,
	"collatz": `vec2 t = 3.14159265359 * z, w = vec2(cos(t.x) * cosh(t.y), -sin(t.x) * sinh(t.y));
  z = (vec2(2.0, 0.0) + 7.0 * z - times(vec2(2.0, 0.0) + 5.0 * z, w)) / 4.0 + c;`,
	"drop": `z = times(z, z) + over(vec2(1.0, 0.0), c);`,
	"ringlets": `if (z == vec2(0.0)) { float r = pow(length(c) / 2.0, 1.0 / 3.0), t = atan(c.y, c.x) / 3.0; z = r * vec2(cos(t), sin(t)); }
  z = times(z, z) + over(c, z);`,
	"twin": `if (z == vec2(0.0)) { vec2 q = over(c, 3.0 * (c - vec2(1.0, 0.0))); float r = sqrt(length(q)), t = atan(q.y, q.x) / 2.0; z = r * vec2(cos(t), sin(t)); }
  z = times(z, c + times(vec2(1.0, 0.0) - c, times(z, z)));`,
	"root": `z = times(z, z); z = (z.x < 0.0 ? -z : z) + c;`,
}

// cardExponent is forced.settle, for a word whose steps are written out.
func cardExponent(f forced) string {
	steps := strings.NewReplacer("A", " go(v.z);", "B", " go(v.w);").Replace(string(f))
	number := func(x float64) string { return strconv.FormatFloat(x, 'e', -1, 64) }
	return `
vec4 start(vec2 p) { return vec4(0.0, slice, p); }
float x, d;
void go(float r) { d *= r * (1.0 - 2.0 * x); x = r * x * (1.0 - x); }` + cardPoint + `
  const int rest = ` + strconv.Itoa(f.words(exponentRest)) + `, count = ` + strconv.Itoa(f.words(exponentCount)) + `;
  float end = 254.0, took = float(ticks), sum = 0.0;
  x = v.y;
  for (int i = 0; i < rest + count && abs(x) < 4.0; i++) {
    d = 1.0;` + steps + `
    if (i >= rest) sum += log(max(abs(d), ` + number(exponentLeast) + `));
  }
  if (abs(x) < 4.0) {
    sum = clamp(sum / float(count) / ` + number(float64(len(f))) + `, ` + number(exponentLow) + `, ` + number(exponentHigh) + `);
    end = sum < 0.0 ? 253.0 : 252.0;
    took *= (sum - ` + number(exponentLow) + `) / ` + number(exponentHigh-exponentLow) + `;
  }` + cardTold
}

// cardProgram is the whole shader of a system.
func cardProgram(s *System) string {
	if s.Exponent {
		return cardHead + cardExponent(forced(s.Name))
	}
	return cardHead + cardLawOf(s) + cardSettle
}

// cardLawOf is the shader's part of a system: cardLaws's, or a rule of the
// Escape Map's.
func cardLawOf(s *System) string {
	if !s.Escapes {
		return cardLaws[s.Name]
	}
	start := `
uniform float from;
vec4 start(vec2 p) { return vec4(slice * p + (1.0 - slice) * vec2(from, 0.0), (1.0 - slice) * p + slice * k); }`
	if s.Start != nil {
		start = `
vec4 start(vec2 p) { return vec4(p.yx, 0.0, 0.0); }`
	}
	return cardComplex + start + `
void go(inout vec4 v) { vec2 z = v.xy, c = v.zw; ` + cardEscapes[s.Name] + ` v = vec4(z, c); }`
}
