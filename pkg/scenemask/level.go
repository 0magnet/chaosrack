package scenemask

import "math"

// Level is the mask's level at x, y, a point in the frame's pixels with y
// down (a pixel's middle is at +0.5), as GLSL's maskLevel works it out.
// img is the picture an image mask reads, nil for the others.
func (u *Uniforms) Level(x, y float32, img *Image) float32 {
	dx, dy := x-u.Center[0], y-u.Center[1]
	tx := dx*u.Turn[0] + dy*u.Turn[1]
	ty := -dx*u.Turn[1] + dy*u.Turn[0]
	r := float32(math.Sqrt(float64(tx*tx + ty*ty)))
	turn := turnOf(tx, ty)
	n := u.Count
	var l float32
	switch u.Shape {
	case shapeBars:
		l = fract((tx + u.Half) / (2 * u.Half) * n)
	case shapeBarnDoor:
		l = abs32(tx) / u.Half
	case shapeChecker:
		i, j := floor32(tx/u.Cell), floor32(ty/u.Cell)
		parity := i + j - 2*floor32((i+j)/2)
		l = (parity + fract(tx/u.Cell)) * 0.5
	case shapeMatrixZigzag, shapeMatrixSpiral:
		cols, rows := int32(u.Cells[0]), int32(u.Cells[1])
		i := min(max(int32(floor32((tx+u.Size[0]*0.5)/u.Cell)), 0), cols-1)
		j := min(max(int32(floor32((ty+u.Size[1]*0.5)/u.Cell)), 0), rows-1)
		var at int32
		if u.Shape == shapeMatrixZigzag {
			at = matrixZigzag(i, j, cols)
		} else {
			at = matrixSpiral(i, j, cols, rows)
		}
		l = (float32(at) + 0.5) / float32(cols*rows)
	case shapeIris:
		l = r / u.Reach
	case shapeDiamond:
		l = (abs32(tx) + abs32(ty)) / u.Reach
	case shapeStar:
		a := turn * n
		l = r / (0.5 + 0.5*abs32(fract(a)*2-1)) / u.Reach
	case shapePolygon:
		sector := 6.2831853 / n
		th := turn * 6.2831853
		phi := th - sector*floor32(th/sector) - sector*0.5
		l = r * float32(math.Cos(float64(phi))) / u.Reach
	case shapeClock:
		l = fract(turn * n)
	case shapeFan:
		l = abs32(fract(turn*n)*2 - 1)
	case shapeSpiral:
		rn := r / u.Reach
		k := floor32(rn*n - turn)
		l = (k + turn + 1) / (n + 1)
	case shapeHex:
		qx, qy := tx/u.Cell, ty/u.Cell
		ax, ay := floor32(qx/1)+0.5, floor32(qy/1.7320508)+0.5
		bx, by := floor32((qx-0.5)/1)+0.5, floor32((qy-1)/1.7320508)+0.5
		px, py := qx-ax*1, qy-ay*1.7320508
		ox, oy := qx-(bx+0.5)*1, qy-(by+0.5)*1.7320508
		idx, idy := bx+0.5, by+0.5
		if px*px+py*py < ox*ox+oy*oy {
			idx, idy = ax, ay
		}
		cx, cy := idx*1, idy*1.7320508
		rr := float32(math.Sqrt(float64(cx*cx+cy*cy))) * u.Cell / u.Reach
		l = 0.5*hash01(int32(floor32(idx*2)), int32(floor32(idy*2)), u.Seed) + 0.5*min(max(rr, 0), 1)
	case shapeNoise:
		qx, qy := tx/u.Cell, ty/u.Cell
		v := 0.5*noise(qx, qy, u.Seed) + 0.25*noise(qx*2+17, qy*2+17, u.Seed) + 0.125*noise(qx*4+41, qy*4+41, u.Seed)
		l = (v/0.875-0.5)*2.2 + 0.5
	case shapeRadial:
		rn := r / u.Reach
		l = rn * rn
	case shapeImage:
		if img != nil {
			l = img.Sample(x/u.Size[0], y/u.Size[1])
		}
	}
	l = min(max(l, 0), 1)
	if u.Invert > 0.5 {
		l = 1 - l
	}
	return l
}

// turnOf is how far round from the top, clockwise on the screen, tx, ty
// is, 0 up to 1.
func turnOf(tx, ty float32) float32 {
	t := float32(math.Atan2(float64(tx), float64(-ty))) / 6.2831853
	if t < 0 {
		t++
	}
	return t
}

// matrixZigzag is cell i, j's place when the cells go row by row, each row
// back the way the last came.
func matrixZigzag(i, j, cols int32) int32 {
	if j%2 == 1 {
		return j*cols + cols - 1 - i
	}
	return j*cols + i
}

// matrixSpiral is cell i, j's place when the cells go round from the top
// left corner, clockwise, ring by ring into the middle.
func matrixSpiral(i, j, cols, rows int32) int32 {
	k := min(min(i, j), min(cols-1-i, rows-1-j))
	w, h := cols-2*k, rows-2*k
	before := cols*rows - w*h
	var at int32
	switch {
	case j == k:
		at = i - k
	case i == cols-1-k:
		at = (w - 1) + (j - k)
	case j == rows-1-k:
		at = (w - 1) + (h - 1) + (cols - 1 - k - i)
	default:
		at = 2*(w-1) + (h - 1) + (rows - 1 - k - j)
	}
	return before + at
}

