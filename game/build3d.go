package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Buildings as low-poly models: a walled box with its painted facade on
// the front, material walls down the sides, a gabled roof with overhanging
// eaves, a chimney, and a bell tower for the chapel. Step inside and the
// roof and front wall come away to show the room: back wall with its
// windows, side walls, a low front sill with the doorway, and the floor.

type bmesh struct {
	ext, extLit *mesh3
	intr        *mesh3
	season      int
	facade      *Img
	doors       [][4]float64 // door rectangles on the front wall (x0,x1,y0,y1) in world units
	hw, base    float64
	ridge       float64
	lights      [][3]float64 // lanterns: world x, y(height), z
	windows     [][3]float64
}

func (b *Building) base3D() float64 {
	m := b.Map
	h := m.tileH(b.X+b.W/2, b.Y+b.H)
	if len(b.Doors) > 0 {
		h = m.tileH(b.X+b.Doors[0], b.Y+b.H)
	}
	if h < -100 {
		// an upper floor with nothing outside its front wall: stand on its own floor
		h = m.tileH(b.X+b.W/2, b.Y+b.H-2)
		if h < -100 {
			h = 0
		}
	}
	return h
}

func (g *Game) bmeshFor(b *Building) *bmesh {
	s := g.scene()
	bm := s.bld[b]
	if bm != nil && bm.season == CurrentSeason {
		return bm
	}
	bm = buildMesh(b)
	s.bld[b] = bm
	return bm
}

// facadeCrop takes the front wall out of the painted exterior.
func facadeCrop(b *Building) (img *Img, ea *ExteriorArt, top int) {
	ea = b.ext()
	src := ea.Img
	fac := max(2, b.Style.Facade)
	facH := fac*AS - 6
	if fac >= 3 {
		facH = fac*AS - 10
	}
	top = src.H - facH + 2
	h := src.H - top
	w := b.W * AS
	img = e.NewImage(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := src.Pix[(top+y)*src.W+x+dsOver]
			if c>>24 < 128 {
				c = e.Hex(b.Style.WallC)
			}
			img.Pix[y*w+x] = c | 0xff000000
		}
	}
	return
}

func buildMesh(b *Building) *bmesh {
	st := b.Style
	bm := &bmesh{season: CurrentSeason}
	base := b.base3D()
	bm.base = base
	fa := paintFacade3D(b.W, b.Doors, b.Windows, b.Style)
	facade, lit := fa.img, fa.lit
	if CurrentSeason == 3 && !b.Map.Indoor {
		// snow on the sills and the step
		facade, lit = snowSills(facade, fa), snowSills(lit, fa)
	}
	bm.facade = facade
	hw := float64(facade.H) * kV
	bm.hw = hw
	x0, x1 := float64(b.X*TS), float64((b.X+b.W)*TS)
	zb, zf := float64(b.Y*TS)+6, float64((b.Y+b.H)*TS)
	// texel (tx, ty) on the facade is at world x0+tx*2, height base+hw-ty*kV
	for _, d := range fa.doors {
		dx0 := x0 + float64(d[0])*2
		dx1 := dx0 + float64(d[2])*2
		dy1 := base + hw - float64(d[1])*kV
		dy0 := dy1 - float64(d[3])*kV
		bm.doors = append(bm.doors, [4]float64{dx0, dx1, math.Max(base, dy0), dy1})
	}
	for _, l := range fa.lanterns {
		bm.lights = append(bm.lights, [3]float64{x0 + float64(l[0])*2, base + hw - float64(l[1])*kV, zf + 4})
	}
	for _, wr := range fa.windows {
		bm.windows = append(bm.windows, [3]float64{x0 + float64(wr[0]+wr[2]/2)*2, base + hw - float64(wr[1]+wr[3]/2)*kV, zf + 2})
	}
	bm.ext = buildExterior(b, facade, base, hw, x0, x1, zb, zf)
	bm.extLit = buildExterior(b, lit, base, hw, x0, x1, zb, zf)
	bm.ridge = bm.ext.maxZ // stored in buildExterior
	bm.intr = buildInterior(b, base)
	_ = st
	return bm
}

