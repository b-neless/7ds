package game

import e "github.com/b-neless/7ds/engine"

// The yard's pieces at the game's own scale (FIXES §19, §29; SDV §31): the
// trough, the feed bin, the training post, the nest box, the bird table,
// the hanging feeder, the bird bath, the park's sign and the gate, drawn
// in the one projection with outlines in their own darkest colour and a
// soft shadow at their foot (they were halved paintings).

// paintTroughN: a plank trough on short legs: its rim, and water or feed in
// it when there is.
func paintTroughN(water, feed bool) *Img {
	m := e.NewImage(16, 10)
	wd := woodPlain
	m.FillRect(2, 7, 2, 2, wd[rDark])
	m.FillRect(12, 7, 2, 2, wd[rDark])
	faceBox(m, 1, 3, 14, 5, wd)
	grain(m, 2, 14, 5, wd, 7)
	topBox(m, 1, 1, 14, 2, wd)
	m.HLine(2, 13, 2, wd[rDark]) // the inside, below the rim
	if water {
		m.HLine(2, 7, 2, e.Hex(0x3a78b4))
		m.Set(3, 2, e.Hex(0x8ac0e8))
	}
	if feed {
		m.HLine(8, 13, 2, e.Hex(0xc8a860))
		m.Set(10, 2, e.Hex(0xe0c880))
	}
	outlineRect(m, 1, 1, 14, 7, wd[rOut])
	floorShadow(m, 1, 14, 9)
	return m
}

// paintFeedBinN: a lidded feed bin of boards.
func paintFeedBinN() *Img {
	m := e.NewImage(12, 12)
	wd := woodPlain
	faceBox(m, 1, 4, 10, 6, wd)
	m.VLine(4, 5, 9, wd[rShade])
	m.VLine(7, 5, 9, wd[rShade])
	topBox(m, 0, 1, 12, 3, woodDark)
	m.HLine(0, 11, 3, woodDark[rShade])
	m.Set(6, 4, ironRamp[rLight]) // the hasp
	outlineRect(m, 0, 1, 12, 9, wd[rOut])
	floorShadow(m, 1, 10, 10)
	return m
}

// paintTrainingPostN: a post with a stuffed sack lashed to it, on a foot.
func paintTrainingPostN() *Img {
	m := e.NewImage(10, 19)
	wd := woodPlain
	faceBox(m, 4, 1, 3, 16, wd)
	sack := hueRamp(0xc8b890)
	faceBox(m, 2, 4, 7, 6, sack)
	m.HLine(2, 8, 5, sack[rShade]) // the lashing
	m.HLine(2, 8, 8, sack[rShade])
	m.Set(3, 7, e.Hex(0xd8b860)) // straw poking out
	m.Set(8, 6, e.Hex(0xd8b860))
	m.FillRect(1, 15, 9, 2, woodDark[rBase])
	m.HLine(1, 9, 15, woodDark[rLight])
	outlineRect(m, 1, 1, 9, 16, wd[rOut])
	floorShadow(m, 1, 9, 17)
	return m
}

// paintNestBoxN: a nest box on its pole: the box, its hole, a lid.
func paintNestBoxN() *Img {
	m := e.NewImage(8, 17)
	wd := woodPlain
	faceBox(m, 3, 8, 2, 7, woodDark)
	faceBox(m, 1, 2, 6, 6, wd)
	m.FillRect(3, 4, 2, 2, e.Hex(0x1a1008))
	topBox(m, 0, 1, 8, 1, woodDark)
	outlineRect(m, 0, 1, 8, 7, wd[rOut])
	floorShadow(m, 2, 5, 15)
	return m
}

// paintBirdTableN: a bird table: the post, the tray with its rim, a little
// roof on two uprights.
func paintBirdTableN() *Img {
	m := e.NewImage(9, 17)
	wd := woodPlain
	faceBox(m, 4, 7, 2, 8, woodDark)
	m.FillRect(2, 14, 6, 1, woodDark[rShade])
	topBox(m, 0, 5, 9, 2, wd)
	m.HLine(0, 8, 7, wd[rShade])
	m.VLine(1, 1, 4, woodDark[rBase])
	m.VLine(7, 1, 4, woodDark[rShade])
	topBox(m, 0, 0, 9, 2, woodDark)
	outlineRect(m, 0, 0, 9, 8, wd[rOut])
	floorShadow(m, 2, 7, 15)
	return m
}

