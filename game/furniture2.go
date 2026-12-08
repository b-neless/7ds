package game

import (
	e "github.com/b-neless/7ds/engine"
)

// More furniture at the game's own scale (FIXES §20-30, SDV §40): benches
// and the chapel's pews, its altar, the smith's anvil and the weaver's
// loom, drawn pixel for pixel rather than painted large and halved (which
// smeared them and gave them outlines of different weights).

// paintBenchN: a bench two tiles long. With a back, facing us: the back's
// rails stand behind the seat; facing away (a chapel's pews, seen from the
// door): the back is nearest us and hides most of the seat. Without a back:
// a plank seat on four legs.
func paintBenchN(back, facingUs bool, wd ramp6) *Img { return paintBenchW(back, facingUs, wd, 32) }

// paintBenchW: a bench (or a one-tile settle) of a width in art pixels.
func paintBenchW(back, facingUs bool, wd ramp6, W int) *Img {
	m := e.NewImage(W, 24)
	switch {
	case back && !facingUs:
		// the seat just showing behind the back's top rail
		topBox(m, 1, 6, W-2, 3, wd)
		// the back: two broad boards between end posts
		faceBox(m, 1, 3, W-2, 4, wd)
		faceBox(m, 1, 8, W-2, 5, wd)
		m.HLine(2, W-3, 7, wd[rDark])
		grain(m, 3, W-3, 4, wd, 11)
		grain(m, 3, W-3, 10, wd, 23)
		for _, x := range []int{0, W - 2} {
			m.FillRect(x, 1, 2, 19, wd[rBase])
			m.VLine(x, 1, 19, wd[rLight])
			m.Set(x, 1, wd[rHi])
		}
		// its legs and the stretcher between them
		m.FillRect(4, 13, 2, 7, wd[rShade])
		m.FillRect(W-6, 13, 2, 7, wd[rShade])
		m.HLine(4, W-5, 16, wd[rDark])
	case back:
		// the back's rails behind the seat
		for _, x := range []int{1, W - 3} {
			m.FillRect(x, 0, 2, 12, wd[rBase])
			m.VLine(x, 0, 11, wd[rLight])
		}
		for _, y := range []int{1, 5} {
			m.HLine(3, W-4, y, wd[rBase])
			m.HLine(3, W-4, y+1, wd[rShade])
		}
		m.HLine(1, W-2, 0, wd[rHi])
		topBox(m, 1, 10, W-2, 4, wd)
		grain(m, 3, W-3, 12, wd, 7)
		faceBox(m, 1, 14, W-2, 2, wd)
		for _, x := range []int{2, W - 4} {
			m.FillRect(x, 16, 2, 5, wd[rBase])
		}
		m.FillRect(5, 16, 1, 3, wd[rDark])
		m.FillRect(W-6, 16, 1, 3, wd[rDark])
	default:
		topBox(m, 1, 10, W-2, 4, wd)
		grain(m, 3, W-3, 12, wd, 5)
		faceBox(m, 1, 14, W-2, 2, wd)
		for _, x := range []int{2, W - 4} {
			m.FillRect(x, 16, 2, 5, wd[rBase])
		}
	}
	outlineRect(m, 0, 0, W, 24, wd[rOut])
	floorShadow(m, 1, W-2, 21)
	return m
}

