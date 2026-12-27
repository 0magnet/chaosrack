const gl = canvas.getContext("webgl2", {antialias: false, depth: false, preserveDrawingBuffer: true});
if (!gl || !gl.getExtension("EXT_color_buffer_float") || !gl.getExtension("EXT_float_blend")) return null;
const waveWide = 256, waveHigh = 153, side = 201, paradeWide = 85, samplesMost = 65536;
const wide = waveWide + side, high = side;
const head = `#version 300 es
precision highp float;
precision highp int;
precision highp sampler2D;
const int waveWide = ${waveWide}, waveHigh = ${waveHigh}, side = ${side}, paradeWide = ${paradeWide};
const vec2 size = vec2(${wide}, ${high});
uniform vec4 s[5]; // show, line, cells for a U or V of 1, the waveform's beam; the brightness's weights and U's; V's, the phosphor's color; tinted, the waveform's gain and position, the vectorscope's beam; its turn's cosine and sine
`;
// Every pixel that is read is a point, which adds 1 to the cell it falls on.
const count = head + `
uniform sampler2D pic;
uniform ivec4 read; // pixels across to read, the step from one to the next, the first row, how many there are in a row
uniform int screen, channel; // 0 the waveform and 1 the vectorscope; the brightness, red, green or blue
out vec4 one;
void main() {
	gl_PointSize = 1.;
	gl_Position = vec4(2, 2, 2, 1);
	int y = read.z + gl_VertexID / read.w, i = y % read.y + gl_VertexID % read.w * read.y;
	if (i >= read.x) return;
	vec3 c = floor(texelFetch(pic, ivec2(i * textureSize(pic, 0).x / read.x, y), 0).rgb * 255. + .5);
	float l = dot(c, s[1].xyz);
	int column = i * waveWide / read.x;
	ivec2 at;
	one = vec4(1);
	if (screen == 0) {
		if (channel > 0) {
			l = c[channel - 1];
			one = vec4(equal(ivec3(0, 1, 2), ivec3(channel - 1)), 1);
			if (s[0].x == 1.) {
				column = column * paradeWide / waveWide + (channel - 1) * paradeWide;
				one = vec4(1);
			}
		}
		at = ivec2(column, floor((280.5 - l * s[3].y - s[3].z) / 2.));
		if (at.y < 0 || at.y >= waveHigh) return;
	} else {
		vec2 uv = vec2(s[1].w, s[2].x) * (c.br - l) / 255. * s[0].z;
		uv = vec2(uv.x * s[4].x - uv.y * s[4].y, -uv.x * s[4].y - uv.y * s[4].x) + float(side) / 2.;
		at = ivec2(floor(uv));
		if (min(at.x, at.y) < 0 || max(at.x, at.y) >= side) return;
		at.x += waveWide;
	}
	gl_Position = vec4((vec2(at) + .5) / size * 2. - 1., 0, 1);
}`;
const add = `#version 300 es
precision highp float;
in vec4 one;
out vec4 o;
void main() { o = one; }`;
const whole = `#version 300 es
void main() { gl_Position = vec4(gl_VertexID == 1 ? 3 : -1, gl_VertexID == 2 ? 3 : -1, 0, 1); }`;
// Each cell with the beam's spot spread over it, as bright as its count's logarithm.
const paint = head + `
uniform sampler2D cells;
uniform float counts;
out vec4 o;
vec3 bright(vec3 n, float beam, float all, float reach) {
	return min(log(1. + reach * beam * n / (64. * all)) / log(1. + reach), 1.);
}
vec3 lit(vec3 color, float b) {
	float white = 2.4 * max(b - .75, 0.);
	return mix(color * b, vec3(1), white * white);
}
vec3 tint(vec2 at) {
	vec3 c = vec3(at.y / s[2].x, 0, at.x / s[1].w);
	c.g = -(s[1].x * c.r + s[1].z * c.b) / s[1].y;
	float low = min(c.r, min(c.g, c.b)), most = max(c.r, max(c.g, c.b)) - low;
	if (most > 0.) c = (c - low) / most;
	return mix(vec3(1), c, min(length(at) * 2.5, .85));
}
void main() {
	ivec2 p = ivec2(gl_FragCoord.x, size.y - gl_FragCoord.y);
	bool wave = p.x < waveWide;
	ivec2 from = ivec2(wave ? 0 : waveWide, 0), to = wave ? ivec2(waveWide, waveHigh) : ivec2(size);
	o = vec4(0, 0, 0, 1);
	if (p.y >= to.y) return;
	vec3 n = vec3(0);
	for (int y = -1; y <= 1; y++) for (int x = -1; x <= 1; x++) {
		ivec2 q = p + ivec2(x, y);
		if (all(greaterThanEqual(q, from)) && all(lessThan(q, to)))
			n += texelFetch(cells, q, 0).rgb * float((x == 0 ? 8 : 1) * (y == 0 ? 8 : 1));
	}
	const vec3 red = vec3(255, 72, 60) / 255., green = vec3(70, 235, 90) / 255., blue = vec3(80, 130, 255) / 255.;
	if (!wave) {
		vec2 at = vec2(p.x - waveWide - side / 2, side / 2 - p.y) / float(side / 2);
		at = vec2(at.x * s[4].x + at.y * s[4].y, at.y * s[4].x - at.x * s[4].y);
		float b = bright(n, s[3].w, counts, 50000.).r;
		o.rgb = s[3].x > 0. ? tint(at) * lit(vec3(1), b) : lit(s[2].yzw, b);
	} else if (s[0].x == 0.) {
		o.rgb = lit(s[2].yzw, bright(n, s[0].w, counts / float(waveWide), 5000.).r);
	} else if (s[0].x == 1.) {
		o.rgb = lit(p.x < paradeWide ? red : p.x < 2 * paradeWide ? green : blue, bright(n, s[0].w, counts / float(paradeWide), 5000.).r);
	} else {
		vec3 b = bright(n, s[0].w, counts / float(waveWide), 5000.);
		o.rgb = min(lit(red, b.r) + lit(green, b.g) + lit(blue, b.b), 1.);
	}
}`;
const program = (v, f) => {
	const p = gl.createProgram();
	for (const [kind, source] of [[gl.VERTEX_SHADER, v], [gl.FRAGMENT_SHADER, f]]) {
		const shader = gl.createShader(kind);
		gl.shaderSource(shader, source);
		gl.compileShader(shader);
		gl.attachShader(p, shader);
	}
	gl.linkProgram(p);
	if (!gl.getProgramParameter(p, gl.LINK_STATUS)) throw new Error(gl.getProgramInfoLog(p) + gl.getAttachedShaders(p).map(x => gl.getShaderInfoLog(x)).join(""));
	return {p, at: name => gl.getUniformLocation(p, name)};
};
const counting = program(count, add), painting = program(whole, paint);
const texture = () => {
	const t = gl.createTexture();
	gl.bindTexture(gl.TEXTURE_2D, t);
	for (const k of [gl.TEXTURE_MIN_FILTER, gl.TEXTURE_MAG_FILTER]) gl.texParameteri(gl.TEXTURE_2D, k, gl.NEAREST);
	for (const k of [gl.TEXTURE_WRAP_S, gl.TEXTURE_WRAP_T]) gl.texParameteri(gl.TEXTURE_2D, k, gl.CLAMP_TO_EDGE);
	return t;
};
canvas.width = wide;
canvas.height = high;
const pic = texture(), cells = texture(), into = gl.createFramebuffer();
gl.texStorage2D(gl.TEXTURE_2D, 1, gl.RGBA32F, wide, high);
gl.bindFramebuffer(gl.FRAMEBUFFER, into);
gl.framebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, cells, 0);
if (gl.checkFramebufferStatus(gl.FRAMEBUFFER) !== gl.FRAMEBUFFER_COMPLETE) return null;
gl.viewport(0, 0, wide, high);
gl.blendFunc(gl.ONE, gl.ONE);
gl.pixelStorei(gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL, true);
return (media, w, h, settings) => {
	gl.bindTexture(gl.TEXTURE_2D, pic);
	if (media) {
		try {
			gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, media);
		} catch (e) {
			return false;
		}
	}
	const n = Math.max(w, waveWide), one = settings[1] > 0, rows = one ? 1 : h;
	const step = Math.ceil(n * rows / samplesMost), row = one ? Math.min(settings[1], h) - 1 : 0, slots = Math.ceil(n / step);
	let counts = 0;
	for (let y = 0; y < Math.min(rows, step); y++) counts += Math.ceil((n - (y + row) % step) / step) * Math.ceil((rows - y) / step);
	gl.bindFramebuffer(gl.FRAMEBUFFER, into);
	gl.clearColor(0, 0, 0, 0);
	gl.clear(gl.COLOR_BUFFER_BIT);
	gl.enable(gl.BLEND);
	gl.useProgram(counting.p);
	gl.uniform4fv(counting.at("s"), settings);
	gl.uniform4i(counting.at("read"), n, step, row, slots);
	const points = (screen, channel) => {
		gl.uniform1i(counting.at("screen"), screen);
		gl.uniform1i(counting.at("channel"), channel);
		gl.drawArrays(gl.POINTS, 0, rows * slots);
	};
	for (const channel of settings[0] > 0 ? [1, 2, 3] : [0]) points(0, channel);
	points(1, 0);
	gl.disable(gl.BLEND);
	gl.bindFramebuffer(gl.FRAMEBUFFER, null);
	gl.bindTexture(gl.TEXTURE_2D, cells);
	gl.useProgram(painting.p);
	gl.uniform4fv(painting.at("s"), settings);
	gl.uniform1f(painting.at("counts"), counts);
	gl.drawArrays(gl.TRIANGLES, 0, 3);
	return true;
};
