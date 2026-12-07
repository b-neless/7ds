package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// The 3D scene. Terrain, cliffs, water, bridges, buildings and trees are
// real low-poly geometry with pixel textures; characters and small props
// are 2D sprites standing in the same depth buffer. A fixed raised camera
// looks north and down, like the handheld games this takes its look from.
// The simulation is untouched: this only reads the world.

const (
	view3W   = ScreenW / 2
	view3H   = ScreenH / 2
	camPitch = 1.05   // radians below the horizon (~60 degrees), calibrated against the handheld references
	camDist  = 1400.0 // world units from the camera to what it looks at (a long lens keeps walls upright)
	levelH   = 72.0   // world units per terrain level
	waterY   = -7.0
)

// kV: world units per texel up a vertical surface, so walls show one
// texel per screen pixel at the camera's pitch.
var kV = 2 / math.Cos(camPitch)

type scene3 struct {
	r      *e.Raster
	cam    e.Cam3
	bld    map[*Building]*bmesh
	trees  map[*Object]*mesh3
	stumps map[*Object]*mesh3
	m      *Map
	// connected fence geometry, rebuilt when a fence or its neighbours change
	fences map[*Object]*fenceCached
}

type tri3 struct {
	a, b, c e.Vert
	tex     *Img
	mode    uint8
}

type mesh3 struct {
	tris           []tri3
	minX, maxX     float64
	minZ, maxZ     float64
	ox, oz         float64
	shadowR, sOffZ float64
}

func (ms *mesh3) quad(tl, tr, br, bl e.Vert, tex *Img, mode int) {
	ms.tris = append(ms.tris, tri3{tl, tr, br, tex, uint8(mode)}, tri3{tl, br, bl, tex, uint8(mode)})
}

func (ms *mesh3) tri(a, b, c e.Vert, tex *Img, mode int) {
	ms.tris = append(ms.tris, tri3{a, b, c, tex, uint8(mode)})
}

func (s *scene3) draw(ms *mesh3, dx, dy, dz float64) {
	for i := range ms.tris {
		t := &ms.tris[i]
		a, b, c := t.a, t.b, t.c
		if dx != 0 || dy != 0 || dz != 0 {
			a.X, a.Y, a.Z = a.X+dx, a.Y+dy, a.Z+dz
			b.X, b.Y, b.Z = b.X+dx, b.Y+dy, b.Z+dz
			c.X, c.Y, c.Z = c.X+dx, c.Y+dy, c.Z+dz
		}
		s.r.Tri(&s.cam, a, b, c, t.tex, int(t.mode))
	}
}

func vtx(x, y, z, u, v float64, sh float32) e.Vert {
	return e.Vert{X: x, Y: y, Z: z, U: u, V: v, R: sh, G: sh, B: sh}
}

// face shading for the fixed sun: up, south (toward the camera), east, west
const (
	shTop   = 1.0
	shSouth = 0.86
	shEast  = 0.74
	shWest  = 0.64
)

// ---------------------------------------------------------------------------
// Terrain heights

func cliffLike(t Tile) bool { return t == TCliff || t == TCave || t == TStairs }

