package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// The last of the props that were painted at double size and halved as
// they were drawn (FIXES §29): bushes and hedges, the wild finds lying in
// the woods, the charcoal heap and chopping stumps, washing lines, the
// tourney's board, stone and table, the bathtub, the town's hurdles and
// drains. Each is painted here at the size it's seen, so no detail is lost
// to the halving.

// paintBushN: a bush from the leaf template at its own size; berries are
// single bright pixels on the leaves.
func paintBushN(seed uint32, berries bool) *Img {
	var m *Img
	if sp := pxl("bush_0"); sp != nil {
		m = e.NewImage(sp.w, sp.h)
		drawPxl(m, sp, 0, 0, leafPal(oakRamp), false, seed%2 == 1)
	} else {
		m = e.NewImage(18, 15)
		blobShade(m, 6, 8.5, 4.5, 4, oakRamp, seed)
		blobShade(m, 12, 8.5, 4.5, 4, oakRamp, seed+1)
		blobShade(m, 9, 6.5, 5, 4, oakRamp, seed+2)
		outlineOpaque(m, e.Hex(0x183a24))
	}
	if berries {
		for i, pt := range [][2]int{{5, 5}, {11, 4}, {8, 9}, {13, 8}, {4, 10}} {
			if m.In(pt[0], pt[1]) && m.At(pt[0], pt[1])>>24 != 0 {
				c := e.Hex(0x5a5ad8)
				if i%2 == 1 {
					c = e.Hex(0x9090f4)
				}
				m.Set(pt[0], pt[1], c)
			}
		}
	}
	return m
}

// bushArt: a bush where the halved one stood.
func bushArt(seed uint32, berries bool) *Art {
	return nativeArt(9, 13, paintBushN(seed, berries))
}