// paintSeedFeederN: a hanging seed feeder on its crook: the pole, the arm,
// the tube of seed and its tray.
func paintSeedFeederN() *Img {
	m := e.NewImage(9, 17)
	wd := woodDark
	faceBox(m, 1, 1, 2, 14, wd)
	m.HLine(1, 6, 1, wd[rBase])
	m.VLine(5, 2, 3, ironRamp[rLight]) // its chain
	tube := hueRamp(0xb89a62)
	faceBox(m, 4, 4, 4, 5, tube)
	m.FillRect(5, 5, 2, 3, e.Hex(0xd8c890)) // the seed through its window
	m.HLine(3, 8, 9, wd[rLight])
	outlineRect(m, 4, 4, 4, 6, tube[rOut])
	floorShadow(m, 0, 3, 15)
	return m
}

// paintBirdBathN: a stone bird bath: the bowl with its water, the
// pedestal, the foot.
func paintBirdBathN() *Img {
	m := e.NewImage(10, 11)
	st := stoneRamp
	faceBox(m, 4, 4, 3, 4, st)
	m.FillRect(2, 8, 6, 2, st[rShade])
	m.HLine(2, 7, 8, st[rLight])
	m.FillEllipse(0, 1, 10, 4, st[rLight])
	m.FillEllipse(1, 2, 8, 2, e.Hex(0x6a8aa0))
	m.Set(3, 2, e.Hex(0xa8c8e0))
	m.HLine(1, 8, 4, st[rShade])
	floorShadow(m, 1, 8, 10)
	return m
}

// paintParkSignN: the animal park's sign: a board on a post, a painted
// rabbit and a line of lettering.
func paintParkSignN() *Img {
	m := e.NewImage(11, 17)
	wd := woodDark
	faceBox(m, 5, 6, 2, 9, wd)
	board := hueRamp(0xd8bc78)
	faceBox(m, 0, 1, 11, 6, board)
	m.FillRect(2, 3, 2, 2, e.Hex(0x8a7a68)) // the rabbit
	m.Set(2, 2, e.Hex(0x8a7a68))
	m.HLine(5, 9, 3, e.Hex(0x3a5a2a))
	m.HLine(5, 8, 5, e.Hex(0x3a5a2a))
	outlineRect(m, 0, 1, 11, 6, board[rOut])
	floorShadow(m, 4, 7, 15)
	return m
}

// paintGateN: a field gate between its posts: three rails and a brace, or
// swung back against its post.
func paintGateN(open bool) *Img {
	m := e.NewImage(16, 14)
	post := woodDark
	faceBox(m, 0, 1, 2, 12, post)
	rail := woodPlain
	if open {
		faceBox(m, 1, 3, 3, 9, rail) // swung back, edge on
		outlineRect(m, 0, 1, 4, 12, post[rOut])
		floorShadow(m, 0, 4, 13)
		return m
	}
	faceBox(m, 14, 1, 2, 12, post)
	for _, y := range []int{3, 6, 9} {
		m.HLine(2, 13, y, rail[rBase])
		m.HLine(2, 13, y+1, rail[rShade])
	}
	for i := 0; i <= 11; i++ {
		m.Set(2+i, 10-i*7/11, rail[rLight]) // the brace
	}
	m.Set(13, 10, ironRamp[rLight]) // the latch
	outlineRect(m, 0, 1, 16, 12, post[rOut])
	floorShadow(m, 0, 15, 13)
	return m
}

