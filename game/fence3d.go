package game

import (
	e "github.com/b-neless/7ds/engine"
)

// Connected fences. Every fence panel and gate is built as real low-poly
// geometry from what it touches: a post at the tile's middle and rails (or
// wattle, or stakes) running out to each side that meets another fence or
// a gate, so a run of panels is one continuous fence with corners,
// T-junctions and crossings, and a gate hangs between its own posts in the
// line of the fence. Each length follows the ground: a rail's ends sit at
// the ground height where they are, so a fence climbs a slope instead of
// stepping or floating. Rails, posts, wattle and stakes share one scale,
// one set of textures and the same sun whichever way the fence runs.

// fence links: north, east, south, west
const (
	lkN = 1 << iota
	lkE
	lkS
	lkW
)

type fenceCached struct {
	key int
	ms  *mesh3
}

// fenceIndex: the fences and gates on a map, by tile.
func fenceIndex(m *Map) map[int]*Object {
	idx := map[int]*Object{}
	for _, o := range m.Objects {
		if (o.Kind == OFence || o.Kind == OGate) && !o.Hidden {
			idx[o.TY*m.W+o.TX] = o
		}
	}
	return idx
}

// fenceLinks: which sides of a fence tile meet another fence or a gate.
func fenceLinks(m *Map, idx map[int]*Object, o *Object) int {
	l := 0
	at := func(x, y int) bool { return m.In(x, y) && idx[y*m.W+x] != nil }
	if at(o.TX, o.TY-1) {
		l |= lkN
	}
	if at(o.TX+1, o.TY) {
		l |= lkE
	}
	if at(o.TX, o.TY+1) {
		l |= lkS
	}
	if at(o.TX-1, o.TY) {
		l |= lkW
	}
	return l
}

// gateRunsNS: a gate hangs in the line of the fence it's set in.
func gateRunsNS(links int) bool {
	return links&(lkE|lkW) == 0 && links&(lkN|lkS) != 0
}

// fenceMesh: the geometry for one fence tile or gate, cached until it or
// its neighbours or the ground change.
func (g *Game) fenceMesh(s *scene3, m *Map, idx map[int]*Object, o *Object) *mesh3 {
	links := fenceLinks(m, idx, o)
	rot := 0
	if o.MaxHP > 0 && o.HP < o.MaxHP*0.3 {
		rot = 1
	}
	snow := 0
	if CurrentSeason == 3 && !m.Indoor {
		snow = 1
	}
	key := links | o.Var<<4 | o.Stage<<8 | rot<<10 | snow<<11 | int(o.Kind)<<12 | o.PlacedDir<<17 | m.ver<<20
	if s.fences == nil || len(s.fences) > 4096 {
		s.fences = map[*Object]*fenceCached{} // let go of fences long gone
	}
	if c := s.fences[o]; c != nil && c.key == key {
		return c.ms
	}
	var ms *mesh3
	if o.Kind == OGate {
		ms = buildGate(m, o, links, snow == 1)
	} else {
		ms = buildFence(m, o, links, rot == 1, snow == 1)
	}
	s.fences[o] = &fenceCached{key, ms}
	return ms
}

// --------------------------------------------------------------------------
// Textures: one scale for every fence (two world units to a texel across,
// kV up)