// paintAltarN: the chapel's altar: a stone table under a white cloth with a
// coloured runner falling down its front, two candles and an open book on
// it, the Dawn's sun worked on the runner.
func paintAltarN(lit bool) *Img {
	m := e.NewImage(32, 30)
	st := stoneRamp
	// the stone block and its plinth
	faceBox(m, 2, 12, 28, 14, st)
	m.FillRect(1, 25, 30, 3, st[rShade])
	m.HLine(1, 30, 25, st[rLight])
	// the cloth over the top and down the sides
	cloth := hueRamp(0xe8e0cc)
	topBox(m, 1, 9, 30, 4, cloth)
	m.FillRect(1, 13, 3, 6, cloth[rBase])
	m.FillRect(28, 13, 3, 6, cloth[rShade])
	// the runner down the front, gold-edged, with the sun on it
	run := hueRamp(0xa8342e)
	m.FillRect(12, 9, 8, 15, run[rBase])
	m.VLine(12, 9, 23, brassRamp[rLight])
	m.VLine(19, 9, 23, brassRamp[rShade])
	m.HLine(12, 19, 23, brassRamp[rBase])
	sun := brassRamp[rHi]
	m.FillRect(15, 15, 2, 2, sun)
	for _, d := range [][2]int{{0, -2}, {0, 3}, {-2, 0}, {3, 0}} {
		m.Set(15+d[0], 15+d[1], brassRamp[rLight])
		m.Set(16+d[0], 16+d[1]-1, brassRamp[rLight])
	}
	// the open book in the middle
	m.FillRect(13, 7, 3, 3, e.Hex(0xf4ecd8))
	m.FillRect(16, 7, 3, 3, e.Hex(0xe8dcc0))
	m.VLine(16, 7, 9, e.Hex(0x8a6a4a))
	// the two candles in brass sticks
	for _, x := range []int{5, 25} {
		m.FillRect(x-1, 8, 3, 2, brassRamp[rBase])
		m.FillRect(x, 3, 2, 5, e.Hex(0xf2ead2))
		m.VLine(x+1, 3, 7, e.Hex(0xd8ccae))
		if lit {
			m.Set(x, 1, e.Hex(0xfff0a0))
			m.Set(x, 2, e.Hex(0xffb040))
			m.Set(x+1, 2, e.Hex(0xffd060))
		}
	}
	outlineRect(m, 0, 0, 32, 30, st[rOut])
	floorShadow(m, 1, 30, 28)
	return m
}

// paintAnvilN: the smith's anvil on its stump: the horn to the left, the
// flat face, the heel, the waist, the feet, on a ringed oak block.
func paintAnvilN() *Img {
	m := e.NewImage(20, 18)
	ir := ironRamp
	// the stump
	stump := woodDark
	faceBox(m, 5, 10, 10, 6, stump)
	m.HLine(5, 14, 10, stump[rLight])
	m.HLine(6, 13, 13, stump[rShade])
	// the anvil: face and horn
	m.FillRect(4, 3, 13, 2, ir[rLight])
	m.HLine(4, 16, 3, ir[rHi])
	m.FillRect(1, 4, 3, 1, ir[rBase]) // the horn, tapering
	m.Set(0, 4, ir[rShade])
	m.FillRect(4, 5, 13, 2, ir[rBase])
	m.HLine(4, 16, 6, ir[rShade])
	m.FillRect(7, 7, 6, 2, ir[rShade]) // the waist
	m.FillRect(5, 9, 10, 2, ir[rBase]) // the feet
	m.HLine(5, 14, 10, ir[rShade])
	m.Set(15, 4, ir[rDark]) // the hardy hole
	outlineRect(m, 0, 0, 20, 18, ir[rOut])
	floorShadow(m, 4, 15, 16)
	return m
}

// paintLoomN: a standing loom: two uprights and the cross-beam, the warp
// threads down from the beam, the woven cloth on the breast beam, the
// treadles at its foot.
func paintLoomN(cloth ramp6) *Img {
	m := e.NewImage(18, 30)
	wd := woodPlain
	for _, x := range []int{1, 15} {
		m.FillRect(x, 0, 2, 27, wd[rBase])
		m.VLine(x, 0, 26, wd[rLight])
	}
	faceBox(m, 1, 1, 16, 2, wd)  // the top beam
	faceBox(m, 1, 17, 16, 2, wd) // the breast beam
	// the warp, pale threads down from the top
	for x := 4; x <= 13; x += 2 {
		m.VLine(x, 3, 12, e.Hex(0xe6dcc4))
	}
	m.HLine(3, 14, 9, wd[rShade]) // the heddle bar across them
	// the cloth woven so far
	m.FillRect(3, 13, 12, 4, cloth[rBase])
	m.HLine(3, 14, 13, cloth[rLight])
	m.HLine(3, 14, 16, cloth[rShade])
	for x := 4; x < 14; x += 3 {
		m.Set(x, 15, cloth[rDark])
	}
	// the treadles
	m.FillRect(5, 23, 8, 1, wd[rShade])
	m.FillRect(5, 25, 8, 1, wd[rDark])
	outlineRect(m, 0, 0, 18, 30, wd[rOut])
	floorShadow(m, 1, 16, 27)
	return m
}

