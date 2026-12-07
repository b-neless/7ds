package engine

import (
	"math"
	"runtime"
	"sync"
)

// A small software 3D rasteriser for the handheld look: low-poly geometry
// with pixel textures, perspective-correct, a depth buffer, per-vertex
// light, cut-out transparency, and 2D sprites placed into the same depth
// buffer so scenery and characters occlude each other correctly.
//
// World axes: X east, Y up, Z south. The camera sits south of its target,
// raised, looking north and down at a fixed pitch.
//
// Precision. Callers work in logical pixels (the camera's own screen, the
// size the art is drawn for); the raster can hold K physical pixels to
// each logical one. Geometry is rasterised at the physical resolution
// from unrounded projected coordinates, and sprites are placed at their
// fractional positions, so a scene moves in steps of 1/K of an art pixel
// rather than whole art pixels. Nothing is rounded before rasterisation.
//
// Sampling. With Smooth on, textures and sprites are sampled sharp but
// anti-aliased: inside a texel the colour is exactly the texel's; across
// a texel boundary it blends over one physical pixel, by how much of the
// pixel each texel covers. Texels keep their hard pixel-art look, but
// their edges no longer jump a whole pixel at a time as the camera moves
// (the shimmer of nearest-neighbour sampling). With Smooth off, sampling
// is nearest-neighbour, as the classic look had it.
//
// Draws are recorded and carried out together when the picture is next
// read (View, Flush), split across the processor's cores by bands of
// rows; every band runs every draw in order, so the result is exactly as
// if they had been drawn one by one.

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

// Project returns screen coordinates (logical pixels) and depth.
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

// Unproject casts a ray through a screen point (logical pixels) and
// returns where it meets the horizontal plane y = py.
func (c *Cam3) Unproject(sx, sy, py float64) (x, z float64, ok bool) {
	rx := (sx - c.CX) / c.F
	ru := -(sy - c.CY) / c.F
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
	W, H   int // physical pixels
	K      int // physical pixels to a logical one
	LW, LH int // logical size: what the camera and the callers work in
	Color  *Image
	Z      []float32 // 1/depth; 0 is infinitely far
	Cull   bool
	// Shadow strength for ModeShadow (0..1)
	ShadowK float32
	// Smooth: sharp, anti-aliased texel and sprite edges (see above)
	Smooth bool
	// stencil for shadows so overlapping shadows don't double up
	shadowMark []uint16
	shadowID   uint16
	// Tris counts triangles drawn (for the debug overlay)
	Tris int
	// Serial runs the recorded draws on one core (for measuring)
	Serial bool

	cmds  []rcmd
	tris  []rtri
	sprs  []rspr
	ells  []rell
	bands int
}

type rcmd struct {
	kind uint8 // 0 triangle, 1 sprite, 2 shadow ellipse
	i    int32
}

type rtri struct {
	p    [3]pv
	tex  *Image
	mode uint8
	sid  uint16
	sk   float32
}

type rspr struct {
	img  *Image
	x, y float64 // physical top-left, unrounded
	d    float64
	o    SpriteOpt
}

type rell struct {
	cx, cy, rx, ry, d float64
	k                 float32
}

func NewRaster(w, h int) *Raster { return NewRasterK(w, h, 1) }

// NewRasterK: a raster of lw x lh logical pixels, k physical pixels to each.
func NewRasterK(lw, lh, k int) *Raster {
	if k < 1 {
		k = 1
	}
	w, h := lw*k, lh*k
	bands := runtime.NumCPU()
	if bands > 8 {
		bands = 8
	}
	return &Raster{W: w, H: h, K: k, LW: lw, LH: lh, Color: NewImage(w, h), Z: make([]float32, w*h), Cull: true, ShadowK: 0.62, shadowMark: make([]uint16, w*h), bands: bands}
}

// View: the finished picture so far (draws recorded are carried out first).
func (r *Raster) View() *Image {
	r.Flush()
	return r.Color
}

