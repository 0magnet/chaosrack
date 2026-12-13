/*{
	"CHAOSRACK": "1",
	"TITLE": "Plasma",
	"DESCRIPTION": "A plasma whose folds swell on the kick and whose colors turn with the bar.",
	"CREDIT": "chaosrack, MIT license",
	"INPUTS": [
		{"NAME": "scale", "LABEL": "scale", "TYPE": "float", "MIN": 1.0, "MAX": 12.0, "DEFAULT": 4.0},
		{"NAME": "swell", "LABEL": "swell", "TYPE": "float", "MIN": 0.0, "MAX": 2.0, "DEFAULT": 0.8},
		{"NAME": "tint", "LABEL": "tint", "TYPE": "color", "DEFAULT": [0.2, 0.6, 1.0, 1.0]},
		{"NAME": "bands", "LABEL": "bands", "TYPE": "bool", "DEFAULT": true}
	]
}*/

void main() {
	vec2 uv = (gl_FragCoord.xy - 0.5 * rackResolution) / rackResolution.y;
	float t = rackTime * 0.4 + soundTime * 0.6;
	vec2 p = uv * (scale + swell * 2.0 * soundBassHits);
	float v = sin(p.x + t);
	v += sin(p.y * 1.3 - t * 0.7);
	v += sin((p.x + p.y) * 0.7 + t * 1.1);
	v += sin(length(p + vec2(sin(t * 0.3), cos(t * 0.4)) * 3.0) - t);
	v *= 0.25;
	float hue = v + beatBar + 0.15 * soundMidTime;
	vec3 col = 0.5 + 0.5 * cos(6.28318 * (hue + vec3(0.0, 0.33, 0.67)));
	col = mix(col, tint.rgb, 0.35);
	if (bands) {
		float stripe = smoothstep(0.92, 1.0, abs(sin(v * 12.0 + soundHighTime * 4.0)));
		col += stripe * soundHighLevel * 0.8;
	}
	col *= 0.55 + 0.45 * soundLevel + 0.4 * beatOn;
	fragColor = vec4(col, 1.0);
}
