package game

import e "github.com/b-neless/7ds/engine"

// The streets' and the yard's standing props at the game's own scale
// (FIXES §29; SDV §31, §33): the signpost, the notice board, the well, a
// grave's stone, the weapon rack and the training dummy, drawn in the one
// projection with outlines in their own darkest colour and a shadow at
// their foot (they were halved paintings). The arts below are what every
// place puts up.

// signArt, noticeArt, wellArt, graveArt, rackArt, dummyArt: the props'
// pictures, anchored at their foot.
func signArt() *Art             { return nativeArt(7, 20, paintSignN()) }
func noticeArt() *Art           { return nativeArt(12, 24, paintNoticeN()) }
func wellArt() *Art             { return nativeArt(13, 30, paintWellN()) }
func graveArt(seed uint32) *Art { return nativeArt(5, 11, paintGraveN(seed)) }
func rackArt() *Art             { return nativeArt(11, 22, paintRackN()) }
func dummyArt(hit bool) *Art    { return nativeArt(7, 23, paintDummyN(hit)) }

// paintSignN: a signpost: a board on a post, its lettering.
func paintSignN() *Img {
	m := e.NewImage(14, 22)
	wd := woodDark
	faceBox(m, 6, 6, 2, 14, wd)
	board := hueRamp(0xb88a52)
	faceBox(m, 0, 1, 14, 6, board)
	topBox(m, 0, 1, 14, 1, board)
	m.HLine(2, 10, 3, wd[rDark])
	m.HLine(2, 8, 5, wd[rDark])
	outlineRect(m, 0, 1, 14, 6, board[rOut])
	floorShadow(m, 5, 8, 20)
	return m
}

// paintNoticeN: a notice board under its little red roof, papers pinned
// on it, on two legs.
func paintNoticeN() *Img {
	m := e.NewImage(24, 26)
	wd := woodDark
	faceBox(m, 2, 15, 2, 9, wd)
	faceBox(m, 20, 15, 2, 9, wd)
	board := hueRamp(0xa87a48)
	faceBox(m, 1, 3, 22, 13, board)
	rf := hueRamp(0x9a3a2a)
	topBox(m, 0, 0, 24, 3, rf)
	m.HLine(0, 23, 2, rf[rShade])
	paper := hueRamp(0xf0ead8)
	for i, p := range [][4]int{{3, 5, 5, 6}, {9, 5, 5, 4}, {15, 4, 5, 7}, {4, 12, 6, 3}, {12, 11, 5, 4}} {
		pc := paper
		if i == 2 {
			pc = hueRamp(0xf0e0a0)
		}
		faceBox(m, p[0], p[1], p[2], p[3], pc)
		m.HLine(p[0]+1, p[0]+p[2]-2, p[1]+1, e.Hex(0x8a8070))
		if p[3] > 3 {
			m.HLine(p[0]+1, p[0]+p[2]-3, p[1]+2, e.Hex(0x8a8070))
		}
		m.Set(p[0]+p[2]/2, p[1], e.Hex(0xc03a3a)) // the pin
	}
	outlineRect(m, 1, 3, 22, 13, board[rOut])
	floorShadow(m, 1, 22, 24)
	return m
}

// paintWellN: a well: a ring of coursed stones round the dark water, two
// posts carrying a roof of red tiles, the windlass, a bucket on its rope.
func paintWellN() *Img {
	m := e.NewImage(26, 32)
	st := stoneRamp
	// the ring, seen from above and in front
	m.FillEllipse(2, 17, 22, 12, st[rShade])
	for y := 20; y < 29; y++ {
		for x := 2; x < 24; x++ {
			if m.At(x, y)>>24 != 0 {
				c := st[rBase]
				switch {
				case (y-20)%3 == 0:
					c = st[rShade] // the courses
				case (x+(y-20)/3*3)%6 == 0:
					c = st[rDark] // the joints
				case x < 6:
					c = st[rLight]
				}
				m.Set(x, y, c)
			}
		}
	}
	m.FillEllipse(4, 18, 18, 6, st[rLight]) // the coping
	m.FillEllipse(6, 19, 14, 4, e.Hex(0x1e2a3a))
	m.FillEllipse(8, 20, 9, 2, e.Hex(0x2e4a6a)) // the water far down
	// posts, windlass, rope and bucket
	wd := woodDark
	faceBox(m, 3, 6, 2, 17, wd)
	faceBox(m, 21, 6, 2, 17, wd)
	m.HLine(4, 21, 11, wd[rBase])
	m.HLine(4, 21, 12, wd[rShade])
	m.VLine(13, 13, 15, hueRamp(0xc8c0b0)[rBase])
	faceBox(m, 11, 15, 4, 3, woodPlain)
	m.HLine(11, 14, 15, ironRamp[rBase])
	// the roof: red tiles in rows, spreading down to the eaves
	rf := hueRamp(0xa8483a)
	for y := 0; y < 7; y++ {
		half := 5 + y*2
		c := rf[rBase]
		if y%2 == 1 {
			c = rf[rShade]
		}
		m.HLine(max(0, 13-half), min(25, 12+half), y, c)
		m.Set(max(0, 13-half), y, rf[rLight])
	}
	m.HLine(0, 25, 7, rf[rDark])
	floorShadow(m, 3, 22, 30)
	return m
}

