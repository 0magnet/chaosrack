const gl = canvas.getContext("webgl2", {antialias: false, depth: false, preserveDrawingBuffer: true});
if (!gl) return null;
const vertex = `#version 300 es
void main() { gl_Position = vec4(gl_VertexID == 1 ? 3 : -1, gl_VertexID == 2 ? 3 : -1, 0, 1); }`;
const head = `#version 300 es
precision highp float;
precision highp sampler2D;
uniform sampler2D pic, was;
uniform vec4 s[6];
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
void main() {
	vec2 size = vec2(textureSize(was, 0)), uv = gl_FragCoord.xy / size, wide = vec2(s[0].w, 1);
	if (s[0].x > 0.) {
		vec2 p = (uv - .5) * wide;
		float n = 3.14159265 / s[0].x, a = atan(p.x, p.y) - s[0].y;
		a = abs(mod(a + n, 2. * n) - n) + s[0].y;
		uv = 1. - abs(mod(length(p) * vec2(sin(a), cos(a)) / wide + .5, 2.) - 1.);
	}
	vec3 c = texture(pic, uv).rgb;
	float a = 1.;
	if (s[2].x > 0.) {
		float y = luma(c);
		vec2 h = vec2(.492 * (c.b - y), .877 * (c.r - y));
		float m = length(h), off = acos(clamp(dot(h, s[2].yz) / max(m, 1e-4), -1., 1.));
		a = 1. - (1. - smoothstep(s[2].w, s[2].w + .15, off)) * smoothstep(.04, .1, m);
	}
	if (s[0].z > 0.) {
		c.r = texture(pic, uv + vec2(s[0].z, 0)).r;
		c.b = texture(pic, uv - vec2(s[0].z, 0)).b;
	}
	o = vec4(turned(c, s[1].xy, 1.) * a, a);
}`;
const memory = head + `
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
		q = q / wide + .5 - vec2(s[4].x, 0);
		if (q == clamp(q, 0., 1.)) mixed(x, texture(was, q), s[3].x, s[4].yz, o, most);
	}
	if (s[5].x > 0.) mixed(x, texture(was, uv), s[5].x, s[5].yz, o, most);
}`;
const plain = head + "void main() { o = texelFetch(pic, ivec2(gl_FragCoord.xy), 0); }";
let programs, source, shaped, kept, sink, w = 0, h = 0, air, received;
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
	programs = [shape, memory, plain].map(text => {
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
		gl.uniform1i(gl.getUniformLocation(p, "was"), 1);
		gl.uniform1f(gl.getUniformLocation(p, "sink"), sink);
		return {p, s: gl.getUniformLocation(p, "s")};
	});
	gl.pixelStorei(gl.UNPACK_FLIP_Y_WEBGL, true);
};
const layer = format => {
	const t = texture(), f = gl.createFramebuffer();
	gl.texStorage2D(gl.TEXTURE_2D, 1, format, w, h);
	gl.bindFramebuffer(gl.FRAMEBUFFER, f);
	gl.framebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, t, 0);
	gl.clear(gl.COLOR_BUFFER_BIT);
	return {t, f};
};
const bind = (unit, t) => { gl.activeTexture(gl.TEXTURE0 + unit); gl.bindTexture(gl.TEXTURE_2D, t); };
const pass = (n, from, step, to) => {
	gl.useProgram(programs[n].p);
	gl.uniform4fv(programs[n].s, step);
	bind(0, from);
	gl.bindFramebuffer(gl.FRAMEBUFFER, to);
	gl.drawArrays(gl.TRIANGLES, 0, 3);
};
canvas.addEventListener("webglcontextlost", e => e.preventDefault());
canvas.addEventListener("webglcontextrestored", start);
try { start(); } catch (e) { console.error(e); return null; }
return (picture, wide, high, step, goes, sent) => {
	if (gl.isContextLost()) return true;
	bind(0, source);
	if (picture) {
		try { gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, picture); } catch (e) { return false; }
	}
	if (!w || wide != canvas.width || high != canvas.height) {
		for (const l of [shaped, ...(kept || [])]) if (l) { gl.deleteTexture(l.t); gl.deleteFramebuffer(l.f); }
		w = canvas.width = wide;
		h = canvas.height = high;
		gl.viewport(0, 0, w, h);
		shaped = layer(gl.RGBA8);
		kept = [0, 1].map(() => layer(sink ? gl.RGBA8 : gl.RGBA16F));
	}
	if (goes) kept.reverse();
	if (!sent) {
		if (received) air.forget();
		received = null;
	} else if (goes || !received) {
		try { air ||= broadcast(gl); } catch (e) { console.error(e); air = {next: t => t, forget() {}}; }
		received = air.next(source, w, h, sent);
		gl.viewport(0, 0, w, h);
	}
	bind(1, kept[1].t);
	pass(0, received || source, step, shaped.f);
	pass(1, shaped.t, step, kept[0].f);
	pass(2, kept[0].t, step, null);
	return true;
};