func (r *Raster) Clear(col uint32) {
	r.cmds, r.tris, r.sprs, r.ells = r.cmds[:0], r.tris[:0], r.sprs[:0], r.ells[:0]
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
	r.Flush()
	r.shadowID++
	if r.shadowID == 0 {
		for i := range r.shadowMark {
			r.shadowMark[i] = 0
		}
		r.shadowID = 1
	}
}

// Flush carries out the recorded draws, band by band, in parallel.
func (r *Raster) Flush() {
	if len(r.cmds) == 0 {
		return
	}
	n := r.bands
	if r.Serial || n < 2 || r.H < 64 || len(r.cmds) < 8 {
		n = 1
	}
	if n == 1 {
		r.run(0, r.H)
	} else {
		var wg sync.WaitGroup
		h := (r.H + n - 1) / n
		for b := 0; b < n; b++ {
			y0, y1 := b*h, min((b+1)*h, r.H)
			if y0 >= y1 {
				break
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				r.run(y0, y1)
			}()
		}
		wg.Wait()
	}
	r.cmds, r.tris, r.sprs, r.ells = r.cmds[:0], r.tris[:0], r.sprs[:0], r.ells[:0]
}

// run carries out every recorded draw within rows [y0, y1).
func (r *Raster) run(y0, y1 int) {
	for _, c := range r.cmds {
		switch c.kind {
		case 0:
			t := &r.tris[c.i]
			r.tri(&t.p[0], &t.p[1], &t.p[2], t.tex, int(t.mode), t.sid, t.sk, y0, y1)
		case 1:
			s := &r.sprs[c.i]
			r.sprite(s, y0, y1)
		case 2:
			e := &r.ells[c.i]
			r.shadowEllipse(e, y0, y1)
		}
	}
}

type pv struct {
	x, y, iz float64
	uz, vz   float64
	r, g, b  float32
}

func (r *Raster) project(c *Cam3, v *Vert) pv {
	sx, sy, d := c.Project(v.X, v.Y, v.Z)
	k := float64(r.K)
	iz := 1 / d
	return pv{x: sx * k, y: sy * k, iz: iz, uz: v.U * iz, vz: v.V * iz, r: v.R, g: v.G, b: v.B}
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
		in := [3]Vert{a, b, cc}
		ds := [3]float64{da, db, dc}
		var out [4]Vert
		no := 0
		for i := 0; i < 3; i++ {
			j := (i + 1) % 3
			if ds[i] >= n {
				out[no] = in[i]
				no++
			}
			if (ds[i] >= n) != (ds[j] >= n) {
				t := (n - ds[i]) / (ds[j] - ds[i])
				out[no] = lerpVert(&in[i], &in[j], t)
				no++
			}
		}
		for i := 1; i+1 < no; i++ {
			r.addTri(r.project(c, &out[0]), r.project(c, &out[i]), r.project(c, &out[i+1]), tex, mode)
		}
		return
	}
	r.addTri(r.project(c, &a), r.project(c, &b), r.project(c, &cc), tex, mode)
}

// addTri records a projected triangle (culled now, while Cull says so).
func (r *Raster) addTri(p0, p1, p2 pv, tex *Image, mode int) {
	area := edge(p0.x, p0.y, p1.x, p1.y, p2.x, p2.y)
	if area == 0 {
		return
	}
	if area < 0 {
		if r.Cull {
			return
		}
		p1, p2 = p2, p1
	}
	if math.Max(p0.x, math.Max(p1.x, p2.x)) < 0 || math.Min(p0.x, math.Min(p1.x, p2.x)) > float64(r.W) ||
		math.Max(p0.y, math.Max(p1.y, p2.y)) < 0 || math.Min(p0.y, math.Min(p1.y, p2.y)) > float64(r.H) {
		return
	}
	r.Tris++
	r.cmds = append(r.cmds, rcmd{0, int32(len(r.tris))})
	r.tris = append(r.tris, rtri{p: [3]pv{p0, p1, p2}, tex: tex, mode: uint8(mode), sid: r.shadowID, sk: r.ShadowK})
}

