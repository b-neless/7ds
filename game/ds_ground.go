package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Ground rendering in the handheld style: the world is drawn on a 16-pixel
// tile grid (AS art pixels per tile; the simulation keeps TS=32 units per
// tile, so one art pixel is two world units). Terrain borders are crisp
// autotiled edges with rounded corners and outlines, like a hand-made
// tileset, rather than noise. Each map is baked once into Map.Ground and
// patched locally when terrain changes.

const (
	AS = 16      // art pixels per tile
	RS = TS / AS // world units per art pixel
)

// GroundPal is one palette set for terrain. Seasons and biomes swap it.
type GroundPal struct {
	Grass   [5]uint32 // outline, shade, base, light, highlight
	Path    [4]uint32 // shadow, base, light, speck
	Sand    [3]uint32 // shade, base, light
	Pave    [4]uint32 // gap, shade, base, light
	Water   [5]uint32 // outline, deep, base, light, foam
	Farm    [3]uint32 // furrow, base, light
	Rock    [4]uint32 // dark, shade, base, light
	Snowy   bool
	Flowers bool
}

var palSummer = GroundPal{
	Grass:   [5]uint32{0x2a9658, 0x46c078, 0x5cd68a, 0x82e4a4, 0xaaf0c2},
	Path:    [4]uint32{0xc4a466, 0xf4dc9a, 0xfcecba, 0xdec282},
	Sand:    [3]uint32{0xdcbe7a, 0xf2dc9c, 0xfaecbc},
	Pave:    [4]uint32{0x8a8270, 0xb0a88c, 0xc6be9c, 0xdad2b2},
	Water:   [5]uint32{0x1e4e9a, 0x2a62c4, 0x3472d5, 0x6a9ee8, 0xd8ecff},
	Farm:    [3]uint32{0x7e5236, 0xa4704a, 0xbc8a5c},
	Rock:    [4]uint32{0x6a4630, 0x9c6e48, 0xc29262, 0xe0b67e},
	Flowers: true,
}

var palAutumn = GroundPal{
	Grass: [5]uint32{0x5a6a2a, 0x9a9a3c, 0xbab454, 0xd0c46a, 0xe8d890},
	Path:  palSummer.Path, Sand: palSummer.Sand, Pave: palSummer.Pave, Water: palSummer.Water,
	Farm: palSummer.Farm, Rock: palSummer.Rock,
}

var palWinter = GroundPal{
	Grass: [5]uint32{0x7a9ac0, 0xc8d8ec, 0xe6eef8, 0xf4f8fe, 0xffffff},
	Path:  [4]uint32{0xa8a8b8, 0xd0d4e0, 0xe2e6f0, 0xb8bccc},
	Sand:  [3]uint32{0xc8ccd8, 0xe0e4ee, 0xf0f2f8},
	Pave:  [4]uint32{0x9a9cac, 0xc0c4d2, 0xd6dae6, 0xe8ecf6},
	Water: [5]uint32{0x2a5a88, 0x3a78b4, 0x6aa8d8, 0x98c8ea, 0xf0faff},
	Farm:  [3]uint32{0x9aa0b4, 0xc8d0e0, 0xdce2ee},
	Rock:  palSummer.Rock,
	Snowy: true,
}

var palSpring = GroundPal{
	Grass: [5]uint32{0x2c985c, 0x4cc27e, 0x62d892, 0x88e6aa, 0xb0f2c8},
	Path:  palSummer.Path, Sand: palSummer.Sand, Pave: palSummer.Pave, Water: palSummer.Water,
	Farm: palSummer.Farm, Rock: palSummer.Rock, Flowers: true,
}

// terrain classes for autotiling; higher priority overhangs lower.
const (
	cNone = iota
	cWater
	cIce
	cSand
	cFarm
	cDirt
	cPave
	cBurnt
	cGrass
)

func tileClass(t Tile) int {
	switch t {
	case TWater, TDeep:
		return cWater
	case TIce:
		return cIce
	case TSand:
		return cSand
	case TFarm:
		return cFarm
	case TDirt:
		return cDirt
	case TCobble:
		return cPave
	case TBurnt:
		return cBurnt
	case TGrass, TPlateau:
		return cGrass
	}
	return cNone
}

