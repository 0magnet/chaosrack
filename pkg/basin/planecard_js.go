//go:build js && wasm && !canvasonly

package basin

import (
	"math"
	"strconv"
	"time"

	"github.com/0magnet/chaosrack/pkg/cardwork"
)

// The graphics card's twin of a planeRun, a pixel a place, in single precision and in
// as many stages as keep the page at its rate. card_js_test.go holds the two together.

// planeJob is some places of a map that a card is at.
type planeJob struct {
	chart *Chart
	span  Span
	block int       // the next
	asked time.Time // when its map was last asked for
}

// planeStale is after how long a map that nobody asks for any more is let go of.
const planeStale = 100 * time.Millisecond

// Staged reports whether the card can make a Knob Map.
func (d *Card) Staged() bool { return d.Ready() && d.Card.Staged() != nil }

// planeSettle is Settle for a Knob Map.
func (d *Card) planeSettle(c *Chart) bool {
	stages := d.Card.Staged()
	if stages == nil {
		return false
	}
	if d.job != nil && d.job.chart == c {
		d.job.asked = time.Now()
	}
	if j := d.job; j != nil && j.chart != c && j.chart.Begun() && time.Since(j.asked) > planeStale {
		j.chart.round(j.chart.Side)
		d.job = nil
	}
	if d.job == nil {
		if c.Finished() || c.left == 0 {
			return true // it is being told what the card has done
		}
		d.job = &planeJob{chart: c, span: c.Next(cardwork.StagedMost(c.Side)), asked: time.Now()}
	}
	d.planeStage(d.job, stages)
	return true
}

// planeStage has the card go on with j.
func (d *Card) planeStage(j *planeJob, stages *cardwork.Staged) {
	p := j.chart.View.Of
	name := "plane " + strconv.Itoa(d.planeNumber(p))
	work := d.Program(name, func() string { return cardwork.StagedHead + p.shader() + planeStageMain })
	tell := d.Program(name+" told", func() string { return cardwork.Head + cardwork.StagedRead + p.shader() + planeTellMain })
	if work == nil || tell == nil {
		return // they are being compiled
	}
	blocks := p.blocks()
	if j.block < blocks {
		if !stages.Spare() {
			return
		}
		d.Use(work)
		d.planeSet(work, j)
		steps := min(stages.Steps(work, j.span.Count), blocks-j.block)
		d.GL.Call("uniform1i", d.At(work, "first"), j.block)
		d.GL.Call("uniform1i", d.At(work, "last"), j.block+steps)
		stages.Stage(work, j.span.Side, j.span.From, j.span.Count, steps)
		if j.block += steps; j.block < blocks {
			return
		}
	}
	d.Use(tell)
	d.planeSet(tell, j)
	stages.Read(tell)
	c, s := j.chart, j.span
	d.job = nil
	d.Run(tell, s.Side, s.From, s.Count, func(got []byte) {
		ends, exponents := make([]uint8, s.Count), make([]float32, s.Count)
		for i := range ends {
			ends[i] = got[4*i]
			part := (256*float64(got[4*i+1])+float64(got[4*i+2]))/32767 - 1
			exponents[i] = float32(planeTold * part * math.Abs(part) / p.unit())
			if ends[i] == EndGone || ends[i] == EndNone {
				exponents[i] = 0
			}
		}
		c.Put(s, ends, exponents)
	}, func() { c.round(s.Side) })
}

// planeNumber is one for all planes with the same code.
func (d *Card) planeNumber(p *Plane) int {
	for i, c := range d.codes {
		if c == p.Code {
			return i
		}
	}
	d.codes = append(d.codes, p.Code)
	return len(d.codes) - 1
}

// planeTold is the most that an exponent is told as, for a step.
const planeTold = 2.0

// planeSet has program use the constants of j's plane.
func (d *Card) planeSet(program *cardwork.Program, j *planeJob) {
	p, v := j.chart.View.Of, j.chart.View
	set := func(name, kind string, x ...float64) { d.Set(program, name, kind, x...) }
	midX, midY := v.Place(0, 0)
	farX, farY := v.Place(1, 1)
	set("view", "uniform4fv", midX, midY, farX-midX, farY-midY)
	set("given", "uniform1fv", p.Params...)
	set("sides", "uniform4fv", p.Axes[0].Low, p.Axes[0].High, p.Axes[1].Low, p.Axes[1].High)
	d.GL.Call("uniform2i", d.At(program, "on"), p.Axes[0].Param, p.Axes[1].Param)
	d.GL.Call("uniform1i", d.At(program, "steps"), planeBlock)
	set("start", "uniform4fv", p.Start[:]...)
	set("rate", "uniform1fv", p.Step)
	set("rest", "uniform1fv", float64(p.Rest))
	set("count", "uniform1fv", float64(p.Count))
	set("edge", "uniform1fv", p.Edge()*p.unit())
}