func buildExterior(b *Building, facade *Img, base, hw, x0, x1, zb, zf float64) *mesh3 {
	st := b.Style
	ms := &mesh3{minX: x0 - 16, maxX: x1 + 16, minZ: zb - 16, maxZ: zf + 16}
	wt := wallTex(st)
	rt := roofTex(st)
	winter := CurrentSeason == 3 && !b.Map.Indoor
	if winter {
		rt = snowTex(rt, "roof"+itoa(st.Roof)+itoa(int(st.RoofC)))
	}
	top := base + hw
	fw := float64(facade.W)
	fh := float64(facade.H)
	// front wall with the painted facade
	ms.quad(vtx(x0, top, zf, 0, 0, shSouth), vtx(x1, top, zf, fw, 0, shSouth), vtx(x1, base, zf, fw, fh, shSouth), vtx(x0, base, zf, 0, fh, shSouth), facade, e.ModeOpaque)
	// side walls
	dz := (zf - zb) / 2
	hv := hw / kV
	ms.quad(vtx(x1, top, zf, 0, 0, shEast), vtx(x1, top, zb, dz, 0, shEast), vtx(x1, base, zb, dz, hv, shEast), vtx(x1, base, zf, 0, hv, shEast), wt, e.ModeOpaque)
	ms.quad(vtx(x0, top, zb, 0, 0, shWest), vtx(x0, top, zf, dz, 0, shWest), vtx(x0, base, zf, dz, hv, shWest), vtx(x0, base, zb, 0, hv, shWest), wt, e.ModeOpaque)
	// foundation course along the front
	stn := stoneTex()
	ms.quad(vtx(x0-2, base+6, zf+2, 0, 0, shSouth*0.9), vtx(x1+2, base+6, zf+2, (x1-x0)/2, 0, shSouth*0.9), vtx(x1+2, base, zf+2, (x1-x0)/2, 4, shSouth*0.9), vtx(x0-2, base, zf+2, 0, 4, shSouth*0.9), stn, e.ModeOpaque)
	ms.quad(vtx(x0-2, base+6, zb, 0, 0, shTop), vtx(x1+2, base+6, zb, (x1-x0)/2, 0, shTop), vtx(x1+2, base+6, zf+2, (x1-x0)/2, 2, shTop), vtx(x0-2, base+6, zf+2, 0, 2, shTop), stn, e.ModeOpaque)
	// the roof: a gable along the building's width, eaves overhanging
	// a handheld-town roof: broad and low so the facade, door and windows
	// carry the building and the roof never swallows the view
	ov := 8.0
	zr := (zb + zf) / 2
	half := (zf - zb) / 2
	rise := half * 0.44
	if st.Roof == 1 {
		rise = half * 0.54 // thatch is a little steeper
	}
	ridge := top + rise
	ex0, ex1 := x0-8, x1+8
	eF, eB := zf+ov, zb-ov
	dropF := ov * rise / half
	slope := math.Hypot(half+ov, rise+dropF) / 2
	ru := (ex1 - ex0) / 2
	// front slope
	ms.quad(vtx(ex0, ridge, zr, 0, 0, shTop), vtx(ex1, ridge, zr, ru, 0, shTop), vtx(ex1, top-dropF, eF, ru, slope, 0.92), vtx(ex0, top-dropF, eF, 0, slope, 0.92), rt, e.ModeOpaque)
	// back slope
	ms.quad(vtx(ex1, ridge, zr, 0, 0, 0.8), vtx(ex0, ridge, zr, ru, 0, 0.8), vtx(ex0, top-dropF, eB, ru, slope, 0.7), vtx(ex1, top-dropF, eB, 0, slope, 0.7), rt, e.ModeOpaque)
	// fascia board under the front eave
	fas := e.Hex(st.TrimC)
	_ = fas
	trim := plankTex()
	ms.quad(vtx(ex0, top-dropF, eF, 0, 0, shSouth*0.7), vtx(ex1, top-dropF, eF, ru, 0, shSouth*0.7), vtx(ex1, top-dropF-5, eF, ru, 2, shSouth*0.6), vtx(ex0, top-dropF-5, eF, 0, 2, shSouth*0.6), trim, e.ModeOpaque)
	// gable ends
	gu := (zf - zb) / 2
	ms.tri(vtx(x1, ridge, zr, gu/2, 0, shEast), vtx(x1, top, zb, gu, rise/kV, shEast), vtx(x1, top, zf, 0, rise/kV, shEast), wt, e.ModeOpaque)
	ms.tri(vtx(x0, ridge, zr, gu/2, 0, shWest), vtx(x0, top, zf, gu, rise/kV, shWest), vtx(x0, top, zb, 0, rise/kV, shWest), wt, e.ModeOpaque)
	// roof ends (the slopes' edges seen from the side)
	ms.tri(vtx(ex1, ridge, zr, 0, 0, shEast*0.8), vtx(ex1, top-dropF, eB, 8, 2, shEast*0.8), vtx(ex1, top-dropF, eF, 0, 2, shEast*0.8), trim, e.ModeOpaque)
	ms.tri(vtx(ex0, ridge, zr, 0, 0, shWest*0.8), vtx(ex0, top-dropF, eF, 8, 2, shWest*0.8), vtx(ex0, top-dropF, eB, 0, 2, shWest*0.8), trim, e.ModeOpaque)
	// ridge cap
	cap := roofCapTex(st)
	ms.quad(vtx(ex0, ridge+3, zr-3, 0, 0, shTop), vtx(ex1, ridge+3, zr-3, ru, 0, shTop), vtx(ex1, ridge-1, zr+5, ru, 3, shSouth), vtx(ex0, ridge-1, zr+5, 0, 3, shSouth), cap, e.ModeOpaque)
	// chimney
	if st.Chimney >= 0 && !st.Tower {
		cx := x0 + float64(st.Chimney*TS) + 6
		cz := zr - 22
		ch := chimneyTex(st)
		box3m(ms, cx, top, cz, cx+18, ridge+26, cz+16, ch, ch, 1)
		box3m(ms, cx-2, ridge+26, cz-2, cx+20, ridge+30, cz+18, stoneTex(), stoneTex(), 0.9)
	}
	if st.Tower {
		// a square bell tower rising from the middle of the front
		tw := 2.6 * TS
		cx := (x0 + x1) / 2
		tz0, tz1 := zf-2.4*TS, zf+4
		ty1 := ridge + 70
		box3m(ms, cx-tw/2, base, tz0, cx+tw/2, ty1, tz1, stoneTex(), wallTex(st), 1)
		// belfry opening
		ms.quad(vtx(cx-12, ty1-10, tz1+0.5, 0, 0, 0.25), vtx(cx+12, ty1-10, tz1+0.5, 12, 0, 0.25), vtx(cx+12, ty1-38, tz1+0.5, 12, 9, 0.25), vtx(cx-12, ty1-38, tz1+0.5, 0, 9, 0.25), nil, e.ModeOpaque)
		// pyramid roof
		px, pz := cx, (tz0+tz1)/2
		apex := ty1 + 64
		ox := tw/2 + 6
		oz := (tz1-tz0)/2 + 6
		ms.tri(vtx(px, apex, pz, 8, 0, shTop), vtx(px+ox, ty1, pz+oz, 16, 20, 0.92), vtx(px-ox, ty1, pz+oz, 0, 20, 0.92), rt, e.ModeOpaque)
		ms.tri(vtx(px, apex, pz, 8, 0, shEast), vtx(px+ox, ty1, pz-oz, 16, 20, shEast), vtx(px+ox, ty1, pz+oz, 0, 20, shEast), rt, e.ModeOpaque)
		ms.tri(vtx(px, apex, pz, 8, 0, shWest), vtx(px-ox, ty1, pz+oz, 16, 20, shWest), vtx(px-ox, ty1, pz-oz, 0, 20, shWest), rt, e.ModeOpaque)
		ms.tri(vtx(px, apex, pz, 8, 0, 0.7), vtx(px-ox, ty1, pz-oz, 16, 20, 0.7), vtx(px+ox, ty1, pz-oz, 0, 20, 0.7), rt, e.ModeOpaque)
	}
	ms.maxZ = ridge
	return ms
}

