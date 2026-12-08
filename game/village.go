package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// The heart of Thistledown, made by hand: an oval cobbled plaza round a
// fountain instead of a field of paving, garden corners with trees, hedges
// and flower beds, cobbled lanes up to the tavern and the store, a herb
// bed and a woodpile by the cottages, planters at the doors. Done after the
// rest of the valley is generated so nothing else in the world shifts.

func (w *World) reshapeSquare(m *Map) {
	const cx, cy = 60.0, 45.5
	const rx, ry = 10.5, 6.6
	inPlaza := func(x, y int) bool {
		dx := (float64(x) + 0.5 - cx) / rx
		dy := (float64(y) + 0.5 - cy) / ry
		return dx*dx+dy*dy <= 1
	}
	for y := 38; y <= 52; y++ {
		for x := 48; x <= 71; x++ {
			if m.At(x, y) != TCobble || m.BldAt(x, y) >= 0 {
				continue
			}
			road := y == 45 || y == 46 || x == 60 || x == 61
			switch {
			case inPlaza(x, y):
			case road:
				m.Set(x, y, TDirt)
			default:
				m.Set(x, y, TGrass)
			}
		}
	}
	// cobbled lanes to the tavern and the store doors, and the road east
	lane := func(x0, y0, x1, y1 int) {
		for y := min(y0, y1); y <= max(y0, y1); y++ {
			for x := min(x0, x1); x <= max(x0, x1); x++ {
				if m.BldAt(x, y) < 0 && (m.At(x, y) == TGrass || m.At(x, y) == TDirt) {
					m.Set(x, y, TCobble)
				}
			}
		}
	}
	lane(53, 36, 54, 40)
	lane(67, 34, 67, 40)
	for x := 70; x <= 74; x++ {
		lane(x, 45, x, 46)
	}
	for x := 45; x <= 50; x++ {
		lane(x, 45, x, 46)
	}
	// the fountain replaces the old well, at the plaza's head
	for _, o := range append([]*Object(nil), m.Objects...) {
		if o.Kind == OWell && o.TX == 56 && o.TY == 41 {
			w.RemoveObject(o)
		}
	}
	f := w.put(m, OWell, 59, 41, 3, 2, wellArt())
	f.Name = "Fountain"
	f.addSpot(0, 14, DirUp, SpUse).addSpot(-58, -16, DirRight, SpUse).addSpot(58, -16, DirLeft, SpUse)
	// garden corners: a tree, hedges and beds of flowers
	r := e.NewRand(uint64(m.Seed) + 515)
	free := func(x, y int) bool {
		return m.At(x, y) == TGrass && m.BldAt(x, y) < 0 && w.objAtTile(m, x, y) == nil && !inPlaza(x, y)
	}
	tree := func(x, y, kind int) {
		if !free(x, y) {
			return
		}
		o := w.put(m, OTree, x, y, 1, 1, TreeArt(kind, uint32(x*131+y)))
		o.Var = kind
		o.HP, o.MaxHP = 40, 40
		o.AnimRate = 0.5 + r.Float()*0.4
	}
	tree(49, 39, 3)
	tree(70, 39, 4)
	tree(49, 51, 0)
	tree(71, 51, 3)
	bush := func(x, y int) {
		if free(x, y) {
			o := w.put(m, OBush, x, y, 1, 1, withPlant(single(PaintBush(uint32(x*7+y), r.Chance(0.4)), 17, 25), plantBush))
			o.Name = "Hedge"
		}
	}
	for _, p := range [][2]int{{48, 41}, {48, 42}, {48, 49}, {48, 50}, {71, 41}, {71, 42}, {71, 48}, {71, 49}} {
		bush(p[0], p[1])
	}
	flowers := func(x, y int, col uint32) {
		if !free(x, y) {
			return
		}
		fl := w.put(m, OFlowers, x, y, 0, 0, withPlant(&Art{Frames: []*Img{PaintFlowers(col, uint32(x*5+y), 0), PaintFlowers(col, uint32(x*5+y), 1)}, OX: 12, OY: 16}, plantFlower))
		fl.AnimRate = 1 + r.Float()
		fl.Flat = true
	}
	_ = flowers
	// the corners are planted as tidy beds, one colour each
	m.ensureBloom()
	for y := 38; y <= 52; y++ {
		for x := 48; x <= 71; x++ {
			if free(x, y) {
				set := 1 + ((x/6)+(y/7))%5
				m.Bloom[y*m.W+x] = uint8(set)
			}
		}
	}
	// planters and tubs by doors, sacks and baskets at the market
	doorFront := map[[2]int]bool{}
	for _, b := range w.Buildings {
		if b.Map == m {
			for _, d := range b.Doors {
				for dy := 0; dy <= 2; dy++ {
					doorFront[[2]int{b.X + d, b.Y + b.H + dy}] = true
				}
			}
		}
	}
	pot := func(x, y int) {
		if m.Walkable(x, y) && w.objAtTile(m, x, y) == nil && !doorFront[[2]int{x, y}] && !doorFront[[2]int{x, y - 1}] && m.Walkable(x, y+1) {
			o := w.put(m, OPlant, x, y, 1, 1, nativeArt(5, 10, paintPlanter(uint32(x*3+y))))
			o.Name = "Planter"
		}
	}
	for _, b := range w.Buildings {
		if b.Map != m || b.Kind == BForge {
			continue
		}
		for _, d := range b.Doors {
			dx, dy := b.X+d, b.Y+b.H
			if math.Abs(float64(dx)-cx) < 14 && math.Abs(float64(dy)-cy) < 14 || b.Style.Flowers {
				pot(dx-1, dy)
				pot(dx+1, dy)
			}
		}
	}
	for _, p := range [][2]int{{53, 50}, {66, 50}, {54, 51}} {
		if m.Walkable(p[0], p[1]) && w.objAtTile(m, p[0], p[1]) == nil {
			w.put(m, OSack, p[0], p[1], 1, 1, single(PaintSack(), 10, 20)).Name = "Sack of grain"
		}
	}
}

// paintPlanter: a wooden tub of flowers, at the game's own scale: the
// staved tub with its band, the leaves, the flowers in its seed's colours.
func paintPlanter(seed uint32) *Img {
	m := e.NewImage(10, 11)
	wd := woodPlain
	faceBox(m, 1, 6, 8, 4, wd)
	m.HLine(1, 8, 6, wd[rLight])
	m.HLine(1, 8, 8, ironRamp[rShade]) // its band
	m.VLine(4, 7, 9, wd[rShade])
	leaf := hueRamp(0x3a8a3a)
	for i := 0; i < 6; i++ {
		x := 1 + int(e.Rnd01(int(seed), i, 7)*7)
		y := 2 + int(e.Rnd01(int(seed), i, 8)*3)
		m.FillRect(x, y, 2, 2, leaf[rBase])
		m.Set(x, y, leaf[rLight])
	}
	cols := []uint32{0xe05a7a, 0xf0d040, 0xf4f0f0, 0xa060e0}
	for i := 0; i < 4; i++ {
		x := 1 + int(e.Rnd01(int(seed), i, 9)*8)
		y := 1 + int(e.Rnd01(int(seed), i, 10)*4)
		c := hueRamp(cols[(int(seed)+i)%4])
		m.Set(x, y, c[rBase])
		m.Set(min(8, x+1), y, c[rLight])
	}
	outlineOpaque(m, wd[rOut])
	floorShadow(m, 1, 8, 10)
	return m
}