// paintFenceN: a tile's run of fence of a kind (fencekinds.go): post and
// rail, boards, garden paling, a dry-stone wall, an iron railing, a woven
// hurdle or a palisade of stakes; rotten, its wood mottled grey.
func paintFenceN(v int, rotten bool) *Img {
	var m *Img
	wd := woodPlain
	switch v {
	case fencePlank:
		m = e.NewImage(16, 15)
		for i, x := 0, 0; x < 16; i, x = i+1, x+4 {
			faceBox(m, x, 1+i%2, 4, 12-i%2, wd)
		}
		m.HLine(0, 15, 4, wd[rDark])
		m.HLine(0, 15, 10, wd[rDark])
	case fencePicket:
		m = e.NewImage(16, 9)
		pale := hueRamp(0xe0d4b8)
		m.HLine(0, 15, 4, pale[rShade])
		for x := 1; x < 16; x += 4 {
			faceBox(m, x, 1, 2, 6, pale)
			m.Set(x, 0, pale[rHi]) // the point
		}
	case fenceStone:
		m = e.NewImage(16, 11)
		st := stoneRamp
		for y := 2; y < 9; y += 2 {
			off := (y / 2 % 2) * 2
			for x := -off; x < 16; x += 4 {
				x0 := max(0, x)
				faceBox(m, x0, y, min(4, 16-x0), 2, st)
			}
		}
		topBox(m, 0, 0, 16, 2, st) // the coping
	case fenceIron:
		m = e.NewImage(16, 16)
		ir := ironRamp
		for x := 1; x < 16; x += 2 {
			m.VLine(x, 2, 14, ir[rBase])
			m.Set(x, 1, ir[rLight]) // the finials
		}
		m.HLine(0, 15, 3, ir[rDark])
		m.HLine(0, 15, 12, ir[rDark])
	case fenceHurdle:
		m = e.NewImage(16, 11)
		hz := hueRamp(0xa8864e)
		for y := 3; y < 10; y += 2 {
			m.HLine(0, 15, y, hz[rBase])
			m.HLine(0, 15, y+1, hz[rShade])
			for x := (y / 2 % 2) * 2; x < 16; x += 4 {
				m.Set(x, y, hz[rLight]) // the weave
			}
		}
		for _, x := range []int{0, 5, 10, 15} {
			m.VLine(x, 2, 10, woodDark[rBase])
		}
	case fencePalisade:
		m = e.NewImage(16, 18)
		for i, x := range []int{0, 3, 6, 9, 12, 14} {
			faceBox(m, x, 2+i%2, 2, 15-i%2, wd)
			m.Set(x, 1+i%2, wd[rLight]) // the sharpened tops
		}
		m.HLine(0, 15, 6, hueRamp(0xc8b890)[rBase]) // the lashings
		m.HLine(0, 15, 12, hueRamp(0xc8b890)[rBase])
	default: // post and rail
		m = e.NewImage(16, 14)
		faceBox(m, 0, 2, 3, 11, wd)
		m.HLine(0, 2, 2, wd[rHi])
		faceBox(m, 0, 4, 16, 2, wd)
		faceBox(m, 0, 8, 16, 2, wd)
	}
	if rotten {
		for y := 0; y < m.H; y++ {
			for x := 0; x < m.W; x++ {
				if c := m.At(x, y); c>>24 == 0xff && (x+y)%3 == 0 {
					m.Set(x, y, e.Mix(c, e.Hex(0x4a4a3a), 0.6))
				}
			}
		}
	}
	// its outline in its own darkest colour, and a shadow at its foot
	dark := wd[rOut]
	switch v {
	case fenceStone:
		dark = stoneRamp[rOut]
	case fenceIron:
		dark = ironRamp[rOut]
	}
	outlineOpaque(m, dark)
	floorShadow(m, 0, m.W-1, m.H-2)
	return m
}

// outlineOpaque: a one-pixel edge in a colour round whatever's painted.
func outlineOpaque(m *Img, c uint32) {
	var edge [][2]int
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			if m.At(x, y)>>24 != 0 {
				continue
			}
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if m.In(x+d[0], y+d[1]) && m.At(x+d[0], y+d[1])>>24 == 0xff {
					edge = append(edge, [2]int{x, y})
					break
				}
			}
		}
	}
	for _, p := range edge {
		if p[1] > 0 {
			m.Set(p[0], p[1], c)
		}
	}
}
