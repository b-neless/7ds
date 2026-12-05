package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Flower meadows: rounded beds of small four-petal flowers painted into the
// grass in tidy rows, the way handheld towns and routes fill open ground
// with colour rather than scattering random specks. They are part of the
// ground bake, so they cost nothing to draw, and they are regenerated from
// the world seed, so they never need saving. Only grass tiles bloom; dig,
// farm or pave a tile and its flowers go with it.

// bloomDeepGrass marks the ground under a tall-grass patch: darker, with
// blade marks, so the patch reads as one continuous mass between its clumps.
const bloomDeepGrass = 9

func (m *Map) ensureBloom() {
	if len(m.Bloom) != m.W*m.H {
		m.Bloom = make([]uint8, m.W*m.H)
	}
}

func (m *Map) bloomAt(tx, ty int) uint8 {
	if len(m.Bloom) == 0 || !m.In(tx, ty) || m.At(tx, ty) != TGrass {
		return 0
	}
	return m.Bloom[ty*m.W+tx]
}

// tidyBanks turns the scattered sand tiles along the river into grass, so
// the banks are clean grass edges as on the handheld routes; real beaches
// (sand with plenty of sand around it) stay.
func (w *World) tidyBanks(m *Map) {
	var turn [][2]int
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			if m.At(x, y) != TSand {
				continue
			}
			sand, water := 0, false
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if !m.In(x+dx, y+dy) || dx == 0 && dy == 0 {
						continue
					}
					switch t := m.At(x+dx, y+dy); {
					case t == TSand:
						sand++
					case t.IsWater():
						water = true
					}
				}
			}
			if water && sand <= 3 && w.objAtTile(m, x, y) == nil {
				turn = append(turn, [2]int{x, y})
			}
		}
	}
	for _, p := range turn {
		m.Set(p[0], p[1], TGrass)
	}
}

func (w *World) plantMeadows(m *Map) {
	m.ensureBloom()
	r := e.NewRand(uint64(m.Seed) + 919)
	nearBuilt := func(x, y int) bool {
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				if m.In(x+dx, y+dy) && m.BldAt(x+dx, y+dy) >= 0 {
					return true
				}
			}
		}
		return false
	}
	patches := m.W * m.H / 160
	for i := 0; i < patches; i++ {
		cx, cy := r.Intn(m.W), r.Intn(m.H)
		if m.At(cx, cy) != TGrass || nearBuilt(cx, cy) {
			continue
		}
		rx := 1.4 + r.Float()*2.4
		ry := 1.0 + r.Float()*1.4
		set := uint8(1 + r.Intn(5))
		for y := cy - 3; y <= cy+3; y++ {
			for x := cx - 4; x <= cx+4; x++ {
				if !m.In(x, y) || m.At(x, y) != TGrass || w.objAtTile(m, x, y) != nil || nearBuilt(x, y) || m.Bloom[y*m.W+x] != 0 {
					continue
				}
				dx, dy := float64(x-cx)/rx, float64(y-cy)/ry
				if dx*dx+dy*dy <= 1 {
					m.Bloom[y*m.W+x] = set
				}
			}
		}
	}
}

// flower colour sets: petal, petal shade, highlight
var bloomSets = [6][3]uint32{
	{},
	{0xf06a8a, 0xc04466, 0xffc8d4}, // rose
	{0x8a7af0, 0x5e4ec4, 0xd8d0ff}, // violet
	{0xf4d23a, 0xc89a1a, 0xfff2b0}, // buttercup
	{0xf4f4f0, 0xb8c4cc, 0xffffff}, // daisy
	{0x5aa8f0, 0x3a72c4, 0xc8e6ff}, // cornflower
}

// flower mask, 5x5: 1 petal, 2 highlight, 3 shade, 4 centre
var bloomMask = [5][5]uint8{
	{0, 1, 1, 1, 0},
	{1, 2, 1, 1, 3},
	{1, 1, 4, 1, 3},
	{1, 1, 1, 3, 3},
	{0, 3, 3, 3, 0},
}

