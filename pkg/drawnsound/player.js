// Written by internal/workletscript from the Go files of the same names. Do not edit.
"use strict";
const copy = (to, from) => { to.set(from.length > to.length ? from.subarray(0, to.length) : from); };
class Settings {
  constructor() {
    this.Motion = 0;
    this.Seconds = 0;
    this.Position = 0;
    this.Low = 0;
    this.High = 0;
    this.Hertz = false;
    this.Level = 0;
  }
}
class Heard {
  constructor() {
    this.Wide = 0;
    this.High = 0;
    this.Levels = new Float64Array(0);
    this.Loud = new Float32Array(0);
    this.column = new Float32Array(0);
  }
  read(from, to) {
    this.column.fill(0);
    let wide = this.Wide;
    let crossed = 1;
    let way = Math.abs((to - from));
    if ((way < 0.5)) {
      crossed = Math.min((1 + Math.trunc((way * wide))), 64);
    }
    let share = (1 / crossed);
    for (let i = 0, i$n = crossed; i < i$n; i++) {
      let x = Math.min(Math.max((((to - (((to - from) * i) / crossed)) * wide) - 0.5), 0), (wide - 1));
      let x0 = Math.trunc(x);
      let part = (x - x0);
      let a = (x0 * this.High);
      let b = (Math.min((x0 + 1), (this.Wide - 1)) * this.High);
      for (let y = 0, y$n = this.column.length; y < y$n; y++) {
        this.column[y] += Math.fround((share * ((this.Loud[this.Levels[(a + y)]] * (1 - part)) + (this.Loud[this.Levels[(b + y)]] * part))));
      }
    }
  }
  row(up) {
    let y = Math.min(Math.max(((up * this.High) - 0.5), 0), (this.High - 1));
    let y0 = Math.trunc(y);
    let part = (y - y0);
    return ((this.column[y0] * (1 - part)) + (this.column[Math.min((y0 + 1), (this.High - 1))] * part));
  }
}
const blackman = new Float64Array([0.35875, 0.48829, 0.14128, 0.01168]);
class Player {
  constructor() {
    this.rate = 0;
    this.set = null;
    this.run = 0;
    this.at = 0;
    this.was = null;
    this.is = null;
    this.mix = 0;
    this.ladder = new Float64Array(0);
    this.start = new Float64Array(0);
    this.off = new Float64Array(0);
    this.phase = new Float64Array(0);
    this.bin = new Float64Array(0);
    this.kernel = new Float64Array(0);
    this.shape = new Float64Array(0);
    this.cos = new Float64Array(0);
    this.sin = new Float64Array(0);
    this.re = new Float64Array(0);
    this.im = new Float64Array(0);
    this.out = new Float32Array(0);
    this.tail = new Float32Array(0);
    this.taken = 0;
    this.left = 0;
  }
  Set(s) {
    if ((s.Motion === 0)) {
      this.run = 0;
    }
    this.set = s;
  }
  Hear(h) {
    if ((this.is !== null)) {
      this.was = this.is;
      this.mix = 0;
    }
    h.column = new Float32Array(h.High);
    this.is = h;
  }
  Follow(run) {
    this.run = run;
  }
  Run() {
    return this.run;
  }
  At() {
    return this.at;
  }
  resting() {
    return ((this.set === null) || (this.set.Motion === 0));
  }
  Sounding() {
    return (((!this.resting()) || (this.left > 0)) || (this.taken > 0));
  }
  Next(out) {
    for (let i = 0, i$n = out.length; i < i$n; i++) {
      if ((this.taken === 0)) {
        this.frameNext();
      }
      out[i] = this.out[this.taken];
      this.taken++;
      if ((this.taken === 512)) {
        this.taken = 0;
      }
    }
  }
  move() {
    let step = ((512 / this.rate) / Math.max(this.set.Seconds, 0.001));
    if ((this.set.Motion === 2)) {
      this.run -= step;
    } else {
      if ((this.set.Motion !== 4)) {
        this.run += step;
      }
    }
    if (((this.set.Motion === 3) || ((this.set.Motion === 4) && (this.run > 1)))) {
      this.run -= (2 * Math.floor((this.run / 2)));
    } else {
      this.run -= Math.floor(this.run);
    }
    let at = this.run;
    if ((at > 1)) {
      at = (2 - at);
    }
    at += this.set.Position;
    if ((at > 1)) {
      at--;
    }
    return at;
  }
  frameNext() {
    copy(this.out, this.tail);
    this.tail.fill(0);
    this.left = Math.max((this.left - 1), 0);
    if ((this.resting() || (this.is === null))) {
      return;
    }
    let from = this.at;
    this.at = this.move();
    this.is.read(from, this.at);
    if ((this.mix < 1)) {
      this.was.read(from, this.at);
    }
    this.re.fill(0);
    this.im.fill(0);
    if (this.tonesPut()) {
      this.left = 2;
      this.transform();
      for (let i = 0, i$n = 512; i < i$n; i++) {
        this.out[i] += Math.fround((this.re[(1536 + i)] * this.shape[i]));
        this.tail[i] = Math.fround((this.re[i] * this.shape[(512 + i)]));
      }
    }
    this.mix = Math.min((this.mix + ((512 / this.rate) / 0.1)), 1);
  }
  tonesPut() {
    let bins = (2048 / this.rate);
    let first = 0;
    let count = 720;
    let base = ladderPlace(this.set.Low);
    let span = (ladderPlace(this.set.High) - base);
    if ((!this.set.Hertz)) {
      first = Math.max(Math.trunc(Math.ceil((Math.min(base, (base + span)) - 1e-06))), 0);
      count = ((Math.min(Math.trunc(Math.floor((Math.max(base, (base + span)) + 1e-06))), 863) - first) + 1);
    }
    if ((count < 1)) {
      return false;
    }
    let gain = ((this.set.Level * 0.3) * Math.sqrt((2 / count)));
    let sounding = false;
    for (let i = first; (i < (first + count)); i++) {
      let up = 0.5;
      if (this.set.Hertz) {
        up = (((i + 0.5) + this.off[i]) / 720);
      } else {
        if ((span !== 0)) {
          up = ((i - base) / span);
        }
      }
      let bin = (this.ladder[i] * bins);
      if (this.set.Hertz) {
        bin = ((this.set.Low + (up * (this.set.High - this.set.Low))) * bins);
      }
      let turned = (this.phase[i] + ((((this.bin[i] + bin) / 2) * 512) / 2048));
      this.phase[i] = (turned - Math.floor(turned));
      this.bin[i] = bin;
      if ((bin >= 962.56)) {
        continue;
      }
      let loud = this.is.row(up);
      if ((this.mix < 1)) {
        loud = ((loud * this.mix) + (this.was.row(up) * (1 - this.mix)));
      }
      if ((loud === 0)) {
        continue;
      }
      sounding = true;
      this.tonePut(bin, (gain * loud), (6.283185307179586 * (this.phase[i] + this.start[i])));
    }
    return sounding;
  }
  tonePut(bin, loud, turned) {
    let c = (loud * Math.cos(turned));
    let s = (loud * Math.sin(turned));
    for (let b = (Math.ceil(bin) - 4); (b < (bin + 4)); b++) {
      let d = (Math.abs((b - bin)) * 512);
      let j = Math.trunc(d);
      let k = (this.kernel[j] + ((d - j) * (this.kernel[(j + 1)] - this.kernel[j])));
      let at = (Math.trunc(b) & 2047);
      this.re[at] += (c * k);
      this.im[at] += (s * k);
    }
  }
  transform() {
    let re = this.re;
    let im = this.im;
    let j = 0;
    for (let i = 1; (i < 2048); i++) {
      let bit = 1024;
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
    for (let half = 1; (half < 2048); half *= 2) {
      let step = Math.trunc(1024 / half);
      for (let from = 0; (from < 2048); from += (2 * half)) {
        for (let k = 0, k$n = half; k < k$n; k++) {
          let c = this.cos[(k * step)];
          let s = this.sin[(k * step)];
          let a = (from + k);
          let b = (a + half);
          let x = ((re[b] * c) - (im[b] * s));
          let y = ((re[b] * s) + (im[b] * c));
          re[b] = (re[a] - x);
          im[b] = (im[a] - y);
          re[a] += x;
          im[a] += y;
        }
      }
    }
  }
}
function NewPlayer(rate) {
  let p = Object.assign(new Player(), { rate: rate, mix: 1, ladder: new Float64Array(864), start: new Float64Array(864), off: new Float64Array(864), phase: new Float64Array(864), bin: new Float64Array(864), kernel: new Float64Array(2050), shape: new Float64Array(1024), cos: new Float64Array(1024), sin: new Float64Array(1024), re: new Float64Array(2048), im: new Float64Array(2048), out: new Float32Array(512), tail: new Float32Array(512) });
  let random = 1;
  for (let i = 0, i$n = 864; i < i$n; i++) {
    p.ladder[i] = (440 * Math.pow(2, ((i - 432) / 72)));
    random = ((random * 48271) % 2.147483647e+09);
    p.start[i] = (random / 2.147483647e+09);
    random = ((random * 48271) % 2.147483647e+09);
    p.off[i] = (0.6 * ((random / 2.147483647e+09) - 0.5));
  }
  for (let i = 0, i$n = p.kernel.length; i < i$n; i++) {
    let d = (i / 512);
    let v = (blackman[0] * frameSum(d));
    for (let m = 1; (m < 4); m++) {
      v += ((blackman[m] / 2) * (frameSum((d - m)) + frameSum((d + m))));
    }
    p.kernel[i] = v;
  }
  for (let i = 0, i$n = p.shape.length; i < i$n; i++) {
    let n = (i - 512);
    let made = 0;
    for (let m = 0, m$n = blackman.length; m < m$n; m++) {
      made += (blackman[m] * Math.cos((((6.283185307179586 * m) * n) / 2048)));
    }
    p.shape[i] = ((0.5 + (0.5 * Math.cos(((3.141592653589793 * n) / 512)))) / made);
  }
  for (let i = 0, i$n = p.cos.length; i < i$n; i++) {
    p.cos[i] = Math.cos(((6.283185307179586 * i) / 2048));
    p.sin[i] = Math.sin(((6.283185307179586 * i) / 2048));
  }
  return p;
}
function frameSum(d) {
  if ((d === 0)) {
    return 1;
  }
  return ((Math.sin((3.141592653589793 * d)) / Math.tan(((3.141592653589793 * d) / 2048))) / 2048);
}
function ladderPlace(hertz) {
  return ((72 * Math.log2((hertz / 440))) + 432);
}
