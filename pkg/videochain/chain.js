const gl = canvas.getContext("webgl2", {antialias: false, depth: false, preserveDrawingBuffer: true});
if (!gl) return null;
const vertex = `#version 300 es
void main() { gl_Position = vec4(gl_VertexID == 1 ? 3 : -1, gl_VertexID == 2 ? 3 : -1, 0, 1); }`;
const head = `#version 300 es
precision highp float;
precision highp sampler2D;
uniform sampler2D pic, was;
uniform vec4 s[11];
uniform float sink;
out vec4 o;
float luma(vec3 c) { return dot(c, vec3(.299, .587, .114)); }
vec3 turned(vec3 c, vec2 t, float most) {
	if (t.y == 0.) return c;
	float y = luma(c), u = .492 * (c.b - y), v = .877 * (c.r - y);
	float a = (u * t.x - v * t.y) / .492, b = (u * t.y + v * t.x) / .877;
	vec3 d = vec3(b, -(.299 * b + .114 * a) / .587, a);
	vec3 room = mix(vec3(-y), vec3(most - y), greaterThan(d, vec3(0)));
	vec3 k = mix(vec3(1), room / d, greaterThan(abs(d), abs(room)));
	return y + d * min(k.r, min(k.g, k.b));
}
`;
const shape = head + `
vec3 leveled(vec3 c) {
	if (s[10].z == 0.) return c;
	float y = luma(c);
	c = clamp(.5 + s[9].z * (clamp(y + s[10].y * (c - y), 0., 1.) - .5) + s[9].y, 0., 1.);
	if (s[9].w != 1.) c = pow(c, vec3(s[9].w));
	if (s[10].x > 0.) c = min(floor(c / s[10].x + .5) * s[10].x, 1.);
	return c + s[9].x * (1. - 2. * c);
}
void main() {
	vec2 size = vec2(textureSize(was, 0)), uv = gl_FragCoord.xy / size, wide = vec2(s[0].w, 1);
	if (s[0].x > 0.) {
		vec2 p = (uv - .5) * wide;
		float n = 3.14159265 / s[0].x, a = atan(p.x, p.y) - s[0].y;
		a = abs(mod(a + n, 2. * n) - n) + s[0].y;
		uv = 1. - abs(mod(length(p) * vec2(sin(a), cos(a)) / wide + .5, 2.) - 1.);
	}
	vec3 c = leveled(texture(pic, uv).rgb);
	float a = 1.;
	if (s[2].x > 0.) {
		float y = luma(c);
		vec2 h = vec2(.492 * (c.b - y), .877 * (c.r - y));
		float m = length(h), off = acos(clamp(dot(h, s[2].yz) / max(m, 1e-4), -1., 1.));
		a = 1. - (1. - smoothstep(s[2].w, s[2].w + .15, off)) * smoothstep(.04, .1, m);
	}
	if (s[0].z > 0.) {
		c.r = leveled(texture(pic, uv + vec2(s[0].z, 0)).rgb).r;
		c.b = leveled(texture(pic, uv - vec2(s[0].z, 0)).rgb).b;
	}
	o = vec4(turned(c, s[1].xy, 1.) * a, a);
}`;
const memory = head + `
uniform sampler2D soft, mask;
vec4 softened(vec4 p, vec2 uv) {
	vec4 b = mix(p, texture(soft, uv), min(s[6].x, 1.));
	if (s[6].z > 0.) {
		vec4 w = texture(mask, uv);
		b.rgb = clamp(b.rgb + s[6].z * (3. * (b.rgb - w.rgb) + .5 * w.a - w.rgb), 0., b.a);
	}
	return mix(p, b, s[6].w);
}
vec4 at(ivec2 p) { return texelFetch(pic, clamp(p, ivec2(0), textureSize(pic, 0) - 1), 0); }
// x with as much of h as h is brighter and much says, if that is more than best adds.
void mixed(vec4 x, vec4 h, float much, vec2 hue, inout vec4 best, inout float most) {
	h = max(h - sink, 0.);
	h.rgb = turned(h.rgb, hue, h.a);
	float over = luma(h.rgb) - luma(x.rgb), k = much * clamp(over * 32., 0., 1.);
	if (k * over <= most) return;
	most = k * over;
	best = vec4(mix(x.rgb, h.rgb, k), x.a + k * max(h.a - x.a, 0.));
}
void main() {
	ivec2 p = ivec2(gl_FragCoord.xy);
	vec4 x = at(p);
	if (s[1].z >= 0.) {
		int r = int(s[4].w);
		vec3 a = at(p + ivec2(-r, r)).rgb, b = at(p + ivec2(0, r)).rgb, c = at(p + ivec2(r, r)).rgb,
			d = at(p + ivec2(-r, 0)).rgb, f = at(p + ivec2(r, 0)).rgb,
			g = at(p + ivec2(-r, -r)).rgb, h = at(p + ivec2(0, -r)).rgb, i = at(p + ivec2(r, -r)).rgb;
		vec3 across = c + 2. * f + i - a - 2. * d - g, up = a + 2. * b + c - g - 2. * h - i;
		x.rgb = min(sqrt(across * across + up * up) * .25 * s[1].z * x.a + s[1].w * x.rgb, x.a);
	}
	o = x;
	float most = 0.;
	vec2 uv = gl_FragCoord.xy / vec2(textureSize(was, 0)), wide = vec2(s[0].w, 1);
	if (s[3].x > 0.) {
		vec2 q = (uv - .5) * wide * s[3].y;
		q = vec2(q.x * s[3].z + q.y * s[3].w, q.y * s[3].z - q.x * s[3].w);
		q = q / wide + .5 - vec2(s[4].x, s[5].w);
		if (q == clamp(q, 0., 1.)) {
			vec4 last = texture(was, q);
			if (s[6].y > 0.) last = softened(last, q);
			mixed(x, last, s[3].x, s[4].yz, o, most);
		}
	}
	if (s[5].x > 0.) mixed(x, texture(was, uv), s[5].x, s[5].yz, o, most);
}`;
const plain = head + "void main() { o = texelFetch(pic, ivec2(gl_FragCoord.xy), 0); }";
const shrink = head + `
void main() {
	vec2 one = 1. / vec2(textureSize(was, 0)), uv = gl_FragCoord.xy * one, d = .25 * one;
	o = .25 * (texture(pic, uv - d) + texture(pic, uv + d) + texture(pic, uv + vec2(d.x, -d.y)) + texture(pic, uv + vec2(-d.x, d.y)));
}`;
// As small as k says and with its top row first, over black.
const fitted = head + `
uniform vec3 k;
void main() {
	vec2 uv = gl_FragCoord.xy * k.xy, d = .25 * k.xy;
	uv.y = 1. - uv.y;
	o = vec4(.25 * (texture(pic, uv - d) + texture(pic, uv + d) + texture(pic, uv + vec2(d.x, -d.y)) + texture(pic, uv + vec2(-d.x, d.y))).rgb, 1);
}`;
// Blurred by k.z along k.xy.
const blur = head + `
uniform vec3 k;
void main() {
	ivec2 p = ivec2(gl_FragCoord.xy), most = textureSize(pic, 0) - 1;
	o = texelFetch(pic, p, 0);
	float sum = 1.;
	for (int i = 1; k.z > 0. && i <= min(int(ceil(2.6 * k.z)), 32); i++) {
		float w = exp(-float(i * i) / (2. * k.z * k.z));
		ivec2 d = ivec2(k.xy) * i;
		o += w * (texelFetch(pic, min(p + d, most), 0) + texelFetch(pic, max(p - d, 0), 0));
		sum += 2. * w;
	}
	o /= sum;
}`;
const magnet = head + magnetField + `
// How much of beam gun lands on each color where the magnet throws it by d.
vec3 landing(float gun, vec2 d) {
	vec3 a = 6.28318531 / .35 * (1. + .1 * (gun - 1.)) * vec3(d.y, dot(d, vec2(-.8660254, -.5)), dot(d, vec2(.8660254, -.5)));
	float c = dot(cos(a), vec3(1)), s = dot(sin(a), vec3(1));
	vec3 at = 2.0943951 * (vec3(0, 1, 2) - gun);
	return max(1. / 3. + 2. / 9. * (c * cos(at) - s * sin(at)), 0.);
}
void main() {
	vec2 uv = gl_FragCoord.xy / vec2(textureSize(was, 0)), wide = vec2(s[0].w, 1);
	vec2 d = thrown(s[7], s[8], (2. * uv - 1.) * wide);
	o = vec4(0, 0, 0, s[2].x > 0. ? 0. : 1.);
	for (int gun = 0; gun < 3; gun++) {
		vec2 q = uv - (1. + .03 * float(gun - 1)) * d / 2. / wide;
		if (q != clamp(q, 0., 1.)) continue;
		vec4 aimed = texture(pic, q);
		o.rgb += aimed[gun] * landing(float(gun), d);
		if (gun == 1) o.a = aimed.a;
	}
	o.rgb = min(o.rgb, o.a);
}`;
let programs, rare, little, source, shaped, kept, sink, w = 0, h = 0, air, received, last;
const texture = () => {
	const t = gl.createTexture();
	gl.bindTexture(gl.TEXTURE_2D, t);
	for (const [k, v] of [[gl.TEXTURE_MIN_FILTER, gl.LINEAR], [gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE], [gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE]]) gl.texParameteri(gl.TEXTURE_2D, k, v);
	return t;
};
const start = () => {
	// Half floats keep a trail smooth to its end. Without them it sinks a step each time, or it would never reach it.
	const fine = gl.getExtension("EXT_color_buffer_float") || gl.getExtension("EXT_color_buffer_half_float");
	sink = fine ? 0 : 1 / 255;
	w = h = 0;
	air = received = null;
	source = texture();
	rare = {}; // made when they are first needed
	little = reading = null;
	programs = [shape, memory, plain].map(build);
	gl.pixelStorei(gl.UNPACK_FLIP_Y_WEBGL, true);
};
const build = text => {
	const p = gl.createProgram();
	for (const [kind, src] of [[gl.VERTEX_SHADER, vertex], [gl.FRAGMENT_SHADER, text]]) {
		const s = gl.createShader(kind);
		gl.shaderSource(s, src);
		gl.compileShader(s);
		gl.attachShader(p, s);
	}
	gl.linkProgram(p);
	if (!gl.getProgramParameter(p, gl.LINK_STATUS) && !gl.isContextLost()) throw new Error(gl.getProgramInfoLog(p));
	gl.useProgram(p);
	["was", "soft", "mask"].forEach((name, i) => gl.uniform1i(gl.getUniformLocation(p, name), 1 + i));
	gl.uniform1f(gl.getUniformLocation(p, "sink"), sink);
	return {p, s: gl.getUniformLocation(p, "s"), k: gl.getUniformLocation(p, "k")};
};
const layer = (format, w, h) => {
	const t = texture(), f = gl.createFramebuffer();
	gl.texStorage2D(gl.TEXTURE_2D, 1, format, w, h);
	gl.bindFramebuffer(gl.FRAMEBUFFER, f);
	gl.framebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, t, 0);
	gl.clear(gl.COLOR_BUFFER_BIT);
	return {t, f};
};
const bind = (unit, t) => { gl.activeTexture(gl.TEXTURE0 + unit); gl.bindTexture(gl.TEXTURE_2D, t); };
const pass = (program, from, step, to, k) => {
	gl.useProgram(program.p);
	if (program.s) gl.uniform4fv(program.s, step);
	if (k) gl.uniform3f(program.k, ...k);
	bind(0, from);
	gl.bindFramebuffer(gl.FRAMEBUFFER, to);
	gl.drawArrays(gl.TRIANGLES, 0, 3);
};
const drop = l => { gl.deleteTexture(l.t); gl.deleteFramebuffer(l.f); };
// The picture before, small, blurred for the feedback's FOCUS and its NEGATIVE.
const blurred = step => {
	const high = Math.min(h, 180), across = Math.max(Math.floor((w * high + (h >> 1)) / h), 1);
	if (!little || little.across != across || little.high != high) {
		if (little) little.layers.forEach(drop);
		little = {across, high, layers: [0, 1, 2, 3].map(() => layer(sink ? gl.RGBA8 : gl.RGBA16F, across, high))};
	}
	const [small, along, soft, mask] = little.layers;
	rare.shrink ||= build(shrink);
	rare.blur ||= build(blur);
	gl.viewport(0, 0, across, high);
	bind(1, along.t);
	pass(rare.shrink, kept[1].t, step, small.f);
	bind(1, null);
	for (const [to, rows] of [[soft, step[24]], [mask, step[25]]]) {
		pass(rare.blur, small.t, step, along.f, [1, 0, rows]);
		pass(rare.blur, along.t, step, to.f, [0, 1, rows]);
	}
	gl.viewport(0, 0, w, h);
	bind(2, soft.t);
	bind(3, mask.t);
};
// The picture made last, wide by high, for who reads its pixels. It is asked for and
// taken when the card has it, as waiting for the card would hold up the page. With
// straight it is the one from before the magnet.
let reading = null;
const ask = (wide, high, straight) => {
	if (gl.isContextLost() || !kept) return;
	rare.pack ||= gl.createBuffer();
	rare.fitted ||= build(fitted);
	if (!rare.read || rare.wide != wide || rare.high != high) {
		if (rare.read) drop(rare.read);
		Object.assign(rare, {wide, high, read: layer(gl.RGBA8, wide, high)});
	}
	let from = kept[0].t;
	if (last[31] && !straight) {
		if (!rare.bent || rare.across != w || rare.up != h) {
			if (rare.bent) drop(rare.bent);
			Object.assign(rare, {across: w, up: h, bent: layer(gl.RGBA8, w, h)});
		}
		bind(1, kept[1].t);
		pass(rare.magnet, from, last, rare.bent.f);
		from = rare.bent.t;
	}
	// Drawn and not blitted, which some graphics drivers lose the whole context by.
	gl.viewport(0, 0, wide, high);
	pass(rare.fitted, from, last, rare.read.f, [1 / wide, 1 / high, 0]);
	gl.viewport(0, 0, w, h);
	gl.bindBuffer(gl.PIXEL_PACK_BUFFER, rare.pack);
	gl.bufferData(gl.PIXEL_PACK_BUFFER, 4 * wide * high, gl.STREAM_READ);
	gl.readPixels(0, 0, wide, high, gl.RGBA, gl.UNSIGNED_BYTE, 0);
	gl.bindBuffer(gl.PIXEL_PACK_BUFFER, null);
	if (reading) gl.deleteSync(reading);
	reading = gl.fenceSync(gl.SYNC_GPU_COMMANDS_COMPLETE, 0);
	gl.flush();
};
const take = bytes => {
	if (!reading || gl.clientWaitSync(reading, 0, 0) === gl.TIMEOUT_EXPIRED) return false;
	gl.deleteSync(reading);
	reading = null;
	gl.bindBuffer(gl.PIXEL_PACK_BUFFER, rare.pack);
	gl.getBufferSubData(gl.PIXEL_PACK_BUFFER, 0, bytes);
	gl.bindBuffer(gl.PIXEL_PACK_BUFFER, null);
	return true;
};
canvas.addEventListener("webglcontextlost", e => e.preventDefault());
canvas.addEventListener("webglcontextrestored", start);
try { start(); } catch (e) { console.error(e); return null; }
return Object.assign((picture, wide, high, step, goes, sent) => {
	if (gl.isContextLost()) return true;
	bind(0, source);
	if (picture) {
		try { gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, picture); } catch (e) { return false; }
	}
	if (!w || wide != canvas.width || high != canvas.height) {
		for (const l of [shaped, ...(kept || [])]) if (l) drop(l);
		w = canvas.width = wide;
		h = canvas.height = high;
		gl.viewport(0, 0, w, h);
		shaped = layer(gl.RGBA8, w, h);
		kept = [0, 1].map(() => layer(sink ? gl.RGBA8 : gl.RGBA16F, w, h));
	}
	if (goes) kept.reverse();
	if (!sent) {
		if (received) air.forget();
		received = null;
	} else if (goes || !received) {
		try { air ||= broadcast(gl); } catch (e) { console.error(e); air = {next: t => t, forget() {}}; }
		received = air.next(source, w, h, sent);
		gl.viewport(0, 0, w, h);
		// Its whole numbers may not stay where the memory shader looks for softened ones.
		bind(2, null);
		bind(3, null);
	}
	if (step[25]) blurred(step);
	bind(1, kept[1].t);
	pass(programs[0], received || source, step, shaped.f);
	pass(programs[1], shaped.t, step, kept[0].f);
	last = step;
	pass(step[31] ? (rare.magnet ||= build(magnet)) : programs[2], kept[0].t, step, null);
	return true;
}, {ask, take});
