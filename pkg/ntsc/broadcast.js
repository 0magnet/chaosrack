// Every number between the passes is a 32 bit float kept as its bits, which any WebGL 2 can draw to.
const head = `#version 300 es
precision highp float;
precision highp int;
precision highp usampler2D;
uniform vec4 s[6];
const int LINES = 525, LONG = 910, HALF = 455, FRAME = LINES * LONG, BIN = 13, BINS = 70;
const float MICRO = 14.318182, FROM = 9.2 * MICRO, WIDE = 910. - 1.5 * MICRO - FROM, SPAN = 92.5, BURST = 76.;
const float QUARTER[4] = float[4](0., 1., 0., -1.);
int phase(int n, int i) { return (2 * n + i + 2 * int(s[2].y)) & 3; }
// Sample i of line n, i up to a line off its ends.
float at(usampler2D t, int n, int i) {
	if (i < 0) { i += LONG; n--; } else if (i >= LONG) { i -= LONG; n++; }
	return uintBitsToFloat(texelFetch(t, ivec2(i, n < 0 ? n + LINES : n >= LINES ? n - LINES : n), 0).r);
}
vec4 four(usampler2D t, int x, int y) { return uintBitsToFloat(texelFetch(t, ivec2(x, y), 0)); }
`;
const bits = head + "uniform usampler2D a, b;\nout uvec4 o;\n#define P ivec2(gl_FragCoord.xy)\n";
const send = head + `
uniform sampler2D a;
out uvec4 o;
float edge(float t, float wide) { return .5 + .5 * sin(3.14159265 * clamp(t / wide, -.5, .5)); }
float pulse(float t, float len, float wide) { return edge(t, wide) * (1. - edge(t - len, wide)); }
const float EDGE = .14 * MICRO / .5903;
float syncAt(int h, float t) {
	h = h % (2 * LINES);
	int q = h % LINES;
	float len = q >= 6 && q < 12 ? 455. - 4.7 * MICRO : q < 18 ? 2.3 * MICRO : h % 2 == 0 ? 4.7 * MICRO : 0.;
	return len > 0. ? pulse(t, len, EDGE) : 0.;
}
vec3 color(float i, float v) { return texture(a, vec2((i - FROM) / WIDE, v)).rgb; }
float luma(vec3 c) { return dot(c, vec3(.299, .587, .114)); }
void main() {
	int n = int(gl_FragCoord.y), i = int(gl_FragCoord.x);
	float x = float(i), v = 0.;
	if (i < HALF) v += syncAt(2 * n, x);
	if (i >= HALF - 4) v += syncAt(2 * n + 1, x - 455.);
	if (i >= LONG - 4) v += syncAt(2 * n + 2, x - 910.);
	v *= -40.;
	int p = phase(n, i);
	float sine = QUARTER[p], cosine = QUARTER[(p + 1) & 3];
	if (2 * n % LINES >= 18) v -= 20. * pulse(x - BURST, 36., .3 * MICRO / .5903) * (sine * s[1].z - cosine * s[1].w);
	int row = n >= 283 ? 2 * (n - 283) + 1 : n >= 20 && n < 263 ? 2 * (n - 20) : -1;
	if (row >= 0 && i >= 129 && i < 892) {
		float down = 1. - (float(row) + .5) / 484.;
		float taps[6] = float[6](TAPS);
		vec3 c = taps[0] * color(x, down);
		for (int k = 1; k < 6; k++) c += taps[k] * (color(x - float(k), down) + color(x + float(k), down));
		float y = luma(c), shown = edge(x - FROM, EDGE) * (1. - edge(x - FROM - WIDE, EDGE));
		if (row == 484) shown *= 1. - edge(x - FROM - WIDE + 455., EDGE);
		y = (luma(color(x - .25, down)) + luma(color(x + .25, down))) / 2. + .492111 * (c.b - y) * sine + .877283 * (c.r - y) * cosine;
		v += shown * (7.5 + SPAN * y);
	}
	o.r = floatBitsToUint(v);
}`;
const mix = bits + `
float noise(uint k) {
	uint x = k * 747796405u + 2891336453u;
	x = ((x >> ((x >> 28u) + 4u)) ^ x) * 277803737u;
	x = (x >> 22u) ^ x;
	return (float((x & 255u) + (x >> 8u & 255u) + (x >> 16u & 255u) + (x >> 24u)) - 510.) / 147.8;
}
void main() {
	float v = at(a, P.y, P.x);
	if (s[0].z != 0.) {
		int late = P.x - int(s[0].w);
		v = (v + s[0].z * mix(at(a, P.y, late), at(a, P.y, late - 1), fract(s[0].w))) / (1. + s[0].z);
	}
	if (s[0].y > 0.) {
		uint k = uint(s[2].z) * uint(FRAME) + uint(P.y * LONG + P.x);
		v += s[0].y * (noise(k - 1u) + 2. * noise(k) + noise(k + 1u)) / 4. / (1. + s[0].z);
	}
	o.r = floatBitsToUint(v);
}`;
const filter = bits + `
void main() {
	float v = s[3].x * at(a, P.y, P.x);
	for (int i = 1; i < 12; i++) v += s[3 + i / 4][i % 4] * (at(a, P.y, P.x - i) + at(a, P.y, P.x + i));
	o.r = floatBitsToUint(v);
}`;
const separate = bits + `
void main() {
	float x[29], sum = 0., was = 0.;
	for (int i = 0; i < 29; i++) x[i] = at(a, P.y, P.x * BIN + i - 9);
	for (int i = 0; i < 16; i++) sum += x[i];
	was = clamp((-20. - sum / 16.) / 10. + .5, 0., 1.);
	vec3 to = vec3(0);
	for (int i = 0; i < BIN; i++) {
		sum += x[i + 16] - x[i];
		float now = clamp((-20. - sum / 16.) / 10. + .5, 0., 1.), rise = max(now - was, 0.);
		was = now;
		to += vec3(rise, rise * float(P.x * BIN + i), now);
	}
	o = floatBitsToUint(vec4(to, 0));
}`;
const add = bits + `
void main() {
	vec4 sum = vec4(0);
	for (int i = 0; i < P.x; i++) sum += four(a, i, P.y);
	o = floatBitsToUint(sum);
}`;
const oscillate = bits + `
uniform float begun;
vec2 binsTo(int n, int i, int first) {
	int m = (i + 2 * BINS) / BINS - 2;
	vec2 c = four(a, i - m * BINS, (n + m + LINES) % LINES).xy;
	c.y += float(m * LONG) * c.x;
	if (m > first) {
		vec2 all = four(a, BINS, (n + first + LINES) % LINES).xy;
		c += vec2(all.x, all.y + float(first * LONG) * all.x);
	}
	return c;
}
int bin(float x) { return int(floor(x / 13. + .5)); }
float compare(int n, float late) {
	late += 1.;
	const float END = 48., BACK = END / (455. - END);
	int from = bin(late - 455.), first = (from + 2 * BINS) / BINS - 2;
	vec2 c0 = binsTo(n, from, first), c1 = binsTo(n, bin(late - END), first), c2 = binsTo(n, bin(late + END), first), c3 = binsTo(n, from + BINS, first);
	float off = -BACK * ((455. - late) * (c1.x - c0.x) + c1.y - c0.y);
	off += c2.y - c1.y - late * (c2.x - c1.x);
	off += BACK * ((455. + late) * (c3.x - c2.x) - c3.y + c2.y);
	return clamp(off, -END, END);
}
void main() {
	vec4 v = begun > 0. ? four(b, 0, LINES) : vec4(0, 0, 0, TOP + 242.5);
	for (int n = 0; n < P.y; n++) {
		float off = compare(n, v.x);
		v.y += (off - v.y) / 15.;
		v.x += s[1].x + .2 * off + .42 * v.y;
		v.x += v.x < -455. ? 910. : v.x > 455. ? -910. : 0.;
		float first = four(a, BINS / 2, n).z, all = four(a, BINS, n).z;
		for (int h = 0; h < 2; h++) {
			float was = v.z;
			v.z += .35 * ((h == 0 ? first : all - first) / 455. - was);
			if (was < .5 && v.z >= .5) {
				float part = (.5 - was) / (v.z - was) / 2.;
				if (v.w + part >= s[1].y * .88) v.w = -part;
			}
			v.w += .5;
			if (v.w >= s[1].y) v.w -= s[1].y;
		}
	}
	o = floatBitsToUint(v);
}`;
// a is what arrived and b the oscillators.
const gate = bits + `
void main() {
	int from = int(floor(four(b, 0, P.y).x + .5)) + 84;
	vec2 c = vec2(0);
	for (int i = from; i < from + 20; i++) {
		int p = phase(P.y, i);
		c += at(a, P.y, i) * vec2(QUARTER[p], QUARTER[(p + 1) & 3]);
	}
	o = floatBitsToUint(vec4(c / 200., 0, 0));
}`;
// a is the bursts and b the oscillators. The first four are the runs of lines, and the last what a color is turned by.
const sum = bits + `
void main() {
	if (P.x == 4) {
		vec3 c = vec3(0);
		for (int n = 0; n < LINES; n++) { vec2 one = four(a, 0, n).xy; c += vec3(one, dot(one, one)); }
		c /= 507.;
		float power = dot(c.xy, c.xy);
		float len = max(sqrt(power), 1e-6), shown = smoothstep(.1, .25, len) * smoothstep(.35, .55, power / max(c.z, 1e-6));
		o = floatBitsToUint(vec4(-c.xy * shown * s[2].x * min(1. / len, 4.) / len, 0, 0));
		return;
	}
	int run = -1;
	vec4 found = vec4(0);
	float was = 1e9;
	for (int n = 0; n < LINES; n++) {
		float field = four(b, 0, n).w;
		if (field <= was && run < 3) {
			if (run == P.x) { found.y = float(n); break; }
			run++;
			if (run == P.x) found = vec4(n, LINES, 2. * (field - TOP), 1);
		}
		was = field;
	}
	o = floatBitsToUint(found);
}`;
// a is what arrived. A place is a cycle long, and there are two lines of them to a row.
const decode = bits + `
float take(int n, int i) {
	float x = at(a, n, i);
	return s[0].x > 0. ? (2. * x - at(a, n - 1, i) - at(a, n + 1, i)) / 4. : x;
}
void main() {
	int from = P.x * 4, n = P.y * 2 + from / LONG;
	from %= LONG;
	vec2 c = vec2(0);
	DECODE
	o = floatBitsToUint(vec4((1. - 2. * s[2].y) * c, 0, 0));
}`;
// a is the sums and b the oscillators. A row of the screen has the two lines nearest to it, one of each field: where
// each is, how late, and how much of it is seen.
const painted = bits + `
uniform vec2 size;
void main() {
	float row = (size.y - gl_FragCoord.y) / size.y * 484. - .5;
	vec2 far = vec2(2);
	ivec2 line = ivec2(0);
	for (int i = 0; i < 4; i++) {
		vec4 run = four(a, i, 0);
		if (run.w == 0.) break;
		int from = int(run.x), n = clamp(from + int(floor((row - run.z) / 2. + .5)), from, int(run.y) - 1);
		float off = abs(run.z + 2. * float(n - from) - row);
		if (off < far.x) { far = vec2(off, far.x); line = ivec2(n, line.x); }
		else if (off < far.y) { far.y = off; line.y = n; }
	}
	float much = far.x >= 2. ? 0. : far.y >= 2. || far.x + far.y == 0. ? 1. : far.y / (far.x + far.y);
	o = floatBitsToUint(vec4(line[P.x], four(b, 0, line[P.x]).x, P.x == 0 ? much : much > 0. ? 1. - much : 0., 0));
}`;
// a is what arrived, b the rows, c the sums and d the colors.
const show = head + `
uniform usampler2D a, b, c, d;
uniform vec2 size;
out vec4 o;
vec2 color(int k) { return uintBitsToFloat(texelFetch(d, ivec2(k % HALF, k / HALF), 0).rg); }
void main() {
	vec3 v = vec3(0);
	for (int j = 0; j < 2; j++) {
		vec4 line = four(b, j, int(gl_FragCoord.y));
		if (line.z == 0.) break;
		float t = line.y + FROM + gl_FragCoord.x / size.x * WIDE, whole = floor(t);
		t -= whole;
		int n = int(line.x), i = int(whole), k = n * LONG + i;
		k += k < 0 ? FRAME : k >= FRAME ? -FRAME : 0;
		vec2 p = color(k >> 2), each = (color((k >> 2) + 1) - p) / 4.;
		p += float(k & 3) * each;
		int q = phase(n, i);
		vec2 wave = vec2(QUARTER[q], QUARTER[(q + 1) & 3]), next = p + each;
		float one = at(a, n, i) - dot(p, wave), two = at(a, n, i + 1) - next.x * wave.y + next.y * wave.x;
		v += line.z * vec3(mix(one, two, t) - 7.5, p + t * each);
	}
	o = vec4(0, 0, 0, 1);
	if (v == vec3(0)) return;
	v /= SPAN;
	vec2 turn = four(c, 4, 0).xy;
	v.yz = vec2(v.y * turn.x + v.z * turn.y, v.z * turn.x - v.y * turn.y);
	float red = v.x + v.z / .877283, blue = v.x + v.y / .492111;
	o.rgb = clamp(vec3(red, (v.x - .299 * red - .114 * blue) / .587, blue), 0., 1.);
}`;
const program = text => {
	const p = gl.createProgram();
	for (const [kind, src] of [[gl.VERTEX_SHADER, `#version 300 es
void main() { gl_Position = vec4(gl_VertexID == 1 ? 3 : -1, gl_VertexID == 2 ? 3 : -1, 0, 1); }`], [gl.FRAGMENT_SHADER, text]]) {
		const shader = gl.createShader(kind);
		gl.shaderSource(shader, src);
		gl.compileShader(shader);
		gl.attachShader(p, shader);
	}
	gl.linkProgram(p);
	return p;
};
const programs = [send, mix, filter, separate, add, oscillate, gate, sum, decode, painted, show].map(program);
for (const p of programs) {
	if (!gl.getProgramParameter(p, gl.LINK_STATUS) && !gl.isContextLost()) throw new Error(gl.getProgramInfoLog(p));
	gl.useProgram(p);
	["a", "b", "c", "d"].forEach((name, unit) => gl.uniform1i(gl.getUniformLocation(p, name), unit));
	p.s = gl.getUniformLocation(p, "s");
	for (const name of ["begun", "size"]) p[name] = gl.getUniformLocation(p, name);
}
const layer = (w, h, format, smooth) => {
	const t = gl.createTexture(), f = gl.createFramebuffer();
	gl.bindTexture(gl.TEXTURE_2D, t);
	const way = smooth ? gl.LINEAR : gl.NEAREST;
	for (const [k, v] of [[gl.TEXTURE_MIN_FILTER, way], [gl.TEXTURE_MAG_FILTER, way], [gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE], [gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE]]) gl.texParameteri(gl.TEXTURE_2D, k, v);
	gl.texStorage2D(gl.TEXTURE_2D, 1, format, w, h);
	gl.bindFramebuffer(gl.FRAMEBUFFER, f);
	gl.framebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, t, 0);
	return {t, f, w, h};
};
gl.activeTexture(gl.TEXTURE0);
const sent = layer(910, 525, gl.R32UI), mixed = layer(910, 525, gl.R32UI), arrived = layer(910, 525, gl.R32UI),
	bins = layer(70, 525, gl.RGBA32UI), sums = layer(71, 525, gl.RGBA32UI), lines = [0, 1].map(() => layer(1, 526, gl.RGBA32UI)),
	bursts = layer(1, 525, gl.RGBA32UI), facts = layer(5, 1, gl.RGBA32UI), colors = layer(455, 263, gl.RG32UI);