// Quad draws a quad given clockwise corners (as seen from its front).
func (r *Raster) Quad(c *Cam3, v0, v1, v2, v3 Vert, tex *Image, mode int) {
	r.Tri(c, v0, v1, v2, tex, mode)
	r.Tri(c, v0, v2, v3, tex, mode)
}

func edge(ax, ay, bx, by, px, py float64) float64 {
	return (bx-ax)*(py-ay) - (by-ay)*(px-ax)
}

// sharp: where a sample at texel coordinate u with a pixel footprint of
// fw texels falls: texel i, blended toward texel i+1 by f. Inside a texel
// f is 0; it rises only across the boundary, over one pixel.
func sharp(u, fw float64) (int, float32) {
	s := math.Floor(u + 0.5)
	t := (u - s) / fw
	switch {
	case t <= -0.5:
		return int(s) - 1, 0
	case t >= 0.5:
		return int(s), 0
	}
	return int(s) - 1, float32(t + 0.5)
}

func wrapT(i, n int, pow2 bool) int {
	if pow2 {
		return i & (n - 1)
	}
	i %= n
	if i < 0 {
		i += n
	}
	return i
}

func (r *Raster) tri(p0, p1, p2 *pv, tex *Image, mode int, sid uint16, sk float32, by0, by1 int) {
	area := edge(p0.x, p0.y, p1.x, p1.y, p2.x, p2.y)
	if area <= 0 {
		return
	}
	minX := int(math.Floor(math.Min(p0.x, math.Min(p1.x, p2.x))))
	maxX := int(math.Ceil(math.Max(p0.x, math.Max(p1.x, p2.x))))
	minY := int(math.Floor(math.Min(p0.y, math.Min(p1.y, p2.y))))
	maxY := int(math.Ceil(math.Max(p0.y, math.Max(p1.y, p2.y))))
	if minX < 0 {
		minX = 0
	}
	if minY < by0 {
		minY = by0
	}
	if maxX > r.W-1 {
		maxX = r.W - 1
	}
	if maxY > by1-1 {
		maxY = by1 - 1
	}
	if minX > maxX || minY > maxY {
		return
	}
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
	// edge functions: their steps along a row and down a column
	e0dx, e0dy := -(p2.y - p1.y), (p2.x - p1.x)
	e1dx, e1dy := -(p0.y - p2.y), (p0.x - p2.x)
	e2dx, e2dy := -(p1.y - p0.y), (p1.x - p0.x)
	sx := float64(minX) + 0.5
	sy := float64(minY) + 0.5
	w0row := edge(p1.x, p1.y, p2.x, p2.y, sx, sy)
	w1row := edge(p2.x, p2.y, p0.x, p0.y, sx, sy)
	w2row := edge(p0.x, p0.y, p1.x, p1.y, sx, sy)
	// every interpolated value is affine on the screen: its steps
	grad := func(a, b, c float64) (float64, float64) {
		return (e0dx*a + e1dx*b + e2dx*c) * inv, (e0dy*a + e1dy*b + e2dy*c) * inv
	}
	dizx, dizy := grad(p0.iz, p1.iz, p2.iz)
	duzx, duzy := grad(p0.uz, p1.uz, p2.uz)
	dvzx, dvzy := grad(p0.vz, p1.vz, p2.vz)
	drx, _ := grad(float64(p0.r), float64(p1.r), float64(p2.r))
	dgx, _ := grad(float64(p0.g), float64(p1.g), float64(p2.g))
	dbx, _ := grad(float64(p0.b), float64(p1.b), float64(p2.b))
	var tw, th int
	var tpix []uint32
	pow2 := false
	if tex != nil {
		tw, th, tpix = tex.W, tex.H, tex.Pix
		pow2 = tw&(tw-1) == 0 && th&(th-1) == 0
	}
	smooth := r.Smooth && tex != nil
	// a pixel's footprint in texels, taken at the triangle's middle (the
	// long lens keeps it nearly the same across one triangle)
	var ifu, ifv, hu, hv float64
	if smooth {
		iz := (p0.iz + p1.iz + p2.iz) / 3
		uz, vz := (p0.uz+p1.uz+p2.uz)/3, (p0.vz+p1.vz+p2.vz)/3
		zz := 1 / iz
		u, v := uz*zz, vz*zz
		fwu := math.Abs((duzx-u*dizx)*zz) + math.Abs((duzy-u*dizy)*zz)
		fwv := math.Abs((dvzx-v*dizx)*zz) + math.Abs((dvzy-v*dizy)*zz)
		ifu, ifv = 1/math.Max(fwu, 1e-4), 1/math.Max(fwv, 1e-4)
		hu, hv = 0.5/ifu, 0.5/ifv
	}
	cpix := r.Color.Pix
	zbuf := r.Z
	W := r.W
	shadeOnly := tex == nil
	inside := func(w0, w1, w2 float64) bool { return w0+b0 >= 0 && w1+b1 >= 0 && w2+b2 >= 0 }
	for y := minY; y <= maxY; y++ {
		// the row's span: where all three edges are satisfied
		xl, xr := minX, maxX
		for _, ed := range [3][2]float64{{w0row + b0, e0dx}, {w1row + b1, e1dx}, {w2row + b2, e2dx}} {
			w, d := ed[0], ed[1]
			switch {
			case d > 0:
				xl = max(xl, minX+int(math.Ceil(-w/d))-1)
			case d < 0:
				xr = min(xr, minX+int(math.Floor(w/-d))+1)
			case w < 0:
				xr = xl - 1
			}
		}
		at := func(x int) (float64, float64, float64) {
			f := float64(x - minX)
			return w0row + e0dx*f, w1row + e1dx*f, w2row + e2dx*f
		}
		// the division above is close; the edge test itself decides
		for xl <= xr {
			if a, b, c := at(xl); inside(a, b, c) {
				break
			}
			xl++
		}
		for xr >= xl {
			if a, b, c := at(xr); inside(a, b, c) {
				break
			}
			xr--
		}
		if xl <= xr {
			w0, w1, w2 := at(xl)
			l0, l1, l2 := w0*inv, w1*inv, w2*inv
			iz := l0*p0.iz + l1*p1.iz + l2*p2.iz
			uz := l0*p0.uz + l1*p1.uz + l2*p2.uz
			vz := l0*p0.vz + l1*p1.vz + l2*p2.vz
			cr := l0*float64(p0.r) + l1*float64(p1.r) + l2*float64(p2.r)
			cg := l0*float64(p0.g) + l1*float64(p1.g) + l2*float64(p2.g)
			cb := l0*float64(p0.b) + l1*float64(p1.b) + l2*float64(p2.b)
			row := y * W
			for x := xl; x <= xr; x, iz, uz, vz, cr, cg, cb = x+1, iz+dizx, uz+duzx, vz+dvzx, cr+drx, cg+dgx, cb+dbx {
				i := row + x
				zf := float32(iz)
				switch mode {
				case ModeShadow:
					if zf*1.002 < zbuf[i] || r.shadowMark[i] == sid {
						continue
					}
				default:
					if zf <= zbuf[i] {
						continue
					}
				}
				var col uint32 = 0xffffffff
				if !shadeOnly {
					zz := 1 / iz
					u, v := uz*zz, vz*zz
					if smooth {
						// most pixels lie inside one texel: that texel, and done
						const off = 1 << 20
						fu0, fv0 := u+off, v+off
						iu, iv := int(fu0), int(fv0)
						fru, frv := fu0-float64(iu), fv0-float64(iv)
						if fru >= hu && fru <= 1-hu && frv >= hv && frv <= 1-hv {
							if pow2 {
								col = tpix[(iv&(th-1))*tw+iu&(tw-1)]
							} else {
								col = tpix[wrapT(iv-off, th, false)*tw+wrapT(iu-off, tw, false)]
							}
						} else {
							col = sampleSharp(tpix, tw, th, pow2, u, v, ifu, ifv)
						}
					} else {
						const off = 1 << 20
						ui, vi := wrapT(int(u+off)-off, tw, pow2), wrapT(int(v+off)-off, th, pow2)
						col = tpix[vi*tw+ui]
					}
				}
				a := col >> 24
				switch mode {
				case ModeOpaque:
					a = 255
				case ModeCutout:
					if a < 128 {
						continue
					}
				case ModeShadow:
					if a < 40 {
						continue
					}
					k := 1 - sk*float32(a)/255
					r.shadowMark[i] = sid
					cpix[i] = scaleCol(cpix[i], k, k, k*1.04)
					continue
				}
				lit := scaleCol(col, float32(cr), float32(cg), float32(cb))
				switch mode {
				case ModeBlend:
					cpix[i] = blendCol(cpix[i], lit, a)
				case ModeGlow:
					cpix[i] = addCol(cpix[i], lit, a)
				default:
					cpix[i] = 0xff000000 | lit&0xffffff
					zbuf[i] = zf
				}
			}
		}
		w0row += e0dy
		w1row += e1dy
		w2row += e2dy
	}
}