func box3m(ms *mesh3, x0, y0, z0, x1, y1, z1 float64, top, side *Img, k float32) {
	tu, tv := (x1-x0)/2, (z1-z0)/2
	ms.quad(vtx(x0, y1, z0, 0, 0, shTop*k), vtx(x1, y1, z0, tu, 0, shTop*k), vtx(x1, y1, z1, tu, tv, shTop*k), vtx(x0, y1, z1, 0, tv, shTop*k), top, e.ModeOpaque)
	hv := (y1 - y0) / kV
	ms.quad(vtx(x0, y1, z1, 0, 0, shSouth*k), vtx(x1, y1, z1, tu, 0, shSouth*k), vtx(x1, y0, z1, tu, hv, shSouth*k), vtx(x0, y0, z1, 0, hv, shSouth*k), side, e.ModeOpaque)
	ms.quad(vtx(x1, y1, z1, 0, 0, shEast*k), vtx(x1, y1, z0, tv, 0, shEast*k), vtx(x1, y0, z0, tv, hv, shEast*k), vtx(x1, y0, z1, 0, hv, shEast*k), side, e.ModeOpaque)
	ms.quad(vtx(x0, y1, z0, 0, 0, shWest*k), vtx(x0, y1, z1, tv, 0, shWest*k), vtx(x0, y0, z1, tv, hv, shWest*k), vtx(x0, y0, z0, 0, hv, shWest*k), side, e.ModeOpaque)
}