func (m *Map) heights() []float32 {
	if m.h3 != nil && m.h3ver == m.ver {
		return m.h3
	}
	n := m.W * m.H
	h := make([]float32, n)
	for i := 0; i < n; i++ {
		t := m.T[i]
		switch {
		case t == TVoid:
			h[i] = -1000
		case t == TRock:
			h[i] = levelH * 1.3
		case t.IsWater():
			h[i] = waterY
		case cliffLike(t):
			h[i] = 0
		case t == TBridge:
			h[i] = 2
		default:
			h[i] = float32(m.Height[i]) * levelH
		}
	}
	// cliffs step down from the high ground to the low in even ledges
	dist := func(high bool) []int {
		d := make([]int, n)
		var q []int
		for i := 0; i < n; i++ {
			d[i] = -1
		}
		for y := 0; y < m.H; y++ {
			for x := 0; x < m.W; x++ {
				i := y*m.W + x
				if !cliffLike(m.T[i]) {
					continue
				}
				for _, dd := range [][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
					nx, ny := x+dd[0], y+dd[1]
					if !m.In(nx, ny) {
						continue
					}
					j := ny*m.W + nx
					if cliffLike(m.T[j]) || m.T[j] == TVoid {
						continue
					}
					if (m.Height[j] > 0) == high && d[i] < 0 {
						d[i] = 1
						q = append(q, i)
					}
				}
			}
		}
		for len(q) > 0 {
			i := q[0]
			q = q[1:]
			x, y := i%m.W, i/m.W
			for _, dd := range [][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
				nx, ny := x+dd[0], y+dd[1]
				if !m.In(nx, ny) {
					continue
				}
				j := ny*m.W + nx
				if cliffLike(m.T[j]) && d[j] < 0 {
					d[j] = d[i] + 1
					q = append(q, j)
				}
			}
		}
		return d
	}
	dh, dl := dist(true), dist(false)
	for i := 0; i < n; i++ {
		if !cliffLike(m.T[i]) {
			continue
		}
		a, b := dh[i], dl[i]
		switch {
		case a < 0 && b < 0:
			h[i] = levelH / 2
		case a < 0:
			h[i] = 0
		case b < 0:
			h[i] = levelH
		default:
			h[i] = float32(levelH * float64(b) / float64(a+b))
		}
	}
	m.h3, m.h3ver = h, m.ver
	return h
}

func (m *Map) tileH(tx, ty int) float64 {
	if !m.In(tx, ty) {
		tx = max(0, min(m.W-1, tx))
		ty = max(0, min(m.H-1, ty))
	}
	return float64(m.heights()[ty*m.W+tx])
}

// stairEdges: a stair tile is a ramp from its north edge to its south edge.
func (m *Map) stairEdges(tx, ty int) (n, s float64) {
	h := m.tileH(tx, ty)
	n, s = h, h
	if m.At(tx, ty-1) == TStairs {
		n = (h + m.tileH(tx, ty-1)) / 2
	} else {
		n = m.tileH(tx, ty-1)
	}
	if m.At(tx, ty+1) == TStairs {
		s = (h + m.tileH(tx, ty+1)) / 2
	} else {
		s = m.tileH(tx, ty+1)
	}
	return
}

// GroundY is the height of the ground under a world position.
func (m *Map) GroundY(x, y float64) float64 {
	tx, ty := int(math.Floor(x/TS)), int(math.Floor(y/TS))
	if m.At(tx, ty) == TStairs {
		n, s := m.stairEdges(tx, ty)
		f := y/TS - float64(ty)
		return n + (s-n)*f
	}
	h := m.tileH(tx, ty)
	if h < -100 {
		return 0
	}
	if h < 0 {
		return 0 // waders and swimmers stand in it
	}
	return h
}

// ---------------------------------------------------------------------------
// The frame

func (g *Game) scene() *scene3 {
	R := g.R
	k := g.worldK()
	if R.s3 == nil || R.s3.r.K != k {
		old := R.s3
		R.s3 = &scene3{r: e.NewRasterK(view3W, view3H, k), bld: map[*Building]*bmesh{}, trees: map[*Object]*mesh3{}}
		if old != nil {
			R.s3.bld, R.s3.trees, R.s3.stumps, R.s3.fences = old.bld, old.trees, old.stumps, old.fences
		}
	}
	R.s3.r.Smooth = g.smoothTexels()
	return R.s3
}

// DrawWorld3D renders the current map into fb.
func (g *Game) DrawWorld3D(fb *Img) {
	s := g.scene()
	m, zoom := g.renderScene(s)
	presentWorld(fb, s.r.View(), s.r.K)
	g.drawOverlays(fb, m, 0, 0, zoom)
}

// DSView renders the same moment through the same camera into a 256x192
// view, the Nintendo DS screen size, for side-by-side comparison with
// handheld captures (development only; the game itself stays widescreen).
func (g *Game) DSView() *Img {
	main := g.scene()
	s := &scene3{r: e.NewRaster(256, 192), bld: main.bld, trees: main.trees, fences: main.fences}
	g.renderScene(s)
	return s.r.View()
}

