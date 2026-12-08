package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// More of the halved props, at the one scale (FIXES §29): the wayside
// shrines of the four faiths, the finds on the ground for foraging, the
// snowmen, a branch down in a gale, a fish trap, dung, pond stakes, a
// leaf-covered mound, flattened grass, the hand-built camp pieces (a rain
// cover of leaves, a reed mat, a bark box, a bundle), and the tourney's
// pieces: the trampled ring and its stakes, the tilt barrier, the archery
// butt, the fishing derby's table, and the trophy hung up after a legend's
// end. Native 16-pixel art in flat bands of their own ramps, outlined in
// their own darkest colour.

// paintFaithHouseN: a wayside shrine: the threads' cord-wound pole, the
// fires' ring of stones round a flame, the quiet's standing stones, the
// ember's lamp on its pillar.
func paintFaithHouseN(faith string) *Img {
	m := e.NewImage(14, 18)
	st := hueRamp(0x8a8a90)
	wd := woodPlain
	out := st[rOut]
	switch faith {
	case "threads":
		m.FillRect(6, 2, 2, 16, wd[rBase])
		m.VLine(7, 2, 17, wd[rShade])
		for i, c := range []uint32{0xe05a3a, 0x7ac0f0, 0xc0e0a0, 0x9a7a5a, 0xf0e060, 0xfff0c0, 0x6a5a7a} {
			m.HLine(4, 9, 4+i, e.Hex(c)) // the seven cords
		}
		out = wd[rOut]
	case "fires":
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 6.283
			x, y := 6+int(4.5*math.Cos(a)), 13+int(2*math.Sin(a))
			m.FillRect(x, y, 2, 2, st[rBase])
			m.Set(x, y, st[rLight])
		}
		fire := hueRamp(0xf08a2a)
		m.FillRect(5, 9, 4, 4, fire[rBase])
		m.FillRect(6, 10, 2, 2, fire[rHi])
		m.Set(6, 8, fire[rLight])
	case "quiet":
		for i := 0; i < 5; i++ {
			x := 1 + i*2 + i/2
			top := 9 + (i%2)*2
			m.FillRect(x, top, 2, 18-top, st[rBase])
			m.Set(x, top, st[rLight])
		}
	case "ember":
		m.FillRect(5, 7, 4, 11, st[rBase])
		m.VLine(8, 7, 17, st[rShade])
		m.FillRect(4, 3, 6, 4, hueRamp(0x5a5a62)[rBase])
		m.FillRect(6, 4, 2, 2, hueRamp(0xffa040)[rLight])
	default:
		m.FillRect(5, 6, 4, 12, st[rBase])
	}
	outlineOpaque(m, out)
	return m
}

func faithHouseArt(faith string) *Art { return nativeArt(7, 17, paintFaithHouseN(faith)) }