type gbake struct {
	m   *Map
	sd  uint32
	pal *GroundPal
}

func hx(c uint32) uint32 { return 0xFF000000 | c }

func (g *gbake) cls(tx, ty int) int {
	if !g.m.In(tx, ty) {
		// off the map edge, continue the nearest tile
		tx = max(0, min(g.m.W-1, tx))
		ty = max(0, min(g.m.H-1, ty))
	}
	return tileClass(g.m.At(tx, ty))
}

// edge returns the class overhanging pixel (lx,ly) of tile (tx,ty) whose own
// class is pc, and a signed distance d (d<0: inside the overhang).
func (g *gbake) edge(tx, ty, lx, ly, pc int) (int, float64) {
	qx, qy := -1, -1
	ox, oy := float64(lx)+0.5, float64(ly)+0.5
	if lx >= AS/2 {
		qx, ox = 1, float64(AS-1-lx)+0.5
	}
	if ly >= AS/2 {
		qy, oy = 1, float64(AS-1-ly)+0.5
	}
	hc, vc, dc := g.cls(tx+qx, ty), g.cls(tx, ty+qy), g.cls(tx+qx, ty+qy)
	fh, fv, fd := hc > pc && hc != cNone, vc > pc && vc != cNone, dc > pc && dc != cNone
	// clean, rounded borders: road corners are soft and ponds and river
	// bends are properly round rather than tile-square
	const inset = 2.0
	R := 5.0
	if pc == cWater {
		R = 6.5
	}
	fc := cNone
	d := 99.0
	switch {
	case fh && fv:
		fc = max(hc, vc)
		if ox < inset+R && oy < inset+R {
			d = R - math.Hypot(inset+R-ox, inset+R-oy)
		} else {
			d = math.Min(ox-inset, oy-inset)
		}
	case fh:
		fc, d = hc, ox-inset
		if fc == cGrass {
			d -= g.tuft(tx*AS+lx, ty*AS+ly, false)
		}
	case fv:
		fc, d = vc, oy-inset
		if fc == cGrass {
			d -= g.tuft(tx*AS+lx, ty*AS+ly, true)
		}
	case fd:
		fc, d = dc, math.Hypot(ox, oy)-inset
	}
	return fc, d
}

// tuft gives grass edges a little irregularity along straight runs.
func (g *gbake) tuft(px, py int, horiz bool) float64 {
	k := py
	if horiz {
		k = px
	}
	// a gentle, regular scallop rather than random notches
	_ = g
	if (k/4)%3 == 0 && k%4 != 0 && k%4 != 3 {
		return 0.6
	}
	return 0
}