// renderScene draws the world into a scene's raster (any size).
func (g *Game) renderScene(s *scene3) (*Map, float64) {
	w := g.W
	p := g.focus()
	m := p.Map
	if s.m != m {
		s.m = m
	}
	if m.Ground == nil {
		BakeGround(m)
	}
	Rebake(m)
	c := &g.Cam
	zoom := c.Zoom
	if zoom == 0 {
		zoom = 1
	}
	tx, tz := c.X+c.sx, c.Y+c.sy+16
	ty := m.GroundY(p.X, p.Y)
	focal := camDist / 2 * zoom
	s.cam.Look(tx, ty, tz, camDist, camPitch, focal, s.r.LW, s.r.LH)
	r := s.r
	bg := e.Hex(0x0b0a10)
	if !m.Indoor && !m.Under {
		bg = e.Hex(0x2a4a2e)
	}
	r.Clear(bg)
	if s == g.R.s3 {
		g.R.vx0, g.R.vy0 = int(tx/RS)-view3W/2, int(tz/RS)-view3H/2
	}

	x0, z0, x1, z1 := g.visibleArea(s, m)
	g.drawTerrain3D(s, m, x0, z0, x1, z1)
	g.drawPuddles3D(s, m, x0, z0, x1, z1)
	g.drawMires3D(s, m)
	g.drawPrints3D(s, m, x0, z0, x1, z1)
	g.drawBuildings3D(s, m, x0, z0, x1, z1)
	g.drawShadows3D(s, m, x0, z0, x1, z1)
	g.drawObjects3D(s, m, x0, z0, x1, z1)
	g.drawActors3D(s, m, x0, z0, x1, z1)
	g.drawParticles3D(s, m)
	g.drawLiveBirds3D(s, m)
	g.drawWeather3D(s, m)
	view := r.View()
	g.light3D(s, m)
	if pb := g.playerBuilding(); pb != nil && pb.Map == m && !m.Indoor {
		g.roomFocus(s, pb)
	}
	if w.Flash > 0 {
		f := w.Flash
		if g.Set.ReduceFlash {
			f *= 0.25
		}
		view.BlendRect(0, 0, view.W, view.H, e.WithAlpha(0xf0f4ff, uint8(e.Clamp(f*150, 0, 255))))
	}
	return m, zoom
}

// roomFocus: once you are inside, the world beyond the walls sinks into the
// dark the way an interior map sits on black, so the room is the scene.
func (g *Game) roomFocus(s *scene3, b *Building) {
	k := (1 - b.Fade) * 0.95
	if k < 0.02 {
		return
	}
	bm := g.bmeshFor(b)
	base := bm.base
	hi := storyH * kV
	X0, X1 := float64(b.X*TS), float64((b.X+b.W)*TS)
	zf, Z1 := float64((b.Y+2)*TS), float64((b.Y+b.H)*TS)
	// the room's outline on screen: the back wall's top, down its corners
	// (which lean a little with the lens) and round the floor
	const n = 6
	var px, py [n]float64
	for i, c := range [n][3]float64{{X0, base + hi, zf - backLip}, {X1, base + hi, zf - backLip}, {X1, base, zf}, {X1, base, Z1}, {X0, base, Z1}, {X0, base, zf}} {
		px[i], py[i], _ = s.cam.Project(c[0], c[1], c[2])
	}
	view := s.r.View()
	dark := e.Hex(0x0b0a10)
	kf := float64(s.r.K)
	for y := 0; y < view.H; y++ {
		fy := (float64(y) + 0.5) / kf
		lo, hi := math.Inf(1), math.Inf(-1)
		for i := 0; i < n; i++ {
			j := (i + 1) % n
			y0, y1 := py[i], py[j]
			if (fy < y0) == (fy < y1) {
				continue
			}
			x := px[i] + (fy-y0)/(y1-y0)*(px[j]-px[i])
			lo, hi = math.Min(lo, x), math.Max(hi, x)
		}
		row := view.Pix[y*view.W : (y+1)*view.W]
		for x := range row {
			fx := (float64(x) + 0.5) / kf
			if fx >= lo && fx <= hi {
				continue
			}
			row[x] = e.Mix(row[x], dark, k) | 0xff000000
		}
	}
}