// paintHandFindN: the wild finds you gather by hand (handcraft.go), each
// lying as it would be found.
func paintHandFindN(id ItemID) (*Img, bool) {
	m := e.NewImage(14, 11)
	outc := cOutline
	switch id {
	case IStraightBranch, IWithy:
		rod := hueRamp(0x7a5634)
		if id == IWithy {
			rod = hueRamp(0x9a8a4a)
		}
		leaf := hueRamp(0x5a9a42)
		for i := 0; i < 4; i++ {
			x := 1 + i*3
			if id == IWithy { // bent over
				m.Line(x, 10, x+1, 5, rod[rBase])
				m.Line(x+1, 5, x+3, 2+i%2, rod[rLight])
			} else { // straight
				m.Line(x, 10, x+2, 2+i%2*2, rod[rBase])
			}
		}
		m.Set(3, 2, leaf[rBase])
		m.Set(4, 2, leaf[rLight])
		m.Set(9, 3, leaf[rBase])
		outc = rod[rOut]
	case IPlantFibre:
		stem := hueRamp(0x7a9a52)
		for i := 0; i < 6; i++ {
			x := 1 + i*2
			top := 3 + (i%3)*1
			m.VLine(x, top, 10, stem[rBase])
			m.Set(x, top-1, e.Hex(0x7a9ae0)) // a flax flower
			if i%2 == 0 {
				m.Set(x+1, top-1, e.Hex(0xa8c0f4))
			}
		}
		outc = stem[rOut]
	case IBark:
		b := hueRamp(0x6a4a32)
		for _, p := range [][2]int{{1, 6}, {6, 8}, {9, 5}} {
			m.FillRect(p[0], p[1], 4, 2, b[rBase])
			m.HLine(p[0], p[0]+3, p[1], e.Hex(0xc8a878)) // the pale inner side curling up
			m.Set(p[0]+3, p[1]+1, b[rDark])
		}
		outc = b[rOut]
	case ILeaves:
		for i, p := range [][3]int{{1, 6, 0x5a9a42}, {5, 7, 0x4a8a3a}, {8, 5, 0x6aa04a}} {
			l := hueRamp(uint32(p[2]))
			m.FillEllipse(p[0], p[1], 5, 3, l[rBase])
			m.HLine(p[0]+1, p[0]+3, p[1]+1, l[rLight]) // the midrib
			if i == 1 {
				m.Set(p[0]+4, p[1]+2, l[rShade])
			}
		}
		outc = hueRamp(0x4a8a3a)[rOut]
	case IDryGrass:
		st := hueRamp(0xd8c070)
		for i := 0; i < 6; i++ {
			c := st[rBase]
			if i%2 == 1 {
				c = st[rShade]
			}
			m.Line(1+i*2, 10, 2+i*2, 4+(i%3), c)
		}
		outc = st[rOut]
	case IMoss:
		mo := hueRamp(0x4a7a32)
		m.FillEllipse(1, 6, 12, 4, mo[rBase])
		m.HLine(3, 7, 6, mo[rLight])
		for _, x := range []int{4, 8, 10} {
			m.Set(x, 7, mo[rHi])
		}
		m.HLine(2, 11, 9, mo[rShade])
		outc = mo[rOut]
	case IClay:
		cl := hueRamp(0x8a8a82)
		m.FillEllipse(1, 5, 12, 5, cl[rBase])
		m.HLine(4, 7, 6, cl[rLight]) // the wet sheen
		m.Set(5, 5, cl[rHi])
		m.HLine(2, 11, 9, cl[rDark])
		outc = cl[rOut]
	case IResin:
		tr := hueRamp(0x5a3c22)
		m.FillRect(5, 1, 4, 10, tr[rBase])
		m.VLine(5, 1, 10, tr[rLight])
		m.VLine(8, 1, 10, tr[rDark])
		am := hueRamp(0xd89a30)
		m.FillRect(6, 3, 2, 3, am[rBase]) // the amber run
		m.Set(6, 3, am[rHi])
		m.Set(7, 6, am[rShade])
		outc = tr[rOut]
	case IFeather:
		for i, p := range [][2]int{{1, 8}, {5, 9}, {9, 7}} {
			c := e.Hex(0xe0e0e8)
			if i == 1 {
				c = e.Hex(0xa8a8b4)
			}
			m.Line(p[0], p[1], p[0]+3, p[1]-2, c)
			m.Set(p[0], p[1], e.Hex(0x6a6a72)) // the quill
		}
		outc = hueRamp(0xa8a8b4)[rOut]
	case IShell:
		for _, p := range [][2]int{{1, 7}, {5, 8}, {9, 6}} {
			m.FillEllipse(p[0], p[1], 3, 2, e.Hex(0x3a3a5a))
			m.Set(p[0]+1, p[1], e.Hex(0xa8b0d0)) // the pearly inside
		}
		outc = e.Hex(0x1a1a2a)
	case IBone:
		bo := hueRamp(0xe8e0c8)
		m.Line(3, 8, 10, 5, bo[rBase])
		m.Line(3, 9, 10, 6, bo[rShade])
		m.FillRect(1, 7, 2, 3, bo[rBase])
		m.FillRect(11, 4, 2, 3, bo[rBase])
		m.Set(1, 7, bo[rHi])
		outc = bo[rOut]
	case IAntler:
		an := hueRamp(0xb89a6a)
		m.Line(3, 10, 7, 4, an[rBase])
		m.Line(4, 10, 8, 4, an[rShade])
		m.Line(6, 7, 10, 6, an[rBase]) // a tine
		m.Line(7, 4, 9, 1, an[rLight])
		m.Line(5, 8, 2, 6, an[rBase])
		outc = an[rOut]
	case IWood:
		wd := hueRamp(0x6a4a2a)
		m.FillRect(0, 6, 12, 3, wd[rBase])
		m.HLine(0, 11, 6, wd[rLight])
		m.HLine(0, 11, 8, wd[rDark])
		m.FillEllipse(10, 5, 3, 4, e.Hex(0xc8a070)) // the cut end
		m.Set(11, 6, e.Hex(0x9a7448))
		outc = wd[rOut]
	default:
		return nil, false
	}
	outlineOpaque(m, outc)
	return m, true
}