// sharpAxis: along one texture axis, the texel at coordinate u and how
// far toward the next one to blend (see sharp), for a pixel footprint of
// 1/iw texels (hw is half of it). Inside a texel there's no blend; only
// within half a pixel of a boundary does the next texel come in.
func sharpAxis(u, iw, hw float64) (int, float32) {
	const off = 1 << 20 // keeps the conversion a floor for negative u too
	fu0 := u + off
	iu := int(fu0)
	fr := fu0 - float64(iu)
	iu -= off
	if hw >= 0.5 {
		// texels smaller than a pixel: an even blend across the nearer boundary
		if fr < 0.5 {
			return iu - 1, float32(math.Min(1, math.Max(0, fr*iw+0.5)))
		}
		return iu, float32(math.Min(1, math.Max(0, (fr-1)*iw+0.5)))
	}
	switch {
	case fr < hw:
		return iu - 1, float32(fr*iw + 0.5)
	case fr > 1-hw:
		return iu, float32((fr-1)*iw + 0.5)
	}
	return iu, 0
}

// sampleSharp: the texel at (u, v), its edges anti-aliased over a pixel
// whose footprint is 1/ifu by 1/ifv texels (see sharp).
func sampleSharp(pix []uint32, tw, th int, pow2 bool, u, v, ifu, ifv float64) uint32 {
	ui, fu := sharpAxis(u, ifu, 0.5/ifu)
	vi, fv := sharpAxis(v, ifv, 0.5/ifv)
	u0, v0 := wrapT(ui, tw, pow2), wrapT(vi, th, pow2)
	c00 := pix[v0*tw+u0]
	switch {
	case fu == 0 && fv == 0:
		return c00
	case fv == 0:
		return lerpTexel(c00, pix[v0*tw+wrapT(ui+1, tw, pow2)], fu)
	case fu == 0:
		return lerpTexel(c00, pix[wrapT(vi+1, th, pow2)*tw+u0], fv)
	}
	u1, v1 := wrapT(ui+1, tw, pow2), wrapT(vi+1, th, pow2)
	top := lerpTexel(c00, pix[v0*tw+u1], fu)
	bot := lerpTexel(pix[v1*tw+u0], pix[v1*tw+u1], fu)
	return lerpTexel(top, bot, fv)
}