// benchFacing: whether a bench's sitters face us (its spots tell).
func benchFacing(o *Object) bool {
	return len(o.Spots) == 0 || o.Spots[0].Dir != DirUp
}

// paintFurnaceN: the smith's forge: a brick hearth with the coals glowing
// in its mouth, a stone hood narrowing to the chimney, the bellows on its
// left, a tray of coal at its foot. Three frames of the fire.
func paintFurnaceN(lit bool, frame int) *Img {
	m := e.NewImage(32, 38)
	br := brickRamp
	st := stoneRamp
	// the chimney and the hood
	faceBox(m, 12, 0, 9, 10, st)
	m.HLine(12, 20, 0, st[rHi])
	for y := 10; y < 16; y++ {
		in := (16 - y) / 2
		m.HLine(6+in, 26-in, y, st[rBase])
		m.Set(6+in, y, st[rLight])
		m.Set(26-in, y, st[rShade])
	}
	// the brick body
	faceBox(m, 5, 16, 22, 18, br)
	for y := 18; y < 33; y += 3 {
		m.HLine(6, 25, y, br[rShade])
		off := (y / 3 % 2) * 3
		for x := 7 + off; x < 26; x += 6 {
			m.Set(x, y+1, br[rShade])
		}
	}
	// the mouth, arched, and the fire in it
	m.FillRect(10, 22, 12, 8, e.Hex(0x1a0e0c))
	m.HLine(11, 20, 21, e.Hex(0x1a0e0c))
	if lit {
		glow := []uint32{0xffd860, 0xff9a30, 0xd8481c}
		for x := 11; x < 21; x++ {
			h := 2 + int(hash01(flameKey(x, frame))*4)
			for y := 29 - h; y < 30; y++ {
				c := glow[min(2, (29-y)*3/max(1, h))]
				m.Set(x, y, e.Hex(c))
			}
		}
		m.HLine(10, 21, 30, e.Hex(0xffb040))
	}
	m.HLine(9, 22, 30, st[rLight]) // the hearth's lip
	// the bellows to the left
	bel := hueRamp(0x6e4a2c)
	m.FillRect(0, 24, 6, 5, bel[rBase])
	m.HLine(0, 5, 24, bel[rLight])
	m.HLine(0, 5, 28, bel[rDark])
	m.FillRect(5, 26, 2, 1, ironRamp[rBase])
	// coal at its foot
	for x := 22; x < 30; x++ {
		m.Set(x, 34+(x%2), e.Hex(0x2a2a30))
		m.Set(x, 35, e.Hex(0x3a3a44))
	}
	outlineRect(m, 0, 0, 32, 38, br[rOut])
	floorShadow(m, 4, 28, 35)
	return m
}

func flameKey(x, f int) string { return string(rune('a'+x)) + string(rune('A'+f)) }