func roofCapTex(st BStyle) *Img {
	return cachedTex("cap"+itoa(int(st.RoofC)), func() *Img {
		m := e.NewImage(16, 4)
		c := e.Shade(e.Hex(st.RoofC), 0.7)
		for y := 0; y < 4; y++ {
			for x := 0; x < 16; x++ {
				v := c
				if y == 0 {
					v = e.Lighten(c, 0.25)
				} else if x%4 == 0 {
					v = e.Shade(c, 0.8)
				}
				m.Set(x, y, v)
			}
		}
		return m
	})
}

func chimneyTex(st BStyle) *Img {
	if st.Wall == 3 {
		return wallTex(st)
	}
	return stoneTex()
}

// buildInterior: the room with its roof off.
// backLip is how much of the back wall's cut top shows (world units).
const backLip = 6.0

func buildInterior(b *Building, base float64) *mesh3 {
	st := b.Style
	m := b.Map
	ms := &mesh3{}
	hi := storyH * kV // a storey of wall
	stub := 10.0
	in := innerWallTex(st)
	out := wallTex(st)
	topTex := wallTopTex()
	X0, X1 := b.X, b.X+b.W-1
	Y0, Y1 := b.Y, b.Y+b.H-1
	// the back wall: rows Y0..Y0+1, its face at Y0+2. Only a thin lip of
	// its top shows, the way a handheld interior's back wall meets the dark.
	zf := float64((Y0 + 2) * TS)
	ms.quad(vtx(float64(X0*TS), base+hi, zf-backLip, 0, 0, 0.9), vtx(float64((X1+1)*TS), base+hi, zf-backLip, float64(b.W*16), 0, 0.9),
		vtx(float64((X1+1)*TS), base+hi, zf, float64(b.W*16), 3, 0.9), vtx(float64(X0*TS), base+hi, zf, 0, 3, 0.9), topTex, e.ModeOpaque)
	bw := backWall3D(b)
	if bw != nil {
		x0, x1 := float64((X0+1)*TS), float64(X1*TS)
		ms.quad(vtx(x0, base+hi, zf, 0, 0, shSouth), vtx(x1, base+hi, zf, float64(bw.W), 0, shSouth), vtx(x1, base, zf, float64(bw.W), float64(bw.H), shSouth), vtx(x0, base, zf, 0, float64(bw.H), shSouth), bw, e.ModeOpaque)
	}
	// the corners of the back wall, where the low side walls meet it
	hv := hi / kV
	for _, cx := range []float64{float64(X0 * TS), float64(X1 * TS)} {
		ms.quad(vtx(cx, base+hi, zf, 0, 64-hv, shSouth*0.85), vtx(cx+TS, base+hi, zf, 16, 64-hv, shSouth*0.85), vtx(cx+TS, base, zf, 16, 64, shSouth*0.85), vtx(cx, base, zf, 0, 64, shSouth*0.85), in, e.ModeOpaque)
	}
	// other walls: the outer sides and front are a low sill so the whole
	// room shows; partitions inside stand full height
	for ty := Y0 + 2; ty <= Y1; ty++ {
		for tx := X0; tx <= X1; tx++ {
			if m.At(tx, ty) != TWall {
				continue
			}
			h := hi
			if ty == Y1 || tx == X0 || tx == X1 {
				h = stub
			}
			x0, x1 := float64(tx*TS), float64(tx*TS+TS)
			z0, z1 := float64(ty*TS), float64(ty*TS+TS)
			y1 := base + h
			ms.quad(vtx(x0, y1, z0, 0, 0, 0.9), vtx(x1, y1, z0, 16, 0, 0.9), vtx(x1, y1, z1, 16, 16, 0.9), vtx(x0, y1, z1, 0, 16, 0.9), topTex, e.ModeOpaque)
			hv := h / kV
			face := out
			if ty < Y1 {
				face = in
			}
			if m.At(tx, ty+1) != TWall || ty == Y1 {
				ms.quad(vtx(x0, y1, z1, 0, 64-hv, shSouth), vtx(x1, y1, z1, 16, 64-hv, shSouth), vtx(x1, base, z1, 16, 64, shSouth), vtx(x0, base, z1, 0, 64, shSouth), face, e.ModeOpaque)
			}
			if m.At(tx+1, ty) != TWall {
				f := in
				if tx == X1 {
					f = out
				}
				ms.quad(vtx(x1, y1, z1, 0, 64-hv, shEast), vtx(x1, y1, z0, 16, 64-hv, shEast), vtx(x1, base, z0, 16, 64, shEast), vtx(x1, base, z1, 0, 64, shEast), f, e.ModeOpaque)
			}
			if m.At(tx-1, ty) != TWall {
				f := in
				if tx == X0 {
					f = out
				}
				ms.quad(vtx(x0, y1, z0, 0, 64-hv, shWest), vtx(x0, y1, z1, 16, 64-hv, shWest), vtx(x0, base, z1, 16, 64, shWest), vtx(x0, base, z0, 0, 64, shWest), f, e.ModeOpaque)
			}
		}
	}
	return ms
}