// lerpTexel: a texel blended toward another by f, colour weighted by
// alpha (a transparent texel lends no colour, only its transparency).
func lerpTexel(a, b uint32, f float32) uint32 {
	if a == b || f <= 0 {
		return a
	}
	if f >= 1 {
		return b
	}
	aa, ba := a>>24, b>>24
	if aa == 255 && ba == 255 {
		w := uint32(f*256 + 0.5)
		iw := 256 - w
		return 0xff000000 | ((a>>16&255)*iw+(b>>16&255)*w)>>8<<16 | ((a>>8&255)*iw+(b>>8&255)*w)>>8<<8 | ((a&255)*iw+(b&255)*w)>>8
	}
	wa := float32(aa) * (1 - f)
	wb := float32(ba) * f
	al := wa + wb
	if al <= 0 {
		return 0
	}
	ia := 1 / al
	r := (float32(a>>16&255)*wa + float32(b>>16&255)*wb) * ia
	g := (float32(a>>8&255)*wa + float32(b>>8&255)*wb) * ia
	bb := (float32(a&255)*wa + float32(b&255)*wb) * ia
	return uint32(al+0.5)<<24 | uint32(r+0.5)<<16 | uint32(g+0.5)<<8 | uint32(bb+0.5)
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
	ClipBottom int // rows hidden from the bottom (wading, swimming)
	// Upright, if set, makes the sprite a vertical plane standing on the
	// ground at its base row (BaseRow, from the top of the image) rather
	// than a card at one depth: each row takes the true depth of that
	// plane, so someone standing in front of a wall is in front of all of
	// it, not just their feet.
	Upright *Cam3
	BaseRow int
}

