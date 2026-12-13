/*{
	"CHAOSRACK": "1",
	"TITLE": "Ring Scope",
	"DESCRIPTION": "The waveform drawn round a ring and the spectrum as rays out of it, with the level trail as a halo.",
	"CREDIT": "chaosrack, MIT license",
	"INPUTS": [
		{"NAME": "radius", "LABEL": "radius", "TYPE": "float", "MIN": 0.1, "MAX": 0.45, "DEFAULT": 0.25},
		{"NAME": "gain", "LABEL": "gain", "TYPE": "float", "MIN": 0.0, "MAX": 3.0, "DEFAULT": 1.0},
		{"NAME": "glow", "LABEL": "glow", "TYPE": "float", "MIN": 0.0, "MAX": 1.0, "DEFAULT": 0.5},
		{"NAME": "beam", "LABEL": "beam", "TYPE": "color", "DEFAULT": [0.3, 1.0, 0.5, 1.0]},
		{"NAME": "spin", "LABEL": "spin", "TYPE": "bool", "DEFAULT": true}
	]
}*/

void main() {
	vec2 uv = (gl_FragCoord.xy - 0.5 * rackResolution) / rackResolution.y;
	float a = atan(uv.y, uv.x);
	if (spin) a += beatTime * 0.25;
	float u = fract(a / 6.28318 + 0.5);
	float r = length(uv);
	float wave = texture(soundSpectrum, vec2(u, 0.5)).a - 0.5;
	float rr = radius + wave * 0.25 * gain;
	float line = smoothstep(0.006, 0.0, abs(r - rr));
	float s = texture(soundSpectrum, vec2(abs(u * 2.0 - 1.0), 0.5)).g;
	float ray = step(radius + 0.02, r) * smoothstep(radius + 0.02 + 0.3 * s * gain, radius + 0.02, r);
	ray *= 0.5 + 0.5 * cos(u * 6.28318 * 64.0);
	float trail = texture(soundLevelTrail, vec2(clamp((r - radius) * 2.0, 0.0, 1.0), 0.5)).r;
	vec3 col = beam.rgb * line * 1.5;
	col += mix(beam.rgb, vec3(1.0, 0.4, 0.8), u) * ray * 0.8;
	col += beam.rgb * trail * glow * 0.35 * step(radius, r);
	col += vec3(0.6, 0.7, 1.0) * soundHits * 0.3 * smoothstep(radius, 0.0, r);
	vec3 last = texture(rackLastFrame, gl_FragCoord.xy / rackResolution).rgb;
	col = max(col, last * glow * 0.9);
	fragColor = vec4(col, 1.0);
}