// texture of a natural class at a pixel.
func (g *gbake) tex(c int, t Tile, px, py int) uint32 {
	p := g.pal
	tx, ty := px/AS, py/AS
	lx, ly := px%AS, py%AS
	switch c {
	case cGrass:
		if c, ok := g.bloomPixel(px, py); ok {
			return c
		}
		// handheld-style grass: one calm base colour with a regular, quiet
		// pattern of tiny tufts, two layouts alternating tile by tile
		if p.Snowy {
			if (lx+ly*3)%13 == 0 {
				return hx(p.Grass[1])
			}
			return hx(p.Grass[2])
		}
		if c, ok := tilePx("tile_grass_"+string(rune('0'+(tx*3+ty)%2)), px, py, hx(p.Grass[0]), hx(p.Grass[1]), hx(p.Grass[2]), hx(p.Grass[3])); ok {
			return c
		}
		alt := (tx+ty)%2 == 1
		marks := [][2]int{{3, 4}, {11, 3}, {7, 10}, {14, 12}}
		if alt {
			marks = [][2]int{{5, 2}, {13, 7}, {2, 11}, {9, 13}}
		}
		for _, mk := range marks {
			dx, dy := lx-mk[0], ly-mk[1]
			if dy == 0 && (dx == -1 || dx == 1) {
				return hx(p.Grass[3])
			}
			if dy == 1 && dx == 0 {
				return hx(p.Grass[3])
			}
		}
		if t == TPlateau && (lx+ly*5)%17 == 0 {
			return hx(p.Grass[3])
		}
		return hx(p.Grass[2])
	case cDirt:
		if c, ok := tilePx("tile_path", px, py, hx(p.Path[0]), hx(p.Path[3]), hx(p.Path[1]), hx(p.Path[2])); ok {
			return c
		}
		// a packed sandy road: regular fine grains, no noise
		if (px%4 == 1 && py%4 == 1) && (px/4+py/4)%2 == 0 {
			return hx(p.Path[3])
		}
		if (px%6 == 4 && py%6 == 3) && (px/6+py/6)%3 == 0 {
			return hx(p.Path[2])
		}
		return hx(p.Path[1])
	case cSand:
		n := e.Rnd01(px, py, g.sd+10)
		if n > 0.92 {
			return hx(p.Sand[0])
		}
		if n < 0.06 {
			return hx(p.Sand[2])
		}
		if (px*7+py*3)%37 == 0 {
			return hx(p.Sand[0])
		}
		return hx(p.Sand[1])
	case cPave:
		if c, ok := tilePx("tile_paving", px, py, hx(p.Pave[0]), hx(p.Pave[1]), hx(p.Pave[2]), hx(p.Pave[3])); ok {
			return c
		}
		return hx(g.cobble(px, py))
	case cWater:
		if t == TDeep {
			return hx(p.Water[1])
		}
		return hx(p.Water[2])
	case cIce:
		if (px+py*2)%19 == 0 || (px*3-py)%29 == 0 {
			return hx(0xa8d4ec)
		}
		return hx(0xd8f0fa)
	case cFarm:
		if py%4 == 0 {
			return hx(p.Farm[0])
		}
		if py%4 == 1 {
			return hx(p.Farm[2])
		}
		if e.Rnd01(px, py, g.sd+12) > 0.92 {
			return hx(p.Farm[0])
		}
		return hx(p.Farm[1])
	case cBurnt:
		n := e.Rnd01(px, py, g.sd+13)
		if n > 0.92 {
			return hx(0x8a8078)
		}
		if n < 0.07 {
			return hx(0x6a3a20)
		}
		return hx(0x4a4038)
	}
	return hx(0x101018)
}

func (g *gbake) outline(c int) uint32 {
	p := g.pal
	switch c {
	case cGrass:
		return p.Grass[0]
	case cDirt:
		return p.Path[0]
	case cSand:
		return p.Sand[0]
	case cPave:
		return p.Pave[0]
	case cFarm:
		return p.Farm[0]
	case cBurnt:
		return 0x2a241e
	}
	return 0x202020
}

// naturalPixel renders a natural-terrain pixel with autotiled borders.
func (g *gbake) naturalPixel(t Tile, px, py int) (uint32, bool) {
	tx, ty := px/AS, py/AS
	lx, ly := px%AS, py%AS
	pc := tileClass(t)
	fc, d := g.edge(tx, ty, lx, ly, pc)
	water := pc == cWater
	if fc != cNone {
		switch {
		case d < -1:
			return g.tex(fc, TGrass, px, py), false
		case d < 0:
			return hx(g.outline(fc)), false
		case d < 1:
			if water {
				return hx(g.pal.Water[4]), false
			}
			return hx(e.Mix(g.tex(pc, t, px, py), g.outline(pc), 0.55)), false
		case d < 2 && water:
			return hx(g.pal.Water[3]), false
		}
	}
	// shallow water fades into deep water with a dithered band
	if t == TDeep {
		for _, o := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			nt := g.m.At(tx+o[0], ty+o[1])
			if nt == TWater {
				dd := 0
				switch {
				case o[0] < 0:
					dd = lx
				case o[0] > 0:
					dd = AS - 1 - lx
				case o[1] < 0:
					dd = ly
				default:
					dd = AS - 1 - ly
				}
				if dd < 2 || (dd < 4 && (px+py)%2 == 0) {
					return hx(g.pal.Water[2]), true
				}
			}
		}
	}
	return g.tex(pc, t, px, py), water
}