// bloomSmall: a younger flower, 3x3.
var bloomSmall = [3][3]uint8{
	{0, 1, 0},
	{1, 4, 3},
	{0, 3, 0},
}

// bloomPixel paints flower-bed pixels: flowers on an 8x8 lattice with
// alternate rows offset, each drawn from the tile its centre sits in. So
// the beds don't read as wallpaper, each flower is nudged a pixel or so,
// some are buds, some are a second colour, and gaps open up, more so at a
// bed's ragged edge.
func (g *gbake) bloomPixel(px, py int) (uint32, bool) {
	if len(g.m.Bloom) == 0 || g.pal.Snowy {
		return 0, false
	}
	row := int(math.Floor(float64(py) / 8))
	oy := py - row*8
	shift := (row & 1) * 4
	col := int(math.Floor(float64(px+shift) / 8))
	ox := px + shift - col*8
	ccx, ccy := col*8-shift+4, row*8+3
	if g.m.bloomAt(px/AS, py/AS) == bloomDeepGrass {
		// short dark blades in staggered rows
		lx, ly := px%4, (py+(px/4)%2*2)%4
		if lx == 1 && ly == 0 {
			return hx(g.pal.Grass[0]), true
		}
		return hx(g.pal.Grass[1]), true
	}
	set := g.m.bloomAt(ccx/AS, ccy/AS)
	if set == 0 || set == bloomDeepGrass {
		return 0, false
	}
	// the bed thins out towards its edge
	tx, ty := ccx/AS, ccy/AS
	edge := false
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if g.m.bloomAt(tx+d[0], ty+d[1]) != set {
			edge = true
		}
	}
	gap := 0.05
	if edge {
		gap = 0.18
	}
	if e.Rnd01(col, row, g.sd+401) < gap {
		if (ox == 0 || ox == 7) && oy == 4 {
			return hx(g.pal.Grass[1]), true
		}
		return 0, false
	}
	jx := int(e.Rnd01(col, row, g.sd+402)*3) - 1
	jy := int(e.Rnd01(col, row, g.sd+403)*2) - 0
	if e.Rnd01(col, row, g.sd+404) < 0.08 {
		// a bud: smaller, same colours
		bx, by := ox-3-jx, oy-2-jy
		if bx >= 0 && bx < 3 && by >= 0 && by < 3 {
			if k := bloomSmall[by][bx]; k != 0 {
				cs := bloomSets[set]
				switch k {
				case 3:
					return hx(cs[1]), true
				case 4:
					return hx(0xf8d040), true
				}
				return hx(cs[0]), true
			}
		}
		if by == 3 && bx == 1 {
			return hx(g.pal.Grass[1]), true
		}
		return 0, false
	}
	mx, my := ox-2-jx, oy-1-jy
	if my == 5 && mx >= 1 && mx <= 3 {
		return hx(g.pal.Grass[1]), true // the little shadow under each flower
	}
	if mx < 0 || mx > 4 || my < 0 || my > 4 {
		// leaves between the flowers
		if (ox == 0 || ox == 7) && oy == 4 {
			return hx(g.pal.Grass[1]), true
		}
		return 0, false
	}
	k := bloomMask[my][mx]
	if k == 0 {
		return 0, false
	}
	cs := bloomSets[set]
	// a mixed bed: a few flowers of another colour among the rest
	if set == 1 && (col+row)%3 == 0 {
		cs = bloomSets[3]
	} else if e.Rnd01(col, row, g.sd+405) < 0.12 {
		cs = bloomSets[set%5+1]
	}
	switch k {
	case 2:
		return hx(cs[2]), true
	case 3:
		return hx(cs[1]), true
	case 4:
		return hx(0xf8d040), true
	}
	return hx(cs[0]), true
}
