// Pass 0 draws the point over the last frame of the trail, faded; the
// frame shows the trail with a little bloom.

vec4 renderMain() {
	if (PASSINDEX == 0) {
		vec4 last = texture(trail, _uv) * fade;
		vec2 d = _uvc - dot_pos;
		float glow = smoothstep(size, 0.0, length(d)) * (0.5 + syn_Level);
		vec3 hue = _hsv2rgb(vec3(fract(dot_hue), 0.8, 1.0));
		return vec4(last.rgb + hue * glow, 1.0);
	}
	vec3 c = texture(trail, _uv).rgb;
	c += 0.25 * _edgeDetect(trail).rgb;
	return vec4(c, 1.0);
}