// cliffPixel draws cliff faces, side edges and back rims around raised ground.
func (g *gbake) cliffPixel(px, py int) uint32 {
	m := g.m
	p := g.pal
	tx, ty := px/AS, py/AS
	lx, ly := px%AS, py%AS
	high := func(x, y int) bool {
		t := m.At(x, y)
		return t == TPlateau || (m.In(x, y) && m.Height[y*m.W+x] > 0 && t != TCliff)
	}
	isC := func(x, y int) bool { t := m.At(x, y); return t == TCliff || t == TCave || t == TStairs }
	n, s := m.At(tx, ty-1), m.At(tx, ty+1)
	rock := func(fx, fy int) uint32 {
		// rounded vertical rock bands of varying width, lit from the upper
		// left, with the odd crack; darker toward the foot of the cliff
		x := fx
		col, start, cw := 0, 0, 5
		for k := 0; ; k++ {
			cw = 4 + int(e.Rnd01(k, 1, g.sd+20)*4)
			if x < start+cw {
				col = k
				break
			}
			start += cw
		}
		lx := x - start
		c := p.Rock[2]
		if e.Rnd01(col, 2, g.sd+20) < 0.35 {
			c = e.Mix(p.Rock[2], p.Rock[1], 0.35)
		}
		switch {
		case lx == cw-1:
			c = p.Rock[1]
		case lx == 0 && (fy+col*3)%9 < 6:
			c = p.Rock[3]
		}
		if (fy+col*5)%13 == 0 && lx > 0 && lx < cw-1 && e.Rnd01(col, fy/13, g.sd+22) > 0.5 {
			c = p.Rock[0]
		}
		if fy%AS > AS-4 && e.Rnd01(fx, fy, g.sd+23) > 0.55 {
			c = p.Rock[1]
		}
		return hx(c)
	}
	// south-facing face (higher ground or more cliff to the north)
	if high(tx, ty-1) || n == TCliff && !high(tx-1, ty) && !high(tx+1, ty) {
		depth := 0
		for m.At(tx, ty-depth-1) == TCliff {
			depth++
		}
		fy := depth*AS + ly
		c := rock(px, fy)
		// grass lip from the ground above
		if depth == 0 && high(tx, ty-1) {
			if ly < 2 {
				return hx(p.Grass[2])
			}
			if ly == 2 {
				return hx(p.Grass[0])
			}
			if ly == 3 {
				return hx(p.Rock[3])
			}
		}
		// open ends of the face are rounded and outlined
		leftOpen := !isC(tx-1, ty) && !high(tx-1, ty)
		rightOpen := !isC(tx+1, ty) && !high(tx+1, ty)
		if leftOpen && lx == 0 || rightOpen && lx == AS-1 {
			return hx(p.Rock[0])
		}
		if rightOpen && lx >= AS-3 {
			c = hx(p.Rock[1])
		}
		if s != TCliff && s != TStairs {
			if ly == AS-1 {
				return hx(p.Rock[0])
			}
			if ly == AS-2 {
				return hx(e.Mix(c, p.Rock[0], 0.4))
			}
		}
		return c
	}
	// side edges: raised ground to the east or west
	if high(tx+1, ty) || high(tx-1, ty) {
		east := high(tx+1, ty)
		d := lx
		if !east {
			d = AS - 1 - lx
		}
		// d: distance from the low side. low ground, then a rock band, then the rim.
		switch {
		case d < 7:
			c, _ := g.naturalPixel(TGrass, px, py)
			if d >= 5 {
				c = hx(e.Mix(c, 0x000000, 0.25))
			}
			return c
		case d == 7:
			return hx(p.Rock[0])
		case d < 12:
			return rock(px, py)
		case d == 12:
			return hx(p.Grass[0])
		}
		return hx(p.Grass[2])
	}
	// back rim: raised ground to the south
	if high(tx, ty+1) {
		switch {
		case ly < 9:
			c, _ := g.naturalPixel(TGrass, px, py)
			return c
		case ly == 9:
			return hx(p.Rock[0])
		case ly < 12:
			return hx(p.Rock[1])
		case ly == 12:
			return hx(p.Grass[0])
		}
		return hx(p.Grass[2])
	}
	return rock(px, py)
}