// visibleArea: the tiles the camera can see, with a margin.
func (g *Game) visibleArea(s *scene3, m *Map) (x0, z0, x1, z1 int) {
	minX, minZ, maxX, maxZ := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, py := range []float64{-20, levelH * 1.5} {
		vw, vh := float64(s.r.LW), float64(s.r.LH)
		for _, c := range [][2]float64{{0, 0}, {vw, 0}, {0, vh}, {vw, vh}} {
			x, z, ok := s.cam.Unproject(c[0], c[1], py)
			if !ok {
				continue
			}
			minX, maxX = math.Min(minX, x), math.Max(maxX, x)
			minZ, maxZ = math.Min(minZ, z), math.Max(maxZ, z)
		}
	}
	x0 = max(0, int(minX/TS)-3)
	x1 = min(m.W-1, int(maxX/TS)+3)
	z0 = max(0, int(minZ/TS)-2)
	z1 = min(m.H-1, int(maxZ/TS)+6)
	return
}

// tileDrawnByBuilding: tiles that a building's own geometry covers.
func (g *Game) tileDrawnByBuilding(m *Map, tx, ty int) bool {
	if m.facAt != nil && m.In(tx, ty) && m.facAt[ty*m.W+tx] >= 0 {
		return true // a town's building
	}
	bi := m.BldAt(tx, ty)
	if bi < 0 {
		return false
	}
	b := g.W.Buildings[bi]
	if b.exterior3D() {
		return true
	}
	return m.At(tx, ty) == TWall
}

func (b *Building) exterior3D() bool { return !b.Map.Indoor && b.Fade >= 0.5 }

func (g *Game) drawTerrain3D(s *scene3, m *Map, x0, z0, x1, z1 int) {
	r, cam := s.r, &s.cam
	frame := int(g.Time*3) % 4
	under := m.Under
	winter := CurrentSeason == 3 && !m.Indoor && !under
	for ty := z0; ty <= z1; ty++ {
		for tx := x0; tx <= x1; tx++ {
			t := m.At(tx, ty)
			if t == TVoid || g.tileDrawnByBuilding(m, tx, ty) {
				continue
			}
			h := m.tileH(tx, ty)
			X0, X1 := float64(tx*TS), float64(tx*TS+TS)
			Z0, Z1 := float64(ty*TS), float64(ty*TS+TS)
			hn, hs := h, h
			if t == TStairs {
				hn, hs = m.stairEdges(tx, ty)
			}
			// the top
			var tex *Img
			u0, v0 := float64(tx*AS), float64(ty*AS)
			switch {
			case t.IsWater():
				tex = m.Ground // the baked water keeps its painted shorelines
			case t == TRock:
				tex = rockTopTex(true)
				u0, v0 = 0, 0
			case cliffLike(t) && t != TStairs:
				tex = rockTopTex(under)
				if winter {
					tex = snowTex(tex, "rocktop")
				}
				u0, v0 = 0, 0
			default:
				tex = m.Ground
			}
			r.Quad(cam,
				vtx(X0, hn, Z0, u0, v0, shTop), vtx(X1, hn, Z0, u0+AS, v0, shTop),
				vtx(X1, hs, Z1, u0+AS, v0+AS, shTop), vtx(X0, hs, Z1, u0, v0+AS, shTop), tex, e.ModeOpaque)
			// faces down to lower neighbours: south, east, west
			sideTex := func(nb Tile, nbH float64) *Img {
				switch {
				case t == TRock || cliffLike(t) || m.Height[ty*m.W+tx] > 0:
					return rockFaceTex(under)
				case t == TBridge:
					return plankTex()
				}
				return bankTex()
			}
			if nb := m.At(tx, ty+1); ty+1 < m.H {
				nh := m.tileH(tx, ty+1)
				if nb == TStairs {
					nh, _ = m.stairEdges(tx, ty+1)
				}
				if nh < hs-0.5 && nh > -100 {
					st := sideTex(nb, nh)
					r.Quad(cam,
						vtx(X0, hs, Z1, 0, 0, shSouth), vtx(X1, hs, Z1, AS, 0, shSouth),
						vtx(X1, nh, Z1, AS, (hs-nh)/kV, shSouth), vtx(X0, nh, Z1, 0, (hs-nh)/kV, shSouth), st, e.ModeOpaque)
				}
			}
			for _, side := range []int{1, -1} {
				nx := tx + side
				if !m.In(nx, ty) {
					continue
				}
				nb := m.At(nx, ty)
				nh := m.tileH(nx, ty)
				if nh <= -100 {
					continue
				}
				nhn, nhs := nh, nh
				if nb == TStairs {
					nhn, nhs = m.stairEdges(nx, ty)
				}
				if nhn >= hn-0.5 && nhs >= hs-0.5 {
					continue
				}
				st := sideTex(nb, nh)
				bn, bs := math.Min(nhn, hn), math.Min(nhs, hs)
				if side == 1 {
					r.Quad(cam,
						vtx(X1, hs, Z1, 0, 0, shEast), vtx(X1, hn, Z0, AS, 0, shEast),
						vtx(X1, bn, Z0, AS, (hn-bn)/kV, shEast), vtx(X1, bs, Z1, 0, (hs-bs)/kV, shEast), st, e.ModeOpaque)
				} else {
					r.Quad(cam,
						vtx(X0, hn, Z0, 0, 0, shWest), vtx(X0, hs, Z1, AS, 0, shWest),
						vtx(X0, bs, Z1, AS, (hs-bs)/kV, shWest), vtx(X0, bn, Z0, 0, (hn-bn)/kV, shWest), st, e.ModeOpaque)
				}
			}
			if t == TBridge {
				g.bridgeRails(s, m, tx, ty, h)
			}
			if t.IsWater() {
				// moving glints on the surface
				gt := glintTex(frame)
				gu, gv := float64((tx*AS)%32), float64((ty*AS)%32)
				r.Quad(cam,
					vtx(X0, hn+0.4, Z0, gu, gv, 1), vtx(X1, hn+0.4, Z0, gu+AS, gv, 1),
					vtx(X1, hs+0.4, Z1, gu+AS, gv+AS, 1), vtx(X0, hs+0.4, Z1, gu, gv+AS, 1), gt, e.ModeCutout)
			}
		}
	}
}