// paintCharcoalHeapN: the burner's clamp, turf-black and smoking, ash
// round its foot and a glow at the vents.
func paintCharcoalHeapN() *Img {
	m := e.NewImage(16, 12)
	r := e.NewRand(77)
	m.FillEllipse(0, 7, 16, 5, e.Hex(0x8a8680)) // the ash
	m.FillEllipse(1, 2, 14, 9, e.Hex(0x2a2628))
	for i := 0; i < 16; i++ {
		x, y := 3+r.Intn(10), 3+r.Intn(6)
		if m.At(x, y)>>24 == 0 {
			continue
		}
		m.Set(x, y, e.Hex([]uint32{0x3e3a3e, 0x4a464a, 0x5a5658, 0x1e1a1e}[r.Intn(4)]))
	}
	for x := 4; x < 12; x += 2 {
		m.Set(x, 3, e.Hex(0x6a6668)) // light on the crown
	}
	m.Set(4, 8, e.Hex(0xd0602a)) // the vents' glow
	m.Set(11, 8, e.Hex(0xd0602a))
	m.Set(12, 8, e.Hex(0x9a3a1a))
	outlineOpaque(m, cOutline)
	return m
}

// washingArtN: a line between two posts, bare or hung with sheets, shirts
// and breeches; with washing on it, two frames of the wind.
func washingArtN(full bool, seed int) *Art {
	frame := func(sway int) *Img {
		m := e.NewImage(48, 24)
		wd := hueRamp(0x8a6a44)
		for _, x := range []int{1, 45} {
			m.FillRect(x, 3, 2, 21, wd[rBase])
			m.VLine(x, 3, 23, wd[rLight])
			m.HLine(x-1, x+2, 2, wd[rDark]) // the crosspiece
		}
		ry := func(x int) int { return 4 + int(math.Round(1.5*math.Sin(float64(x-3)/42*math.Pi))) }
		if full {
			pal := []uint32{0xeee8dc, 0xc8d8e8, 0xd8b890, 0xa83c3c, 0x5a7ab0, 0x7a9a5a, 0xe0d070}
			col := func(i int) uint32 { return pal[(seed*3+i*5)%len(pal)] }
			x := 5
			for i := 0; x < 41; i++ {
				c := e.Hex(col(i))
				sh := e.Shade(c, 0.78)
				top := ry(x) + 1
				dx := sway * (i % 2)
				switch i % 3 {
				case 0: // a sheet
					m.FillRect(x+dx, top, 9, 8, c)
					m.VLine(x+dx+8, top, top+7, sh)
					m.HLine(x+dx, x+dx+8, top+7, sh)
					x += 11
				case 1: // a shirt, arms out
					m.FillRect(x+dx, top, 7, 2, c)
					m.FillRect(x+dx+2, top, 3, 6, c)
					m.VLine(x+dx+4, top+1, top+5, sh)
					x += 9
				default: // breeches
					m.FillRect(x+dx, top, 5, 2, c)
					m.FillRect(x+dx, top+2, 2, 5, c)
					m.FillRect(x+dx+3, top+2, 2, 5, c)
					m.VLine(x+dx+1, top+2, top+6, sh)
					x += 7
				}
			}
		}
		outlineOpaque(m, cOutline)
		// the rope and pegs over the outline, so the line stays one thread
		for x := 3; x < 45; x++ {
			m.Set(x, ry(x), e.Hex(0xd8ccb0))
		}
		if full {
			for px := 4; px < 44; px += 5 {
				m.Set(px, ry(px), e.Hex(0x6a5030))
			}
		}
		return m
	}
	if !full {
		return nativeArt(24, 23, frame(0))
	}
	return nativeArt(24, 23, frame(0), frame(1))
}

