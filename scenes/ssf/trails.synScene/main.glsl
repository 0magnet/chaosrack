// Pass 0 fades the trail by what script.js gives for the time the frame
// took and draws the point over it; the frame adds a little bloom.

vec4 renderMain() {
	if (PASSINDEX == 0) {
		vec4 last = texture(trail, _uv) * trail_fade;
		vec2 d = _uvc - dot_pos;
		float glow = (1.0 - smoothstep(0.0, size, length(d))) * (0.5 + syn_Level);
		vec3 hue = _hsv2rgb(vec3(fract(dot_hue), 0.8, 1.0));
		return vec4(last.rgb + hue * glow, 1.0);
	}
	vec3 c = texture(trail, _uv).rgb;
	c += 0.25 * _edgeDetect(trail).rgb;
	return vec4(c, 1.0);
}