// wallTopTex: the cut top of a wall, a timber top-plate with a lit edge,
// so a cutaway room has clean edges instead of black slabs.
func wallTopTex() *Img {
	return cachedTex("walltop", func() *Img {
		m := e.NewImage(16, 16)
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				c := e.Hex(0x7a5236)
				if y%8 == 0 {
					c = e.Hex(0x9a6e48)
				} else if y%8 == 7 {
					c = e.Hex(0x5a3a24)
				} else if e.Rnd01(x/5, y/8, 31) < 0.3 {
					c = e.Hex(0x6e4a30)
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

// drawBuildings3D draws each building, outside or in.
func (g *Game) drawBuildings3D(s *scene3, m *Map, x0, z0, x1, z1 int) {
	w := g.W
	night := 1 - w.Daylight()
	for _, b := range w.droppedFac {
		delete(g.scene().bld, b) // a town walked and left
	}
	w.droppedFac = nil
	for _, b := range w.bldsFor(m) {
		if b.Map != m || b.X > x1+2 || b.X+b.W < x0-2 || b.Y > z1+2 || b.Y+b.H < z0-8 {
			continue
		}
		bm := g.bmeshFor(b)
		if b.exterior3D() {
			ms := bm.ext
			if night > 0.25 && b.lit(w) {
				ms = bm.extLit
			}
			s.draw(ms, 0, 0, 0)
			// open doors show the dark inside
			zf := float64((b.Y+b.H)*TS) + 0.6
			for i, d := range bm.doors {
				if i < len(b.DoorOpen) && b.DoorOpen[i] > 0.05 {
					k := float32(0.12)
					s.r.Quad(&s.cam, vtx(d[0]+2, d[3]-2, zf, 0, 0, k), vtx(d[1]-2, d[3]-2, zf, 0, 0, k), vtx(d[1]-2, d[2], zf, 0, 0, k), vtx(d[0]+2, d[2], zf, 0, 0, k), nil, e.ModeOpaque)
				}
			}
		} else {
			s.draw(bm.intr, 0, 0, 0)
		}
	}
}

var backWallCache = map[*Building]*Img{}

func backWall3D(b *Building) *Img {
	if img := backWallCache[b]; img != nil {
		return img
	}
	img := paintBackWall3D(b.W-2, b.Style, b.BackWindows)
	backWallCache[b] = img
	return img
}

// snowSills: winter settles on the window sills, the step and the sign.
func snowSills(src *Img, fa *facadeArt) *Img {
	m := e.NewImage(src.W, src.H)
	copy(m.Pix, src.Pix)
	white := e.Hex(0xf0f4fa)
	for _, wr := range fa.windows {
		m.FillRect(wr[0]-2, wr[1]+wr[3]+1, wr[2]+4, 1, white)
		m.FillRect(wr[0]-2, wr[1]-3, wr[2]+4, 1, white)
	}
	for _, d := range fa.doors {
		m.FillRect(d[0]-3, src.H-footing, d[2]+6, 1, white)
	}
	if fa.sign[2] > 0 {
		m.FillRect(fa.sign[0], fa.sign[1]-1, fa.sign[2], 1, white)
	}
	return m
}