// paintForageN: a find on the ground: an egg in its scrape, ramsons,
// flowers, a berry bush, mushrooms, hazelnuts, reeds, a fibre plant, flint,
// a good stone. False for anything else.
func paintForageN(id ItemID) (*Img, bool) {
	m := e.NewImage(14, 11)
	leaf := hueRamp(0x3a8a32)
	outc := leaf[rOut]
	switch id {
	case IEgg:
		straw := hueRamp(0xc8a85a)
		m.FillEllipse(2, 6, 9, 4, straw[rBase])
		m.FillEllipse(4, 3, 5, 6, e.Hex(0xd8b088))
		m.Set(5, 4, e.Hex(0xf4e0c4))
		outc = straw[rOut]
	case IRamsons:
		for i := 0; i < 5; i++ {
			x := 1 + i*3
			m.FillRect(x, 3+(i%2)*2, 2, 8-(i%2)*2, leaf[rBase])
			m.VLine(x+1, 4+(i%2)*2, 9, leaf[rLight])
		}
		for _, p := range [][2]int{{3, 1}, {8, 1}, {11, 2}} {
			m.Set(p[0], p[1], e.Hex(0xf8f8f0))
		}
	case IFlowers:
		for i, c := range []uint32{0xe86a9a, 0xf0d040, 0xa070e0, 0xf8f8f0} {
			x := 2 + i*3
			m.VLine(x, 4, 10, leaf[rBase])
			m.FillRect(x-1, 2, 2, 2, e.Hex(c))
			m.Set(x, 3, e.Hex(0xf8e070))
		}
	case IBerries:
		m.FillEllipse(0, 2, 14, 9, leaf[rShade])
		m.FillEllipse(2, 2, 9, 5, leaf[rBase])
		for _, p := range [][2]int{{3, 5}, {6, 4}, {9, 6}, {5, 7}, {8, 8}, {11, 4}} {
			m.Set(p[0], p[1], e.Hex(0x6a2a8a))
		}
		m.Set(6, 3, e.Hex(0xc080e0))
	case IMushroom:
		stem := e.Hex(0xf0e8d0)
		for i, p := range [][3]int{{1, 4, 4}, {6, 2, 5}, {10, 5, 3}} {
			cap := hueRamp(0x9a5a2a)
			if i == 1 {
				cap = hueRamp(0xb46c34)
			}
			m.VLine(p[0]+p[2]/2, p[1]+2, 10, stem)
			m.FillRect(p[0], p[1], p[2], 2, cap[rBase])
			m.Set(p[0]+1, p[1], cap[rLight])
		}
		outc = hueRamp(0x9a5a2a)[rOut]
	case IHazelnuts:
		m.FillEllipse(1, 6, 12, 4, leaf[rLight])
		for _, p := range [][2]int{{4, 5}, {7, 4}, {10, 6}} {
			nut := hueRamp(0xa8743a)
			m.FillRect(p[0], p[1], 2, 2, nut[rBase])
			m.Set(p[0], p[1], nut[rLight])
		}
	case IReed:
		reed := hueRamp(0x8a9a4a)
		for i := 0; i < 6; i++ {
			x := 1 + i*2
			h := 7 + (i*5)%3
			m.VLine(x, 10-h, 10, reed[rBase])
			m.Set(x, 10-h, hueRamp(0x6a4a2a)[rBase]) // the head
		}
		outc = reed[rOut]
	case IFibre:
		fb := hueRamp(0x7a9a5a)
		for i := 0; i < 5; i++ {
			x := 2 + i*2
			m.Line(7, 10, x, 2+(i%2), fb[rBase])
		}
		outc = fb[rOut]
	case IFlint, IStone:
		st := hueRamp(0x7a7a80)
		if id == IFlint {
			st = hueRamp(0x4a4a5a)
		}
		m.FillEllipse(3, 5, 8, 5, st[rBase])
		m.HLine(5, 8, 5, st[rLight])
		m.Set(6, 7, st[rDark])
		outc = st[rOut]
	default:
		return paintHandFindN(id) // (propsart4.go)
	}
	outlineOpaque(m, outc)
	return m, true
}

// paintSnowmanN: a snowman, three of a sort (v), stick arms and coal eyes.
func paintSnowmanN(v int) *Img {
	m := e.NewImage(11, 17)
	sn := hueRamp(0xeef2f8)
	m.FillEllipse(1, 9, 9, 8, sn[rBase])
	m.FillEllipse(2, 4, 7, 6, sn[rBase])
	m.FillEllipse(3, 0, 5, 5, sn[rLight])
	m.HLine(2, 8, 16, sn[rShade])
	coal := e.Hex(0x22222a)
	m.Set(4, 2, coal)
	m.Set(6, 2, coal)
	m.Set(5, 3, e.Hex(0xe8802a)) // a carrot nose
	stick := hueRamp(0x6a4a2a)[rBase]
	m.Line(1, 6, 0, 4, stick)
	m.Line(9, 6, 10, 4+v%2, stick)
	switch v % 3 {
	case 1:
		m.HLine(3, 7, 4, e.Hex(0xb83c3c)) // a scarf
	case 2:
		m.FillRect(3, 0, 5, 1, e.Hex(0x3a3a44)) // a hat
	}
	outlineOpaque(m, sn[rOut])
	return m
}

// paintBranchN: a branch brought down in a gale.
func paintBranchN(seed int) *Img {
	m := e.NewImage(17, 10)
	bk := hueRamp(0x6a4a2a)
	m.Line(0, 8, 16, 5, bk[rBase])
	m.Line(0, 9, 16, 6, bk[rShade])
	m.Line(6, 7, 9, 2, bk[rBase])
	m.Line(11, 6, 14, 2+seed%2, bk[rBase])
	lf := hueRamp(0x4a7a2a)
	for _, p := range [][2]int{{8, 1}, {10, 2}, {13, 1}, {15, 3}, {4, 6}} {
		m.FillRect(p[0], p[1], 2, 2, lf[rBase])
		m.Set(p[0], p[1], lf[rLight])
	}
	outlineOpaque(m, bk[rOut])
	return m
}

// paintFishTrapN: a wicker fish trap half in the water, a fish in it if full.
func paintFishTrapN(full bool) *Img {
	m := e.NewImage(10, 6)
	wk := hueRamp(0xb89058)
	m.FillEllipse(0, 1, 8, 5, wk[rBase])
	m.FillRect(7, 2, 3, 3, wk[rDark]) // the funnel mouth
	for x := 1; x < 7; x += 2 {
		m.VLine(x, 1, 4, wk[rShade])
	}
	if full {
		m.HLine(2, 4, 2, e.Hex(0x9ab0c0))
	}
	water := e.Hex(0x3a78b4)
	for y := 4; y < 6; y++ {
		for x := 0; x < 10; x++ {
			if m.At(x, y)>>24 != 0 {
				m.Set(x, y, e.Mix(m.At(x, y), water, 0.55))
			}
		}
	}
	outlineOpaque(m, wk[rOut])
	return m
}