// paintStallN: a market stall two tiles wide at the game's own scale: two
// posts, a striped awning with a scalloped edge (stirring in the wind on
// the second frame), a plank counter, and its goods on top by kind (fruit,
// greens, pots and wares, fish on ice, bread and grain; -1 bare).
func paintStallN(awn uint32, goods, frame int) *Img {
	m := e.NewImage(32, 34)
	wd := woodPlain
	for _, x := range []int{2, 28} {
		m.FillRect(x, 8, 2, 24, wd[rBase])
		m.VLine(x, 8, 31, wd[rLight])
	}
	// the counter
	topBox(m, 1, 19, 30, 3, wd)
	faceBox(m, 1, 22, 30, 9, wd)
	for x := 6; x < 30; x += 6 {
		m.VLine(x, 23, 29, wd[rShade])
	}
	// the goods along the top
	if goods >= 0 {
		cols := map[int][]uint32{0: {0xd8342a, 0xe8a030, 0x7ac040}, 1: {0x6aa84a, 0x8ad06a, 0xc06ad0}, 2: {0x9aa8b8, 0xc8d0dc, 0x8a6a4a},
			4: {0x8ab4d0, 0xb8d4e8, 0x6a94b8}}[goods]
		if cols == nil {
			cols = []uint32{0xc8883a, 0xe0b060, 0xf0dcb0}
		}
		for i := 0; i < 8; i++ {
			c := hueRamp(cols[i%3])
			x := 3 + i*3 + i/3
			m.FillRect(x, 17, 3, 2, c[rBase])
			m.Set(x, 17, c[rHi])
			m.Set(x+2, 18, c[rShade])
		}
	}
	// the striped awning, wider at its foot, with its scalloped edge
	ar := hueRamp(awn)
	cream := hueRamp(0xf4ecd8)
	for y := 0; y < 9; y++ {
		in := (9 - y) / 3
		for x := in; x < 32-in; x++ {
			r := ar
			if ((x+frame)/4)%2 == 1 {
				r = cream
			}
			c := r[rBase]
			if y < 2 {
				c = r[rLight]
			} else if y == 8 {
				c = r[rShade]
			}
			m.Set(x, y, c)
		}
	}
	for x := 0; x < 32; x += 4 {
		r := ar
		if (x/4)%2 == 1 {
			r = cream
		}
		m.FillRect(x, 9, 4, 1+frame%2, r[rShade])
		m.Set(x+1, 10+frame%2, r[rShade])
		m.Set(x+2, 10+frame%2, r[rShade])
	}
	outlineRect(m, 0, 0, 32, 34, wd[rOut])
	floorShadow(m, 1, 30, 31)
	return m
}

// stallArt: a stall's two frames, drawn natively.
func stallArt(awn uint32, goods int) *Art {
	return nativeArt(16, 31, paintStallN(awn, goods, 0), paintStallN(awn, goods, 1))
}

// paintHutchN: a rabbit hutch: a wooden box on short legs, wire mesh over
// the left of its front (the dark of the inside through it, the straw on its
// floor), a solid door on the right with its hinges and catch, a pent roof
// of boards overhanging the front.
func paintHutchN() *Img {
	m := e.NewImage(16, 19)
	wd := woodPlain
	// legs
	m.FillRect(2, 14, 2, 3, wd[rShade])
	m.FillRect(12, 14, 2, 3, wd[rDark])
	// the box
	faceBox(m, 1, 5, 14, 10, wd)
	// the mesh: the inside, straw, then the wire over it
	m.FillRect(2, 6, 8, 7, e.Hex(0x2a1e18))
	m.HLine(2, 9, 12, e.Hex(0xc8a860))
	m.Set(4, 11, e.Hex(0xd8b870))
	m.Set(7, 11, e.Hex(0xb89850))
	for x := 2; x <= 9; x += 2 {
		m.VLine(x, 6, 12, ironRamp[rLight])
	}
	for y := 6; y <= 12; y += 2 {
		m.HLine(2, 9, y, ironRamp[rBase])
	}
	// the door: boards, hinges and a catch
	m.FillRect(10, 6, 4, 7, wd[rBase])
	m.VLine(10, 6, 12, wd[rDark])
	m.VLine(12, 6, 12, wd[rShade])
	m.Set(11, 7, ironRamp[rDark])
	m.Set(11, 11, ironRamp[rDark])
	m.Set(13, 9, brassRamp[rLight])
	// the roof: boards sloping to the front, overhanging
	dk := woodDark
	topBox(m, 0, 2, 16, 3, dk)
	m.HLine(0, 15, 4, dk[rShade])
	for x := 3; x < 16; x += 4 {
		m.VLine(x, 2, 4, dk[rBase])
	}
	outlineRect(m, 0, 2, 16, 15, wd[rOut])
	floorShadow(m, 1, 14, 17)
	return m
}