// bridgeRails: posts and a rail along a bridge's open edges.
func (g *Game) bridgeRails(s *scene3, m *Map, tx, ty int, h float64) {
	pl := plankTex()
	X0, X1 := float64(tx*TS), float64(tx*TS+TS)
	for _, edge := range []int{-1, 1} {
		nb := m.At(tx, ty+edge)
		if nb == TBridge || !(nb.IsWater() || nb == TSand) {
			continue
		}
		z := float64(ty * TS)
		if edge == 1 {
			z = float64(ty*TS + TS - 3)
		}
		railY := h + 12*kV/2
		box3(s, X0, railY-3, z, X1, railY, z+3, pl, pl, 0.9)
		px := X0 + 4
		box3(s, px, h, z, px+4, railY, z+3, pl, pl, 0.8)
	}
}

// box3 draws an axis-aligned box (top, south, east, west faces).
func box3(s *scene3, x0, y0, z0, x1, y1, z1 float64, top, side *Img, k float32) {
	r, cam := s.r, &s.cam
	tu, tv := (x1-x0)/2, (z1-z0)/2
	r.Quad(cam, vtx(x0, y1, z0, 0, 0, shTop*k), vtx(x1, y1, z0, tu, 0, shTop*k), vtx(x1, y1, z1, tu, tv, shTop*k), vtx(x0, y1, z1, 0, tv, shTop*k), top, e.ModeOpaque)
	hv := (y1 - y0) / kV
	r.Quad(cam, vtx(x0, y1, z1, 0, 0, shSouth*k), vtx(x1, y1, z1, tu, 0, shSouth*k), vtx(x1, y0, z1, tu, hv, shSouth*k), vtx(x0, y0, z1, 0, hv, shSouth*k), side, e.ModeOpaque)
	r.Quad(cam, vtx(x1, y1, z1, 0, 0, shEast*k), vtx(x1, y1, z0, tv, 0, shEast*k), vtx(x1, y0, z0, tv, hv, shEast*k), vtx(x1, y0, z1, 0, hv, shEast*k), side, e.ModeOpaque)
	r.Quad(cam, vtx(x0, y1, z0, 0, 0, shWest*k), vtx(x0, y1, z1, tv, 0, shWest*k), vtx(x0, y0, z1, tv, hv, shWest*k), vtx(x0, y0, z0, 0, hv, shWest*k), side, e.ModeOpaque)
}

// project3 places a world point (x, height, y) on the scene view.
func (g *Game) project3(m *Map, x, y, up float64) (float64, float64, float64) {
	s := g.scene()
	return s.cam.Project(x, m.GroundY(x, y)+up, y)
}
