package linedraw

// The attribute locations the shaders fix, so every front end binds a
// vertex buffer the same way.
const (
	AttribPosition = 0 // x, y, z in the model's own coordinates
	AttribTrailT   = 1 // the place along the trail, 0 to 1
	AttribDwell    = 2 // the beam's dwell, 1 at the trail's mean speed
	AttribBirth    = 3 // when a persisted line was traced, in Uniforms.Now's seconds
)

// FragmentShader colors a line: the page's gradient (source, palette,
// reverse, colormap window, rainbow), its dashes, the split plane and the
// beam's dwell. It is the page's trace shader, which is the look every
// front end follows.
const FragmentShader = `#version 300 es
	precision mediump float;
	// The colormap, as a 256x1 texture. See palette_js.go for why a texture and
	// not an array of stops.
	uniform sampler2D uPalette;
	uniform vec3 uBaseColor;
	uniform vec3 uTopColor;
	uniform vec3 uMidColor;
	uniform highp float uMinZ;
	uniform highp float uMaxZ;
	uniform highp float uMinX;
	uniform highp float uMaxX;
	uniform highp float uMinY;
	uniform highp float uMaxY;
	uniform int uGradientSource;
	uniform int uGradientColors;
	uniform int uGradientReverse;
	uniform float uDashDuty;
	uniform float uDashCount;
	uniform float uGradientFreq;
	uniform float uGradientPhase;
	// Where the colormap window starts. One more float against a fragment
	// uniform budget palette_js.go already admits is over the guaranteed
	// minimum — which is exactly why it is one float and not a second copy of
	// uGradientFreq: the period this pairs with is the rainbow's, reused.
	uniform float uPaletteShift;
	// The palette turned with time (palette-drift), in palette crossings,
	// added to the index: positive runs with the beam, negative against it.
	uniform float uPaletteDrift;
	uniform float uTrailHead;
	// The depth partition. uSplitSide is 0 when there is none, which is the
	// only state the rest of the app has ever produced, so nothing is discarded
	// unless something asks for it: +1 keeps what is NEARER than the plane, -1
	// keeps what is FARTHER.
	uniform float uSplitZ;
	uniform int uSplitSide;
	// The camera, for source 14 (CameraSource), read at uv = p * uCameraMap.xy
	// + uCameraShift.xy: p the fragment's place on the screen while
	// uCameraMap.z is 0, or the model's own x and y while it is 1. At 2 it is fitted to
	// the model: p is from the model's middle, in its widths. From 2 on the picture repeats,
	// and at 3 p is the place on the screen.
	uniform sampler2D uCamera;
	uniform vec3 uCameraMap;
	uniform vec3 uCameraShift;
	in vec3 vPosition;
	in float vAudioT;
	in float vTrailT;
	in float vDwell;
	in float vViewZ;
	in vec3 vOwnColor;
	// The half of the model that is turned away has its colors inverted while uBackNegative
	// is 1. Source 18 (MaskSource) draws that half green and the other red,
	// with how near it is in blue: 0.5 at the middle of the model and 1 half its size before it.
	uniform int uBackNegative;
	in float vBack;
	out vec4 fragColor;

	vec3 backed(vec3 c) { return uBackNegative == 1 && vBack < 0.0 ? 1.0 - c : c; }

	vec3 hsv2rgb(vec3 c) {
		vec4 K = vec4(1.0, 2.0/3.0, 1.0/3.0, 3.0);
		vec3 p = abs(fract(c.xxx + K.xyz) * 6.0 - K.www);
		return c.z * mix(K.xxx, clamp(p - K.xxx, 0.0, 1.0), c.y);
	}

	void main(void) {
		// The camera looks down -Z, so a point nearer the eye has the LARGER
		// (less negative) view z. Discarding here rather than clipping keeps
		// the two passes pixel-exact against each other: every fragment is
		// evaluated by exactly one of them, so the seam is where the plane is
		// and not where a triangle happened to be cut.
		if (uSplitSide > 0 && vViewZ < uSplitZ) { discard; }
		if (uSplitSide < 0 && vViewZ >= uSplitZ) { discard; }
		// The beam is blanked here, on its way to the start of another line.
		if (vDwell <= 0.0) { discard; }
		// Points and a continuous line as two ends of one knob, rather than a
		// switch between two draw modes. The trail parameter is already a ramp
		// along the curve, so cutting it into uDashCount cycles and keeping
		// uDashDuty of each gives a dashed line: duty 1 is the solid line
		// unchanged, and as duty falls the dashes shorten toward the beads a
		// POINTS draw would put at the same places.
		if (uDashDuty < 0.999) {
			if (fract(vTrailT * uDashCount) > uDashDuty) { discard; }
		}
		// Coloring is a source × scheme product. uGradientSource picks what the
		// gradient parameter t follows: 0=X, 1=Y, 2=Z (spatial), 3=trail age,
		// 4=audio (the table above, filled per frame — a short-time spectrum
		// along the trail where the trail is a time axis, one flat value
		// everywhere else).
		// uGradientColors picks the palette: 1=monochrome, 2=two-color,
		// 3=three-color, 4=rainbow (HSV, animated via uGradientPhase).
		if (uGradientSource == 16) {
			fragColor = vec4(backed(vOwnColor) * vDwell, 1.0);
			return;
		}
		if (uGradientSource == 18) {
			bool away = uBackNegative == 1 && vBack < 0.0;
			float reach = max(uMaxX - uMinX, max(uMaxY - uMinY, uMaxZ - uMinZ));
			fragColor = vec4(away ? vec2(0.0, 1.0) : vec2(1.0, 0.0), clamp(0.5 + vBack / max(reach, 0.001), 0.0, 1.0), 1.0);
			return;
		}
		if (uGradientSource == 14) {
			vec2 cp = uCameraMap.z > 0.5 && uCameraMap.z < 2.5 ? vPosition.xy : gl_FragCoord.xy;
			if (uCameraMap.z > 1.5 && uCameraMap.z < 2.5) {
				vec2 low = vec2(uMinX, uMinY), high = vec2(uMaxX, uMaxY);
				cp = (cp - 0.5 * (low + high)) / max(max(high.x - low.x, high.y - low.y), 0.001);
			}
			vec2 cuv = cp * uCameraMap.xy + uCameraShift.xy;
			if (uCameraMap.z > 1.5) { cuv = fract(cuv); }
			fragColor = vec4(backed(texture(uCamera, cuv).rgb) * vDwell, 1.0);
			return;
		}
		float t;
		if (uGradientSource == 0) {
			t = clamp((vPosition.x - uMinX) / max(uMaxX - uMinX, 0.001), 0.0, 1.0);
		} else if (uGradientSource == 1) {
			t = clamp((vPosition.y - uMinY) / max(uMaxY - uMinY, 0.001), 0.0, 1.0);
		} else if (uGradientSource == 2) {
			t = clamp((vPosition.z - uMinZ) / max(uMaxZ - uMinZ, 0.001), 0.0, 1.0);
		} else if (uGradientSource >= 4 && uGradientSource != 5) {
			// Both audio sources arrive through the same trail table; which
			// quantity filled it was decided on the CPU side.
			t = vAudioT;
		} else {
			// Ring-trail mode: age relative to the beam head (uTrailHead=0 in
			// scan mode makes this exactly t = vTrailT). Left as the else so an
			// unexpected source still lands on a sensible one.
			t = vTrailT - uTrailHead;
			if (t < 0.0) { t += 1.0; }
		}
		// The drift keeps its way along the figure whichever way the map runs.
		float drift = uGradientReverse == 1 ? -uPaletteDrift : uPaletteDrift;
		if (uGradientReverse == 1) t = 1.0 - t;
		// The two- and three-color mixes turned by SHIFT and the drift, folded back at
		// each end as the colormaps are, so no seam crosses the figure.
		float td = t + uPaletteShift + drift;
		td = abs(td - 2.0 * floor(td * 0.5 + 0.5));
		vec3 color;
		if (uGradientColors == 1) {
			color = uBaseColor;
		} else if (uGradientColors == 3) {
			if (td < 0.5) {
				color = mix(uBaseColor, uMidColor, td * 2.0);
			} else {
				color = mix(uMidColor, uTopColor, (td - 0.5) * 2.0);
			}
		} else if (uGradientColors >= 5) {
			// A colormap through a window: uGradientFreq crossings of it
			// across the figure starting at uPaletteShift, folded back at each
			// end (pkg/colormap Fold) so the color field has no seam.
			float pt = t * uGradientFreq + uPaletteShift + drift;
			pt = abs(pt - 2.0 * floor(pt * 0.5 + 0.5));
			color = texture(uPalette, vec2(pt, 0.5)).rgb;
		} else if (uGradientColors == 4) {
			color = hsv2rgb(vec3(t * uGradientFreq + uGradientPhase + uPaletteShift + drift, 1.0, 1.0));
		} else {
			color = mix(uBaseColor, uTopColor, td);
		}
		// Beam-dwell exposure: a real CRT trace is bright where the beam
		// lingers and dim where it sweeps fast. vDwell is 1.0 at the trail's
		// mean speed (and for geometry, which disables the attribute).
		fragColor = vec4(backed(color) * vDwell + max(vDwell - 2.0, 0.0) * 0.6, 1.0); // white past 2: LightDwell
	}
`