// paintMewsN: a falconer's mews: a small plank shed under a shingled
// pitched roof, its front slatted for air (the dark inside between the
// slats, the perch bar across), a door to the right with an iron ring.
func paintMewsN() *Img {
	m := e.NewImage(24, 34)
	wd := hueRamp(0x8a6a44)
	// the walls
	faceBox(m, 2, 13, 20, 19, wd)
	for x := 5; x < 21; x += 4 {
		m.VLine(x, 14, 30, wd[rShade]) // plank joints
	}
	// the slatted front: dark inside, the slats over it, the perch
	m.FillRect(4, 16, 11, 11, e.Hex(0x221810))
	m.HLine(5, 13, 22, woodDark[rLight]) // the perch
	m.VLine(6, 23, 26, woodDark[rShade])
	m.VLine(12, 23, 26, woodDark[rShade])
	for x := 4; x <= 14; x += 2 {
		m.VLine(x, 16, 26, wd[rLight])
	}
	// the door
	m.FillRect(16, 17, 5, 14, wd[rBase])
	m.VLine(16, 17, 30, wd[rDark])
	m.HLine(16, 20, 17, wd[rLight])
	m.Set(19, 24, ironRamp[rLight])
	m.Set(19, 25, ironRamp[rDark])
	// the roof: shingles in rows, rising to the ridge
	sh := hueRamp(0x6a5a4a)
	for i := 0; i < 12; i++ {
		x0, x1 := 12-i-1, 12+i
		c := sh[rBase]
		if i%3 == 0 {
			c = sh[rShade]
		}
		m.HLine(max(0, x0), min(23, x1), 2+i, c)
		m.Set(max(0, x0), 2+i, sh[rLight])
	}
	m.HLine(10, 13, 1, sh[rHi])
	m.HLine(0, 23, 13, sh[rDark])
	floorShadow(m, 2, 21, 32)
	outlineRect(m, 2, 13, 20, 19, wd[rOut])
	return m
}

// paintLoftN: a pigeon loft: a dovecote box on a stout post, three arched
// holes along its front each with a landing ledge, a pitched roof, a bird
// on the ridge.
func paintLoftN() *Img {
	m := e.NewImage(18, 46)
	wd := hueRamp(0xb89a6a)
	dk := hueRamp(0x6a5034)
	// the post
	faceBox(m, 7, 22, 4, 22, dk)
	m.FillRect(5, 42, 8, 2, dk[rShade]) // its foot
	// the box
	faceBox(m, 1, 10, 16, 12, wd)
	for _, x := range []int{3, 8, 13} {
		m.FillRect(x, 13, 3, 4, e.Hex(0x2a1a10))
		m.Set(x, 13, wd[rBase]) // the arch's shoulders
		m.Set(x+2, 13, wd[rBase])
		m.HLine(x-1, x+3, 17, dk[rLight]) // the ledge
	}
	m.HLine(1, 16, 21, dk[rShade])
	// the roof
	rf := hueRamp(0x8a5a3a)
	for i := 0; i < 9; i++ {
		m.HLine(max(0, 8-i), min(17, 9+i), 2+i, rf[rBase])
		m.Set(max(0, 8-i), 2+i, rf[rLight])
		m.Set(min(17, 9+i), 2+i, rf[rShade])
	}
	m.HLine(0, 17, 10, rf[rDark])
	// a bird on the ridge
	g := hueRamp(0xa8a8b8)
	m.FillRect(10, 0, 4, 2, g[rBase])
	m.Set(13, 0, g[rLight])
	m.Set(9, 1, g[rShade])
	m.Set(13, 1, e.Hex(0x3a3a48))
	outlineRect(m, 1, 10, 16, 12, wd[rOut])
	floorShadow(m, 5, 12, 44)
	return m
}

// rugArt: a rug of a colour, its size given as the old painting's (twice
// the game's scale), laid flat on the floor.
func rugArt(col uint32, ow, oh int) *Art {
	w, h := max(6, ow/2), max(4, oh/2)
	return nativeArt(w/2, h-1, paintRugN(col, w, h))
}

