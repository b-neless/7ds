package engine

import "math"

// A small software 3D rasteriser for the handheld look: low-poly geometry
// with pixel textures sampled nearest-neighbour and perspective-correct,
// a depth buffer, per-vertex light, cut-out transparency, and 2D sprites
// placed into the same depth buffer so scenery and characters occlude each
// other correctly.
//
// World axes: X east, Y up, Z south. The camera sits south of its target,
// raised, looking north and down at a fixed pitch.

type Cam3 struct {
	X, Y, Z    float64 // position
	Pitch      float64 // radians below the horizon
	F          float64 // focal length in pixels
	CX, CY     float64 // screen centre
	Near       float64
	sp, cp     float64
	TargetDist float64
}

// Look places the camera dist units from (tx,ty,tz) at the given pitch.
func (c *Cam3) Look(tx, ty, tz, dist, pitch, focal float64, w, h int) {
	c.Pitch = pitch
	c.sp, c.cp = math.Sin(pitch), math.Cos(pitch)
	c.X = tx
	c.Y = ty + dist*c.sp
	c.Z = tz + dist*c.cp
	c.F = focal
	c.CX, c.CY = float64(w)/2, float64(h)/2
	c.Near = 8
	c.TargetDist = dist
}

// Depth is the distance along the view direction.
func (c *Cam3) Depth(x, y, z float64) float64 {
	return -(y-c.Y)*c.sp - (z-c.Z)*c.cp
}

// Project returns screen coordinates and depth.
func (c *Cam3) Project(x, y, z float64) (sx, sy, d float64) {
	dx, dy, dz := x-c.X, y-c.Y, z-c.Z
	d = -dy*c.sp - dz*c.cp
	up := dy*c.cp - dz*c.sp
	if d < 0.001 {
		d = 0.001
	}
	sx = c.CX + dx*c.F/d
	sy = c.CY - up*c.F/d
	return
}

// Unproject casts a ray through a screen pixel and returns where it meets
// the horizontal plane y = py.
func (c *Cam3) Unproject(sx, sy, py float64) (x, z float64, ok bool) {
	// ray direction in camera space: right, up, forward
	rx := (sx - c.CX) / c.F
	ru := -(sy - c.CY) / c.F
	// world direction = rx*R + ru*U + 1*Fwd
	// R=(1,0,0) U=(0,cp,-sp) Fwd=(0,-sp,-cp)
	dx := rx
	dy := ru*c.cp - c.sp
	dz := -ru*c.sp - c.cp
	if math.Abs(dy) < 1e-6 {
		return 0, 0, false
	}
	t := (py - c.Y) / dy
	if t < 0 {
		return 0, 0, false
	}
	return c.X + dx*t, c.Z + dz*t, true
}

// Vert is a vertex in world space with texel coordinates and a light colour
// (1,1,1 = texture as painted).
type Vert struct {
	X, Y, Z float64
	U, V    float64
	R, G, B float32
}

// Draw modes.
const (
	ModeOpaque = iota // depth test and write
	ModeCutout        // alpha < 128 discarded, depth test and write
	ModeBlend         // alpha blended, depth test, no write
	ModeShadow        // darken what's below by the texture's alpha (or A), test with bias, no write
	ModeGlow          // additive, depth test, no write
)

type Raster struct {
	W, H  int
	Color *Image
	Z     []float32 // 1/depth; 0 is infinitely far
	Cull  bool
	// Shadow strength for ModeShadow (0..1)
	ShadowK float32
	// stencil for shadows so overlapping shadows don't double up
	shadowMark []uint16
	shadowID   uint16
	// Trace counts triangles drawn (for the debug overlay)
	Tris int
}

func NewRaster(w, h int) *Raster {
	return &Raster{W: w, H: h, Color: NewImage(w, h), Z: make([]float32, w*h), Cull: true, ShadowK: 0.62, shadowMark: make([]uint16, w*h)}
}

func (r *Raster) Clear(col uint32) {
	p := r.Color.Pix
	for i := range p {
		p[i] = col
	}
	for i := range r.Z {
		r.Z[i] = 0
	}
	r.Tris = 0
}

// NewShadowPass starts a new set of shadows that must not overlap-darken.
func (r *Raster) NewShadowPass() {
	r.shadowID++
	if r.shadowID == 0 {
		for i := range r.shadowMark {
			r.shadowMark[i] = 0
		}
		r.shadowID = 1
	}
}

type pv struct {
	x, y, iz   float64
	uz, vz     float64
	r, g, b    float32
	d          float64
	wx, wy, wz float64
	u, v       float64
}

