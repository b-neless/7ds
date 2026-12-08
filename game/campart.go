package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// A camp's things at the game's own scale (FIXES §29; SDV §31): the tent,
// the cairn, the bedroll, the cart and the campfire, drawn in the one
// projection with outlines in their own darkest colour (they were halved
// paintings). The roads', the camps' and the founding's places are made of
// these.

func tentArt() *Art    { return nativeArt(15, 23, paintTentN()) }
func cairnArt() *Art   { return nativeArt(5, 10, paintCairnN()) }
func bedrollArt() *Art { return nativeArt(7, 5, paintBedrollN()) }
func cartArt() *Art    { return nativeArt(17, 22, paintCartN()) }

// campfireArt: a campfire's four frames of flame over its ring of stones.
func campfireArt() *Art {
	a := &Art{Native: true, OX: 8, OY: 13}
	for f := 0; f < 4; f++ {
		a.Frames = append(a.Frames, paintCampfireN(f))
	}
	return a
}

// paintTentN: a ridge tent of canvas: the lit side and the shaded, the
// open flap showing the dark inside, the pole and the guy lines.
func paintTentN() *Img {
	m := e.NewImage(30, 25)
	cv := hueRamp(0xb8a070)
	for y := 0; y < 20; y++ {
		half := y * 13 / 20
		m.HLine(15-half, 15+half, 3+y, cv[rBase])
		m.HLine(15-half, 15-half+1, 3+y, cv[rLight])
		m.HLine(15, 15+half, 3+y, cv[rShade])
		if y%5 == 4 {
			m.HLine(15-half+2, 15+half-1, 3+y, cv[rShade]) // the seams
		}
	}
	for y := 9; y < 23; y++ {
		half := (y - 9) * 4 / 14
		m.HLine(15-half, 15+half, y, e.Hex(0x2a2418)) // the flap, open
	}
	m.VLine(15, 1, 22, woodDark[rBase]) // the pole
	m.Set(15, 0, woodDark[rLight])
	m.Line(1, 23, 4, 21, cv[rDark]) // pegs and lines
	m.Line(28, 23, 25, 21, cv[rDark])
	m.HLine(2, 28, 23, cv[rDark])
	outlineOpaque(m, cv[rOut])
	floorShadow(m, 2, 27, 23)
	return m
}

// paintCairnN: a cairn of stones, the smaller laid on the larger.
func paintCairnN() *Img {
	m := e.NewImage(10, 12)
	st := stoneRamp
	for i, p := range [][3]int{{1, 6, 8}, {2, 3, 6}, {3, 0, 4}} {
		m.FillEllipse(p[0], p[1], p[2], 5-i, st[rBase])
		m.HLine(p[0]+1, p[0]+p[2]/2, p[1]+1, st[rLight])
		m.Set(p[0]+p[2]-2, p[1]+3-i, st[rShade])
	}
	outlineOpaque(m, st[rOut])
	floorShadow(m, 1, 8, 10)
	return m
}

// paintBedrollN: a bedroll on straw: the blanket, its pleats, the rolled
// end for a pillow.
func paintBedrollN() *Img {
	m := e.NewImage(15, 8)
	straw := hueRamp(0xc8a868)
	m.FillEllipse(0, 1, 15, 6, straw[rBase])
	bl := hueRamp(0x7a4a3a)
	faceBox(m, 3, 2, 11, 4, bl)
	m.HLine(3, 13, 2, bl[rLight])
	for x := 5; x < 13; x += 3 {
		m.VLine(x, 3, 5, bl[rShade])
	}
	m.FillEllipse(0, 2, 4, 4, hueRamp(0xe8dcc0)[rBase])
	outlineOpaque(m, straw[rOut])
	return m
}

// paintCartN: a two-wheeled cart with its load: its bed of boards, the
// shafts, the spoked wheels, sacks, a crate and a bundle of straw.
func paintCartN() *Img {
	m := e.NewImage(34, 24)
	wd := hueRamp(0xa0703e)
	faceBox(m, 2, 5, 26, 10, wd)
	topBox(m, 2, 4, 26, 2, wd)
	for x := 6; x < 28; x += 5 {
		m.VLine(x, 6, 14, wd[rShade])
	}
	m.Line(28, 12, 33, 15, wd[rDark]) // the shafts
	m.Line(28, 13, 33, 16, wd[rShade])
	for _, cx := range []int{8, 22} {
		m.FillCircle(cx, 17, 5, woodDark[rDark])
		m.FillCircle(cx, 17, 3, woodDark[rBase])
		for k := 0; k < 4; k++ {
			a := float64(k) * math.Pi / 4
			m.Line(cx, 17, cx+int(math.Round(math.Cos(a)*4)), 17+int(math.Round(math.Sin(a)*4)), woodDark[rLight])
		}
		m.Set(cx, 17, ironRamp[rBase])
	}
	// the load
	sack := hueRamp(0xd8c08a)
	faceBox(m, 4, 0, 7, 5, sack)
	faceBox(m, 12, 0, 6, 5, woodPlain)
	m.FillEllipse(19, 0, 8, 5, hueRamp(0xe0bc5a)[rBase])
	outlineOpaque(m, wd[rOut])
	floorShadow(m, 3, 27, 22)
	return m
}