let shown, screen, begun = 0;
const pass = (n, step, to, ...from) => {
	gl.useProgram(programs[n]);
	gl.uniform4fv(programs[n].s, step);
	from.forEach((t, unit) => { gl.activeTexture(gl.TEXTURE0 + unit); gl.bindTexture(gl.TEXTURE_2D, t); });
	gl.bindFramebuffer(gl.FRAMEBUFFER, to.f);
	gl.viewport(0, 0, to.w, to.h);
	gl.drawArrays(gl.TRIANGLES, 0, 3);
};
return {
	// next is the texture of picture, itself a texture, after a frame of the broadcast. It has no more pixels than the
	// signal has samples and rows, for whoever draws it to make larger.
	next(picture, w, h, step) {
		w = Math.min(w, 754);
		h = Math.min(h, 484);
		if (!shown || shown.w != w || shown.h != h) {
			for (const l of [shown, screen]) if (l) { gl.deleteTexture(l.t); gl.deleteFramebuffer(l.f); }
			gl.activeTexture(gl.TEXTURE0);
			shown = layer(w, h, gl.RGBA8, true);
			screen = layer(2, h, gl.RGBA32UI);
			for (const n of [9, 10]) { gl.useProgram(programs[n]); gl.uniform2f(programs[n].size, w, h); }
		}
		pass(0, step, sent, picture);
		// What the channel leaves alone needs no pass.
		const added = step[1] > 0 || step[2] != 0, narrow = step[11] > 0;
		if (added) pass(1, step, mixed, sent.t);
		const through = added ? mixed.t : sent.t;
		if (narrow) pass(2, step, arrived, through);
		const got = narrow ? arrived.t : through;
		pass(3, step, bins, got);
		pass(4, step, sums, bins.t);
		lines.reverse();
		gl.useProgram(programs[5]);
		gl.uniform1f(programs[5].begun, begun);
		begun = 1;
		pass(5, step, lines[0], sums.t, lines[1].t);
		pass(6, step, bursts, got, lines[0].t);
		pass(7, step, facts, bursts.t, lines[0].t);
		pass(8, step, colors, got);
		pass(9, step, screen, facts.t, lines[0].t);
		pass(10, step, shown, got, screen.t, facts.t, colors.t);
		return shown.t;
	},
	// forget has the next frame be the first.
	forget() { begun = 0; },
};