func (g *gbake) pixel(px, py int) (uint32, bool) {
	m := g.m
	tx, ty := px/AS, py/AS
	lx, ly := px%AS, py%AS
	t := m.At(tx, ty)
	if tileClass(t) != cNone {
		return g.naturalPixel(t, px, py)
	}
	n := e.Rnd01(px, py, g.sd+30)
	if t == TFloorWood || t == TFloorStone {
		if st, ok := m.FloorStyle[m.Bld[ty*m.W+tx]]; ok && st != fsPlain {
			return floorPixel(st, px, py, g.sd), false
		}
	}
	switch t {
	case TFloorWood, TDoorway:
		if t == TDoorway {
			if lx >= 2 && lx <= 13 && ly >= 3 && ly <= 13 {
				if lx == 2 || lx == 13 || ly == 3 || ly == 13 {
					return hx(0xc8a050), false
				}
				if (lx+ly)%4 == 0 {
					return hx(0xb85a4a), false
				}
				return hx(0x9a3a3a), false
			}
		}
		if c, ok := tilePx("tile_wood", px, py, hx(0x8e5e34), hx(0xbe8650), hx(0xd29c5e), hx(0xe2b072)); ok {
			return c, false
		}
		// planks run left to right, 4px tall, staggered joints
		row := py / 4
		seg := 12 + int(e.Rnd01(row, 0, g.sd+31)*8)
		off := int(e.Rnd01(row, 1, g.sd+31) * 16)
		if py%4 == 3 {
			return hx(0x9a6a3e), false
		}
		if (px+off)%seg == 0 {
			return hx(0xa8763f), false
		}
		v := e.Rnd01((px+off)/seg, row, g.sd+32)
		c := uint32(0xd09a5e)
		if v < 0.33 {
			c = 0xc48d52
		} else if v > 0.8 {
			c = 0xdaa66a
		}
		if py%4 == 0 {
			c = e.Lighten(c, 0.08)
		}
		return hx(c), false
	case TFloorStone:
		if c, ok := tilePx("tile_stone", px, py, hx(0x948c80), hx(0xb4ac9e), hx(0xc8c2b6), hx(0xdcd6cc)); ok {
			return c, false
		}
		sx, sy := px%8, py%8
		if sx == 0 || sy == 0 {
			return hx(0x9e978c), false
		}
		c := uint32(0xc8c2b8)
		if e.Rnd01(px/8, py/8, g.sd+33) < 0.35 {
			c = 0xbeb7ac
		}
		if sx == 1 || sy == 1 {
			return hx(0xdcd6cc), false
		}
		return hx(c), false
	case TWall:
		// tops of interior walls seen from above
		c := uint32(0x6a5244)
		if !m.At(tx, ty+1).Walkable() && m.At(tx, ty+1) != TDoorway {
			return hx(c), false
		}
		if ly >= AS-2 {
			return hx(0x3e2e26), false
		}
		if ly == 0 && m.At(tx, ty-1) != TWall || lx == 0 && m.At(tx-1, ty) != TWall || lx == AS-1 && m.At(tx+1, ty) != TWall {
			return hx(0x8e7462), false
		}
		return hx(c), false
	case TCliff:
		return g.cliffPixel(px, py), false
	case TStairs:
		// stone steps cut into the cliff
		c := uint32(0xd4ccbc)
		step := ly % 5
		if step == 0 {
			c = 0xeee8dc
		} else if step == 4 {
			c = 0x8e8678
		}
		lEdge := m.At(tx-1, ty) != TStairs
		rEdge := m.At(tx+1, ty) != TStairs
		if lEdge && lx < 2 || rEdge && lx > AS-3 {
			return hx(0x8a6a4a), false
		}
		if n > 0.95 {
			c = e.Shade(c, 0.92)
		}
		return hx(c), false
	case TBridge:
		// water or ground underneath shows through the gaps at the edges
		horiz := m.At(tx-1, ty) == TBridge || m.At(tx+1, ty) == TBridge
		a, b := lx, ly
		if !horiz {
			a, b = ly, lx
		}
		_ = b
		c := uint32(0xc08850)
		k := a % 4
		if k == 3 {
			c = 0x7a5232
		} else if k == 0 {
			c = 0xd8a468
		}
		if e.Rnd01(px/4, py/4, g.sd+34) > 0.85 && k != 3 {
			c = 0xb07a46
		}
		// rails along the open sides
		if horiz {
			if m.At(tx, ty-1) != TBridge && ly < 2 || m.At(tx, ty+1) != TBridge && ly > AS-3 {
				return hx(0x5a3a22), false
			}
		} else {
			if m.At(tx-1, ty) != TBridge && lx < 2 || m.At(tx+1, ty) != TBridge && lx > AS-3 {
				return hx(0x5a3a22), false
			}
		}
		return hx(c), false
	case TCave:
		c := uint32(0x8e7e6c)
		if e.Rnd01(px/3, py/3, g.sd+35) > 0.88 {
			c = 0x766858
		} else if n > 0.95 {
			c = 0xa29280
		}
		// darkness at the foot of walls
		if m.At(tx, ty-1) == TRock && ly < 3 {
			c = e.Shade(c, 0.6+float64(ly)*0.1)
		}
		return hx(c), false
	case TRock:
		if m.At(tx, ty+1) == TCave || m.At(tx, ty+1) == TStairs {
			// wall face
			c := uint32(0x6e5a4a)
			if (px+int(e.Rnd01(py/6, px/5, g.sd+36)*3))%6 == 0 {
				c = 0x5a4a3c
			}
			if ly == 0 && m.At(tx, ty-1) == TRock {
				c = 0x84705e
			}
			if ly >= AS-2 {
				c = 0x3a2e26
			}
			return hx(c), false
		}
		c := uint32(0x3e342e)
		if n > 0.9 {
			c = 0x4a3e36
		}
		return hx(c), false
	case TVoid:
		return hx(0x0b0a10), false
	}
	return hx(0x0b0a10), false
}