// hash is a PCG hash (Jarzynski and Olano, "Hash Functions for GPU
// Rendering", JCGT 9(3), 2020), as GLSL's maskHash.
func hash(v uint32) uint32 {
	s := v*747796405 + 2891336453
	w := ((s >> ((s >> 28) + 4)) ^ s) * 277803737
	return (w >> 22) ^ w
}

// Hash01 is a number from 0 up to 1 for x, y and seed, as GLSL's
// maskHash3.
func Hash01(x, y, seed int32) float32 { return hash01(x, y, seed) }

// hash01 is a number from 0 up to 1 for the lattice point x, y and seed.
func hash01(x, y, seed int32) float32 {
	// The bits as they are, as GLSL's uint() takes them.
	h := hash(uint32(x+32768) + hash(uint32(y+32768)+hash(uint32(seed)))) //nolint:gosec // see above
	return float32(h>>8) / 16777216
}

// noise is value noise at x, y: the lattice's numbers, smoothly between.
func noise(x, y float32, seed int32) float32 {
	ix, iy := floor32(x), floor32(y)
	fx, fy := x-ix, y-iy
	i, j := int32(ix), int32(iy)
	a, b := hash01(i, j, seed), hash01(i+1, j, seed)
	c, d := hash01(i, j+1, seed), hash01(i+1, j+1, seed)
	sx, sy := fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	return mix32(mix32(a, b, sx), mix32(c, d, sx), sy)
}

func mix32(a, b, t float32) float32 { return a*(1-t) + b*t }

func floor32(x float32) float32 { return float32(math.Floor(float64(x))) }

func fract(x float32) float32 { return x - floor32(x) }

func abs32(x float32) float32 { return float32(math.Abs(float64(x))) }