// Sprite draws img with its top-left at (x, y) in logical pixels, at a
// single depth d (the depth of its base on the ground), testing and
// writing the depth buffer. The position is kept to the physical pixel:
// each art pixel is K x K physical pixels, and with Smooth on its edges
// fall where they truly are.
func (r *Raster) Sprite(img *Image, x, y float64, d float64, o SpriteOpt) {
	if img == nil {
		return
	}
	k := float64(r.K)
	px, py := x*k, y*k
	if px > float64(r.W) || py > float64(r.H) || px+float64(img.W)*k < 0 || py+float64(img.H)*k < 0 {
		return
	}
	r.cmds = append(r.cmds, rcmd{1, int32(len(r.sprs))})
	r.sprs = append(r.sprs, rspr{img: img, x: px, y: py, d: d, o: o})
}

func (r *Raster) sprite(s *rspr, by0, by1 int) {
	img, o := s.img, &s.o
	K := r.K
	kf := float64(K)
	iz0 := float32(1/s.d) * (1 + o.DepthBias)
	iz := iz0
	// on a vertical plane 1/depth is linear in the screen row:
	// 1/d = (cos p + t sin p) / (camZ - planeZ), t = (CY - row) / F
	var base float64
	if c := o.Upright; c != nil {
		base = c.cp + (c.CY-(s.y/kf+float64(o.BaseRow)))/c.F*c.sp
	}
	lr, lg, lb := o.Light[0], o.Light[1], o.Light[2]
	if lr == 0 && lg == 0 && lb == 0 {
		lr, lg, lb = 1, 1, 1
	}
	h := img.H - o.ClipBottom
	if h <= 0 {
		return
	}
	smooth := r.Smooth && K > 1
	var x0, y0, x1, y1 int
	if smooth {
		x0, y0 = int(math.Floor(s.x)), int(math.Floor(s.y))
		x1, y1 = int(math.Ceil(s.x+float64(img.W)*kf)), int(math.Ceil(s.y+float64(h)*kf))
	} else {
		x0, y0 = int(math.Floor(s.x)), int(math.Floor(s.y))
		x1, y1 = x0+img.W*K, y0+h*K
	}
	y0, y1 = max(y0, by0), min(y1, by1)
	x0c, x1c := max(x0, 0), min(x1, r.W)
	fw := 1 / kf
	for py := y0; py < y1; py++ {
		if c := o.Upright; c != nil && base > 0.01 {
			kk := (c.cp + (c.CY-float64(py)/kf)/c.F*c.sp) / base
			iz = iz0 * float32(max(kk, 0.2))
		}
		var vi int
		var fv float32
		if smooth {
			vi, fv = sharp((float64(py)+0.5-s.y)/kf, fw)
		} else {
			vi = (py - int(math.Floor(s.y))) / K
		}
		row := py * r.W
		for px := x0c; px < x1c; px++ {
			var c uint32
			if smooth {
				ui, fu := sharp((float64(px)+0.5-s.x)/kf, fw)
				c = spriteTexel(img, h, ui, vi, fu, fv, o.FlipX)
			} else {
				ui := (px - x0) / K
				if ui >= img.W || vi < 0 || vi >= h {
					continue
				}
				if o.FlipX {
					ui = img.W - 1 - ui
				}
				c = img.Pix[vi*img.W+ui]
			}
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
			switch {
			case o.Alpha > 0:
				r.Color.Pix[i] = blendCol(r.Color.Pix[i], c, uint32(o.Alpha)*a/255)
			case a < 250 && smooth:
				// an anti-aliased edge: over what's there, and not in the depth
				r.Color.Pix[i] = blendCol(r.Color.Pix[i], c, a)
				if a >= 180 && !o.NoZWrite {
					r.Z[i] = iz
				}
			default:
				r.Color.Pix[i] = 0xff000000 | c&0xffffff
				if !o.NoZWrite {
					r.Z[i] = iz
				}
			}
		}
	}
}