// paintGraveN: a headstone, rounded at the top, a cross cut in it, a little
// mound of earth before it.
func paintGraveN(seed uint32) *Img {
	m := e.NewImage(10, 13)
	st := stoneRamp
	if seed%3 == 1 {
		st = hueRamp(0x9a948a) // a warmer stone
	}
	faceBox(m, 1, 3, 8, 7, st)
	m.FillEllipse(1, 0, 8, 6, st[rBase])
	m.HLine(2, 6, 1, st[rHi])
	m.VLine(4, 3, 7, st[rDark])
	m.HLine(3, 5, 4, st[rDark])
	earth := hueRamp(0x6a5038)
	m.FillRect(0, 9, 10, 2, earth[rBase])
	m.HLine(1, 8, 9, earth[rLight])
	outlineOpaque(m, st[rOut])
	floorShadow(m, 0, 9, 11)
	return m
}

// paintRackN: a weapon rack: its frame, a sword, a spear and an axe stood
// in it.
func paintRackN() *Img {
	m := e.NewImage(22, 24)
	wd := woodDark
	faceBox(m, 1, 3, 2, 19, wd)
	faceBox(m, 19, 3, 2, 19, wd)
	faceBox(m, 1, 3, 20, 2, wd)
	faceBox(m, 1, 18, 20, 2, wd)
	ir := ironRamp
	// a sword: blade, guard, grip
	m.VLine(6, 5, 15, ir[rLight])
	m.VLine(7, 5, 15, ir[rShade])
	m.HLine(5, 8, 16, brassRamp[rBase])
	m.VLine(6, 17, 19, woodPlain[rDark])
	// a spear: the shaft and its head
	m.VLine(11, 1, 20, woodPlain[rBase])
	m.FillRect(10, 0, 3, 2, ir[rLight])
	// an axe: the haft and the head
	m.VLine(16, 6, 19, woodPlain[rBase])
	m.FillRect(14, 6, 2, 4, ir[rLight])
	m.Set(14, 9, ir[rShade])
	outlineOpaque(m, wd[rOut])
	floorShadow(m, 1, 20, 22)
	return m
}

// paintDummyN: a straw training dummy on its post, a red target on its
// chest; struck, it's drawn paler for a moment.
func paintDummyN(hit bool) *Img {
	m := e.NewImage(14, 25)
	wd := woodDark
	faceBox(m, 6, 6, 2, 17, wd)
	faceBox(m, 1, 8, 12, 2, wd) // the arms
	straw := hueRamp(0xd8b860)
	m.FillEllipse(3, 7, 8, 10, straw[rBase])
	m.FillEllipse(4, 1, 6, 6, straw[rBase])
	m.Set(4, 3, straw[rLight])
	m.Set(5, 3, wd[rOut]) // its eyes
	m.Set(8, 3, wd[rOut])
	m.HLine(4, 9, 12, straw[rShade]) // the binding
	m.FillRect(5, 9, 4, 4, e.Hex(0xc03a3a))
	m.FillRect(6, 10, 2, 2, e.Hex(0xf4f0e0))
	if hit {
		for i, c := range m.Pix {
			if c>>24 != 0 {
				m.Pix[i] = e.Mix(c, cWhite, 0.4)
			}
		}
	}
	outlineOpaque(m, wd[rOut])
	floorShadow(m, 4, 9, 23)
	return m
}

// lampArt: a street lamp, unlit and lit (its two frames, as the lamp's
// own state picks).
func lampArt() *Art {
	return &Art{Native: true, OX: 4, OY: 27, Frames: []*Img{paintLampPostN(false), paintLampPostN(true)}}
}

// shrineArt: a wayside shrine.
func shrineArt() *Art { return nativeArt(6, 20, paintShrineN()) }

// paintLampPostN: an iron lamp post: its foot, the post, the lantern with
// its glass (dark, or glowing when lit) and its cap.
func paintLampPostN(lit bool) *Img {
	m := e.NewImage(9, 29)
	ir := ironRamp
	faceBox(m, 3, 7, 2, 19, ir)
	m.FillRect(2, 25, 5, 2, ir[rShade])
	m.HLine(2, 6, 25, ir[rLight])
	faceBox(m, 1, 2, 7, 6, ir)
	glass := e.Hex(0x7a8a9a)
	if lit {
		glass = e.Hex(0xffe08a)
	}
	m.FillRect(2, 3, 5, 4, glass)
	if lit {
		m.Set(3, 3, e.Hex(0xfff6d0))
	}
	m.VLine(4, 3, 6, ir[rDark]) // the glazing bar
	m.HLine(1, 7, 1, ir[rBase]) // the cap
	m.Set(4, 0, ir[rLight])
	outlineOpaque(m, ir[rOut])
	floorShadow(m, 2, 6, 27)
	return m
}

// paintShrineN: a wayside shrine of stone: its plinth, the niche with a
// candle burning in it, the stepped top.
func paintShrineN() *Img {
	m := e.NewImage(12, 22)
	st := stoneRamp
	faceBox(m, 1, 6, 10, 14, st)
	topBox(m, 0, 4, 12, 3, st)
	faceBox(m, 2, 2, 8, 3, st)
	faceBox(m, 4, 0, 4, 2, st)
	m.FillRect(4, 9, 4, 6, e.Hex(0x2a2430)) // the niche
	m.FillRect(5, 11, 2, 3, e.Hex(0xf0e8d0))
	m.Set(5, 10, e.Hex(0xffd070)) // its flame
	m.FillRect(0, 19, 12, 2, st[rShade])
	outlineOpaque(m, st[rOut])
	floorShadow(m, 1, 10, 21)
	return m
}
