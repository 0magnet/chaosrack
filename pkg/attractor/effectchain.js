// Written by internal/workletscript from the Go files of the same names. Do not edit.
"use strict";
const copy = (to, from) => { to.set(from.length > to.length ? from.subarray(0, to.length) : from); };
class block {
  constructor() {
    this.rate = 0;
    this.n = 0;
    this.from = 0;
    this.l = new Float64Array(0);
    this.r = new Float64Array(0);
    this.model = Array.from({ length: 3 }, () => new Float64Array(0));
    this.keys = Array.from({ length: 2 }, () => new Float64Array(0));
    this.chord = new Float64Array(0);
    this.was = new Float64Array(0);
    this.now = new Float64Array(0);
  }
  at(k, i) {
    return (this.was[k] + (((this.now[k] - this.was[k]) * ((this.from + i) + 1)) / 32));
  }
}
class link {
  constructor() {
    this.fx = null;
    this.on = 0;
    this.going = false;
    this.in = false;
    this.ran = 0;
    this.amount = 0;
    this.loud = new leveler();
  }
}
class Chain {
  constructor() {
    this.b = new block();
    this.links = Array.from({ length: 0 }, () => null);
    this.dryL = new Float64Array(0);
    this.dryR = new Float64Array(0);
    this.tick = 0;
    this.resting = false;
    this.glide = 0;
    this.fade = 0;
    this.warm = 0;
    this.feed = 0;
    this.loud = 0;
  }
  Resting(s) {
    return (this.resting && (!s.Up()));
  }
  Ringing() {
    return ((!this.resting) && (this.loud > 0.0001));
  }
  Run(s, sides, l, r) {
    this.loud = 0;
    if (this.Resting(s)) {
      return;
    }
    if (this.resting) {
      this.resting = false;
      this.tick = 0;
      copy(this.b.now, s.Knobs);
    }
    for (let at = 0; (at < l.length); ) {
      if (((this.tick === 0) && (!this.tickStart(s)))) {
        return;
      }
      let n = Math.min((32 - this.tick), (l.length - at));
      this.part(sides, l, r, at, n);
      at += n;
      this.tick = ((this.tick + n) % 32);
    }
  }
  tickStart(s) {
    copy(this.b.was, this.b.now);
    for (let i = 0, i$n = this.b.now.length; i < i$n; i++) {
      this.b.now[i] += ((s.Knobs[i] - this.b.now[i]) * this.glide);
    }
    copy(this.b.chord, s.Chord);
    this.b.from = 0;
    let up = false;
    for (let $i = 0, $i$n = this.links.length; $i < $i$n; $i++) {
      const k = this.links[$i];
      this.b.now[k.on] = s.Knobs[k.on];
      let on = (this.b.now[k.on] > 0.5);
      if ((on && (!k.going))) {
        k.ran = (-32);
        k.loud.out = 0;
        k.loud.in = 0;
        k.fx.start(this.b);
      }
      k.ran = Math.min((k.ran + 32), this.warm);
      k.in = (on && (k.ran === this.warm));
      k.going = (on || (k.amount > 0));
      up = (up || k.going);
    }
    this.resting = (!up);
    return up;
  }
  part(sides, l, r, at, n) {
    let b = this.b;
    b.n = n;
    b.from = this.tick;
    take(b.l, l, at, n);
    take(b.r, r, at, n);
    for (let i = 0, i$n = b.model.length; i < i$n; i++) {
      take(b.model[i], sides.Model[i], at, n);
    }
    for (let i = 0, i$n = b.keys.length; i < i$n; i++) {
      take(b.keys[i], sides.Keys[i], at, n);
    }
    for (let $i = 0, $i$n = this.links.length; $i < $i$n; $i++) {
      const k = this.links[$i];
      if (k.going) {
        this.through(k, b);
      }
    }
    for (let i = 0, i$n = n; i < i$n; i++) {
      l[(at + i)] = Math.fround(b.l[i]);
      r[(at + i)] = Math.fround(b.r[i]);
      this.loud = Math.max(this.loud, Math.abs(b.l[i]), Math.abs(b.r[i]));
    }
  }
  through(k, b) {
    copy(this.dryL, b.l);
    copy(this.dryR, b.r);
    if ((k.ran < this.feed)) {
      for (let i = 0, i$n = b.n; i < i$n; i++) {
        let g = smooth(Math.min(1, (((k.ran + b.from) + i) / this.feed)));
        b.l[i] *= g;
        b.r[i] *= g;
      }
    }
    k.fx.run(b);
    for (let i = 0, i$n = b.n; i < i$n; i++) {
      if (k.in) {
        k.amount = Math.min(1, (k.amount + this.fade));
      } else {
        k.amount = Math.max(0, (k.amount - this.fade));
      }
      let g = k.loud.next(Math.max(Math.abs(this.dryL[i]), Math.abs(this.dryR[i])), Math.max(Math.abs(b.l[i]), Math.abs(b.r[i])));
      b.l[i] = (this.dryL[i] + (k.amount * ((g * b.l[i]) - this.dryL[i])));
      b.r[i] = (this.dryR[i] + (k.amount * ((g * b.r[i]) - this.dryR[i])));
    }
  }
}
function NewChain(rate) {
  let c = Object.assign(new Chain(), { resting: true });
  c.b.rate = rate;
  c.b.l = new Float64Array(32);
  c.b.r = new Float64Array(32);
  for (let i = 0, i$n = c.b.model.length; i < i$n; i++) {
    c.b.model[i] = new Float64Array(32);
  }
  for (let i = 0, i$n = c.b.keys.length; i < i$n; i++) {
    c.b.keys[i] = new Float64Array(32);
  }
  c.b.chord = new Float64Array(6);
  c.b.was = new Float64Array(57);
  c.b.now = new Float64Array(57);
  c.dryL = new Float64Array(32);
  c.dryR = new Float64Array(32);
  c.glide = (1 - Math.exp(((-32) / (0.015 * rate))));
  c.fade = (1 / (0.012 * rate));
  c.warm = Math.trunc((0.03 * rate));
  c.feed = Math.trunc((0.008 * rate));
  c.links = Array.from({ length: 13 }, () => null);
  c.links[0] = newLink(rate, 0, newFilter());
  c.links[1] = newLink(rate, 6, newPhaser());
  c.links[2] = newLink(rate, 12, newFlanger(rate));
  c.links[3] = newLink(rate, 18, newCrusher(rate));
  c.links[4] = newLink(rate, 21, newShifter(rate));
  c.links[5] = newLink(rate, 24, newStutter(rate));
  c.links[6] = newLink(rate, 27, newModel(rate));
  c.links[7] = newLink(rate, 30, newVocoder(rate));
  c.links[8] = newLink(rate, 34, newStrings(rate));
  c.links[9] = newLink(rate, 37, newPitch(rate));
  c.links[10] = newLink(rate, 41, newFreeze(rate));
  c.links[11] = newLink(rate, 44, newGrains(rate));
  c.links[12] = newLink(rate, 51, newTape(rate));
  return c;
}
function newLink(rate, on, fx) {
  let k = Object.assign(new link(), { on: on, fx: fx });
  k.loud.fall = Math.exp(((-1) / (0.25 * rate)));
  k.loud.least = 1;
  return k;
}
function KnobSwitch(i) {
  return (((((((((((((i === 0) || (i === 6)) || (i === 12)) || (i === 18)) || (i === 21)) || (i === 24)) || (i === 27)) || (i === 30)) || (i === 34)) || (i === 37)) || (i === 41)) || (i === 44)) || (i === 51));
}
function take(to, x, at, n) {
  for (let i = 0, i$n = n; i < i$n; i++) {
    let v = 0;
    if ((x.length > 0)) {
      v = x[(at + i)];
    }
    if ((!(v <= 4))) {
      v = 0;
      if (((x.length > 0) && (x[(at + i)] > 0))) {
        v = 4;
      }
    }
    to[i] = Math.max(v, (-4));
  }
}
class Settings {
  constructor() {
    this.Knobs = new Float64Array(57);
    this.Chord = new Float64Array(6);
  }
  Up() {
    for (let i = 0, i$n = this.Knobs.length; i < i$n; i++) {
      if (((this.Knobs[i] > 0.5) && KnobSwitch(i))) {
        return true;
      }
    }
    return false;
  }
}
class Sides {
  constructor() {
    this.Model = Array.from({ length: 3 }, () => new Float32Array(0));
    this.Keys = Array.from({ length: 2 }, () => new Float32Array(0));
  }
}
class leveler {
  constructor() {
    this.in = 0;
    this.out = 0;
    this.fall = 0;
    this.least = 0;
  }
  next(in$, out) {
    this.in = Math.max(in$, (this.in * this.fall));
    this.out = Math.max(out, (this.out * this.fall));
    return Math.min(1, (Math.max(this.least, this.in) / Math.max(this.out, 1e-09)));
  }
}
class ramp {
  constructor() {
    this.was = 0;
    this.now = 0;
  }
  start(v) {
    this.was = v;
    this.now = v;
  }
  next(v) {
    this.was = this.now;
    this.now = v;
  }
  at(i) {
    return (this.was + (((this.now - this.was) * (i + 1)) / 32));
  }
}
class swing {
  constructor() {
    this.phase = 0;
    this.now = 0;
  }
  start(lead) {
    this.phase = 0;
    this.now = Math.sin((6.283185307179586 * lead));
  }
  next(hz, lead, rate) {
    this.phase += ((hz * 32) / rate);
    this.phase -= Math.floor(this.phase);
    this.now = Math.sin((6.283185307179586 * (this.phase + lead)));
  }
}
class line {
  constructor() {
    this.past = new Float32Array(0);
    this.head = 0;
  }
  clear() {
    this.past.fill(0);
    this.head = 0;
  }
  put(x) {
    this.past[this.head] = Math.fround(x);
    this.head++;
    if ((this.head === this.past.length)) {
      this.head = 0;
    }
  }
  back(whole) {
    let i = (this.head - whole);
    if ((i < 0)) {
      i += this.past.length;
    }
    return this.past[i];
  }
  read(late) {
    let whole = Math.trunc(late);
    let f = (late - whole);
    let i = ((this.head - whole) - 2);
    if ((i < 0)) {
      i += this.past.length;
    }
    if (((i + 3) < this.past.length)) {
      return between(f, this.past[(i + 3)], this.past[(i + 2)], this.past[(i + 1)], this.past[i]);
    }
    return between(f, this.back((whole - 1)), this.back(whole), this.back((whole + 1)), this.back((whole + 2)));
  }
}
function newLine(samples) {
  return Object.assign(new line(), { past: new Float32Array((samples + 4)) });
}
function between(f, a, b, c, e) {
  return (b + ((0.5 * f) * ((c - a) + (f * (((((2 * a) - (5 * b)) + (4 * c)) - e) + (f * (((3 * (b - c)) + e) - a)))))));
}
class chance {
  constructor() {
    this.seed = 0;
  }
  next() {
    this.seed = ((this.seed * 16807) % 2.147483647e+09);
    return (this.seed / 2.147483647e+09);
  }
}
function smooth(x) {
  return ((x * x) * (3 - (2 * x)));
}
function semitones(n) {
  return Math.pow(2, (n / 12));
}
function bent(x) {
  x = Math.min(Math.max(x, (-3)), 3);
  return ((x * (27 + (x * x))) / (27 + ((9 * x) * x)));
}
function edgeOf(hz, rate) {
  return Math.tan(((3.141592653589793 * Math.min(Math.max(hz, 20), (0.45 * rate))) / rate));
}
function combGain(back) {
  return (0.5 * Math.sqrt((1 - (back * back))));
}
class fourier {
  constructor() {
    this.size = 0;
    this.cos = new Float64Array(0);
    this.sin = new Float64Array(0);
  }
  transform(re, im) {
    let j = 0;
    for (let i = 1; (i < this.size); i++) {
      let bit = Math.trunc(this.size / 2);
      for (; ((j & bit) !== 0); ) {
        j -= bit;
        bit = Math.trunc(bit / 2);
      }
      j += bit;
      if ((i < j)) {
        {
          const $a = re[j], $b = re[i];
          re[i] = $a;
          re[j] = $b;
        }
        {
          const $a = im[j], $b = im[i];
          im[i] = $a;
          im[j] = $b;
        }
      }
    }
    for (let half = 1; (half < this.size); half *= 2) {
      let step = Math.trunc(this.size / (2 * half));
      for (let k = 0, k$n = half; k < k$n; k++) {
        let c = this.cos[(k * step)];
        let s = this.sin[(k * step)];
        for (let i = k; (i < this.size); i += (2 * half)) {
          let m = (i + half);
          let x = ((re[m] * c) - (im[m] * s));
          let y = ((re[m] * s) + (im[m] * c));
          re[m] = (re[i] - x);
          im[m] = (im[i] - y);
          re[i] += x;
          im[i] += y;
        }
      }
    }
  }
}
function newFourier(size) {
  let f = Object.assign(new fourier(), { size: size, cos: new Float64Array(Math.trunc(size / 2)), sin: new Float64Array(Math.trunc(size / 2)) });
  for (let i = 0, i$n = f.cos.length; i < i$n; i++) {
    f.cos[i] = Math.cos(((6.283185307179586 * i) / size));
    f.sin[i] = (-Math.sin(((6.283185307179586 * i) / size)));
  }
  return f;
}
class filter {
  constructor() {
    this.sweep = new swing();
    this.edge = new ramp();
    this.a = new Float64Array(2);
    this.b = new Float64Array(2);
  }
  start(b) {
    this.sweep.start(0);
    this.a.fill(0);
    this.b.fill(0);
    this.edge.start(this.edgeNow(b));
  }
  edgeNow(b) {
    return edgeOf((b.now[2] * Math.pow(2, ((3 * b.now[5]) * this.sweep.now))), b.rate);
  }
  run(b) {
    if ((b.from === 0)) {
      this.sweep.next(b.now[4], 0, b.rate);
      this.edge.next(this.edgeNow(b));
    }
    for (let i = 0, i$n = b.n; i < i$n; i++) {
      let kind = b.at(1, i);
      let low = Math.max(0, (1 - kind));
      let band = Math.max(0, (1 - Math.abs((kind - 1))));
      let high = Math.max(0, (kind - 1));
      let resonance = b.at(3, i);
      let damp = (2 - (1.9 * resonance));
      let gain = (1 - (0.4 * resonance));
      let g = this.edge.at((b.from + i));
      let whole = (1 / (1 + (g * (g + damp))));
      for (let side = 0, side$n = 2; side < side$n; side++) {
        let x = b.l;
        if ((side === 1)) {
          x = b.r;
        }
        let hp = (((x[i] - ((g + damp) * this.a[side])) - this.b[side]) * whole);
        let bp = ((g * hp) + this.a[side]);
        let lp = ((g * bp) + this.b[side]);
        this.a[side] = ((g * hp) + bp);
        this.b[side] = ((g * bp) + lp);
        x[i] = (gain * (((low * lp) + ((band * damp) * bp)) + (high * hp)));
      }
    }
  }
}
function newFilter() {
  return new filter();
}
class phaser {
  constructor() {
    this.sides = Array.from({ length: 2 }, () => new phaserSide());
  }
  start(b) {
    for (let i = 0, i$n = this.sides.length; i < i$n; i++) {
      let s = this.sides[i];
      s.sweep.start(((b.now[11] / 2) * i));
      s.coef.start(s.coefNow(b));
      s.past.fill(0);
      s.last = 0;
    }
  }
  run(b) {
    this.sides[0].run(b, b.l, 0);
    this.sides[1].run(b, b.r, (b.now[11] / 2));
  }
}
class phaserSide {
  constructor() {
    this.sweep = new swing();
    this.coef = new ramp();
    this.past = new Float64Array(6);
    this.last = 0;
  }
  coefNow(b) {
    let t = edgeOf((b.now[10] * Math.pow(2, ((2 * b.now[8]) * this.sweep.now))), b.rate);
    return ((t - 1) / (t + 1));
  }
  run(b, x, lead) {
    if ((b.from === 0)) {
      this.sweep.next(b.now[7], lead, b.rate);
      this.coef.next(this.coefNow(b));
    }
    for (let i = 0, i$n = b.n; i < i$n; i++) {
      let back = b.at(9, i);
      let a = this.coef.at((b.from + i));
      let in$ = (x[i] + (back * this.last));
      let v = in$;
      for (let k = 0, k$n = 6; k < k$n; k++) {
        let y = ((a * v) + this.past[k]);
        this.past[k] = (v - (a * y));
        v = y;
      }
      this.last = v;
      x[i] = (combGain(back) * (in$ + v));
    }
  }
}
function newPhaser() {
  return new phaser();
}
class flanger {
  constructor() {
    this.sides = Array.from({ length: 2 }, () => new flangerSide());
  }
  start(b) {
    for (let i = 0, i$n = this.sides.length; i < i$n; i++) {
      let s = this.sides[i];
      s.sweep.start(((b.now[17] / 2) * i));
      s.past.clear();
      s.late.start(s.lateNow(b));
    }
  }
  run(b) {
    this.sides[0].run(b, b.l, 0);
    this.sides[1].run(b, b.r, (b.now[17] / 2));
  }
}
class flangerSide {
  constructor() {
    this.sweep = new swing();
    this.past = null;
    this.late = new ramp();
  }
  lateNow(b) {
    return Math.max(2, (((b.now[16] / 1000) * (1 + ((0.95 * b.now[14]) * this.sweep.now))) * b.rate));
  }
  run(b, x, lead) {
    if ((b.from === 0)) {
      this.sweep.next(b.now[13], lead, b.rate);
      this.late.next(this.lateNow(b));
    }
    for (let i = 0, i$n = b.n; i < i$n; i++) {
      let back = b.at(15, i);
      let late = this.past.read(this.late.at((b.from + i)));
      let in$ = (x[i] + (back * late));
      this.past.put(in$);
      x[i] = (combGain(back) * (in$ + late));
    }
  }
}
function newFlanger(rate) {
  let f = new flanger();
  for (let i = 0, i$n = f.sides.length; i < i$n; i++) {
    f.sides[i].past = newLine(Math.trunc((0.025 * rate)));
  }
  return f;
}
class crusher {
  constructor() {
    this.fall = 0;
    this.peak = 0;
    this.due = 0;
    this.heldL = 0;
    this.heldR = 0;
  }
  start(_0_0) {
    this.peak = 0;
    this.due = 1;
  }
  run(b) {
    let steps = Math.pow(2, (b.now[19] - 1));
    for (let i = 0, i$n = b.n; i < i$n; i++) {
      this.peak = Math.max(Math.abs(b.l[i]), Math.abs(b.r[i]), (this.peak * this.fall), 1e-06);
      this.due += (b.now[20] / b.rate);
      if ((this.due >= 1)) {
        this.due -= Math.floor(this.due);
        this.heldL = (stepped((b.l[i] / this.peak), steps) * this.peak);
        this.heldR = (stepped((b.r[i] / this.peak), steps) * this.peak);
      }
      b.l[i] = this.heldL;
      b.r[i] = this.heldR;
    }
  }
}
function newCrusher(rate) {
  return Object.assign(new crusher(), { fall: Math.exp(((-1) / (0.5 * rate))) });
}
function stepped(x, steps) {
  return (Math.floor(((x * steps) + 0.5)) / steps);
}
const shifterStages = new Float64Array([0.47940086558884, 0.8762184935393101, 0.9765975895081994, 0.9974992559355491, 0.16175849836770106, 0.7330289323414906, 0.9453497003291134, 0.9905991566845291]);
class shifter {
  constructor() {
    this.phase = 0;
    this.sides = Array.from({ length: 2 }, () => new shifterSide());
  }
  start(_0_0) {
    this.phase = 0;
    for (let i = 0, i$n = this.sides.length; i < i$n; i++) {
      let p = this.sides[i];
      p.back.clear();
      p.in.fill(0);
      p.out.fill(0);
      p.late = 0;
    }
  }
  run(b) {
    for (let i = 0, i$n = b.n; i < i$n; i++) {
      this.phase += (b.at(22, i) / b.rate);
      this.phase -= Math.floor(this.phase);
      let c = Math.cos((6.283185307179586 * this.phase));
      let q = Math.sin((6.283185307179586 * this.phase));
      let back = b.at(23, i);
      b.l[i] = this.sides[0].next(b.l[i], back, c, q);
      b.r[i] = this.sides[1].next(b.r[i], back, c, q);
    }
  }
}
class shifterSide {
  constructor() {
    this.back = null;
    this.in = new Float64Array(16);
    this.out = new Float64Array(16);
    this.late = 0;
  }
  next(x, back, c, q) {
    x += (back * bent(this.back.back((this.back.past.length - 1))));
    let straight = this.late;
    this.late = this.row(0, x);
    let y = ((straight * c) + (this.row(4, x) * q));
    this.back.put(y);
    return y;
  }
  row(first, x) {
    for (let k = first; (k < (first + 4)); k++) {
      let y = ((shifterStages[k] * (x + this.out[((2 * k) + 1)])) - this.in[((2 * k) + 1)]);
      this.in[((2 * k) + 1)] = this.in[(2 * k)];
      this.in[(2 * k)] = x;
      this.out[((2 * k) + 1)] = this.out[(2 * k)];
      this.out[(2 * k)] = y;
      x = y;
    }
    return x;
  }
}
function newShifter(rate) {
  let s = new shifter();
  for (let i = 0, i$n = s.sides.length; i < i$n; i++) {
    s.sides[i].back = newLine(Math.trunc((0.03 * rate)));
  }
  return s;
}
class stutter {
  constructor() {
    this.l = new Float32Array(0);
    this.r = new Float32Array(0);
    this.join = 0;
    this.size = 0;
    this.laps = 0;
    this.at = 0;
    this.lap = 0;
    this.tailed = false;
    this.tail = 0;
  }
  start(b) {
    this.tailed = false;
    this.take(b);
  }
  take(b) {
    this.at = 0;
    this.lap = 0;
    this.size = Math.min(Math.max(Math.trunc((b.now[25] * b.rate)), (2 * this.join)), ((this.l.length - this.join) - 1));
    this.laps = Math.trunc((b.now[26] + 0.5));
  }
  run(b) {
    for (let i = 0, i$n = b.n; i < i$n; i++) {
      let l = b.l[i];
      let r = b.r[i];
      let tailL = this.l[(this.tail + Math.min(this.at, this.join))];
      let tailR = this.r[(this.tail + Math.min(this.at, this.join))];
      if ((this.lap === 0)) {
        this.l[this.at] = Math.fround(l);
        this.r[this.at] = Math.fround(r);
      } else {
        if (((this.lap === 1) && (this.at <= this.join))) {
          tailL = l;
          tailR = r;
          this.l[(this.size + this.at)] = Math.fround(l);
          this.r[(this.size + this.at)] = Math.fround(r);
        }
        l = this.l[this.at];
        r = this.r[this.at];
      }
      if ((this.tailed && (this.at < this.join))) {
        let w = smooth((this.at / this.join));
        l = (tailL + (w * (l - tailL)));
        r = (tailR + (w * (r - tailR)));
      }
      b.l[i] = l;
      b.r[i] = r;
      this.at++;
      if ((this.at === this.size)) {
        this.lapEnd(b);
      }
    }
  }
  lapEnd(b) {
    this.tail = this.size;
    this.at = 0;
    this.lap++;
    this.tailed = (this.laps > 1);
    if ((this.lap >= this.laps)) {
      this.take(b);
    }
  }
}
function newStutter(rate) {
  let join = Math.trunc((0.004 * rate));
  let most = ((Math.trunc((0.5 * rate)) + join) + 1);
  return Object.assign(new stutter(), { join: join, l: new Float32Array(most), r: new Float32Array(most) });
}
class model {
  constructor() {
    this.fall = 0;
    this.peak = new Float64Array(3);
    this.last = new Float64Array(3);
    this.there = 0;
    this.step = 0;
  }
  start(_0_0) {
    this.peak.fill(0);
    this.there = 0;
  }
  run(b) {
    let hold = (b.now[27] < 0.5);
    for (let i = 0, i$n = b.n; i < i$n; i++) {
      let pair = b.at(29, i);
      let first = Math.max(0, (1 - pair));
      let second = Math.max(0, (1 - Math.abs((pair - 1))));
      let third = Math.max(0, (pair - 1));
      let loud = 0;
      for (let c = 0, c$n = this.peak.length; c < c$n; c++) {
        if ((!hold)) {
          this.last[c] = b.model[c][i];
        }
        let v = Math.abs(this.last[c]);
        this.peak[c] = Math.max(v, (this.peak[c] * this.fall));
        loud = Math.max(loud, this.peak[c]);
      }
      if ((loud > 0.001)) {
        this.there = Math.min(1, (this.there + this.step));
      } else {
        this.there = Math.max(0, (this.there - this.step));
      }
      let x = (this.last[0] / Math.max(this.peak[0], 0.001));
      let y = (this.last[1] / Math.max(this.peak[1], 0.001));
      let z = (this.last[2] / Math.max(this.peak[2], 0.001));
      let depth = (b.at(28, i) * this.there);
      b.l[i] *= (1 + (depth * ((1.5 * (((first * x) + (second * y)) + (third * z))) - 1)));
      b.r[i] *= (1 + (depth * ((1.5 * (((first * y) + (second * z)) + (third * x))) - 1)));
    }
  }
}
function newModel(rate) {
  return Object.assign(new model(), { fall: Math.exp(((-1) / (1 * rate))), step: (1 / (0.012 * rate)) });
}
class vocoder {
  constructor() {
    this.heard = Array.from({ length: 16 }, () => new band());
    this.left = Array.from({ length: 16 }, () => new band());
    this.right = Array.from({ length: 16 }, () => new band());
    this.loud = new Float64Array(16);
    this.saws = new Float64Array(6);
    this.keysFall = 0;
    this.keysPeak = 0;
    this.keysIn = 0;
    this.power = 0;
    this.step = 0;
  }
  start(_0_0) {
    for (let i = 0, i$n = 16; i < i$n; i++) {
      this.heard[i].clear();
      this.left[i].clear();
      this.right[i].clear();
    }
    this.loud.fill(0);
    this.keysPeak = 0;
    this.keysIn = 0;
    this.power = 0;
  }
  run(b) {
    let share = (1 - Math.exp(((-1) / (Math.max(b.now[32], 0.001) * b.rate))));
    for (let i = 0, i$n = b.n; i < i$n; i++) {
      let x = ((b.l[i] + b.r[i]) / 2);
      let saw = this.sawNext(b);
      let kl = b.keys[0][i];
      let kr = b.keys[1][i];
      this.keysPeak = Math.max(Math.abs(kl), Math.abs(kr), (this.keysPeak * this.keysFall));
      if ((this.keysPeak > 0.0001)) {
        this.keysIn = Math.min(1, (this.keysIn + this.step));
      } else {
        this.keysIn = Math.max(0, (this.keysIn - this.step));
      }
      let keys = (this.keysIn / Math.max(this.keysPeak, 0.0001));
      kl = ((kl * keys) + (saw * (1 - this.keysIn)));
      kr = ((kr * keys) + (saw * (1 - this.keysIn)));
      this.power += (((((kl * kl) + (kr * kr)) / 2) - this.power) * this.step);
      let gain = (0.25 / Math.sqrt((this.power + 0.0001)));
      kl *= gain;
      kr *= gain;
      let formant = b.at(31, i);
      let l = 0;
      let r = 0;
      let tilt = 1;
      for (let k = 0, k$n = 16; k < k$n; k++) {
        this.loud[k] += ((Math.abs(this.heard[k].next(x)) - this.loud[k]) * share);
        let g = (this.loudAt((k - formant)) * tilt);
        l += (this.left[k].next(kl) * g);
        r += (this.right[k].next(kr) * g);
        tilt *= 1.13;
      }
      let mix = b.at(33, i);
      b.l[i] += (mix * ((14 * l) - b.l[i]));
      b.r[i] += (mix * ((14 * r) - b.r[i]));
    }
  }
  loudAt(k) {
    if (((k <= (-1)) || (k >= 16))) {
      return 0;
    }
    let low = Math.trunc(Math.floor(k));
    let f = (k - low);
    let y = 0;
    if ((low >= 0)) {
      y = ((1 - f) * this.loud[low]);
    }
    if (((low + 1) < 16)) {
      y += (f * this.loud[(low + 1)]);
    }
    return y;
  }
  sawNext(b) {
    let y = 0;
    for (let k = 0, k$n = this.saws.length; k < k$n; k++) {
      let step = (b.chord[k] / b.rate);
      if ((step <= 0)) {
        continue;
      }
      let p = (this.saws[k] + step);
      p -= Math.floor(p);
      this.saws[k] = p;
      let s = ((2 * p) - 1);
      if ((p < step)) {
        let t = (p / step);
        s -= (((2 * t) - (t * t)) - 1);
      } else {
        if ((p > (1 - step))) {
          let t = ((p - 1) / step);
          s -= (((t * t) + (2 * t)) + 1);
        }
      }
      y += s;
    }
    return (y / 6);
  }
}
class band {
  constructor() {
    this.in = 0;
    this.pole1 = 0;
    this.pole2 = 0;
    this.x1 = 0;
    this.x2 = 0;
    this.y1 = 0;
    this.y2 = 0;
    this.z1 = 0;
    this.z2 = 0;
  }
  tune(hz, rate) {
    let w = ((6.283185307179586 * hz) / rate);
    let alpha = (Math.sin(w) / 10);
    this.in = (alpha / (1 + alpha));
    this.pole1 = ((2 * Math.cos(w)) / (1 + alpha));
    this.pole2 = ((-(1 - alpha)) / (1 + alpha));
  }
  clear() {
    this.x1 = 0;
    this.x2 = 0;
    this.y1 = 0;
    this.y2 = 0;
    this.z1 = 0;
    this.z2 = 0;
  }
  next(x) {
    let y = (((this.in * (x - this.x2)) + (this.pole1 * this.y1)) + (this.pole2 * this.y2));
    this.x2 = this.x1;
    this.x1 = x;
    let z = (((this.in * (y - this.y2)) + (this.pole1 * this.z1)) + (this.pole2 * this.z2));
    this.y2 = this.y1;
    this.y1 = y;
    this.z2 = this.z1;
    this.z1 = z;
    return z;
  }
}
function newVocoder(rate) {
  let v = Object.assign(new vocoder(), { keysFall: Math.exp(((-1) / (0.3 * rate))), step: (1 / (0.02 * rate)) });
  let top = Math.min(7600, (0.4 * rate));
  for (let i = 0, i$n = 16; i < i$n; i++) {
    let hz = (110 * Math.pow((top / 110), (i / 15)));
    v.heard[i].tune(hz, rate);
    v.left[i].tune(hz, rate);
    v.right[i].tune(hz, rate);
  }
  return v;
}
class strings {
  constructor() {
    this.rung = Array.from({ length: 6 }, () => null);
    this.step = 0;
    this.loud = new leveler();
  }
  start(_0_0) {
    this.loud.in = 0;
    this.loud.out = 0;
    for (let $i = 0, $i$n = this.rung.length; $i < $i$n; $i++) {
      const k = this.rung[$i];
      k.hz = 0;
      k.up = 0;
      k.past.clear();
      k.last = 0;
    }
  }
  run(b) {
    for (let i = 0, i$n = this.rung.length; i < i$n; i++) {
      const k = this.rung[i];
      k.tune(b, b.chord[i]);
    }
    this.loud.fall = Math.pow(0.001, (1 / (b.rate * Math.max(b.now[35], 0.05))));
    for (let i = 0, i$n = b.n; i < i$n; i++) {
      let x = ((b.l[i] + b.r[i]) / 2);
      let in$ = Math.max(Math.abs(b.l[i]), Math.abs(b.r[i]));
      let l = (0.35 * b.l[i]);
      let r = (0.35 * b.r[i]);
      for (let m = 0, m$n = this.rung.length; m < m$n; m++) {
        const k = this.rung[m];
        if ((k.hz === 0)) {
          continue;
        }
        if ((k.hz === b.chord[m])) {
          k.up = Math.min(1, (k.up + this.step));
        } else {
          k.up = Math.max(0, (k.up - this.step));
        }
        let y = (k.next(x) * k.up);
        l += (y * k.toL);
        r += (y * k.toR);
      }
      let held = this.loud.next((1.5 * in$), Math.max(Math.abs(l), Math.abs(r)));
      b.l[i] = (l * held);
      b.r[i] = (r * held);
    }
  }
}
class resonator {
  constructor() {
    this.past = null;
    this.hz = 0;
    this.up = 0;
    this.late = 0;
    this.last = 0;
    this.round = 0;
    this.in = 0;
    this.toL = 0;
    this.toR = 0;
    this.damping = 0;
  }
  tune(b, hz) {
    if (((this.up === 0) && (this.hz !== hz))) {
      this.hz = hz;
      this.past.clear();
      this.last = 0;
    }
    if ((this.hz === 0)) {
      return;
    }
    this.round = Math.pow(0.001, (1 / (Math.max(this.hz, 25) * Math.max(b.now[35], 0.05))));
    this.damping = (0.5 * (1 - b.now[36]));
    this.late = ((b.rate / Math.max(this.hz, 25)) - this.damping);
    this.in = (0.8 * Math.sqrt((1 - (this.round * this.round))));
  }
  next(x) {
    let y = this.past.read(this.late);
    let round = (y + (this.damping * (this.last - y)));
    this.last = y;
    this.past.put(((this.in * x) + (this.round * round)));
    return y;
  }
}
function newStrings(rate) {
  let s = Object.assign(new strings(), { step: (1 / (0.006 * rate)) });
  for (let i = 0, i$n = s.rung.length; i < i$n; i++) {
    let at = (1.5707963267948966 * (0.15 + ((0.7 * i) / 5)));
    s.rung[i] = Object.assign(new resonator(), { past: newLine(Math.trunc((rate / 25))), toL: Math.cos(at), toR: Math.sin(at) });
  }
  return s;
}
class pitch {
  constructor() {
    this.l = null;
    this.r = null;
    this.both = null;
    this.voices = Array.from({ length: 2 }, () => new pitchVoice());
    this.join = 0;
    this.held = 0;
    this.reach = 0;
    this.likely = 0;
  }
  near(ratio) {
    return ((steep(ratio) * this.join) + 4);
  }
  far(ratio) {
    return (this.near(ratio) + (steep(ratio) * this.held));
  }
  start(_0_0) {
    this.l.clear();
    this.r.clear();
    this.both.clear();
    for (let i = 0, i$n = this.voices.length; i < i$n; i++) {
      this.voices[i].late = this.near(1);
      this.voices[i].joining = 0;
    }
  }
  run(b) {
    let tune = semitones(b.now[38]);
    let harmony = semitones(((b.now[38] * (1 - b.now[40])) + b.now[39]));
    for (let i = 0, i$n = b.n; i < i$n; i++) {
      this.l.put(b.l[i]);
      this.r.put(b.r[i]);
      this.both.put((b.l[i] + b.r[i]));
      let second = Math.min(1, Math.abs(b.at(39, i)));
      let gain = (1 / Math.sqrt((1 + (second * second))));
      this.move(this.voices[0], tune);
      this.move(this.voices[1], harmony);
      b.l[i] = (gain * (this.voices[0].read(this.l, this.join) + (second * this.voices[1].read(this.l, this.join))));
      b.r[i] = (gain * (this.voices[0].read(this.r, this.join) + (second * this.voices[1].read(this.r, this.join))));
    }
  }
  move(v, ratio) {
    v.late = Math.max(1, ((v.late + 1) - ratio));
    v.before = Math.max(1, ((v.before + 1) - ratio));
    if ((v.joining > 0)) {
      v.joining--;
      return;
    }
    if ((v.late < this.near(ratio))) {
      v.jump(this, (this.far(ratio) - this.reach));
    } else {
      if ((v.late > this.far(ratio))) {
        v.jump(this, this.near(ratio));
      }
    }
  }
  unlike(a, b, most) {
    let d = 0;
    for (let i = 0; ((i < this.likely) && (d < most)); i += 4) {
      d += Math.abs((this.both.back((a + i)) - this.both.back((b + i))));
    }
    return d;
  }
}
class pitchVoice {
  constructor() {
    this.late = 0;
    this.before = 0;
    this.joining = 0;
  }
  jump(p, from) {
    this.before = this.late;
    this.joining = p.join;
    let here = Math.trunc(this.late);
    let first = Math.trunc(from);
    let best = first;
    let least = p.unlike(here, best, 1e+30);
    for (let at = (first + 2); (at < (first + p.reach)); at += 2) {
      {
        let d = p.unlike(here, at, least);
        if ((d < least)) {
          least = d;
          best = at;
        }
      }
    }
    {
      let d = p.unlike(here, (best + 1), least);
      if ((d < least)) {
        best++;
      }
    }
    this.late = ((best + this.late) - here);
  }
  read(past, join) {
    let y = past.read(this.late);
    if ((this.joining > 0)) {
      let w = smooth((this.joining / join));
      y += (w * (past.read(this.before) - y));
    }
    return y;
  }
}
function newPitch(rate) {
  let p = Object.assign(new pitch(), { join: Math.trunc((0.01 * rate)), reach: Math.trunc((rate / 60)), likely: Math.trunc((0.006 * rate)) });
  p.held = (0.045 * rate);
  let size = ((((Math.trunc(p.far(4)) + Math.trunc(p.near(4))) + p.reach) + p.likely) + 8);
  p.l = newLine(size);
  p.r = newLine(size);
  p.both = newLine(size);
  return p;
}
function steep(ratio) {
  return Math.max(1, Math.abs((1 - ratio)));
}
class freeze {
  constructor() {
    this.size = 0;
    this.hop = 0;
    this.fft = null;
    this.window = new Float64Array(0);
    this.l = null;
    this.r = null;
    this.since = 0;
    this.peak = 0;
    this.held = false;
    this.in = 0;
    this.step = 0;
    this.due = 0;
    this.re = new Float64Array(0);
    this.im = new Float64Array(0);
    this.re2 = new Float64Array(0);
    this.im2 = new Float64Array(0);
    this.partsL = null;
    this.partsR = null;
    this.outL = new Float64Array(0);
    this.outR = new Float64Array(0);
    this.at = 0;
  }
  start(_0_0) {
    this.since = 0;
    this.peak = 0;
    this.held = false;
    this.in = 0;
    this.due = 0;
    this.at = 0;
    this.outL.fill(0);
    this.outR.fill(0);
  }
  run(b) {
    let every = b.now[42];
    for (let i = 0, i$n = b.n; i < i$n; i++) {
      this.l.put(b.l[i]);
      this.r.put(b.r[i]);
      this.since++;
      this.peak = Math.max(Math.abs(b.l[i]), Math.abs(b.r[i]), (this.peak * (1 - this.step)));
      let full = ((this.since >= (this.size + this.hop)) && (this.peak > 0.001));
      if ((full && ((!this.held) || ((every >= 0.05) && (this.since >= (every * b.rate)))))) {
        this.take();
      }
      if ((!this.held)) {
        continue;
      }
      if ((this.due === 0)) {
        this.play();
        this.due = this.hop;
      }
      this.due--;
      this.in = Math.min(1, (this.in + this.step));
      let mix = (b.at(43, i) * smooth(this.in));
      b.l[i] += (mix * (this.outL[this.at] - b.l[i]));
      b.r[i] += (mix * (this.outR[this.at] - b.r[i]));
      this.outL[this.at] = 0;
      this.outR[this.at] = 0;
      this.at++;
      if ((this.at === this.size)) {
        this.at = 0;
      }
    }
  }
  take() {
    this.held = true;
    this.since = 0;
    this.spectrum(this.re2, this.im2, (this.size + this.hop));
    this.spectrum(this.re, this.im, this.size);
    for (let k = 0, k$n = this.partsL.re.length; k < k$n; k++) {
      let m = ((this.size - k) % this.size);
      this.partsL.take(k, ((this.re2[k] + this.re2[m]) / 2), ((this.im2[k] - this.im2[m]) / 2), ((this.re[k] + this.re[m]) / 2), ((this.im[k] - this.im[m]) / 2));
      this.partsR.take(k, ((this.im2[k] + this.im2[m]) / 2), ((this.re2[m] - this.re2[k]) / 2), ((this.im[k] + this.im[m]) / 2), ((this.re[m] - this.re[k]) / 2));
    }
  }
  spectrum(re, im, late) {
    for (let i = 0, i$n = this.size; i < i$n; i++) {
      re[i] = (this.window[i] * this.l.back((late - i)));
      im[i] = (this.window[i] * this.r.back((late - i)));
    }
    this.fft.transform(re, im);
  }
  play() {
    let l = this.partsL;
    let r = this.partsR;
    let half = Math.trunc(this.size / 2);
    for (let k = 0, k$n = (half + 1); k < k$n; k++) {
      l.next(k);
      r.next(k);
      if (((k === 0) || (k === half))) {
        this.re[k] = l.re[k];
        this.im[k] = r.re[k];
        continue;
      }
      this.re[k] = (l.re[k] - r.im[k]);
      this.im[k] = (l.im[k] + r.re[k]);
      this.re[(this.size - k)] = (l.re[k] + r.im[k]);
      this.im[(this.size - k)] = (r.re[k] - l.im[k]);
    }
    this.fft.transform(this.im, this.re);
    let gain = (1 / (1.5 * this.size));
    for (let i = 0, i$n = this.size; i < i$n; i++) {
      let at = ((this.at + i) % this.size);
      this.outL[at] += ((gain * this.window[i]) * this.re[i]);
      this.outR[at] += ((gain * this.window[i]) * this.im[i]);
    }
  }
}
class partials {
  constructor() {
    this.re = new Float64Array(0);
    this.im = new Float64Array(0);
    this.turnRe = new Float64Array(0);
    this.turnIm = new Float64Array(0);
  }
  take(k, wasRe, wasIm, re, im) {
    this.re[k] = re;
    this.im[k] = im;
    let x = ((re * wasRe) + (im * wasIm));
    let y = ((im * wasRe) - (re * wasIm));
    let size = Math.sqrt(((x * x) + (y * y)));
    if ((size < 1e-12)) {
      this.turnRe[k] = 1;
      this.turnIm[k] = 0;
      return;
    }
    this.turnRe[k] = (x / size);
    this.turnIm[k] = (y / size);
  }
  next(k) {
    let re = ((this.re[k] * this.turnRe[k]) - (this.im[k] * this.turnIm[k]));
    this.im[k] = ((this.re[k] * this.turnIm[k]) + (this.im[k] * this.turnRe[k]));
    this.re[k] = re;
  }
}
function newPartials(n) {
  return Object.assign(new partials(), { re: new Float64Array(n), im: new Float64Array(n), turnRe: new Float64Array(n), turnIm: new Float64Array(n) });
}
function newFreeze(rate) {
  let size = 256;
  for (; (size < (0.08 * rate)); ) {
    size *= 2;
  }
  let f = Object.assign(new freeze(), { size: size, hop: Math.trunc(size / 4), fft: newFourier(size), step: (1 / (0.08 * rate)) });
  f.window = new Float64Array(size);
  for (let i = 0, i$n = f.window.length; i < i$n; i++) {
    f.window[i] = (0.5 - (0.5 * Math.cos(((6.283185307179586 * i) / size))));
  }
  f.l = newLine((size + f.hop));
  f.r = newLine((size + f.hop));
  f.re = new Float64Array(size);
  f.im = new Float64Array(size);
  f.re2 = new Float64Array(size);
  f.im2 = new Float64Array(size);
  f.partsL = newPartials((Math.trunc(size / 2) + 1));
  f.partsR = newPartials((Math.trunc(size / 2) + 1));
  f.outL = new Float64Array(size);
  f.outR = new Float64Array(size);
  return f;
}
class grains {
  constructor() {
    this.l = null;
    this.r = null;
    this.grains = Array.from({ length: 24 }, () => new grain());
    this.luck = new chance();
    this.due = 0;
  }
  start(_0_0) {
    this.l.clear();
    this.r.clear();
    for (let i = 0, i$n = this.grains.length; i < i$n; i++) {
      this.grains[i].size = 0;
    }
    this.luck.seed = 2.0261225e+07;
    this.due = 0;
  }
  run(b) {
    let density = Math.max(b.now[46], 0.5);
    let gain = (1.4 / Math.sqrt(Math.max(1, ((density * b.now[45]) / 1000))));
    for (let i = 0, i$n = b.n; i < i$n; i++) {
      this.l.put(b.l[i]);
      this.r.put(b.r[i]);
      this.due--;
      if ((this.due <= 0)) {
        this.due += ((b.rate / density) * (0.5 + this.luck.next()));
        this.begin(b);
      }
      let l = 0;
      let r = 0;
      for (let k = 0, k$n = this.grains.length; k < k$n; k++) {
        let p = this.grains[k];
        if ((p.at >= p.size)) {
          continue;
        }
        let w = (p.at / p.size);
        w = ((4 * w) * (1 - w));
        w *= w;
        l += ((w * p.toL) * this.l.read(p.late));
        r += ((w * p.toR) * this.r.read(p.late));
        p.late += (1 - p.run);
        p.at++;
      }
      let mix = b.at(49, i);
      b.l[i] += (mix * ((gain * l) - b.l[i]));
      b.r[i] += (mix * ((gain * r) - b.r[i]));
    }
  }
  begin(b) {
    for (let k = 0, k$n = this.grains.length; k < k$n; k++) {
      let p = this.grains[k];
      if ((p.at < p.size)) {
        continue;
      }
      p.at = 0;
      p.size = Math.trunc(((b.now[45] / 1000) * b.rate));
      p.run = semitones(b.now[48]);
      p.late = ((3 + (Math.max(0, (p.run - 1)) * p.size)) + (((this.luck.next() * b.now[47]) * 1.5) * b.rate));
      let side = (1.5707963267948966 * (0.5 + (b.now[50] * (this.luck.next() - 0.5))));
      p.toL = (1.4142135623730951 * Math.cos(side));
      p.toR = (1.4142135623730951 * Math.sin(side));
      return;
    }
  }
}
class grain {
  constructor() {
    this.at = 0;
    this.size = 0;
    this.late = 0;
    this.run = 0;
    this.toL = 0;
    this.toR = 0;
  }
}
function newGrains(rate) {
  let size = (Math.trunc((2.1 * rate)) + 8);
  return Object.assign(new grains(), { l: newLine(size), r: newLine(size) });
}
class tape {
  constructor() {
    this.l = null;
    this.r = null;
    this.slow = new swing();
    this.quick = new swing();
    this.wobble = new ramp();
    this.speed = 0;
    this.late = 0;
    this.before = 0;
    this.joining = 0;
    this.join = 0;
    this.rest = 0;
    this.filled = 0;
  }
  start(_0_0) {
    this.l.clear();
    this.r.clear();
    this.slow.start(0);
    this.quick.start(0);
    this.wobble.start(0);
    this.speed = 1;
    this.late = this.rest;
    this.joining = 0;
    this.filled = 0;
  }
  run(b) {
    if ((b.from === 0)) {
      this.slow.next(b.now[53], 0, b.rate);
      this.quick.next((b.now[53] * 7.3), 0, b.rate);
      this.wobble.next((((0.004 * b.rate) * b.now[52]) * ((0.94 * this.slow.now) + (0.06 * this.quick.now))));
    }
    let seconds = Math.min(Math.max(b.now[54], 0.05), 2);
    let to = 1;
    let step = (1 / (0.12 * b.rate));
    if ((b.now[55] > 0.5)) {
      to = 0;
      step = (1 / (seconds * b.rate));
    } else {
      if ((b.now[56] > 0.5)) {
        to = (-1);
      }
    }
    let piece = (this.rest + ((2 * seconds) * b.rate));
    for (let i = 0, i$n = b.n; i < i$n; i++) {
      this.l.put(b.l[i]);
      this.r.put(b.r[i]);
      if ((this.speed < to)) {
        this.speed = Math.min(to, (this.speed + step));
      } else {
        this.speed = Math.max(to, (this.speed - step));
      }
      this.filled = Math.min((this.filled + 1), this.l.past.length);
      this.move(to, Math.min(piece, Math.max((this.rest + 1), (this.filled - this.rest))));
      let wobble = this.wobble.at((b.from + i));
      let l = this.l.read((this.late + wobble));
      let r = this.r.read((this.late + wobble));
      if ((this.joining > 0)) {
        let w = smooth((this.joining / this.join));
        l += (w * (this.l.read((this.before + wobble)) - l));
        r += (w * (this.r.read((this.before + wobble)) - r));
      }
      let g = smooth(Math.min(1, (4 * Math.abs(this.speed))));
      b.l[i] = (g * l);
      b.r[i] = (g * r);
    }
  }
  move(to, piece) {
    this.late += (1 - this.speed);
    this.before += (1 - this.speed);
    if ((this.joining > 0)) {
      this.joining--;
      return;
    }
    if ((this.speed === 0)) {
      this.late = this.rest;
      return;
    }
    if (((this.late > piece) || (((this.speed === 1) && (to === 1)) && (this.late > (this.rest + 1))))) {
      this.before = this.late;
      this.late = this.rest;
      this.joining = this.join;
    }
  }
}
function newTape(rate) {
  let size = (Math.trunc((5 * rate)) + 8);
  return Object.assign(new tape(), { l: newLine(size), r: newLine(size), join: Math.trunc((0.03 * rate)), rest: (0.012 * rate) });
}