func (r *Raster) project(c *Cam3, v *Vert) pv {
	sx, sy, d := c.Project(v.X, v.Y, v.Z)
	iz := 1 / d
	return pv{x: sx, y: sy, iz: iz, uz: v.U * iz, vz: v.V * iz, r: v.R, g: v.G, b: v.B, d: d, wx: v.X, wy: v.Y, wz: v.Z, u: v.U, v: v.V}
}

func lerpVert(a, b *Vert, t float64) Vert {
	return Vert{
		X: a.X + (b.X-a.X)*t, Y: a.Y + (b.Y-a.Y)*t, Z: a.Z + (b.Z-a.Z)*t,
		U: a.U + (b.U-a.U)*t, V: a.V + (b.V-a.V)*t,
		R: a.R + (b.R-a.R)*float32(t), G: a.G + (b.G-a.G)*float32(t), B: a.B + (b.B-a.B)*float32(t),
	}
}

// Tri draws one triangle. Vertices should be clockwise as seen on screen
// for front faces when culling is on.
func (r *Raster) Tri(c *Cam3, a, b, cc Vert, tex *Image, mode int) {
	da, db, dc := c.Depth(a.X, a.Y, a.Z), c.Depth(b.X, b.Y, b.Z), c.Depth(cc.X, cc.Y, cc.Z)
	n := c.Near
	if da < n || db < n || dc < n {
		if da < n && db < n && dc < n {
			return
		}
		// clip against the near plane
		in := []Vert{a, b, cc}
		ds := []float64{da, db, dc}
		var out []Vert
		for i := 0; i < 3; i++ {
			j := (i + 1) % 3
			if ds[i] >= n {
				out = append(out, in[i])
			}
			if (ds[i] >= n) != (ds[j] >= n) {
				t := (n - ds[i]) / (ds[j] - ds[i])
				out = append(out, lerpVert(&in[i], &in[j], t))
			}
		}
		for i := 1; i+1 < len(out); i++ {
			r.tri(r.project(c, &out[0]), r.project(c, &out[i]), r.project(c, &out[i+1]), tex, mode)
		}
		return
	}
	r.tri(r.project(c, &a), r.project(c, &b), r.project(c, &cc), tex, mode)
}

// Quad draws a quad given clockwise corners (as seen from its front).
func (r *Raster) Quad(c *Cam3, v0, v1, v2, v3 Vert, tex *Image, mode int) {
	r.Tri(c, v0, v1, v2, tex, mode)
	r.Tri(c, v0, v2, v3, tex, mode)
}

func edge(ax, ay, bx, by, px, py float64) float64 {
	return (bx-ax)*(py-ay) - (by-ay)*(px-ax)
}