// paintCampfireN: a campfire: the ring of stones, the crossed logs, and
// the flames (frame -1: none).
func paintCampfireN(frame int) *Img {
	m := e.NewImage(16, 15)
	st := stoneRamp
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * math.Pi * 2
		x, y := 8+int(math.Round(math.Cos(a)*5)), 11+int(math.Round(math.Sin(a)*2.5))
		m.FillRect(x-1, y-1, 2, 2, st[rBase])
		m.Set(x-1, y-1, st[rLight])
	}
	m.Line(4, 12, 12, 10, woodDark[rBase])
	m.Line(4, 10, 12, 12, woodPlain[rBase])
	if frame >= 0 {
		for i := 0; i < 3; i++ {
			h := 5 + (frame*3+i*5)%4
			x := 6 + i*2
			for y := 0; y < h; y++ {
				c := e.Hex(0xff8a20)
				if y < h/2 {
					c = e.Hex(0xffd040)
				}
				w := max(0, (h-y)/3)
				m.FillRect(x-w/2, 10-y, w+1, 1, c)
			}
		}
	}
	outlineOpaque(m, st[rOut])
	return m
}

func scarecrowArt() *Art { return nativeArt(7, 22, paintScarecrowN()) }
func hayArt() *Art       { return nativeArt(8, 11, paintHayN()) }
func digArt() *Art       { return nativeArt(5, 5, paintDigSiteN()) }

// paintScarecrowN: a scarecrow on its cross-pole: a sacking head under a
// hat, an old blue coat with a red patch, straw at its cuffs and hem.
func paintScarecrowN() *Img {
	m := e.NewImage(14, 24)
	wd := woodDark
	faceBox(m, 6, 7, 2, 16, wd)
	faceBox(m, 1, 8, 12, 1, wd)
	coat := hueRamp(0x4a5a7a)
	faceBox(m, 4, 7, 6, 7, coat)
	m.HLine(4, 9, 7, coat[rLight])
	m.Set(5, 10, e.Hex(0xb84a3a)) // a patch
	straw := hueRamp(0xd8c088)
	for _, x := range []int{1, 12} {
		m.VLine(x, 9, 10, straw[rBase]) // straw hands
	}
	m.FillRect(5, 14, 1, 2, straw[rBase])
	m.FillRect(8, 14, 1, 2, straw[rBase])
	sack := hueRamp(0xe0d0a0)
	m.FillEllipse(4, 2, 6, 6, sack[rBase])
	m.Set(5, 4, wd[rOut]) // its stitched eyes and mouth
	m.Set(8, 4, wd[rOut])
	m.HLine(5, 8, 6, sack[rShade])
	hat := woodDark
	m.HLine(3, 10, 2, hat[rBase]) // the brim
	faceBox(m, 5, 0, 4, 2, hat)
	outlineOpaque(m, wd[rOut])
	floorShadow(m, 5, 8, 23)
	return m
}

// paintHayN: a hay bale with its corners worn round: the top lit, the face
// in shade, straw lying along it, twine round it, a stray straw or two.
func paintHayN() *Img {
	m := e.NewImage(16, 13)
	hy := hueRamp(0xe0bc5a)
	faceBox(m, 0, 3, 16, 8, hy)
	topBox(m, 1, 0, 14, 3, hy)
	m.HLine(0, 15, 2, hy[rLight])
	r := e.NewRand(31)
	for i := 0; i < 16; i++ {
		x, y := 1+r.Intn(13), 4+r.Intn(6)
		m.HLine(x, min(14, x+1+r.Intn(2)), y, hy[rShade])
	}
	for _, x := range []int{4, 11} {
		m.VLine(x, 0, 10, hueRamp(0x8a6a3a)[rBase])
	}
	m.Set(0, 5, hy[rShade])
	m.Set(15, 7, hy[rShade])
	outlineOpaque(m, hy[rOut])
	floorShadow(m, 0, 15, 11)
	return m
}

// paintDigSiteN: a patch of turned earth, the hole darker in it.
func paintDigSiteN() *Img {
	m := e.NewImage(10, 7)
	earth := hueRamp(0x5a4030)
	m.FillEllipse(0, 1, 10, 5, earth[rBase])
	m.FillEllipse(2, 2, 5, 3, earth[rDark])
	m.Set(1, 2, earth[rLight])
	m.Set(8, 4, earth[rLight])
	return m
}