// BakeGround paints a whole map.
func BakeGround(m *Map) {
	if m.Ground == nil || m.Ground.W != m.W*AS {
		m.Ground = e.NewImage(m.W*AS, m.H*AS)
		m.WaterPx = make([]bool, m.W*AS*m.H*AS)
	}
	g := newBake(m)
	g.bake(0, 0, m.W, m.H)
}

// CurrentGroundPal is set by the season system; maps rebake when it changes.
var CurrentGroundPal = &palSummer

func newBake(m *Map) *gbake {
	p := CurrentGroundPal
	if m.Under || m.Indoor {
		p = &palSummer
	}
	return &gbake{m: m, sd: m.Seed + 1234, pal: p}
}

// Rebake repaints the dirty regions of a map after terrain changes.
func Rebake(m *Map) {
	if len(m.dirty) == 0 || m.Ground == nil {
		return
	}
	g := newBake(m)
	for _, r := range m.dirty {
		g.bake(r[0]-1, r[1]-1, r[2]+2, r[3]+2)
	}
	m.dirty = m.dirty[:0]
}

func (g *gbake) bake(tx0, ty0, tw, th int) {
	m := g.m
	tx0, ty0 = max(tx0, 0), max(ty0, 0)
	tx1, ty1 := min(tx0+tw, m.W), min(ty0+th, m.H)
	W := m.W * AS
	img := m.Ground
	for py := ty0 * AS; py < ty1*AS; py++ {
		for px := tx0 * AS; px < tx1*AS; px++ {
			c, isW := g.pixel(px, py)
			m.WaterPx[py*W+px] = isW
			img.Pix[py*W+px] = c
		}
	}
	// soft shadows: at the foot of cliffs, under buildings' east sides and
	// below interior back walls
	for ty := ty0; ty < ty1; ty++ {
		for tx := tx0; tx < tx1; tx++ {
			t := m.At(tx, ty)
			if t == TCliff || t == TWall || t == TRock || t == TVoid {
				continue
			}
			above := m.At(tx, ty-1)
			left := m.At(tx-1, ty)
			for ly := 0; ly < AS; ly++ {
				for lx := 0; lx < AS; lx++ {
					f := 1.0
					if above == TCliff && t != TStairs && ly < 5 {
						f = 0.6 + float64(ly)*0.08
					}
					if (t == TFloorWood || t == TFloorStone || t == TDoorway) && above == TWall && ly < 4 {
						f = math.Min(f, 0.68+float64(ly)*0.08)
					}
					if (t == TFloorWood || t == TFloorStone || t == TDoorway) && left == TWall && lx < 3 {
						f = math.Min(f, 0.8)
					}
					// buildings cast a short shadow to the right
					if m.BldAt(tx, ty) < 0 && m.BldAt(tx-1, ty) >= 0 && lx < 5 && !t.IsWater() {
						f = math.Min(f, 0.78)
					}
					if f < 1 {
						i := (ty*AS+ly)*W + tx*AS + lx
						img.Pix[i] = e.Shade(img.Pix[i], f)
					}
				}
			}
		}
	}
}