// spriteTexel: a sprite's colour at (ui+fu, vi+fv), outside it transparent.
func spriteTexel(img *Image, h, ui, vi int, fu, fv float32, flip bool) uint32 {
	at := func(x, y int) uint32 {
		if x < 0 || y < 0 || x >= img.W || y >= h {
			return 0
		}
		if flip {
			x = img.W - 1 - x
		}
		return img.Pix[y*img.W+x]
	}
	if fu == 0 && fv == 0 {
		return at(ui, vi)
	}
	var r, g, b, a float32
	add := func(c uint32, w float32) {
		if w == 0 {
			return
		}
		ca := float32(c>>24) * w
		a += ca
		r += float32(c>>16&255) * ca
		g += float32(c>>8&255) * ca
		b += float32(c&255) * ca
	}
	add(at(ui, vi), (1-fu)*(1-fv))
	add(at(ui+1, vi), fu*(1-fv))
	add(at(ui, vi+1), (1-fu)*fv)
	add(at(ui+1, vi+1), fu*fv)
	if a <= 0 {
		return 0
	}
	inv := 1 / a
	return uint32(a+0.5)<<24 | uint32(r*inv+0.5)<<16 | uint32(g*inv+0.5)<<8 | uint32(b*inv+0.5)
}

// ShadowEllipse darkens an ellipse (logical pixels) on whatever is drawn
// at depth >= d (a soft blob shadow under a character or prop).
func (r *Raster) ShadowEllipse(cx, cy, rx, ry float64, d float64, k float32) {
	kf := float64(r.K)
	r.cmds = append(r.cmds, rcmd{2, int32(len(r.ells))})
	r.ells = append(r.ells, rell{cx: cx * kf, cy: cy * kf, rx: rx * kf, ry: ry * kf, d: d, k: k})
}

func (r *Raster) shadowEllipse(e *rell, by0, by1 int) {
	iz := float32(1/e.d) * 1.01
	cx, cy, rx, ry := e.cx, e.cy, e.rx, e.ry
	x0, x1 := int(cx-rx), int(cx+rx)
	y0, y1 := max(int(cy-ry), by0), min(int(cy+ry), by1-1)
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
			s := e.k
			if dd > 0.55 {
				s = e.k * 0.6
			}
			r.Color.Pix[i] = scaleCol(r.Color.Pix[i], 1-s, 1-s, 1-s*0.9)
		}
	}
}

