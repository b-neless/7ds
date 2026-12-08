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
func paintBenchN(back, facingUs bool, wd ramp6) *Img {
	m := e.NewImage(32, 24)
	switch {
	case back && !facingUs:
		// the seat just showing behind the back's top rail
		topBox(m, 1, 6, 30, 3, wd)
		// the back: two broad boards between end posts
		faceBox(m, 1, 3, 30, 4, wd)
		faceBox(m, 1, 8, 30, 5, wd)
		m.HLine(2, 29, 7, wd[rDark])
		grain(m, 3, 29, 4, wd, 11)
		grain(m, 3, 29, 10, wd, 23)
		for _, x := range []int{0, 30} {
			m.FillRect(x, 1, 2, 19, wd[rBase])
			m.VLine(x, 1, 19, wd[rLight])
			m.Set(x, 1, wd[rHi])
		}
		// its legs and the stretcher between them
		m.FillRect(4, 13, 2, 7, wd[rShade])
		m.FillRect(26, 13, 2, 7, wd[rShade])
		m.HLine(4, 27, 16, wd[rDark])
	case back:
		// the back's rails behind the seat
		for _, x := range []int{1, 29} {
			m.FillRect(x, 0, 2, 12, wd[rBase])
			m.VLine(x, 0, 11, wd[rLight])
		}
		for _, y := range []int{1, 5} {
			m.HLine(3, 28, y, wd[rBase])
			m.HLine(3, 28, y+1, wd[rShade])
		}
		m.HLine(1, 30, 0, wd[rHi])
		topBox(m, 1, 10, 30, 4, wd)
		grain(m, 3, 29, 12, wd, 7)
		faceBox(m, 1, 14, 30, 2, wd)
		for _, x := range []int{2, 28} {
			m.FillRect(x, 16, 2, 5, wd[rBase])
		}
		m.FillRect(5, 16, 1, 3, wd[rDark])
		m.FillRect(26, 16, 1, 3, wd[rDark])
	default:
		topBox(m, 1, 10, 30, 4, wd)
		grain(m, 3, 29, 12, wd, 5)
		faceBox(m, 1, 14, 30, 2, wd)
		for _, x := range []int{2, 28} {
			m.FillRect(x, 16, 2, 5, wd[rBase])
		}
	}
	outlineRect(m, 0, 0, 32, 24, wd[rOut])
	floorShadow(m, 1, 30, 21)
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