// SetTile changes terrain at runtime and schedules a local rebake.
func (w *World) SetTile(m *Map, tx, ty int, t Tile) {
	if !m.In(tx, ty) || m.At(tx, ty) == t {
		return
	}
	m.Set(tx, ty, t)
	m.MarkDirty(tx, ty, 1, 1)
}

// cobble: irregular rounded setts in mortar, each stone its own shade,
// lit from the upper left, with moss in the joints and a broad tint so a
// big square doesn't read as one repeated tile.
func (g *gbake) cobble(px, py int) uint32 {
	p := g.pal
	const cs = 6
	cx, cy := px/cs, py/cs
	d1, d2 := 1e9, 1e9
	var bx, by, bcx, bcy int
	for j := -1; j <= 1; j++ {
		for i := -1; i <= 1; i++ {
			gx, gy := cx+i, cy+j
			sx := gx*cs + 1 + int(e.Rnd01(gx, gy, g.sd+80)*float64(cs-2))
			sy := gy*cs + 1 + int(e.Rnd01(gx, gy, g.sd+81)*float64(cs-2))
			dx, dy := float64(px-sx), float64(py-sy)*1.15
			d := dx*dx + dy*dy
			if d < d1 {
				d2 = d1
				d1 = d
				bx, by, bcx, bcy = sx, sy, gx, gy
			} else if d < d2 {
				d2 = d
			}
		}
	}
	gap := math.Sqrt(d2) - math.Sqrt(d1)
	tint := e.ValueNoise(float64(px)*0.03, float64(py)*0.03, g.sd+82)
	if gap < 1.0 {
		c := p.Pave[0]
		if !p.Snowy && e.Rnd01(px, py, g.sd+83) < 0.25 && tint > 0.45 {
			c = e.Mix(c, 0x6a8a4a, 0.6) // moss in the joints
		}
		return c
	}
	v := e.Rnd01(bcx, bcy, g.sd+84)
	c := p.Pave[2]
	switch {
	case v < 0.25:
		c = p.Pave[1]
	case v < 0.38:
		c = e.Mix(p.Pave[2], 0xc8a882, 0.3) // warm sandstone
	case v < 0.48:
		c = e.Mix(p.Pave[2], 0x9aa4b4, 0.3) // blue-grey
	}
	if tint < 0.35 {
		c = e.Mix(c, 0xb09c80, 0.18) // worn and dusty
	}
	dx, dy := px-bx, py-by
	if dx+dy <= -2 && gap < 2.2 {
		return e.Mix(c, p.Pave[3], 0.7) // lit edge
	}
	if dx+dy >= 2 && gap < 2.0 {
		return e.Mix(c, p.Pave[0], 0.45) // shaded edge
	}
	return c
}
