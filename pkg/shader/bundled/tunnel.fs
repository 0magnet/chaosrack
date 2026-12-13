/*{
	"CHAOSRACK": "1",
	"TITLE": "Spectrum Tunnel",
	"DESCRIPTION": "A tunnel whose rings are the spectrum, flying faster as the sound grows louder.",
	"CREDIT": "chaosrack, MIT license",
	"INPUTS": [
		{"NAME": "speed", "LABEL": "speed", "TYPE": "float", "MIN": 0.0, "MAX": 4.0, "DEFAULT": 1.0},
		{"NAME": "twist", "LABEL": "twist", "TYPE": "float", "MIN": -2.0, "MAX": 2.0, "DEFAULT": 0.5},
		{"NAME": "sides", "LABEL": "sides", "TYPE": "long", "VALUES": [0, 3, 4, 6, 8], "LABELS": ["round", "3", "4", "6", "8"], "DEFAULT": 0},
		{"NAME": "center", "LABEL": "center", "TYPE": "point2D", "MIN": [-0.5, -0.5], "MAX": [0.5, 0.5], "DEFAULT": [0.0, 0.0]}
	]
}*/

void main() {
	vec2 uv = (gl_FragCoord.xy - 0.5 * rackResolution) / rackResolution.y - center;
	float a = atan(uv.y, uv.x);
	float r = length(uv);
	if (sides > 0) {
		float n = float(sides);
		float k = 6.28318 / n;
		r *= cos(k * 0.5) / cos(mod(a + k * 0.5, k) - k * 0.5);
	}
	float depth = 0.3 / max(r, 0.001) + soundCurvedTime * speed + rackTime * 0.2 * speed;
	float ang = a / 6.28318 + 0.5 + twist * depth * 0.05 + 0.1 * beatTwitch;
	float bin = fract(ang * 2.0);
	bin = abs(bin * 2.0 - 1.0);
	float spec = texture(soundSpectrum, vec2(bin * 0.6, 0.5)).g;
	float ring = smoothstep(0.35, 0.0, abs(fract(depth) - 0.5) - 0.2 * spec);
	vec3 col = 0.5 + 0.5 * cos(6.28318 * (depth * 0.1 + vec3(0.0, 0.2, 0.4) + beatBar));
	col *= ring * (0.4 + 1.2 * spec);
	col += vec3(1.0, 0.8, 0.6) * soundBassHits * 0.25 * smoothstep(0.4, 0.0, r);
	col *= smoothstep(0.0, 0.08, r);
	fragColor = vec4(col, 1.0);
}
