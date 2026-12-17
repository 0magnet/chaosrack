/*{
	"CHAOSRACK": "1",
	"TITLE": "Kaleidoscope Feedback",
	"DESCRIPTION": "The last frame zoomed, turned and folded into a kaleidoscope, fed by sparks on each hit. A buffer kept from frame to frame does the feedback.",
	"CREDIT": "chaosrack",
	"INPUTS": [
		{"NAME": "folds", "LABEL": "folds", "TYPE": "float", "MIN": 2.0, "MAX": 12.0, "DEFAULT": 6.0},
		{"NAME": "zoom", "LABEL": "zoom", "TYPE": "float", "MIN": 0.9, "MAX": 1.1, "DEFAULT": 1.02},
		{"NAME": "turn", "LABEL": "turn", "TYPE": "float", "MIN": -0.1, "MAX": 0.1, "DEFAULT": 0.01},
		{"NAME": "keep", "LABEL": "keep", "TYPE": "float", "MIN": 0.5, "MAX": 0.99, "DEFAULT": 0.93},
		{"NAME": "flash", "LABEL": "flash", "TYPE": "event"}
	],
	"PASSES": [
		{"TARGET": "trail", "PERSISTENT": true, "FLOAT": true},
		{}
	]
}*/

vec2 fold(vec2 p, float n) {
	float a = length(p) > 1e-6 ? atan(p.y, p.x) : 0.0;
	float r = length(p);
	float k = 6.28318 / n;
	a = abs(mod(a, k) - 0.5 * k);
	return r * vec2(cos(a), sin(a));
}

void main() {
	vec2 res = rackResolution;
	vec2 uv = (gl_FragCoord.xy - 0.5 * res) / res.y;
	if (rackPassIndex == 0) {
		float c = cos(turn + 0.05 * soundMidHits), s = sin(turn + 0.05 * soundMidHits);
		vec2 q = mat2(c, -s, s, c) * uv / (zoom + 0.03 * soundBassHits);
		vec2 st = q * res.y / res + 0.5;
		vec3 old = texture(trail, st).rgb * keep;
		// A NaN kept here would spread through the feedback as black specks: any
		// value not in range, NaN included since it fails every test, starts black.
		if (!(all(greaterThanEqual(old, vec3(0.0))) && all(lessThanEqual(old, vec3(4.0))))) old = vec3(0.0);
		float spark = 0.0;
		for (int i = 0; i < 5; i++) {
			float fi = float(i);
			vec2 at = 0.3 * vec2(sin(beatTime * 1.7 + fi * 2.1), cos(beatTime * 1.3 + fi * 1.7));
			spark += 0.0015 / max(dot(uv - at, uv - at), 0.00005);
		}
		vec3 hue = 0.5 + 0.5 * cos(6.28318 * (beatRandom + vec3(0.0, 0.33, 0.67)));
		vec3 col = old + hue * spark * (0.15 + soundHits + (flash ? 2.0 : 0.0));
		fragColor = vec4(min(col, vec3(4.0)), 1.0);
		return;
	}
	vec2 p = fold(uv, floor(folds));
	vec3 col = texture(trail, p * res.y / res + 0.5).rgb;
	col = col / (1.0 + col);
	fragColor = vec4(col * (0.8 + 0.4 * soundLevel), 1.0);
}
