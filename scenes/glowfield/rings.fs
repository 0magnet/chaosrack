/*{
	"CHAOSRACK": "1",
	"DESCRIPTION": "Rings that ride out from the middle on the bass, for the glowfield scene.",
	"CREDIT": "chaosrack examples, MIT license",
	"INPUTS": [
		{"NAME": "rings", "TYPE": "float", "DEFAULT": 8.0, "MIN": 2.0, "MAX": 24.0},
		{"NAME": "hue", "TYPE": "float", "DEFAULT": 0.6, "MIN": 0.0, "MAX": 1.0}
	]
}*/

vec3 hueColor(float h) {
	return clamp(abs(mod(h * 6.0 + vec3(0.0, 4.0, 2.0), 6.0) - 3.0) - 1.0, 0.0, 1.0);
}

void main() {
	vec2 p = (gl_FragCoord.xy - 0.5 * rackResolution) / rackResolution.y;
	float r = length(p);
	float wave = sin(r * rings * 6.2831 - soundBassTime * 4.0);
	float ring = smoothstep(0.6, 1.0, wave) * (0.3 + 0.7 * soundBassLevel);
	float fall = exp(-2.5 * r);
	vec3 c = hueColor(hue + 0.15 * r + 0.1 * beatPhase) * ring * fall;
	c += 0.08 * soundHighHits * hueColor(hue + 0.5);
	fragColor = vec4(c, 1.0);
}