// paintMuckN: a heap of dung, bigger as it builds.
func paintMuckN(size int) *Img {
	m := e.NewImage(10, 6)
	mk := hueRamp(0x5a4428)
	w := 4 + min(size, 3)*2
	m.FillEllipse((10-w)/2, 6-min(6, 3+size), w, min(6, 3+size), mk[rBase])
	m.Set(4, 6-min(6, 3+size), mk[rLight])
	outlineOpaque(m, mk[rOut])
	return m
}

// paintPondStakesN: the stakes marking out a pond being dug, more for each
// spit taken out.
func paintPondStakesN(spits int) *Img {
	m := e.NewImage(4, 10)
	wd := woodPlain
	m.FillRect(1, 2, 2, 8, wd[rBase])
	m.FillRect(0, 1, 4, 2, e.Hex(0xd8c890)) // a twist of string
	if spits > 0 {
		m.Set(3, 9, hueRamp(0x6a5a3a)[rBase])
	}
	outlineOpaque(m, wd[rOut])
	return m
}

// paintPondPostN: a post by a finished pond.
func paintPondPostN() *Img {
	m := e.NewImage(4, 10)
	wd := woodPlain
	m.FillRect(1, 0, 2, 10, wd[rBase])
	m.Set(1, 0, wd[rLight])
	outlineOpaque(m, wd[rOut])
	return m
}

// paintLeafMoundN: a long low mound with leaves drifted over it.
func paintLeafMoundN() *Img {
	m := e.NewImage(16, 7)
	lf := hueRamp(0x8a6a32)
	m.FillEllipse(0, 1, 16, 6, lf[rBase])
	for _, p := range [][3]int{{3, 2, 0xa87a32}, {7, 3, 0x7a5a22}, {11, 2, 0xb08a3a}, {5, 4, 0x6a5a2a}} {
		m.FillRect(p[0], p[1], 2, 1, e.Hex(uint32(p[2])))
	}
	outlineOpaque(m, lf[rOut])
	return m
}

// paintFlattenedN: grass pressed flat where someone lay.
func paintFlattenedN() *Img {
	m := e.NewImage(14, 7)
	gr := hueRamp(0x6a8a3a)
	m.FillEllipse(0, 1, 14, 5, gr[rShade])
	for x := 2; x < 12; x += 3 {
		m.HLine(x, x+1, 3, gr[rLight]) // the blades laid over
	}
	return m // (no outline: it's the ground itself)
}

// paintRainCoverN: a rain cover of leafy boughs on two poles.
func paintRainCoverN() *Img {
	m := e.NewImage(24, 18)
	pole := woodPlain
	m.FillRect(2, 5, 1, 13, pole[rBase])
	m.FillRect(21, 5, 1, 13, pole[rBase])
	lf := hueRamp(0x4a8a3a)
	for x := 1; x < 23; x++ {
		y := 4 + int(math.Round(math.Sin(float64(x)/2.5)))
		m.VLine(x, y, y+2, lf[rBase])
		if x%2 == 0 {
			m.Set(x, y, lf[rLight])
		}
	}
	outlineOpaque(m, lf[rOut])
	return m
}

// paintReedMatN: a woven reed mat on the ground.
func paintReedMatN() *Img {
	m := e.NewImage(16, 7)
	rd := hueRamp(0xc8b878)
	m.FillRect(0, 1, 16, 5, rd[rBase])
	for x := 1; x < 16; x += 2 {
		m.VLine(x, 2, 4, rd[rShade])
	}
	m.HLine(0, 15, 1, rd[rLight])
	outlineOpaque(m, rd[rOut])
	return m
}

// paintBarkBoxN: a box folded from bark and laced.
func paintBarkBoxN() *Img {
	m := e.NewImage(9, 7)
	bk := hueRamp(0x8a6a4a)
	m.FillRect(0, 1, 9, 6, bk[rBase])
	m.HLine(0, 8, 1, bk[rLight])
	m.VLine(4, 2, 6, bk[rDark]) // the lacing
	outlineOpaque(m, bk[rOut])
	return m
}

// paintBundleN: a tied bundle of sticks and gear.
func paintBundleN() *Img {
	m := e.NewImage(8, 7)
	st := hueRamp(0x9a7a4a)
	m.FillRect(0, 2, 8, 4, st[rBase])
	m.HLine(0, 7, 2, st[rLight])
	m.VLine(3, 1, 6, e.Hex(0xd8c890)) // the cord
	outlineOpaque(m, st[rOut])
	return m
}