// paintRugN: a woven rug: its field, a gold border and an inner line, a
// medallion in the middle, the fringe at its ends.
func paintRugN(col uint32, w, h int) *Img {
	m := e.NewImage(w, h)
	r := hueRamp(col)
	gold := hueRamp(0xe8c860)
	m.FillRect(0, 0, w, h, r[rBase])
	m.RectLine(1, 1, w-2, h-2, gold[rBase])
	if w > 8 && h > 7 {
		m.RectLine(3, 3, w-6, h-6, r[rShade])
		m.FillEllipse(w/2-w/6, h/2-h/6, max(2, w/3), max(2, h/3), gold[rLight])
		m.FillEllipse(w/2-w/12, h/2-h/12, max(1, w/6), max(1, h/6), r[rDark])
	}
	for x := 0; x < w; x += 2 {
		m.Set(x, 0, r[rHi])
		m.Set(x, h-1, r[rHi])
	}
	m.HLine(0, w-1, h-1, r[rShade])
	return m
}

// paintPlantN: a potted plant: the clay pot, its rim, the leaves.
func paintPlantN() *Img {
	m := e.NewImage(10, 14)
	clay := hueRamp(0xb8664a)
	faceBox(m, 2, 8, 6, 5, clay)
	topBox(m, 1, 7, 8, 2, clay)
	leaf := hueRamp(0x4a8a3a)
	m.FillEllipse(1, 0, 8, 8, leaf[rBase])
	m.FillEllipse(2, 1, 4, 3, leaf[rLight])
	m.Set(6, 5, leaf[rShade])
	m.Set(3, 6, leaf[rShade])
	m.Set(4, 2, leaf[rHi])
	outlineOpaque(m, leaf[rOut])
	floorShadow(m, 2, 7, 13)
	return m
}

// paintWashstandN: a washstand: its legs and shelf (a towel folded on it),
// the top, the basin with water in it, the jug.
func paintWashstandN() *Img {
	m := e.NewImage(12, 18)
	wd := woodPlain
	faceBox(m, 1, 8, 2, 9, wd)
	faceBox(m, 9, 8, 2, 9, wd)
	faceBox(m, 2, 13, 8, 1, wd)
	faceBox(m, 3, 11, 5, 2, hueRamp(0xe8dcc0)) // the towel
	topBox(m, 0, 7, 12, 2, wd)
	m.HLine(0, 11, 8, wd[rShade])
	ware := hueRamp(0xe8e0d0)
	m.FillEllipse(0, 4, 10, 4, ware[rBase])
	m.FillEllipse(1, 5, 8, 2, e.Hex(0x7ab0d8))
	m.FillEllipse(7, 0, 4, 6, ware[rLight]) // the jug
	m.Set(6, 1, ware[rBase])
	outlineOpaque(m, wd[rOut])
	floorShadow(m, 1, 10, 17)
	return m
}

// paintStairsUpN: a flight of wooden stairs going up, between its strings,
// each tread catching the light, the higher ones further off.
func paintStairsUpN() *Img {
	m := e.NewImage(17, 28)
	wd := woodPlain
	for i := 0; i < 7; i++ {
		y := 24 - i*4
		r := wd
		if i > 3 {
			r = woodDark
		}
		faceBox(m, 1, y, 15, 4, r)
		m.HLine(1, 15, y, r[rHi])
	}
	faceBox(m, 0, 0, 2, 28, woodDark)
	faceBox(m, 15, 0, 2, 28, woodDark)
	outlineRect(m, 0, 0, 17, 28, woodDark[rOut])
	return m
}

// paintStairsDownN: the stairwell going down: the dark below, the first
// treads lit and the deeper ones falling into shadow.
func paintStairsDownN() *Img {
	m := e.NewImage(17, 17)
	m.FillRect(0, 0, 17, 17, e.Hex(0x140e10))
	wd := woodPlain
	for i := 0; i < 4; i++ {
		c := []uint32{wd[rLight], wd[rBase], wd[rShade], wd[rDark]}[i]
		m.FillRect(2, 1+i*4, 13, 3, c)
	}
	outlineRect(m, 0, 0, 17, 17, woodDark[rOut])
	return m
}