// GLSL is the shader's twin of Level: maskLevel(p), p in the frame's
// pixels with y down, and maskLit(level), from the uniforms UniformNames
// lists. Include it in a fragment shader after its precision line.
const GLSL = `
uniform int uMaskShape;
uniform float uMaskCount;
uniform vec2 uMaskTurn;
uniform vec2 uMaskCenter;
uniform vec2 uMaskSize;
uniform float uMaskHalf;
uniform float uMaskReach;
uniform vec2 uMaskCells;
uniform float uMaskCell;
uniform int uMaskSeed;
uniform float uMaskInvert;
uniform float uMaskSoft;
uniform float uMaskThreshold;
uniform sampler2D uMaskImage;
uint maskHash(uint v) {
  uint s = v * 747796405u + 2891336453u;
  uint w = ((s >> ((s >> 28u) + 4u)) ^ s) * 277803737u;
  return (w >> 22u) ^ w;
}
float maskHash3(int x, int y, int seed) {
  uint h = maskHash(uint(x + 32768) + maskHash(uint(y + 32768) + maskHash(uint(seed))));
  return float(h >> 8u) / 16777216.0;
}
float maskHash01(int x, int y) {
  return maskHash3(x, y, uMaskSeed);
}
float maskNoise(vec2 q) {
  vec2 i = floor(q);
  vec2 f = q - i;
  int x = int(i.x), y = int(i.y);
  float a = maskHash01(x, y), b = maskHash01(x + 1, y);
  float c = maskHash01(x, y + 1), d = maskHash01(x + 1, y + 1);
  vec2 s = f * f * (3.0 - 2.0 * f);
  return mix(mix(a, b, s.x), mix(c, d, s.x), s.y);
}
float maskLevel(vec2 p) {
  vec2 d = p - uMaskCenter;
  vec2 t = vec2(d.x * uMaskTurn.x + d.y * uMaskTurn.y, -d.x * uMaskTurn.y + d.y * uMaskTurn.x);
  float r = sqrt(t.x * t.x + t.y * t.y);
  float turn = atan(t.x, -t.y) / 6.2831853;
  if (turn < 0.0) turn += 1.0;
  float n = uMaskCount;
  float l = 0.0;
  if (uMaskShape == 0) {
    l = fract((t.x + uMaskHalf) / (2.0 * uMaskHalf) * n);
  } else if (uMaskShape == 1) {
    l = abs(t.x) / uMaskHalf;
  } else if (uMaskShape == 2) {
    float i = floor(t.x / uMaskCell), j = floor(t.y / uMaskCell);
    float parity = i + j - 2.0 * floor((i + j) / 2.0);
    l = (parity + fract(t.x / uMaskCell)) * 0.5;
  } else if (uMaskShape == 3 || uMaskShape == 4) {
    int cols = int(uMaskCells.x), rows = int(uMaskCells.y);
    int i = clamp(int(floor((t.x + uMaskSize.x * 0.5) / uMaskCell)), 0, cols - 1);
    int j = clamp(int(floor((t.y + uMaskSize.y * 0.5) / uMaskCell)), 0, rows - 1);
    int at;
    if (uMaskShape == 3) {
      at = (j % 2 == 1) ? j * cols + cols - 1 - i : j * cols + i;
    } else {
      int k = min(min(i, j), min(cols - 1 - i, rows - 1 - j));
      int w = cols - 2 * k, h = rows - 2 * k;
      int before = cols * rows - w * h;
      if (j == k) at = i - k;
      else if (i == cols - 1 - k) at = (w - 1) + (j - k);
      else if (j == rows - 1 - k) at = (w - 1) + (h - 1) + (cols - 1 - k - i);
      else at = 2 * (w - 1) + (h - 1) + (rows - 1 - k - j);
      at += before;
    }
    l = (float(at) + 0.5) / float(cols * rows);
  } else if (uMaskShape == 5) {
    l = r / uMaskReach;
  } else if (uMaskShape == 6) {
    l = (abs(t.x) + abs(t.y)) / uMaskReach;
  } else if (uMaskShape == 7) {
    float a = turn * n;
    l = r / (0.5 + 0.5 * abs(fract(a) * 2.0 - 1.0)) / uMaskReach;
  } else if (uMaskShape == 8) {
    float sector = 6.2831853 / n;
    float th = turn * 6.2831853;
    float phi = th - sector * floor(th / sector) - sector * 0.5;
    l = r * cos(phi) / uMaskReach;
  } else if (uMaskShape == 9) {
    l = fract(turn * n);
  } else if (uMaskShape == 10) {
    l = abs(fract(turn * n) * 2.0 - 1.0);
  } else if (uMaskShape == 11) {
    float rn = r / uMaskReach;
    float k = floor(rn * n - turn);
    l = (k + turn + 1.0) / (n + 1.0);
  } else if (uMaskShape == 12) {
    vec2 q = t / uMaskCell;
    vec2 a = vec2(floor(q.x) + 0.5, floor(q.y / 1.7320508) + 0.5);
    vec2 b = vec2(floor(q.x - 0.5) + 0.5, floor((q.y - 1.0) / 1.7320508) + 0.5);
    vec2 pa = vec2(q.x - a.x, q.y - a.y * 1.7320508);
    vec2 pb = vec2(q.x - (b.x + 0.5), q.y - (b.y + 0.5) * 1.7320508);
    vec2 id = dot(pa, pa) < dot(pb, pb) ? a : b + 0.5;
    vec2 c = vec2(id.x, id.y * 1.7320508);
    float rr = sqrt(c.x * c.x + c.y * c.y) * uMaskCell / uMaskReach;
    l = 0.5 * maskHash01(int(floor(id.x * 2.0)), int(floor(id.y * 2.0))) + 0.5 * clamp(rr, 0.0, 1.0);
  } else if (uMaskShape == 13) {
    vec2 q = t / uMaskCell;
    float v = 0.5 * maskNoise(q) + 0.25 * maskNoise(q * 2.0 + 17.0) + 0.125 * maskNoise(q * 4.0 + 41.0);
    l = (v / 0.875 - 0.5) * 2.2 + 0.5;
  } else if (uMaskShape == 14) {
    float rn = r / uMaskReach;
    l = rn * rn;
  } else {
    l = texture(uMaskImage, p / uMaskSize).r;
  }
  l = clamp(l, 0.0, 1.0);
  if (uMaskInvert > 0.5) l = 1.0 - l;
  return l;
}
float maskLit(float level) {
  return smoothstep(uMaskThreshold - uMaskSoft, uMaskThreshold + uMaskSoft, level);
}
`

// UniformNames are GLSL's uniforms, for a host to look up.
var UniformNames = []string{
	"uMaskShape", "uMaskCount", "uMaskTurn", "uMaskCenter", "uMaskSize",
	"uMaskHalf", "uMaskReach", "uMaskCells", "uMaskCell", "uMaskSeed",
	"uMaskInvert", "uMaskSoft", "uMaskThreshold",
}

// UniformSetter sets one of GLSL's uniforms by name: an int, or one or two
// floats.
type UniformSetter struct {
	Int    func(name string, v int32)
	Float  func(name string, v float32)
	Float2 func(name string, a, b float32)
}

// Set gives u, cutting at threshold, to a shader through set.
func (u *Uniforms) Set(set UniformSetter, threshold float32) {
	set.Int("uMaskShape", u.Shape)
	set.Float("uMaskCount", u.Count)
	set.Float2("uMaskTurn", u.Turn[0], u.Turn[1])
	set.Float2("uMaskCenter", u.Center[0], u.Center[1])
	set.Float2("uMaskSize", u.Size[0], u.Size[1])
	set.Float("uMaskHalf", u.Half)
	set.Float("uMaskReach", u.Reach)
	set.Float2("uMaskCells", u.Cells[0], u.Cells[1])
	set.Float("uMaskCell", u.Cell)
	set.Int("uMaskSeed", u.Seed)
	set.Float("uMaskInvert", u.Invert)
	set.Float("uMaskSoft", u.Soft)
	set.Float("uMaskThreshold", threshold)
}