// Pen draws pixel art in logical pixels on the finished picture (smoke,
// birds, sparks): each art pixel is a K x K block, placed at the pen's
// fractional offset so small things drift smoothly rather than hopping.
type Pen struct {
	R      *Raster
	FX, FY float64 // fraction of a logical pixel to shift everything by
}

// PenAt: a pen whose integer origin is (floor(fx), floor(fy)), returned
// with it: draw at x+dx, y+dy as before and the fraction is kept.
func (r *Raster) PenAt(fx, fy float64) (Pen, int, int) {
	r.Flush()
	x, y := math.Floor(fx), math.Floor(fy)
	return Pen{R: r, FX: fx - x, FY: fy - y}, int(x), int(y)
}

func (p Pen) block(x, y int) (int, int, int, int) {
	k := float64(p.R.K)
	x0 := int(math.Floor((float64(x) + p.FX) * k))
	y0 := int(math.Floor((float64(y) + p.FY) * k))
	return x0, y0, x0 + p.R.K, y0 + p.R.K
}

// Set fills one art pixel.
func (p Pen) Set(x, y int, c uint32) {
	x0, y0, x1, y1 := p.block(x, y)
	p.R.Color.FillRect(x0, y0, x1-x0, y1-y0, c)
}

// Blend blends one art pixel.
func (p Pen) Blend(x, y int, c uint32) {
	x0, y0, x1, y1 := p.block(x, y)
	p.R.Color.BlendRect(x0, y0, x1-x0, y1-y0, c)
}

// Behind: whether the art pixel at (x, y) is hidden by something nearer
// than inverse depth iz (scaled by slack).
func (p Pen) Behind(x, y int, iz, slack float32) bool {
	x0, y0, _, _ := p.block(x, y)
	x0 += p.R.K / 2
	y0 += p.R.K / 2
	if x0 < 0 || y0 < 0 || x0 >= p.R.W || y0 >= p.R.H {
		return true
	}
	return p.R.Z[y0*p.R.W+x0] > iz*slack
}

func (p Pen) HLine(x0, x1, y int, c uint32) {
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	for x := x0; x <= x1; x++ {
		p.Blend(x, y, c)
	}
}

func (p Pen) VLine(x, y0, y1 int, c uint32) {
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	for y := y0; y <= y1; y++ {
		p.Blend(x, y, c)
	}
}

func (p Pen) FillRect(x, y, w, h int, c uint32) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			p.Set(xx, yy, c)
		}
	}
}

// FillEllipse fills an axis-aligned ellipse inside the given box,
// smoothly at the physical resolution.
func (p Pen) FillEllipse(x, y, w, h int, c uint32) {
	if w <= 0 || h <= 0 {
		return
	}
	k := float64(p.R.K)
	cx, cy := (float64(x)+p.FX+float64(w)/2)*k, (float64(y)+p.FY+float64(h)/2)*k
	rx, ry := float64(w)/2*k, float64(h)/2*k
	img := p.R.Color
	for yy := int(math.Floor(cy - ry)); yy < int(math.Ceil(cy+ry)); yy++ {
		for xx := int(math.Floor(cx - rx)); xx < int(math.Ceil(cx+rx)); xx++ {
			dx := (float64(xx) + 0.5 - cx) / rx
			dy := (float64(yy) + 0.5 - cy) / ry
			if dx*dx+dy*dy <= 1.0 {
				img.Blend(xx, yy, c)
			}
		}
	}
}

func (p Pen) FillCircle(cx, cy, r int, c uint32) {
	p.FillEllipse(cx-r, cy-r, 2*r+1, 2*r+1, c)
}

// Canvas: what both a plain image and a Pen can draw.
type Canvas interface {
	Set(x, y int, c uint32)
	Blend(x, y int, c uint32)
	HLine(x0, x1, y int, c uint32)
	VLine(x, y0, y1 int, c uint32)
	FillRect(x, y, w, h int, c uint32)
	FillEllipse(x, y, w, h int, c uint32)
	FillCircle(cx, cy, r int, c uint32)
}