// VertexShader poses a line: Pmatrix·Vmatrix·Mmatrix, the swarm's depth
// cue, the audio gradient table, and a persisted line's fade by its age.
const VertexShader = `#version 300 es
	layout(location = 0) in vec3 position;
	layout(location = 1) in float aTrailT;
	layout(location = 2) in float aDwell;
	layout(location = 3) in float aBirth;
	uniform mat4 Pmatrix;
	uniform mat4 Vmatrix;
	uniform mat4 Mmatrix;
	uniform float uPointSize;
	// Depth cueing, for a swarm of points: with tens of thousands of dots, a
	// flat projection smears a 3-D figure into one cloud, and making the
	// nearer points larger and brighter is enough to separate front from
	// back. uDepthCue is how much (0, the default, changes nothing), and
	// uDepthExtent the figure's half-size, which depth is measured against.
	uniform float uDepthCue;
	uniform float uDepthExtent;
	// Model persistence (pkg/linedraw Ring): a line traced at aBirth fades
	// out over uLife seconds after uNow, scaled by uGain. uLife 0, the
	// default, is a live line and changes nothing.
	uniform float uNow;
	uniform float uLife;
	uniform float uGain;
	// The audio gradient table, read HERE rather than in the fragment shader:
	// one lookup per vertex instead of one per fragment, and the varying
	// interpolates between the stops for free.
	uniform float uAudioLUT[32];
	uniform float uMinX;
	uniform float uMaxX;
	uniform float uMinY;
	uniform float uMaxY;
	uniform float uMinZ;
	uniform float uMaxZ;
	out float vBack; // how far nearer than the model's middle
	out vec3 vPosition;
	out float vTrailT;
	out float vDwell;
	out float vViewZ;
	out float vAudioT;
	// The vertex's own color, for source 16 (OwnColorSource), whose aTrailT it is in.
	out vec3 vOwnColor;
	void main(void) {
		// The view-space position is computed on its own so the fragment stage
		// can be told how far from the camera it is. Projected depth would not
		// do: it is non-linear and clip-space, and the partition has to be a
		// plane at a stated distance in front of the eye.
		vec4 viewPos = Vmatrix * Mmatrix * vec4(position, 1.0);
		vViewZ = viewPos.z;
		gl_Position = Pmatrix * viewPos;
		// 1 at the figure's nearest, 0 at its farthest. The vertices are
		// centered, so the figure's center is the model origin.
		vec4 center = Vmatrix * Mmatrix * vec4(0.0, 0.0, 0.0, 1.0);
		float nearness = clamp((viewPos.z - center.z) / max(uDepthExtent, 1e-6), -1.0, 1.0) * 0.5 + 0.5;
		vBack = viewPos.z - (Vmatrix * Mmatrix * vec4(0.5 * (uMinX + uMaxX), 0.5 * (uMinY + uMaxY), 0.5 * (uMinZ + uMaxZ), 1.0)).z;
		gl_PointSize = uPointSize * mix(1.0, 0.5 + nearness, uDepthCue);
		vPosition = position;
		vTrailT = aTrailT;
		float fade = 1.0;
		if (uLife > 0.0) {
			float left = clamp(1.0 - (uNow - aBirth) / uLife, 0.0, 1.0);
			fade = uGain * left * left;
		}
		vDwell = aDwell * mix(1.0, 0.25 + 0.75 * nearness, uDepthCue) * fade;
		vAudioT = uAudioLUT[int(clamp(aTrailT, 0.0, 1.0) * 31.0 + 0.5)];
		vOwnColor = mod(floor(aTrailT / vec3(65536.0, 256.0, 1.0)), 256.0) / 255.0;
	}
`
