/*{
	"CHAOSRACK": "1",
	"DESCRIPTION": "A wall of knobs that turn by themselves, each at a pace of its own.",
	"CREDIT": "chaosrack examples",
	"INPUTS": [
		{"NAME": "clock", "TYPE": "float", "DEFAULT": 0.0, "MIN": 0.0, "MAX": 60.0},
		{"NAME": "near", "TYPE": "float", "DEFAULT": 1.0, "MIN": 1.0, "MAX": 16.0}
	]
}*/

// The wall is laid out as audioprism-go's knob grid is: 25 by 12 cells in a
// picture 1280 by 720.
const vec2 CELL = vec2(51.2, 60.0);
const vec3 LIT = vec3(1.0, 0.18, 0.13);
const vec3 DARK = vec3(0.09, 0.0, 0.0);
const vec3 EDGE = vec3(0.227, 0.0, 0.0);

// The digits' rows, seven of five dots, three rows to a number and the last by
// itself.
int digitRow(int d, int row) {
	int top[12] = int[12](14899, 4484, 14881, 31812, 2250, 32286, 6416, 31778, 14897, 14897, 0, 0);
	int mid[12] = int[12](22321, 4228, 2184, 2097, 19426, 1073, 31281, 4360, 14897, 15394, 12, 0);
	int low[12] = int[12](14, 14, 31, 14, 2, 14, 14, 8, 14, 12, 12, 0);
	if (row == 6) return low[d];
	int three = row < 3 ? top[d] : mid[d];
	return (three >> (5 * (2 - row % 3))) & 31;
}

float disc(vec2 p, float r, float px) { return clamp((r - length(p)) / px + 0.5, 0.0, 1.0); }

void main() {
	float scale = max(rackResolution.x / 1280.0, rackResolution.y / 720.0) * near;
	float px = 1.0 / scale;
	vec2 p = (vec2(gl_FragCoord.x, rackResolution.y - gl_FragCoord.y) - 0.5 * rackResolution) / scale + vec2(640.0, 360.0);
	vec2 cell = floor(p / CELL);
	vec2 q = p - cell * CELL;
	float i = cell.y * 25.0 + cell.x;
	float rate = 0.05 + 0.45 * fract(i * 0.6180339887);
	float v = 0.5 + 0.5 * sin(6.2831853 * (rate * clock + fract(i * 0.7548776662)));
	vec3 c = vec3(0.078, 0.094, 0.110);

	// The readout: four figures of dots.
	vec2 w = vec2(34.5, 10.5);
	vec2 at = vec2(0.5 * (CELL.x - w.x), 5.0);
	vec2 r = q - at;
	vec2 out2 = max(abs(r - 0.5 * w) - 0.5 * w - vec2(3.0, 1.0), 0.0);
	if (out2.x + out2.y <= 0.0) c = DARK;
	else if (max(out2.x, out2.y) < 1.0) c = EDGE;
	vec2 dot2 = floor(r / 1.5);
	if (dot2.x >= 0.0 && dot2.y >= 0.0 && dot2.x < 23.0 && dot2.y < 7.0) {
		int col = int(dot2.x) % 6, place = int(dot2.x) / 6;
		if (col < 5) {
			int tenths = int(floor(v * 999.0 + 0.5));
			int d = place == 3 ? tenths % 10 : place == 2 ? 10 : place == 1 ? (tenths / 10) % 10 : tenths / 100;
			if (place == 0 && d == 0) d = 11;
			bool on = ((digitRow(d, int(dot2.y)) >> (4 - col)) & 1) == 1;
			vec2 in2 = abs(fract(r / 1.5) - 0.5);
			float body = clamp((0.4 - max(in2.x, in2.y)) * 1.5 * scale + 0.5, 0.0, 1.0);
			c = mix(c, LIT, body * (on ? 1.0 : 0.07));
		}
	}

	// The ring of LEDs.
	vec2 k = q - vec2(0.5 * CELL.x, 37.0);
	float sweep = 4.71238898;
	float angle = atan(k.x, -k.y);
	float led = clamp(floor((angle + 0.5 * sweep) / sweep * 14.0 + 0.5), 0.0, 14.0);
	float a = -0.5 * sweep + sweep * led / 14.0;
	vec2 l = k - 16.5 * vec2(sin(a), -cos(a));
	bool lit = led <= floor(v * 14.0 + 0.5);
	c = mix(c, lit ? LIT : EDGE, disc(l, 1.75, px));
	if (!lit) c = mix(c, DARK, disc(l, 1.0, px));
	else c += LIT * 0.45 * exp(-dot(l, l) / 7.0);

	// The knob, the disc on it and the pointer.
	c = mix(c, vec3(0.0), 0.75 * smoothstep(13.5, 10.0, length(k - vec2(0.0, 1.0))));
	float shade = length(k + vec2(3.3, 4.8)) / 21.3;
	vec3 body = shade < 0.68 ? mix(vec3(0.533), vec3(0.227), shade / 0.68) : mix(vec3(0.227), vec3(0.133), (shade - 0.68) / 0.32);
	c = mix(c, vec3(0.067), disc(k, 11.5, px));
	c = mix(c, body, disc(k, 10.7, px));
	float turned = -0.5 * sweep + sweep * v;
	vec2 way = vec2(sin(turned), -cos(turned));
	float along = dot(k, way), beside = abs(dot(k, vec2(-way.y, way.x)));
	float needle = clamp((1.0 - beside) * scale + 0.5, 0.0, 1.0) * step(4.0, along) * step(along, 10.0);
	c = mix(c, vec3(1.0), 0.35 * smoothstep(3.5, 1.0, beside) * step(4.0, along) * step(along, 10.0));
	c = mix(c, vec3(0.94), needle);
	c = mix(c, vec3(0.09), disc(k, 5.6, px));
	c = mix(c, mix(vec3(0.6), vec3(0.28), clamp(length(k + vec2(1.5, 2.0)) / 7.0, 0.0, 1.0)), disc(k, 4.7, px));
	fragColor = vec4(c, 1.0);
}