// paintRingN: the trampled ring of a bout, as a patch of beaten earth.
func paintRingN() *Img {
	m := e.NewImage(56, 33)
	m.FillEllipse(0, 0, 56, 33, e.Hex(0xc8a868))
	m.FillEllipse(3, 2, 50, 29, e.Hex(0xd8bc80))
	for i := 0; i < 45; i++ {
		x, y := (i*37)%52+2, (i*53)%29+2
		m.Set(x, y, e.Hex(0xb89858))
	}
	return m // (ground: no outline)
}

// paintRingStakeN: one of the ring's stakes with its red rag.
func paintRingStakeN() *Img {
	m := e.NewImage(3, 11)
	wd := woodPlain
	m.VLine(1, 1, 10, wd[rBase])
	m.HLine(0, 2, 1, e.Hex(0xb83c3c))
	outlineOpaque(m, wd[rOut])
	return m
}

// paintTiltBarrierN: a length of the tilt barrier, painted in stripes.
func paintTiltBarrierN(stripe bool) *Img {
	m := e.NewImage(16, 11)
	wd := woodPlain
	m.VLine(1, 3, 10, wd[rShade])
	m.VLine(14, 3, 10, wd[rShade])
	a, b := hueRamp(0xd8c8a0), hueRamp(0xb83c3c)
	if stripe {
		a, b = b, a
	}
	for x := 0; x < 16; x++ {
		c := a
		if (x/4)%2 == 1 {
			c = b
		}
		m.VLine(x, 2, 4, c[rBase])
		m.Set(x, 2, c[rLight])
	}
	outlineOpaque(m, wd[rOut])
	return m
}

// paintArcheryButtN: a straw butt on its trestle with a painted target.
func paintArcheryButtN() *Img {
	m := e.NewImage(15, 18)
	wd := woodPlain
	m.Line(3, 17, 5, 10, wd[rBase])
	m.Line(11, 17, 9, 10, wd[rBase])
	straw := hueRamp(0xd8b060)
	m.FillEllipse(1, 1, 13, 12, straw[rBase])
	m.FillEllipse(3, 3, 9, 8, e.Hex(0xf0ece0))
	m.FillEllipse(5, 5, 5, 4, e.Hex(0x3a6ab8))
	m.FillRect(7, 6, 1, 2, e.Hex(0xd83a2a)) // the gold's red heart
	outlineOpaque(m, straw[rOut])
	return m
}

// paintDerbyTableN: the derby's table: its blue-hemmed cloth, a slate of
// names, the steelyard with a fish hung on it, a creel below.
func paintDerbyTableN() *Img {
	m := e.NewImage(30, 28)
	wd := hueRamp(0x8a5a32)
	m.FillRect(4, 18, 2, 9, wd[rDark])
	m.FillRect(23, 18, 2, 9, wd[rDark])
	m.FillRect(2, 15, 25, 4, wd[rBase])
	m.HLine(2, 26, 15, wd[rLight])
	cloth := hueRamp(0x3c6eb8)
	m.FillRect(2, 18, 25, 3, cloth[rBase])
	m.HLine(2, 26, 20, cloth[rShade])
	m.FillRect(4, 9, 9, 6, e.Hex(0x3a3e44)) // the slate
	for y := 10; y < 14; y += 2 {
		m.HLine(5, 9+(y%3), y, e.Hex(0xd8d8d0))
	}
	m.FillRect(20, 1, 2, 14, wd[rDark]) // the steelyard post and beam
	m.HLine(15, 27, 2, e.Hex(0x9aa0a8))
	m.Set(26, 4, e.Hex(0x6a7078))
	m.VLine(16, 3, 5, e.Hex(0x6a7078))
	fish := hueRamp(0x9ab0b8)
	m.FillEllipse(15, 6, 4, 7, fish[rBase])
	m.Set(15, 12, fish[rDark])
	m.Set(17, 12, fish[rDark])
	creel := hueRamp(0xb08040)
	m.FillEllipse(7, 23, 7, 5, creel[rBase])
	m.HLine(8, 12, 24, creel[rDark])
	outlineOpaque(m, wd[rOut])
	return m
}

// paintTrophyN: the Old King of the Wend, landed at last, mounted on its
// board above the inn's hearth.
func paintTrophyN() *Img {
	m := e.NewImage(17, 7)
	bd := hueRamp(0x7a5232)
	m.FillRect(0, 1, 17, 5, bd[rBase])
	m.HLine(0, 16, 1, bd[rLight])
	fish := hueRamp(0x4a6a3a)
	m.FillEllipse(1, 2, 13, 4, fish[rBase])
	m.HLine(3, 12, 4, hueRamp(0xc8d0a0)[rBase]) // its pale belly
	m.FillRect(13, 2, 3, 3, fish[rDark])        // the tail
	m.Set(3, 2, e.Hex(0x101010))                // its eye
	outlineOpaque(m, bd[rOut])
	return m
}