// paintChampionsBoardN: the roll of champions on its post.
func paintChampionsBoardN() *Img {
	m := e.NewImage(15, 18)
	wd := hueRamp(0x8a5a32)
	m.FillRect(6, 10, 2, 8, wd[rDark]) // the post
	m.FillRect(1, 2, 13, 9, wd[rBase])
	m.HLine(1, 13, 2, wd[rLight])
	m.FillRect(2, 3, 11, 7, e.Hex(0xc8a060)) // the parchment
	for y := 4; y < 9; y += 2 {
		m.HLine(3, 11, y, e.Hex(0x6a4a22)) // names
	}
	m.Set(7, 1, e.Hex(0xe0c050)) // a gilt knob
	outlineOpaque(m, cOutline)
	return m
}

// paintWardStoneN: a standing stone cut with the Archive's sigils.
func paintWardStoneN() *Img {
	m := e.NewImage(10, 16)
	st := hueRamp(0x8a8a92)
	m.FillEllipse(1, 1, 8, 5, st[rBase])
	m.FillRect(1, 3, 8, 12, st[rBase])
	m.VLine(1, 3, 14, st[rLight])
	m.VLine(8, 3, 14, st[rShade])
	glow := e.Hex(0x9ad0ff)
	m.VLine(5, 4, 12, glow)
	m.HLine(3, 7, 7, glow)
	m.Set(4, 10, glow)
	m.Set(6, 10, glow)
	outlineOpaque(m, cOutline)
	return m
}

// paintJudgingTableN: the judges' table with its green cloth, a slate of
// marks and a rosette.
func paintJudgingTableN() *Img {
	m := e.NewImage(21, 16)
	wd := hueRamp(0x8a5a32)
	m.FillRect(3, 9, 2, 7, wd[rDark])
	m.FillRect(16, 9, 2, 7, wd[rDark])
	m.FillRect(1, 6, 19, 3, wd[rBase])
	m.HLine(1, 19, 6, wd[rLight])
	cl := hueRamp(0x3a7a4a)
	m.FillRect(1, 8, 19, 3, cl[rBase]) // the cloth
	m.HLine(1, 19, 10, cl[rShade])
	m.FillRect(4, 2, 4, 4, e.Hex(0xd8d0b8)) // the slate of marks
	m.HLine(5, 6, 3, e.Hex(0x6a6a72))
	m.FillRect(14, 3, 3, 3, e.Hex(0xd8b048)) // a rosette
	m.Set(15, 4, e.Hex(0xa83c3c))
	outlineOpaque(m, cOutline)
	return m
}

// paintBathtubN: a copper bath on little feet, water in it.
func paintBathtubN() *Img {
	m := e.NewImage(24, 14)
	cu := hueRamp(0xc07a3a)
	m.FillEllipse(1, 2, 22, 10, cu[rBase])
	m.FillEllipse(2, 2, 20, 5, cu[rDark]) // the rim's inside
	m.FillEllipse(3, 3, 18, 3, e.Hex(0x8ac0e0))
	m.HLine(5, 10, 3, e.Hex(0xc8e4f4))
	for x := 4; x < 21; x += 4 {
		m.Set(x, 8, cu[rLight])
	}
	m.HLine(3, 20, 10, cu[rShade])
	m.FillRect(3, 11, 2, 2, cu[rDark])
	m.FillRect(19, 11, 2, 2, cu[rDark])
	outlineOpaque(m, cOutline)
	return m
}

// paintDrainGrateN: an iron grate in the gutter.
func paintDrainGrateN() *Img {
	m := e.NewImage(6, 4)
	m.FillRect(0, 0, 6, 4, e.Hex(0x6a6a72))
	for x := 1; x < 6; x += 2 {
		m.VLine(x, 1, 2, e.Hex(0x2a2a2e))
	}
	return m
}

// fenceKindArt: a standalone fence piece of a kind (the town's hurdle
// screens), as the fences are drawn.
func fenceKindArt(v int) *Art {
	img := paintFenceN(v, false)
	return nativeArt(img.W/2, img.H-2, img)
}