func fenceWoodTex(rot bool) *Img {
	key := "fwood"
	if rot {
		key += "-rot"
	}
	return cachedTex(key, func() *Img {
		m := e.NewImage(16, 8)
		base := e.Hex(0x9a6a3a)
		if rot {
			base = e.Hex(0x6e6252)
		}
		for y := 0; y < 8; y++ {
			for x := 0; x < 16; x++ {
				c := base
				switch {
				case y == 0:
					c = e.Lighten(base, 0.22)
				case y == 7:
					c = e.Shade(base, 0.62)
				case e.Rnd01(x/3, y, 71) < 0.22:
					c = e.Shade(base, 0.82) // grain
				case e.Rnd01(x, y, 72) < 0.06:
					c = e.Lighten(base, 0.12)
				}
				if rot && e.Rnd01(x/2, y/2, 73) < 0.12 {
					c = e.Hex(0x5a6a3a) // moss
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

func fencePostTex(rot bool) *Img {
	key := "fpost"
	if rot {
		key += "-rot"
	}
	return cachedTex(key, func() *Img {
		m := e.NewImage(8, 16)
		base := e.Hex(0x7e5530)
		if rot {
			base = e.Hex(0x5e5446)
		}
		for y := 0; y < 16; y++ {
			for x := 0; x < 8; x++ {
				c := base
				switch {
				case x == 0:
					c = e.Lighten(base, 0.15)
				case x == 7:
					c = e.Shade(base, 0.6)
				case e.Rnd01(x, y/4, 74) < 0.25:
					c = e.Shade(base, 0.8)
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

func fenceEndTex() *Img {
	return cachedTex("fend", func() *Img {
		m := e.NewImage(4, 4)
		m.FillRect(0, 0, 4, 4, e.Hex(0xc89a62))
		m.Set(1, 1, e.Hex(0x9a6a3a))
		m.Set(2, 2, e.Hex(0x9a6a3a))
		return m
	})
}

func wattleTex(rot bool) *Img {
	key := "fwattle"
	if rot {
		key += "-rot"
	}
	return cachedTex(key, func() *Img {
		m := e.NewImage(16, 16)
		a, b := e.Hex(0x8a6a3e), e.Hex(0x6a4e2c)
		if rot {
			a, b = e.Hex(0x6a6250), e.Hex(0x4e4a3c)
		}
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				// rods woven over and under the stakes every four texels
				band := y / 3
				over := (x/4+band)%2 == 0
				c := b
				if over {
					c = a
					if y%3 == 0 {
						c = e.Lighten(a, 0.18)
					}
				}
				if x%4 == 0 {
					c = e.Shade(b, 0.7) // the uprights between
				}
				if rot && e.Rnd01(x, y, 75) < 0.1 {
					c = e.Hex(0x3a3428) // gaps
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

func stakeTex(rot bool) *Img {
	key := "fstake"
	if rot {
		key += "-rot"
	}
	return cachedTex(key, func() *Img {
		m := e.NewImage(8, 16)
		base := e.Hex(0x6e4e30)
		if rot {
			base = e.Hex(0x585046)
		}
		for y := 0; y < 16; y++ {
			for x := 0; x < 8; x++ {
				c := base
				switch {
				case x == 0 || x == 4:
					c = e.Shade(base, 0.55) // the gap between logs
				case x == 1 || x == 5:
					c = e.Lighten(base, 0.18)
				case e.Rnd01(x, y/3, 76) < 0.25:
					c = e.Shade(base, 0.82)
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

func boardTex(rot bool) *Img {
	key := "fboard"
	if rot {
		key += "-rot"
	}
	return cachedTex(key, func() *Img {
		m := e.NewImage(16, 16)
		base := e.Hex(0xa8784a)
		if rot {
			base = e.Hex(0x6e6454)
		}
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				c := base
				switch {
				case x%4 == 3:
					c = e.Shade(base, 0.5) // the joint between boards
				case x%4 == 0:
					c = e.Lighten(base, 0.14)
				case e.Rnd01(x/4, y/3, 79) < 0.2:
					c = e.Shade(base, 0.85)
				}
				if x%4 == 1 && (y == 3 || y == 12) {
					c = e.Hex(0x3a3a3a) // nail heads
				}
				if rot && e.Rnd01(x, y/2, 80) < 0.08 {
					c = e.Hex(0x5a6a3a)
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

func paleTex() *Img {
	return cachedTex("fpale", func() *Img {
		m := e.NewImage(8, 8)
		base := e.Hex(0xe2d8bc) // limewashed
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				c := base
				if e.Rnd01(x, y, 81) < 0.18 {
					c = e.Shade(base, 0.9)
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

func stoneWallTex() *Img {
	return cachedTex("fstonewall", func() *Img {
		m := e.NewImage(16, 16)
		for y := 0; y < 16; y++ {
			row := y / 3
			for x := 0; x < 16; x++ {
				off := (row % 2) * 3
				w := 5 + (row*7)%3
				c := e.Hex(0x9a8e80)
				if e.Rnd01((x+off)/w, row, 82) < 0.4 {
					c = e.Hex(0x8a8276)
				}
				if e.Rnd01((x+off)/w, row, 83) < 0.15 {
					c = e.Hex(0xa8a090)
				}
				if y%3 == 2 || (x+off)%w == 0 {
					c = e.Hex(0x4e4840) // the dark gaps of a dry wall
				}
				if e.Rnd01(x/2, y/2, 84) < 0.06 {
					c = e.Hex(0x6a7a4a) // moss
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

func copingTex() *Img {
	return cachedTex("fcoping", func() *Img {
		m := e.NewImage(8, 8)
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				c := e.Hex(0xb0a696)
				if x%3 == 2 {
					c = e.Hex(0x6a6258)
				} else if e.Rnd01(x, y, 85) < 0.2 {
					c = e.Hex(0x988e80)
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

func ironTex() *Img {
	return cachedTex("firon", func() *Img {
		m := e.NewImage(4, 8)
		for y := 0; y < 8; y++ {
			for x := 0; x < 4; x++ {
				c := e.Hex(0x34343e)
				if x == 0 {
					c = e.Hex(0x5a5a68)
				} else if e.Rnd01(x, y, 86) < 0.12 {
					c = e.Hex(0x5a3e2e) // a little rust
				}
				m.Set(x, y, c)
			}
		}
		return m
	})
}

func fenceTop(tex *Img, key string, snow bool) *Img {
	if snow {
		return snowTex(tex, key)
	}
	return tex
}

// --------------------------------------------------------------------------
// Geometry

// beamX: a length of timber along x from xa to xb, centred on zc, with its
// underside at ya (west end) and yb (east end), h high and 2*hd deep.
func beamX(ms *mesh3, xa, xb, zc, hd, ya, yb, h float64, side, top *Img, k float32) {
	z0, z1 := zc-hd, zc+hd
	tu := (xb - xa) / 2
	tv := h / kV
	td := (z1 - z0) / 2
	ms.quad(vtx(xa, ya+h, z0, 0, 0, shTop*k), vtx(xb, yb+h, z0, tu, 0, shTop*k), vtx(xb, yb+h, z1, tu, td, shTop*k), vtx(xa, ya+h, z1, 0, td, shTop*k), top, e.ModeOpaque)
	ms.quad(vtx(xa, ya+h, z1, 0, 0, shSouth*k), vtx(xb, yb+h, z1, tu, 0, shSouth*k), vtx(xb, yb, z1, tu, tv, shSouth*k), vtx(xa, ya, z1, 0, tv, shSouth*k), side, e.ModeOpaque)
	ms.quad(vtx(xb, yb+h, z0, 0, 0, 0.55*k), vtx(xa, ya+h, z0, tu, 0, 0.55*k), vtx(xa, ya, z0, tu, tv, 0.55*k), vtx(xb, yb, z0, 0, tv, 0.55*k), side, e.ModeOpaque)
	ms.quad(vtx(xb, yb+h, z1, 0, 0, shEast*k), vtx(xb, yb+h, z0, td, 0, shEast*k), vtx(xb, yb, z0, td, tv, shEast*k), vtx(xb, yb, z1, 0, tv, shEast*k), side, e.ModeOpaque)
	ms.quad(vtx(xa, ya+h, z0, 0, 0, shWest*k), vtx(xa, ya+h, z1, td, 0, shWest*k), vtx(xa, ya, z1, td, tv, shWest*k), vtx(xa, ya, z0, 0, tv, shWest*k), side, e.ModeOpaque)
}

// beamZ: the same along z from za (north) to zb (south), centred on xc.
func beamZ(ms *mesh3, za, zb, xc, hd, ya, yb, h float64, side, top *Img, k float32) {
	x0, x1 := xc-hd, xc+hd
	tu := (zb - za) / 2
	tv := h / kV
	td := (x1 - x0) / 2
	ms.quad(vtx(x0, ya+h, za, 0, 0, shTop*k), vtx(x1, ya+h, za, td, 0, shTop*k), vtx(x1, yb+h, zb, td, tu, shTop*k), vtx(x0, yb+h, zb, 0, tu, shTop*k), top, e.ModeOpaque)
	ms.quad(vtx(x1, ya+h, za, 0, 0, shEast*k), vtx(x1, yb+h, zb, tu, 0, shEast*k), vtx(x1, yb, zb, tu, tv, shEast*k), vtx(x1, ya, za, 0, tv, shEast*k), side, e.ModeOpaque)
	ms.quad(vtx(x0, yb+h, zb, 0, 0, shWest*k), vtx(x0, ya+h, za, tu, 0, shWest*k), vtx(x0, ya, za, tu, tv, shWest*k), vtx(x0, yb, zb, 0, tv, shWest*k), side, e.ModeOpaque)
	ms.quad(vtx(x0, yb+h, zb, 0, 0, shSouth*k), vtx(x1, yb+h, zb, td, 0, shSouth*k), vtx(x1, yb, zb, td, tv, shSouth*k), vtx(x0, yb, zb, 0, tv, shSouth*k), side, e.ModeOpaque)
	ms.quad(vtx(x1, ya+h, za, 0, 0, 0.55*k), vtx(x0, ya+h, za, td, 0, 0.55*k), vtx(x0, ya, za, td, tv, 0.55*k), vtx(x1, ya, za, 0, tv, 0.55*k), side, e.ModeOpaque)
}

// fenceRun: a continuous panel or rail from the middle of the tile out to
// its edge along one arm, its foot following the ground from ya to yb.
func fenceRun(ms *mesh3, a fenceArm, cx, cz, ex, ez, ya, yb, hd, h float64, side, top *Img, k float32) {
	if a.dx != 0 {
		xa, xb, y0, y1 := cx, ex, ya, yb
		if a.dx < 0 {
			xa, xb, y0, y1 = ex, cx, yb, ya
		}
		beamX(ms, xa, xb, cz, hd, y0, y1, h, side, top, k)
		return
	}
	za, zb, y0, y1 := cz, ez, ya, yb
	if a.dz < 0 {
		za, zb, y0, y1 = ez, cz, yb, ya
	}
	beamZ(ms, za, zb, cx, hd, y0, y1, h, side, top, k)
}

// post: an upright, sunk a little into the ground.
func post(ms *mesh3, cx, cz, hw, gy, h float64, side, top *Img, k float32) {
	box3m(ms, cx-hw, gy-3, cz-hw, cx+hw, gy+h, cz+hw, top, side, k)
}

// spike: a sharpened stake top.
func spike(ms *mesh3, cx, cz, hw, y, h float64, tex *Img, k float32) {
	ap := y + h
	a := vtx(cx, ap, cz, 2, 0, shTop*k)
	sw, se := vtx(cx-hw, y, cz+hw, 0, 3, shSouth*k), vtx(cx+hw, y, cz+hw, 4, 3, shSouth*k)
	nw, ne := vtx(cx-hw, y, cz-hw, 0, 3, 0.6*k), vtx(cx+hw, y, cz-hw, 4, 3, 0.6*k)
	ms.tri(a, sw, se, tex, e.ModeOpaque)
	a.R, a.G, a.B = shEast*k, shEast*k, shEast*k
	se.R, se.G, se.B = shEast*k, shEast*k, shEast*k
	ne.R, ne.G, ne.B = shEast*k, shEast*k, shEast*k
	ms.tri(a, se, ne, tex, e.ModeOpaque)
	a.R, a.G, a.B = shWest*k, shWest*k, shWest*k
	nw.R, nw.G, nw.B = shWest*k, shWest*k, shWest*k
	sw.R, sw.G, sw.B = shWest*k, shWest*k, shWest*k
	ms.tri(a, nw, sw, tex, e.ModeOpaque)
	ms.tri(a, ne, nw, tex, e.ModeOpaque)
}

// fence heights in art pixels (one art pixel up is kV world units)
const (
	railPostH  = 15.0
	hurdleH    = 10.0
	palisadeH  = 24.0
	gatePostH  = 17.0
	fenceHalf  = TS / 2
	postHW     = 2.5
	railHD     = 1.2
	wattleHD   = 1.6
	stakeHW    = 3.6
	stakeEvery = 7.2
)

// segments: the half-lengths a fence tile runs out to, from its middle.
type fenceArm struct {
	dx, dz int // the direction (east +1, south +1)
}

func fenceArms(links, dir int) []fenceArm {
	var arms []fenceArm
	if links&lkN != 0 {
		arms = append(arms, fenceArm{0, -1})
	}
	if links&lkE != 0 {
		arms = append(arms, fenceArm{1, 0})
	}
	if links&lkS != 0 {
		arms = append(arms, fenceArm{0, 1})
	}
	if links&lkW != 0 {
		arms = append(arms, fenceArm{-1, 0})
	}
	if len(arms) == 0 {
		// a panel on its own stands a whole length, the way it was turned:
		// east to west unless turned side-on
		arms = []fenceArm{{-1, 0}, {1, 0}}
		if dir == DirLeft || dir == DirRight {
			arms = []fenceArm{{0, -1}, {0, 1}}
		}
	}
	return arms
}

func buildFence(m *Map, o *Object, links int, rot, snow bool) *mesh3 {
	ms := &mesh3{}
	cx, cz := o.X, o.Y-TS/2
	gy := m.GroundY(cx, cz)
	k := float32(1)
	arms := fenceArms(links, o.PlacedDir)
	isolated := links == 0
	end := func(a fenceArm) (float64, float64, float64) {
		ex, ez := cx+float64(a.dx)*fenceHalf, cz+float64(a.dz)*fenceHalf
		return ex, ez, m.GroundY(ex, ez)
	}
	switch o.Var {
	case fenceHurdle:
		wt := wattleTex(rot)
		top := fenceTop(wt, "fwattle", snow)
		ph := hurdleH * kV
		for _, a := range arms {
			ex, ez, ey := end(a)
			lift := 1.0 * kV
			if a.dx != 0 {
				xa, xb, ya, yb := cx, ex, gy, ey
				if a.dx < 0 {
					xa, xb, ya, yb = ex, cx, ey, gy
				}
				beamX(ms, xa, xb, cz, wattleHD, ya+lift, yb+lift, ph-lift, wt, top, k)
			} else {
				za, zb, ya, yb := cz, ez, gy, ey
				if a.dz < 0 {
					za, zb, ya, yb = ez, cz, ey, gy
				}
				beamZ(ms, za, zb, cx, wattleHD, ya+lift, yb+lift, ph-lift, wt, top, k)
			}
			if isolated {
				post(ms, ex-float64(a.dx)*2, ez, 1.6, ey, ph+1.5*kV, fencePostTex(rot), fenceEndTex(), k)
			}
		}
		post(ms, cx, cz, 1.8, gy, ph+1.5*kV, fencePostTex(rot), fenceEndTex(), k)
	case fencePalisade:
		st := stakeTex(rot)
		h := palisadeH * kV
		place := func(x, z float64) {
			y := m.GroundY(x, z)
			// each stake a slightly different height, by where it stands
			hh := h + (e.Rnd01(int(x), int(z), 77)-0.5)*1.5*kV
			box3m(ms, x-stakeHW, y-3, z-stakeHW, x+stakeHW, y+hh, z+stakeHW, st, st, k)
			spike(ms, x, z, stakeHW, y+hh, 3*kV, st, k)
		}
		place(cx, cz)
		for _, a := range arms {
			for d := stakeEvery; d < fenceHalf+0.1; d += stakeEvery {
				place(cx+float64(a.dx)*d, cz+float64(a.dz)*d)
			}
		}
	case fencePlank:
		bt, pt := boardTex(rot), fencePostTex(rot)
		top := fenceTop(fenceWoodTex(rot), "fwood"+itoa(b2i(rot)), snow)
		h := 17 * kV
		for _, a := range arms {
			ex, ez, ey := end(a)
			fenceRun(ms, a, cx, cz, ex, ez, gy+0.5*kV, ey+0.5*kV, 1.3, h-0.5*kV, bt, top, k)
			if isolated {
				post(ms, ex-float64(a.dx)*postHW, ez, postHW, ey, h+kV, pt, fenceEndTex(), k)
			}
		}
		post(ms, cx, cz-1.5, postHW, gy, h+kV, pt, fenceTop(fenceEndTex(), "fend", snow), k)
	case fencePicket:
		pl := paleTex()
		top := fenceTop(pl, "fpale", snow)
		for _, a := range arms {
			ex, ez, ey := end(a)
			fenceRun(ms, a, cx, cz, ex, ez, gy+3*kV, ey+3*kV, 0.8, 1.2*kV, pl, top, k)
			for d := 4.0; d < fenceHalf+0.1; d += 5.3 {
				x, z := cx+float64(a.dx)*d, cz+float64(a.dz)*d
				y := m.GroundY(x, z)
				box3m(ms, x-1.3, y-2, z-0.9, x+1.3, y+8*kV, z+0.9, top, pl, k)
				spike(ms, x, z, 1.3, y+8*kV, 1.6*kV, pl, k)
			}
		}
		post(ms, cx, cz, 1.6, gy, 9*kV, pl, top, k)
		spike(ms, cx, cz, 1.6, gy+9*kV, 1.6*kV, pl, k)
	case fenceStone:
		sw := stoneWallTex()
		top := fenceTop(copingTex(), "fcoping", snow)
		h := 9 * kV
		box3m(ms, cx-4.5, gy-2, cz-4.5, cx+4.5, gy+h, cz+4.5, top, sw, k)
		for _, a := range arms {
			ex, ez, ey := end(a)
			fenceRun(ms, a, cx, cz, ex, ez, gy-2, ey-2, 4.2, h+2, sw, top, k)
			// coping: stones on edge along the top, each its own size
			for d := 3.0; d < fenceHalf+0.1; d += 5 {
				x, z := cx+float64(a.dx)*d, cz+float64(a.dz)*d
				y := m.GroundY(x, z) + h
				ch := (1.2 + e.Rnd01(int(x), int(z), 78)*1.0) * kV
				if a.dx != 0 {
					box3m(ms, x-2.2, y, z-3.6, x+2.2, y+ch, z+3.6, top, sw, k*0.95)
				} else {
					box3m(ms, x-3.6, y, z-2.2, x+3.6, y+ch, z+2.2, top, sw, k*0.95)
				}
			}
		}
	case fenceIron:
		it := ironTex()
		for _, a := range arms {
			ex, ez, ey := end(a)
			fenceRun(ms, a, cx, cz, ex, ez, gy+2*kV, ey+2*kV, 0.7, 1*kV, it, it, k)
			fenceRun(ms, a, cx, cz, ex, ez, gy+15*kV, ey+15*kV, 0.7, 1*kV, it, it, k)
			for d := 4.0; d < fenceHalf+0.1; d += 4 {
				x, z := cx+float64(a.dx)*d, cz+float64(a.dz)*d
				y := m.GroundY(x, z)
				box3m(ms, x-0.6, y-2, z-0.6, x+0.6, y+17*kV, z+0.6, it, it, k)
				spike(ms, x, z, 1.1, y+17*kV, 1.5*kV, it, k)
			}
		}
		post(ms, cx, cz, 1.8, gy, 18*kV, it, it, k)
		spike(ms, cx, cz, 1.8, gy+18*kV, 2*kV, it, k)
	default: // a post-and-rail fence
		wd, pt := fenceWoodTex(rot), fencePostTex(rot)
		top := fenceTop(wd, "fwood"+itoa(b2i(rot)), snow)
		for _, a := range arms {
			ex, ez, ey := end(a)
			for i, hgt := range []float64{5, 11} {
				y0 := hgt * kV
				if rot && i == 1 && a.dx+a.dz > 0 {
					y0 -= 3 * kV // a top rail sagging off its peg
				}
				hgt2 := 2.2 * kV
				if a.dx != 0 {
					xa, xb, ya, yb := cx, ex, gy+y0, ey+hgt*kV
					if a.dx < 0 {
						xa, xb, ya, yb = ex, cx, ey+hgt*kV, gy+y0
					}
					beamX(ms, xa, xb, cz, railHD, ya, yb, hgt2, wd, top, k)
				} else {
					za, zb, ya, yb := cz, ez, gy+y0, ey+hgt*kV
					if a.dz < 0 {
						za, zb, ya, yb = ez, cz, ey+hgt*kV, gy+y0
					}
					beamZ(ms, za, zb, cx, railHD, ya, yb, hgt2, wd, top, k)
				}
			}
			if isolated {
				post(ms, ex-float64(a.dx)*postHW, ez, postHW, ey, railPostH*kV, pt, fenceTop(fenceEndTex(), "fend", snow), k)
			}
		}
		post(ms, cx, cz, postHW, gy, railPostH*kV, pt, fenceTop(fenceEndTex(), "fend", snow), k)
	}
	return ms
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// buildGate: two gateposts at the edges of the tile, in the line of the
// fence, and a framed leaf between them, shut across the gap or swung
// open a quarter turn about its hinge.
func buildGate(m *Map, o *Object, links int, snow bool) *mesh3 {
	ms := &mesh3{}
	cx, cz := o.X, o.Y-TS/2
	k := float32(1)
	wd, pt := fenceWoodTex(false), fencePostTex(false)
	top := fenceTop(wd, "fwood0", snow)
	capT := fenceTop(fenceEndTex(), "fend", snow)
	ns := gateRunsNS(links) || links == 0 && (o.PlacedDir == DirLeft || o.PlacedDir == DirRight)
	open := o.Stage == 1
	ph := gatePostH * kV
	pw := 3.0
	// the posts
	var hx, hz, fx, fz float64 // hinge post and far post
	if ns {
		hx, hz, fx, fz = cx, cz-fenceHalf+pw, cx, cz+fenceHalf-pw
	} else {
		hx, hz, fx, fz = cx-fenceHalf+pw, cz, cx+fenceHalf-pw, cz
	}
	post(ms, hx, hz, pw, m.GroundY(hx, hz), ph, pt, capT, k)
	post(ms, fx, fz, pw, m.GroundY(fx, fz), ph, pt, capT, k)
	// the leaf: a frame of two rails, two stiles and a brace
	leafLen := TS - 4*pw
	gy := m.GroundY(cx, cz)
	rail := 2.0 * kV
	low, high := 2.5*kV, 11.5*kV
	stile := func(x, z float64) {
		box3m(ms, x-1.4, gy+low, z-1.4, x+1.4, gy+high+rail, z+1.4, wd, top, k)
	}
	switch {
	case !ns && !open: // shut, across an east-west fence
		x0, x1 := hx+pw, hx+pw+leafLen
		beamX(ms, x0, x1, cz, railHD, gy+low, gy+low, rail, wd, top, k)
		beamX(ms, x0, x1, cz, railHD, gy+high, gy+high, rail, wd, top, k)
		stile(x0+1.4, cz)
		stile(x1-1.4, cz)
		braceX(ms, x0+2, x1-2, cz, gy+low+rail, gy+high, wd, top, k)
	case !ns && open: // swung north about the west post
		z0, z1 := hz-pw-leafLen, hz-pw
		beamZ(ms, z0, z1, hx, railHD, gy+low, gy+low, rail, wd, top, k)
		beamZ(ms, z0, z1, hx, railHD, gy+high, gy+high, rail, wd, top, k)
		stile(hx, z0+1.4)
		stile(hx, z1-1.4)
	case ns && !open: // shut, across a north-south fence
		z0, z1 := hz+pw, hz+pw+leafLen
		beamZ(ms, z0, z1, cx, railHD, gy+low, gy+low, rail, wd, top, k)
		beamZ(ms, z0, z1, cx, railHD, gy+high, gy+high, rail, wd, top, k)
		stile(cx, z0+1.4)
		stile(cx, z1-1.4)
	default: // swung east about the north post
		x0, x1 := hx+pw, hx+pw+leafLen
		beamX(ms, x0, x1, hz, railHD, gy+low, gy+low, rail, wd, top, k)
		beamX(ms, x0, x1, hz, railHD, gy+high, gy+high, rail, wd, top, k)
		stile(x0+1.4, hz)
		stile(x1-1.4, hz)
	}
	return ms
}

// braceX: the diagonal brace of a gate leaf seen side on.
func braceX(ms *mesh3, x0, x1, zc, y0, y1 float64, side, top *Img, k float32) {
	n := 6
	for i := 0; i < n; i++ {
		xa := x0 + (x1-x0)*float64(i)/float64(n)
		xb := x0 + (x1-x0)*float64(i+1)/float64(n)
		ya := y0 + (y1-y0)*float64(i)/float64(n)
		yb := y0 + (y1-y0)*float64(i+1)/float64(n)
		beamX(ms, xa, xb, zc+0.3, railHD*0.8, ya, yb, 1.6*kV, side, top, k*0.95)
	}
}

// fenceHeightPx: how tall a fence kind stands, in art pixels (for tests
// and the benchmark notes).
func fenceHeightPx(v int) float64 {
	switch v {
	case fenceHurdle:
		return hurdleH
	case fencePalisade:
		return palisadeH + 3
	}
	return railPostH
}