func (r *Raster) tri(p0, p1, p2 pv, tex *Image, mode int) {
	area := edge(p0.x, p0.y, p1.x, p1.y, p2.x, p2.y)
	if area == 0 {
		return
	}
	if area < 0 {
		if r.Cull {
			return
		}
		p1, p2 = p2, p1
		area = -area
	}
	minX := int(math.Floor(math.Min(p0.x, math.Min(p1.x, p2.x))))
	maxX := int(math.Ceil(math.Max(p0.x, math.Max(p1.x, p2.x))))
	minY := int(math.Floor(math.Min(p0.y, math.Min(p1.y, p2.y))))
	maxY := int(math.Ceil(math.Max(p0.y, math.Max(p1.y, p2.y))))
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX > r.W-1 {
		maxX = r.W - 1
	}
	if maxY > r.H-1 {
		maxY = r.H - 1
	}
	if minX > maxX || minY > maxY {
		return
	}
	r.Tris++
	inv := 1 / area
	// top-left rule biases
	bias := func(ax, ay, bx, by float64) float64 {
		dy := by - ay
		dx := bx - ax
		if (dy == 0 && dx > 0) || dy < 0 {
			return 0
		}
		return -1e-9
	}
	b0 := bias(p1.x, p1.y, p2.x, p2.y)
	b1 := bias(p2.x, p2.y, p0.x, p0.y)
	b2 := bias(p0.x, p0.y, p1.x, p1.y)
	// incremental edge functions
	e0dx, e0dy := -(p2.y - p1.y), (p2.x - p1.x)
	e1dx, e1dy := -(p0.y - p2.y), (p0.x - p2.x)
	e2dx, e2dy := -(p1.y - p0.y), (p1.x - p0.x)
	sx := float64(minX) + 0.5
	sy := float64(minY) + 0.5
	w0row := edge(p1.x, p1.y, p2.x, p2.y, sx, sy)
	w1row := edge(p2.x, p2.y, p0.x, p0.y, sx, sy)
	w2row := edge(p0.x, p0.y, p1.x, p1.y, sx, sy)
	var tw, th int
	var tpix []uint32
	pow2 := false
	if tex != nil {
		tw, th, tpix = tex.W, tex.H, tex.Pix
		pow2 = tw&(tw-1) == 0 && th&(th-1) == 0
	}
	cpix := r.Color.Pix
	W := r.W
	shadeOnly := tex == nil
	for y := minY; y <= maxY; y++ {
		w0, w1, w2 := w0row, w1row, w2row
		row := y * W
		for x := minX; x <= maxX; x++ {
			if w0+b0 >= 0 && w1+b1 >= 0 && w2+b2 >= 0 {
				l0, l1, l2 := w0*inv, w1*inv, w2*inv
				iz := l0*p0.iz + l1*p1.iz + l2*p2.iz
				i := row + x
				zf := float32(iz)
				switch mode {
				case ModeOpaque, ModeCutout:
					if zf <= r.Z[i] {
						goto next
					}
				case ModeShadow:
					if zf*1.002 < r.Z[i] || r.shadowMark[i] == r.shadowID {
						goto next
					}
				default:
					if zf <= r.Z[i] {
						goto next
					}
				}
				{
					var col uint32 = 0xffffffff
					if !shadeOnly {
						zz := 1 / iz
						u := (l0*p0.uz + l1*p1.uz + l2*p2.uz) * zz
						v := (l0*p0.vz + l1*p1.vz + l2*p2.vz) * zz
						ui, vi := int(math.Floor(u)), int(math.Floor(v))
						if pow2 {
							ui &= tw - 1
							vi &= th - 1
						} else {
							ui %= tw
							if ui < 0 {
								ui += tw
							}
							vi %= th
							if vi < 0 {
								vi += th
							}
						}
						col = tpix[vi*tw+ui]
					}
					a := col >> 24
					switch mode {
					case ModeOpaque:
						a = 255
					case ModeCutout:
						if a < 128 {
							goto next
						}
					case ModeShadow:
						if a < 40 {
							goto next
						}
						k := 1 - r.ShadowK*float32(a)/255
						r.shadowMark[i] = r.shadowID
						cpix[i] = scaleCol(cpix[i], k, k, k*1.04)
						goto next
					}
					cr := l0*float64(p0.r) + l1*float64(p1.r) + l2*float64(p2.r)
					cg := l0*float64(p0.g) + l1*float64(p1.g) + l2*float64(p2.g)
					cb := l0*float64(p0.b) + l1*float64(p1.b) + l2*float64(p2.b)
					lit := scaleCol(col, float32(cr), float32(cg), float32(cb))
					switch mode {
					case ModeBlend:
						cpix[i] = blendCol(cpix[i], lit, a)
					case ModeGlow:
						cpix[i] = addCol(cpix[i], lit, a)
					default:
						cpix[i] = 0xff000000 | lit&0xffffff
						r.Z[i] = zf
					}
				}
			}
		next:
			w0 += e0dx
			w1 += e1dx
			w2 += e2dx
		}
		w0row += e0dy
		w1row += e1dy
		w2row += e2dy
	}
}

func scaleCol(c uint32, r, g, b float32) uint32 {
	cr := float32(c>>16&255) * r
	cg := float32(c>>8&255) * g
	cb := float32(c&255) * b
	if cr > 255 {
		cr = 255
	}
	if cg > 255 {
		cg = 255
	}
	if cb > 255 {
		cb = 255
	}
	return c&0xff000000 | uint32(cr)<<16 | uint32(cg)<<8 | uint32(cb)
}

func blendCol(dst, src uint32, a uint32) uint32 {
	ia := 255 - a
	r := ((src>>16&255)*a + (dst>>16&255)*ia) / 255
	g := ((src>>8&255)*a + (dst>>8&255)*ia) / 255
	b := ((src&255)*a + (dst&255)*ia) / 255
	return 0xff000000 | r<<16 | g<<8 | b
}

func addCol(dst, src uint32, a uint32) uint32 {
	r := (dst >> 16 & 255) + (src>>16&255)*a/255
	g := (dst >> 8 & 255) + (src>>8&255)*a/255
	b := (dst & 255) + (src&255)*a/255
	if r > 255 {
		r = 255
	}
	if g > 255 {
		g = 255
	}
	if b > 255 {
		b = 255
	}
	return 0xff000000 | r<<16 | g<<8 | b
}

