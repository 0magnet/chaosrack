// Rings that ride out on the bass, with the spectrum drawn around them.

float ring(float r, float n, float t) {
	return 0.5 + 0.5 * sin(r * n * 2 * PI - t * 4);
}

vec4 renderMain() {
	vec2 p = _uvc - center;
	if (mirror > 0.5) p = abs(p);
	p = _rotate(p, spin);
	float r = length(p);
	float a = atan(p.y, p.x) / (2 * PI) + 0.5;

	float rings = ring(r, ring_count, syn_BassTime);
	if (look == 1) rings = step(0.5, rings);
	if (look == 2) rings = pow(rings, 8.0) * 2;

	float spec = texture(syn_Spectrum, a).g;
	float edge = 1.0 - smoothstep(0.0, 0.02, abs(r - 0.3 - spec * 0.15));

	vec3 col = tint * rings * (0.3 + syn_BassLevel);
	col += _palette(a + TIME * 0.05, vec3(0.5), vec3(0.5), vec3(1.0), vec3(0.0, 0.33, 0.67)) * edge;
	col = mix(col, vec3(1.0), flash * 0.6);
	return vec4(col, 1.0);
}