// shader is what the two programs of p's equations share.
func (p *Plane) shader() string {
	many := max(len(p.Params), 1)
	set, difference := "", ""
	for i := range many {
		n := strconv.Itoa(i)
		set += "  param[" + n + "] = on.x == " + n + " ? mix(sides.x, sides.y, (p.x + 1.0) / 2.0) : on.y == " + n + " ? mix(sides.z, sides.w, (p.y + 1.0) / 2.0) : given[" + n + "];\n"
	}
	for i, v := range planeApart {
		if !p.Code.Moves(i) {
			v = 0
		}
		if i > 0 {
			difference += ", "
		}
		difference += strconv.FormatFloat(v, 'e', -1, 64)
	}
	forward := ""
	if p.Step != 0 {
		forward = `void go(inout vec4 v, inout vec4 d) {
  vec4 f = vec4(0.0), g = vec4(0.0), up = vec4(0.0), off = vec4(0.0);
  for (int i = 0; i < 4; i++) {
    float on = i == 0 ? 0.0 : i == 3 ? rate : 0.5 * rate;
    vec4 at = v + on * f, by = d + on * g;
    field(at, by, f, g);
    float weight = i == 0 || i == 3 ? 1.0 : 2.0;
    up += weight * f;
    off += weight * g;
  }
  v += rate / 6.0 * up;
  d += rate / 6.0 * off;
}`
	} else {
		keep := ""
		for i := range planeApart {
			if !p.Code.Moves(i) {
				keep += " v[" + strconv.Itoa(i) + "] = was[" + strconv.Itoa(i) + "];"
			}
		}
		forward = `void go(inout vec4 v, inout vec4 d) { vec4 was = v, f, g; field(v, d, f, g); v = f; d = g;` + keep + ` }`
	}
	return `
uniform vec4 view;
uniform float given[` + strconv.Itoa(many) + `];
uniform vec4 sides;
uniform ivec2 on;
uniform vec4 start;
uniform float rate;
uniform float rest;
uniform float count;
uniform float edge;
// steps is no constant: a compiler that knew it wrote the equations out sixteen times,
// and the page stood still for as long.
uniform int steps;
float param[` + strconv.Itoa(many) + `];
const vec4 apart = vec4(` + difference + `);
const float least = ` + strconv.FormatFloat(planeLeast, 'e', -1, 64) + `;
` + p.Code.Shader() + forward + `
// gone goes by the bits, as a card need not tell what is no number any more.
bool gone(vec4 v) {
  return any(greaterThanEqual(floatBitsToUint(v) & 0x7fffffffu, uvec4(floatBitsToUint(` + strconv.FormatFloat(math.Sqrt(planeFar), 'e', -1, 64) + `))));
}
// place has the parameters be the pixel's, and says whether there is such a setting.
bool place() {
  vec2 q = (at() + 0.5) * 2.0 / grid.x - 1.0;
  vec2 p = view.xy + view.zw * vec2(q.x, -q.y);
` + set + `  return max(abs(p.x), abs(p.y)) <= 1.0;
}
`
}

// The stage's floats are the state, the difference, and the sum, the weights' and
// whether it has gone.
var planeStageMain = `
uniform int first;
uniform int last;
void main() {
  bool there = place();
  vec4 v = stage(0), d = stage(1), s = stage(2);
  if (first == 0) { v = start; d = apart; s = vec4(0.0, 0.0, there ? 0.0 : 1.0, 0.0); }
  for (int block = first; block < last && s.z == 0.0; block++) {
    for (int i = 0; i < steps; i++) go(v, d);
    if (gone(v)) { s.z = 1.0; break; }
    float grown = max(max(abs(d.x), abs(d.y)), max(abs(d.z), abs(d.w)));
    if (grown > least) { d /= grown; float l = length(d); d /= l; grown *= l; } else { grown = least; d = apart; }
    float part = (float(block * ` + strconv.Itoa(planeBlock) + `) + ` + strconv.Itoa(planeBlock/2) + `.0 - rest) / count;
    if (part > 0.0 && part < 1.0) {
      float weight = exp(4.0 - 1.0 / (part * (1.0 - part)));
      s.x += weight * log(grown);
      s.y += weight;
    }
  }
  next0 = v; next1 = d; next2 = s;
}`

var planeTellMain = `
void main() {
  bool there = place();
  vec4 v = stage(0), d = stage(1), s = stage(2);
  float exponent = s.x / max(s.y, 1e-30) / ` + strconv.Itoa(planeBlock) + `.0;
  float end = ` + strconv.Itoa(EndRound) + `.0;
  if (!there) end = ` + strconv.Itoa(EndNone) + `.0;
  else if (s.z > 0.0) end = ` + strconv.Itoa(EndGone) + `.0;
  else if (exponent > edge) end = ` + strconv.Itoa(EndChaos) + `.0;
  else if (rate != 0.0) { if (exponent < -edge) end = ` + strconv.Itoa(EndSettles) + `.0; }
  else {
    vec4 next = v;
    go(next, d);
    if (dot(next - v, next - v) < ` + strconv.FormatFloat(planeStill, 'e', -1, 64) + ` * (1.0 + dot(v, v))) end = ` + strconv.Itoa(EndSettles) + `.0;
  }
  float part = clamp(exponent / ` + strconv.FormatFloat(planeTold, 'e', -1, 64) + `, -1.0, 1.0);
  part = floor((sign(part) * sqrt(abs(part)) + 1.0) * 32767.0 + 0.5);
  color = vec4(end, floor(part / 256.0), mod(part, 256.0), 255.0) / 255.0;
}`