// SpriteOpt controls how a sprite is put into the scene.
type SpriteOpt struct {
	Light      [3]float32 // multiplier; zero means 1,1,1
	Alpha      uint8      // 0 = opaque
	Flash      uint8      // blend toward white
	Solid      uint32     // draw as a solid colour silhouette
	NoZWrite   bool
	Behind     uint32 // if set, pixels hidden by scenery are drawn in this colour (a silhouette)
	BehindA    uint8
	FlipX      bool
	DepthBias  float32
	IgnoreZ    bool
	ScaleX     int // integer upscale (0/1 = 1:1)
	ClipBottom int // rows hidden from the bottom (wading, swimming)
	// Upright, if set, makes the sprite a vertical plane standing on the
	// ground at its base row (BaseRow, from the top of the image) rather
	// than a card at one depth: each row takes the true depth of that
	// plane, so someone standing in front of a wall is in front of all of
	// it, not just their feet.
	Upright *Cam3
	BaseRow int
}

// Sprite draws img with its top-left at (x,y) at a single depth d (the
// depth of its base on the ground), testing and writing the depth buffer.
func (r *Raster) Sprite(img *Image, x, y int, d float64, o SpriteOpt) {
	if img == nil {
		return
	}
	iz0 := float32(1/d) * (1 + o.DepthBias)
	iz := iz0
	// on a vertical plane 1/depth is linear in the screen row:
	// 1/d = (cos p + t sin p) / (camZ - planeZ), t = (CY - row) / F
	var base float64
	if c := o.Upright; c != nil {
		base = c.cp + (c.CY-float64(y+o.BaseRow))/c.F*c.sp
	}
	lr, lg, lb := o.Light[0], o.Light[1], o.Light[2]
	if lr == 0 && lg == 0 && lb == 0 {
		lr, lg, lb = 1, 1, 1
	}
	h := img.H - o.ClipBottom
	for yy := 0; yy < h; yy++ {
		py := y + yy
		if py < 0 || py >= r.H {
			continue
		}
		if c := o.Upright; c != nil && base > 0.01 {
			k := (c.cp + (c.CY-float64(py))/c.F*c.sp) / base
			iz = iz0 * float32(max(k, 0.2))
		}
		row := py * r.W
		srow := yy * img.W
		for xx := 0; xx < img.W; xx++ {
			px := x + xx
			if px < 0 || px >= r.W {
				continue
			}
			sx := xx
			if o.FlipX {
				sx = img.W - 1 - xx
			}
			c := img.Pix[srow+sx]
			a := c >> 24
			if a < 100 {
				continue
			}
			i := row + px
			if !o.IgnoreZ && iz <= r.Z[i] {
				if o.Behind != 0 {
					r.Color.Pix[i] = blendCol(r.Color.Pix[i], o.Behind, uint32(o.BehindA))
				}
				continue
			}
			if o.Solid != 0 {
				c = o.Solid
			} else {
				c = scaleCol(c, lr, lg, lb)
				if o.Flash > 0 {
					c = blendCol(c, 0xffffffff, uint32(o.Flash))
				}
			}
			if o.Alpha > 0 {
				r.Color.Pix[i] = blendCol(r.Color.Pix[i], c, uint32(o.Alpha))
			} else {
				r.Color.Pix[i] = 0xff000000 | c&0xffffff
				if !o.NoZWrite {
					r.Z[i] = iz
				}
			}
		}
	}
}

// FillEllipseDepth darkens an ellipse on whatever is drawn at depth >= d
// (a soft blob shadow under a character or prop).
func (r *Raster) ShadowEllipse(cx, cy, rx, ry float64, d float64, k float32) {
	iz := float32(1/d) * 1.01
	x0, x1 := int(cx-rx), int(cx+rx)
	y0, y1 := int(cy-ry), int(cy+ry)
	for y := y0; y <= y1; y++ {
		if y < 0 || y >= r.H {
			continue
		}
		for x := x0; x <= x1; x++ {
			if x < 0 || x >= r.W {
				continue
			}
			fx := (float64(x) + 0.5 - cx) / rx
			fy := (float64(y) + 0.5 - cy) / ry
			dd := fx*fx + fy*fy
			if dd > 1 {
				continue
			}
			i := y*r.W + x
			if r.Z[i] > iz {
				continue // something nearer covers it
			}
			s := k
			if dd > 0.55 {
				s = k * 0.6
			}
			r.Color.Pix[i] = scaleCol(r.Color.Pix[i], 1-s, 1-s, 1-s*0.9)
		}
	}
}
