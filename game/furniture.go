package game

import (
	"fmt"

	e "github.com/b-neless/7ds/engine"
)

// Furniture, redrawn (FIXES §18-29, SDV interiors). The old pieces were
// painted at twice the size and halved when drawn, so their pixels were
// smeared, their outlines black and of uneven weight, and some (the chairs,
// the bookcases) were side views stood in a room seen from above. Every
// piece here is painted at the game's own scale (16 pixels to the tile) in
// the one projection: the floor seen from above, anything standing showing
// its front and, where it's low enough to see over, its top. Light from the
// upper left; each material its own ramp of hue-shifted colours and its own
// darkest shade for an outline; a soft contact shadow under every piece.
//
// The pieces keep their places, sizes, seats and uses: only how they look
// changes, so old saves show the new furniture too. Things that really
// stand on a table (a candle) are drawn on its top.

var (
	ironRamp   = ramp6{e.Hex(0x1e1a2a), e.Hex(0x343244), e.Hex(0x545468), e.Hex(0x767a8a), e.Hex(0x9aa0ae), e.Hex(0xc8ccd4)}
	brassRamp  = hueRamp(0xc8962e)
	clothRamps = []ramp6{hueRamp(0x9a3030), hueRamp(0x30508a), hueRamp(0x3a7a3a), hueRamp(0xc89a3a), hueRamp(0x6a3a7a), hueRamp(0x8a5a32), hueRamp(0x2a6a6a)}
)

// furnCache: painted pieces, by what decides their look.
var furnCache = map[string]*Art{}

func furnCached(key string, paint func() *Art) *Art {
	if a := furnCache[key]; a != nil {
		return a
	}
	if len(furnCache) > 3000 {
		furnCache = map[string]*Art{}
	}
	a := paint()
	furnCache[key] = a
	return a
}

// furnLook: the piece of furniture as it's drawn now, and how much nearer
// than its own foot it's sorted (something standing on a table is drawn
// after the table); nil for anything that isn't redrawn here (it keeps its
// own art).
func (w *World) furnLook(o *Object) (*Art, float64) {
	// worked out once and kept for a couple of seconds (a stove's fire, a
	// candle's table and what's put on a table can change)
	if o.furnTick != 0 && w.Tick-o.furnTick < 120 && w.Tick >= o.furnTick {
		if o.furnNone {
			return nil, 0
		}
		return o.furnA, o.furnUp
	}
	a, up := w.furnLookNow(o)
	o.furnA, o.furnUp, o.furnNone, o.furnTick = a, up, a == nil, max(1, w.Tick)
	return a, up
}

func (w *World) furnLookNow(o *Object) (*Art, float64) {
	switch o.Kind {
	case OCandle:
		return w.candleLook(o)
	case OItem:
		if t := o.Table; t != nil && !t.Hidden {
			return itemOnTable(o, t), t.Y - o.Y + 1.5
		}
		return nil, 0
	}
	return w.furnArt(o), 0
}

// furnArt: a piece of furniture's own picture.
func (w *World) furnArt(o *Object) *Art {
	if o.Art == nil {
		return nil
	}
	seed := uint32(o.ID)*2654435761 ^ uint32(o.TX*73+o.TY*151)
	if a := w.natureArt(o, seed); a != nil {
		return a // the wild's standing things (natureart.go)
	}
	switch o.Kind {
	case OChair:
		dir := DirDown
		if len(o.Spots) > 0 {
			dir = o.Spots[0].Dir
		}
		return furnCached(fmt.Sprint("chair", dir), func() *Art { return nativeArt(6, 18, paintChairN(dir, woodPlain)) })
	case OStool:
		return furnCached("stool", func() *Art { return nativeArt(5, 11, paintStoolN(woodPlain)) })
	case OTable, OKnead:
		img := o.Art.scaled().Frames[0]
		tw := max(1, (img.W+2)/16)
		round := o.Kind == OTable && w.tableRound(o)
		bare := furnCached(fmt.Sprint("table", tw, round), func() *Art {
			im := paintTableN(tw, round, woodPlain)
			return nativeArt(im.W/2, im.H-2, im)
		})
		if ds := w.tableDiners(o); len(ds) > 0 && o.Kind == OTable {
			// places set for those eating at it (tablelaid.go)
			return furnCached(fmt.Sprint("tablelaid", tw, laidKey(ds)), func() *Art { return laidTable(bare, ds) })
		}
		return bare
	case OBookshelf:
		return furnCached(fmt.Sprint("books", seed%64), func() *Art { return nativeArt(8, 33, paintBookshelfN(seed%64)) })
	case OShelf:
		return furnCached(fmt.Sprint("shelf", o.Var, seed%32), func() *Art { return nativeArt(8, 30, paintShelfN(o.Var, seed%32)) })
	case OPantry:
		// the household's stores: the barrel, the water bucket and a basket
		// by it, the cooking pot (homeware.go)
		return furnCached(fmt.Sprint("pantry", seed%4), func() *Art { return pantryArt(int(seed % 4)) })
	case OBarrel:
		return furnCached("barrel", func() *Art { return nativeArt(6, 15, paintBarrelN(false)) })
	case OQuench:
		return furnCached("barrelw", func() *Art { return nativeArt(6, 15, paintBarrelN(true)) })
	case OCrate:
		return furnCached(fmt.Sprint("crate", seed%4), func() *Art { return nativeArt(7, 14, paintCrateN(seed%4)) })
	case OChest:
		return furnCached("chest", func() *Art { return nativeArt(8, 13, paintChestN()) })
	case OWardrobe:
		return furnCached("wardrobe", func() *Art { return nativeArt(8, 32, paintWardrobeN()) })
	case ODesk:
		img := o.Art.scaled().Frames[0]
		tw := max(1, (img.W+4)/16)
		return furnCached(fmt.Sprint("desk", tw), func() *Art {
			im := paintDeskN(tw)
			return nativeArt(im.W/2, im.H-2, im)
		})
	case OKeg:
		return furnCached("keg", func() *Art { return nativeArt(8, 15, paintKegN()) })
	case OBars:
		return furnCached("bars", func() *Art { return nativeArt(8, 27, paintBarsN()) })
	case OHearth:
		return furnCached("hearth", func() *Art {
			a := &Art{Native: true, OX: 17, OY: 37}
			for f := 0; f < 3; f++ {
				a.Frames = append(a.Frames, paintHearthN(f))
			}
			return a
		})
	case OStove:
		lit := o.Lit || o.Light > 0 && o.Steam
		return furnCached(fmt.Sprint("stove", lit), func() *Art { return nativeArt(9, 22, paintStoveN(lit)) })
	case OOven:
		return furnCached("oven", func() *Art { return nativeArt(15, 28, paintOvenN(true)) })
	case OCounter:
		img := o.Art.scaled().Frames[0]
		tw := max(1, (img.W+2)/16)
		return furnCached(fmt.Sprint("counter", tw), func() *Art {
			im := paintCounterN(tw)
			return nativeArt(im.W/2, im.H-2, im)
		})
	case OBench, OPew:
		facing := benchFacing(o)
		wpx := 32
		if o.TW < 2 {
			wpx = 16 // a one-tile settle
		}
		return furnCached(fmt.Sprint("bench", facing, wpx), func() *Art {
			oy := 20
			if !facing {
				oy = 19
			}
			return nativeArt(wpx/2, oy, paintBenchW(true, facing, woodPlain, wpx))
		})
	case OAltar:
		return furnCached(fmt.Sprint("altar", o.Lit), func() *Art { return nativeArt(16, 27, paintAltarN(o.Lit)) })
	case OAnvil:
		return furnCached("anvil", func() *Art { return nativeArt(10, 16, paintAnvilN()) })
	case OHutch:
		return furnCached("hutch", func() *Art { return nativeArt(8, 17, paintHutchN()) })
	case OTrough:
		water, feed := o.Stage > 0, len(o.Items) > 0
		return furnCached(fmt.Sprint("trough", water, feed), func() *Art { return nativeArt(8, 9, paintTroughN(water, feed)) })
	case OFeedBin:
		return furnCached("feedbin", func() *Art { return nativeArt(6, 10, paintFeedBinN()) })
	case OTrainingPost:
		return furnCached("trainingpost", func() *Art { return nativeArt(5, 17, paintTrainingPostN()) })
	case ONestBox:
		return furnCached("nestbox", func() *Art { return nativeArt(4, 15, paintNestBoxN()) })
	case OBirdCage, OAviary:
		return w.cageArt(o) // (birdcage.go)
	case OWaterButt:
		return waterButtArt(o.Stage) // (water_vessels.go)
	case OBirdTable:
		return furnCached("birdtable", func() *Art { return nativeArt(4, 15, paintBirdTableN()) })
	case OHangingFeeder:
		return furnCached("seedfeeder", func() *Art { return nativeArt(2, 15, paintSeedFeederN()) })
	case OBirdBath:
		return furnCached("birdbath", func() *Art { return nativeArt(5, 10, paintBirdBathN()) })
	case OParkSign:
		return furnCached("parksign", func() *Art { return nativeArt(5, 15, paintParkSignN()) })
	case OFence:
		rotten := o.Var != fenceWorld && o.MaxHP > 0 && o.HP < o.MaxHP*0.3
		v := o.Var
		if v == fenceWorld && o.Name == "Palisade" {
			v = fencePalisade // the town's stockade
		}
		return furnCached(fmt.Sprint("fence", v, rotten), func() *Art {
			img := paintFenceN(v, rotten)
			return nativeArt(img.W/2, img.H-2, img)
		})
	case OGate:
		open := o.Stage == 1
		return furnCached(fmt.Sprint("gate", open), func() *Art { return nativeArt(8, 13, paintGateN(open)) })
	case OMews:
		return furnCached("mews", func() *Art { return nativeArt(12, 32, paintMewsN()) })
	case OLoft:
		return furnCached("loft", func() *Art { return nativeArt(9, 44, paintLoftN()) })
	case OFurnace:
		lit := o.Lit || o.Light > 0
		return furnCached(fmt.Sprint("furnace", lit), func() *Art {
			a := &Art{Native: true, OX: 16, OY: 35} // (the object's own rate flickers it)
			for f := 0; f < 3; f++ {
				a.Frames = append(a.Frames, paintFurnaceN(lit, f))
			}
			return a
		})
	case OLoom:
		return furnCached("loom", func() *Art { return nativeArt(9, 27, paintLoomN(clothRamps[1])) })
	}
	return nil
}

// candleLook: a candle where it really is (FIXES §21, §25): on a table's top
// if it stands on one, in a sconce on the wall if it's against the wall,
// otherwise on a tall iron stand on the floor. (They used to be drawn at
// one height wherever they were, so one put down in the middle of a room
// hung in the air.)
func (w *World) candleLook(o *Object) (*Art, float64) {
	if t := w.under(o); t != nil {
		a := furnCached(fmt.Sprint("candle", tableTop(t)), func() *Art {
			im := paintCandleN()
			return nativeArt(2, im.H-1+tableTop(t)+4, im)
		})
		return a, t.Y - o.Y + 1.5
	}
	m := o.Map
	if m != nil && m.In(o.TX, o.TY-1) && m.At(o.TX, o.TY-1) == TWall {
		return furnCached("sconce", func() *Art {
			im := paintSconceN()
			return nativeArt(4, im.H-1+12, im)
		}), 0
	}
	return furnCached("candlestand", func() *Art {
		im := paintCandleStandN()
		return nativeArt(4, im.H-2, im)
	}), 0
}

// under: the table (desk, counter) something stands on, if any.
func (w *World) under(o *Object) *Object {
	if o.Table != nil && !o.Table.Hidden && tableTop(o.Table) > 0 {
		return o.Table
	}
	if o.Map == nil {
		return nil
	}
	for _, t := range o.Map.Objects {
		if t == o || t.Hidden || tableTop(t) == 0 {
			continue
		}
		if o.TX >= t.TX && o.TX < t.TX+max(1, t.TW) && o.TY >= t.TY && o.TY < t.TY+max(1, t.TH) {
			return t
		}
	}
	return nil
}

// itemOnTable: something put down on a table, drawn on its top.
func itemOnTable(o, t *Object) *Art {
	id := ItemID(o.Var)
	return furnCached(fmt.Sprint("ontable", id, tableTop(t)), func() *Art {
		im := groundItemImg(id)
		return nativeArt(im.W/2, im.H-2+tableTop(t)+3, im)
	})
}

// tableRound: a round table (its old picture was an ellipse).
func (w *World) tableRound(o *Object) bool {
	img := o.Art.scaled().Frames[0]
	// the old round board left its top corners empty
	return img.At(1, 1)>>24 == 0 && img.At(img.W/2, 1)>>24 != 0
}

// tableTop: how far above its foot a piece's top surface is, in art
// pixels, for whatever stands on it.
func tableTop(o *Object) int {
	switch o.Kind {
	case OTable, OKnead, ODesk:
		return 11
	case OCounter:
		return 14
	}
	return 0
}

// ---------------------------------------------------------------------------
// Painting helpers

// faceBox: a front face, lit from the left: light down its left edge, shade
// down its right, dark along its foot.
func faceBox(m *Img, x, y, w, h int, r ramp6) {
	m.FillRect(x, y, w, h, r[rBase])
	m.VLine(x, y, y+h-1, r[rLight])
	m.VLine(x+w-1, y, y+h-1, r[rShade])
	m.HLine(x, x+w-1, y+h-1, r[rShade])
}

// topBox: a top surface seen from above: its back edge catching the light.
func topBox(m *Img, x, y, w, h int, r ramp6) {
	m.FillRect(x, y, w, h, r[rLight])
	m.HLine(x, x+w-1, y, r[rHi])
}

// floorShadow: a soft contact shadow on the floor, under a piece, only where
// nothing's painted.
func floorShadow(m *Img, x0, x1, y int) {
	for x := x0; x <= x1; x++ {
		for k, a := range []uint8{80, 45} {
			if m.In(x, y+k) && m.At(x, y+k)>>24 == 0 {
				m.Set(x, y+k, e.WithAlpha(0x1a1020, a))
			}
		}
	}
}

// grain: a few dark flecks along a board.
func grain(m *Img, x0, x1, y int, r ramp6, seed uint32) {
	for x := x0 + int(seed%3); x < x1; x += 4 + int(seed%3) {
		m.Set(x, y, r[rShade])
		seed = seed*1103515245 + 12345
	}
}

// ---------------------------------------------------------------------------
// The pieces

// paintChairN: a chair as seen from above and in front, facing the way
// whoever sits in it faces: the seat, the legs, the back and its rails.
func paintChairN(dir int, wd ramp6) *Img {
	m := e.NewImage(12, 21)
	switch dir {
	case DirDown:
		// facing us: the back stands behind the seat, its two posts and
		// rails above it; the seat's top and front; the front legs
		m.FillRect(1, 0, 2, 12, wd[rBase])
		m.FillRect(9, 0, 2, 12, wd[rShade])
		m.VLine(1, 0, 11, wd[rLight])
		for _, y := range []int{1, 4} {
			m.HLine(3, 8, y, wd[rBase])
			m.HLine(3, 8, y+1, wd[rShade])
		}
		m.HLine(1, 10, 0, wd[rHi])
		topBox(m, 1, 9, 10, 4, wd)
		faceBox(m, 1, 13, 10, 2, wd)
		m.FillRect(1, 15, 2, 5, wd[rBase])
		m.FillRect(9, 15, 2, 5, wd[rShade])
		m.FillRect(3, 15, 1, 3, wd[rDark]) // the back legs, in shadow
		m.FillRect(8, 15, 1, 3, wd[rDark])
	case DirUp:
		// facing away: the back is nearest us, its rails between two posts
		topBox(m, 1, 9, 10, 4, wd)
		m.FillRect(1, 2, 2, 18, wd[rBase])
		m.FillRect(9, 2, 2, 18, wd[rShade])
		m.VLine(1, 2, 19, wd[rLight])
		m.HLine(1, 10, 2, wd[rHi])
		for _, y := range []int{3, 7, 11} {
			m.HLine(3, 8, y, wd[rBase])
			m.HLine(3, 8, y+1, wd[rShade])
		}
		m.FillRect(3, 15, 1, 3, wd[rDark])
		m.FillRect(8, 15, 1, 3, wd[rDark])
	default:
		// side on, facing right (left is its mirror): the back up behind
		// the seat at the left, the seat's top, its legs
		topBox(m, 1, 9, 10, 4, wd)
		faceBox(m, 1, 13, 10, 2, wd)
		m.FillRect(1, 0, 2, 13, wd[rBase])
		m.VLine(1, 0, 12, wd[rLight])
		m.HLine(1, 2, 0, wd[rHi])
		m.FillRect(3, 2, 1, 7, wd[rShade]) // the back rails, end on
		m.FillRect(1, 15, 2, 5, wd[rBase])
		m.FillRect(9, 15, 2, 5, wd[rShade])
		m.FillRect(4, 15, 1, 3, wd[rDark])
		if dir == DirLeft {
			m = m.FlippedX()
		}
	}
	outlineRect(m, 0, 0, 12, 21, wd[rOut])
	floorShadow(m, 1, 10, 20)
	return m
}

// paintStoolN: a round seat on three legs.
func paintStoolN(wd ramp6) *Img {
	m := e.NewImage(11, 13)
	m.FillEllipse(1, 1, 9, 5, wd[rLight])
	m.HLine(3, 7, 1, wd[rHi])
	m.HLine(2, 8, 5, wd[rShade])
	m.FillRect(2, 6, 2, 5, wd[rBase])
	m.FillRect(7, 6, 2, 5, wd[rShade])
	m.FillRect(5, 6, 1, 4, wd[rDark])
	outlineRect(m, 0, 0, 11, 13, wd[rOut])
	floorShadow(m, 2, 8, 12)
	return m
}

// paintTableN: a table tw tiles wide: its top seen from above, the edge of
// the board, the apron, the legs.
func paintTableN(tw int, round bool, wd ramp6) *Img {
	W := tw*16 - 2
	if round {
		W = tw*16 + 4 // a round board overhangs its tile a little
	}
	H := 24
	m := e.NewImage(W, H)
	if round {
		// a round board seen from above at a slant: wide and low, its edge
		// showing in front, on a turned post with a cross foot
		th := max(8, W*11/20)
		m.FillRect(W/2-2, th, 4, 20-th, wd[rBase])
		m.VLine(W/2-2, th, 19, wd[rLight])
		m.VLine(W/2+1, th, 19, wd[rShade])
		m.HLine(W/2-5, W/2+4, 20, wd[rShade]) // the cross foot
		m.HLine(W/2-4, W/2+3, 19, wd[rBase])
		m.FillEllipse(0, 2, W, th, wd[rShade]) // the board's edge
		m.FillEllipse(0, 0, W, th, wd[rLight])
		m.FillEllipse(2, 1, W/2, th/3+1, wd[rHi])
		ringEllipse(m, float64(W)/2, float64(th)/2, float64(W)*0.3, float64(th)*0.3, wd[rBase])
	} else {
		// the top: boards running across, the far edge lit
		topBox(m, 0, 0, W, 11, wd)
		for y := 3; y < 11; y += 3 {
			m.HLine(0, W-1, y, wd[rBase])
			grain(m, 1, W-1, y-1, wd, uint32(y*7+W))
		}
		// the near edge of the board, and the apron under it
		m.HLine(0, W-1, 11, wd[rBase])
		m.HLine(0, W-1, 12, wd[rShade])
		m.FillRect(1, 13, W-2, 2, wd[rDark])
		// legs
		for _, x := range []int{1, W - 3} {
			m.FillRect(x, 13, 2, 9, wd[rBase])
			m.VLine(x+1, 13, 21, wd[rShade])
		}
		if W > 30 {
			m.FillRect(W/2-1, 15, 2, 1, wd[rDark]) // the stretcher
			m.HLine(3, W-4, 18, wd[rShade])
		}
		m.FillRect(3, 13, 1, 6, wd[rDark]) // the far legs, in shadow
		m.FillRect(W-4, 13, 1, 6, wd[rDark])
	}
	outlineRect(m, 0, 0, W, H, wd[rOut])
	floorShadow(m, 1, W-2, 22)
	return m
}

// paintBookshelfN: a tall case of shelves with books on them, every shelf
// different: tall and short, leaning, a gap, a pile laid flat.
func paintBookshelfN(seed uint32) *Img {
	wd := woodDark
	m := e.NewImage(16, 35)
	// the top, seen from above, and the frame
	topBox(m, 0, 0, 16, 2, wd)
	faceBox(m, 0, 2, 16, 31, wd)
	r := e.NewRand(uint64(seed)*977 + 5)
	for s := 0; s < 4; s++ {
		y := 3 + s*7
		m.FillRect(2, y, 12, 6, wd[rOut]) // the dark inside
		x := 2
		for x < 14 {
			c := clothRamps[r.Intn(len(clothRamps))]
			switch {
			case r.Chance(0.1) && x < 11:
				// a pile laid flat
				for k := 0; k < 3; k++ {
					m.HLine(x, x+2, y+5-k, c[rBase])
					c = clothRamps[r.Intn(len(clothRamps))]
				}
				x += 4
			case r.Chance(0.12):
				x++ // a gap
			default:
				w := 1 + r.Intn(2)
				h := 4 + r.Intn(2)
				if x+w > 14 {
					w = 14 - x
				}
				m.FillRect(x, y+6-h, w, h, c[rBase])
				m.VLine(x, y+6-h, y+5, c[rLight])
				m.Set(x, y+6-h+1, c[rHi]) // the lettering on its spine
				x += w
			}
		}
		m.HLine(1, 14, y+6, wd[rLight]) // the shelf's front edge
	}
	m.FillRect(1, 32, 14, 1, wd[rDark])
	outlineRect(m, 0, 0, 16, 35, wd[rOut])
	floorShadow(m, 1, 14, 33)
	return m
}

// paintShelfN: shelves of a shop or a pantry: jars and pots, sacks, bolts of
// cloth, tools, by what the shop keeps.
func paintShelfN(goods int, seed uint32) *Img {
	wd := woodPlain
	m := e.NewImage(16, 32)
	topBox(m, 0, 0, 16, 2, wd)
	faceBox(m, 0, 2, 16, 28, wd)
	r := e.NewRand(uint64(seed)*131 + uint64(goods))
	clay, glass := hueRamp(0xb4683a), ramp6{e.Hex(0x2a4a50), e.Hex(0x4a8a8a), e.Hex(0x7ab4ac), e.Hex(0xa8d8c8), e.Hex(0xd0f0e4), e.Hex(0xffffff)}
	sack := hueRamp(0xc8a86a)
	for s := 0; s < 3; s++ {
		y := 3 + s*9
		m.FillRect(2, y, 12, 8, wd[rOut])
		x := 2
		for x < 13 {
			switch goods % 3 {
			case 1: // bread and sacks of flour
				m.FillEllipse(x, y+4, 4, 4, sack[rBase])
				m.HLine(x+1, x+2, y+4, sack[rLight])
				x += 4
			case 2: // bolts of cloth
				c := clothRamps[r.Intn(len(clothRamps))]
				m.FillRect(x, y+3, 3, 5, c[rBase])
				m.VLine(x, y+3, y+7, c[rLight])
				x += 3
			default: // jars and pots
				c := clay
				if r.Chance(0.4) {
					c = glass
				}
				h := 3 + r.Intn(3)
				m.FillRect(x, y+8-h, 3, h, c[rBase])
				m.VLine(x, y+8-h, y+7, c[rLight])
				m.HLine(x, x+2, y+8-h, c[rShade]) // the rim
				x += 3 + r.Intn(2)
			}
		}
		m.HLine(1, 14, y+8, wd[rLight])
	}
	outlineRect(m, 0, 0, 16, 32, wd[rOut])
	floorShadow(m, 1, 14, 30)
	return m
}

// paintBarrelN: a barrel standing on its end: the round lid on top, the
// staves bellying out, two iron hoops; a water barrel shows water.
func paintBarrelN(water bool) *Img {
	wd := woodPlain
	m := e.NewImage(12, 17)
	// the body: a little wider at the middle
	for y := 3; y < 15; y++ {
		bulge := 0
		if y >= 5 && y <= 12 {
			bulge = 1
		}
		x0, x1 := 1-bulge, 10+bulge
		for x := x0; x <= x1; x++ {
			c := wd[rBase]
			switch {
			case x <= x0+1:
				c = wd[rLight]
			case x >= x1-1:
				c = wd[rShade]
			case (x-x0)%3 == 0:
				c = wd[rShade] // between the staves
			}
			m.Set(x+1, y, c)
		}
	}
	// hoops
	for _, y := range []int{5, 11} {
		for x := 1; x <= 12; x++ {
			if m.At(x, y)>>24 != 0 {
				c := ironRamp[rBase]
				if x < 4 {
					c = ironRamp[rLight]
				} else if x > 9 {
					c = ironRamp[rShade]
				}
				m.Set(x, y, c)
			}
		}
	}
	// the lid
	m.FillEllipse(1, 0, 10, 5, wd[rDark])
	if water {
		m.FillEllipse(2, 1, 8, 3, e.Hex(0x3a6aa0))
		m.HLine(4, 6, 2, e.Hex(0x8ab8e0))
	} else {
		m.FillEllipse(2, 1, 8, 3, wd[rLight])
		m.HLine(3, 8, 2, wd[rBase])
	}
	outlineRect(m, 0, 0, 12, 17, wd[rOut])
	floorShadow(m, 1, 11, 15)
	return m
}

// paintCrateN: a box of planks: its top, its front, a brace across.
func paintCrateN(v uint32) *Img {
	wd := woodPale
	m := e.NewImage(14, 16)
	topBox(m, 0, 0, 14, 5, wd)
	m.HLine(0, 13, 2, wd[rBase])
	faceBox(m, 0, 5, 14, 9, wd)
	for _, y := range []int{8, 11} {
		m.HLine(1, 12, y, wd[rShade])
	}
	if v%2 == 0 {
		// a diagonal brace
		for k := 0; k < 9; k++ {
			m.Set(1+k*12/8, 13-k, wd[rDark])
		}
	}
	m.VLine(1, 5, 13, wd[rLight])
	m.VLine(12, 5, 13, wd[rShade])
	outlineRect(m, 0, 0, 14, 16, wd[rOut])
	floorShadow(m, 1, 12, 14)
	return m
}

// paintChestN: a chest with a rounded lid, iron bands and a lock.
func paintChestN() *Img {
	wd := woodDark
	m := e.NewImage(16, 15)
	// the lid, curving
	m.FillRect(1, 1, 14, 5, wd[rLight])
	m.HLine(2, 13, 0, wd[rHi])
	m.HLine(1, 14, 5, wd[rShade])
	faceBox(m, 1, 6, 14, 7, wd)
	m.HLine(1, 14, 9, wd[rShade])
	for _, x := range []int{3, 12} {
		m.VLine(x, 0, 12, ironRamp[rBase])
		m.Set(x, 0, ironRamp[rLight])
	}
	m.FillRect(7, 5, 2, 3, brassRamp[rLight])
	m.Set(8, 7, brassRamp[rDark])
	outlineRect(m, 0, 0, 16, 15, wd[rOut])
	floorShadow(m, 1, 14, 13)
	return m
}

// paintWardrobeN: a tall cupboard: its cornice, two panelled doors, the
// handles, its feet.
func paintWardrobeN() *Img {
	wd := woodDark
	m := e.NewImage(16, 34)
	topBox(m, 0, 0, 16, 2, wd)
	m.FillRect(0, 2, 16, 2, wd[rBase]) // the cornice
	m.HLine(0, 15, 3, wd[rShade])
	faceBox(m, 1, 4, 14, 27, wd)
	for _, x := range []int{2, 9} {
		m.FillRect(x, 6, 5, 9, wd[rShade])
		m.FillRect(x+1, 7, 3, 7, wd[rBase])
		m.FillRect(x, 17, 5, 11, wd[rShade])
		m.FillRect(x+1, 18, 3, 9, wd[rBase])
	}
	m.VLine(8, 4, 30, wd[rDark]) // where the doors meet
	m.Set(7, 17, brassRamp[rLight])
	m.Set(9, 17, brassRamp[rLight])
	m.Set(1, 31, wd[rBase]) // feet
	m.Set(2, 31, wd[rBase])
	m.Set(13, 31, wd[rShade])
	m.Set(14, 31, wd[rShade])
	outlineRect(m, 0, 0, 16, 34, wd[rOut])
	floorShadow(m, 1, 14, 32)
	return m
}

// paintDeskN: a writing desk: its top with a book open, a candle and the
// ink; drawers in front.
func paintDeskN(tw int) *Img {
	wd := woodDark
	W := tw*16 - 2
	m := e.NewImage(W, 24)
	topBox(m, 0, 0, W, 11, wd)
	m.HLine(0, W-1, 5, wd[rBase])
	faceBox(m, 0, 11, W, 10, wd)
	// drawers
	for _, x := range []int{2, W - 10} {
		m.FillRect(x, 13, 8, 3, wd[rShade])
		m.Set(x+4, 14, brassRamp[rLight])
		m.FillRect(x, 17, 8, 3, wd[rShade])
		m.Set(x+4, 18, brassRamp[rLight])
	}
	// on top: an open book, a pot of ink and a quill, papers
	pg := e.Hex(0xf0e6c8)
	m.FillRect(W/2-5, 3, 5, 5, pg)
	m.FillRect(W/2+1, 3, 5, 5, pg)
	m.VLine(W/2, 3, 7, e.Hex(0x8a2a2a))
	for y := 4; y < 7; y++ {
		m.HLine(W/2-4, W/2-2, y, e.Hex(0xb0a080))
		m.HLine(W/2+2, W/2+4, y, e.Hex(0xb0a080))
	}
	m.FillRect(W-7, 4, 2, 2, e.Hex(0x1a1a2a))
	m.Set(W-5, 2, e.Hex(0xf0f0f0))
	m.Set(W-6, 3, e.Hex(0xd8d8d8))
	m.FillRect(3, 2, 6, 4, e.Hex(0xe6dcc0))
	m.HLine(4, 7, 3, e.Hex(0xb0a080))
	outlineRect(m, 0, 0, W, 24, wd[rOut])
	floorShadow(m, 1, W-2, 22)
	return m
}

// paintKegN: a keg on its side in a cradle, with a tap.
func paintKegN() *Img {
	wd := woodPlain
	m := e.NewImage(16, 17)
	m.FillRect(1, 12, 14, 3, woodDark[rBase]) // the cradle
	m.HLine(1, 14, 12, woodDark[rLight])
	m.FillEllipse(1, 2, 14, 12, wd[rBase])
	for _, x := range []int{4, 11} {
		m.VLine(x, 3, 12, ironRamp[rBase])
	}
	m.FillEllipse(5, 5, 6, 6, wd[rLight]) // the head, end on
	m.FillEllipse(6, 6, 4, 4, wd[rBase])
	m.FillRect(7, 10, 2, 3, brassRamp[rLight])
	outlineRect(m, 0, 0, 16, 17, wd[rOut])
	floorShadow(m, 1, 14, 15)
	return m
}

// paintCandleN: a candle in a pewter stick, lit.
func paintCandleN() *Img {
	m := e.NewImage(5, 11)
	m.Set(2, 0, e.Hex(0xfff0a0))
	m.Set(2, 1, e.Hex(0xffb040))
	m.Set(2, 2, e.Hex(0x3a2a1a)) // the wick
	m.FillRect(1, 3, 3, 5, e.Hex(0xf4ecd8))
	m.VLine(3, 3, 7, e.Hex(0xc8bca0))
	m.HLine(0, 4, 8, ironRamp[rLight])
	m.HLine(1, 3, 9, ironRamp[rBase])
	outlineRect(m, 0, 0, 5, 11, ironRamp[rOut])
	return m
}

// paintSconceN: a candle in an iron sconce, on the wall.
func paintSconceN() *Img {
	m := e.NewImage(9, 13)
	m.FillRect(3, 4, 3, 7, ironRamp[rShade]) // the back plate
	m.VLine(3, 4, 10, ironRamp[rLight])
	m.HLine(1, 7, 10, ironRamp[rBase]) // the drip tray
	m.Set(4, 0, e.Hex(0xfff0a0))
	m.Set(4, 1, e.Hex(0xffb040))
	m.Set(4, 2, e.Hex(0x3a2a1a))
	m.FillRect(3, 3, 3, 7, e.Hex(0xf4ecd8))
	m.VLine(5, 3, 9, e.Hex(0xc8bca0))
	outlineRect(m, 0, 0, 9, 13, ironRamp[rOut])
	return m
}

// paintCandleStandN: a tall iron candle stand on three feet.
func paintCandleStandN() *Img {
	m := e.NewImage(9, 26)
	m.Set(4, 0, e.Hex(0xfff0a0))
	m.Set(4, 1, e.Hex(0xffb040))
	m.Set(4, 2, e.Hex(0x3a2a1a))
	m.FillRect(3, 3, 3, 5, e.Hex(0xf4ecd8))
	m.VLine(5, 3, 7, e.Hex(0xc8bca0))
	m.HLine(1, 7, 8, ironRamp[rLight])
	m.VLine(4, 9, 21, ironRamp[rBase])
	m.VLine(3, 9, 21, ironRamp[rLight])
	m.HLine(1, 7, 22, ironRamp[rBase])
	m.Set(1, 23, ironRamp[rShade])
	m.Set(7, 23, ironRamp[rShade])
	outlineRect(m, 0, 0, 9, 26, ironRamp[rOut])
	floorShadow(m, 1, 7, 24)
	return m
}

// tableAhead: the table (desk, counter) right in front of someone, if any.
func (w *World) tableAhead(a *Actor) *Object {
	if a.Map == nil {
		return nil
	}
	dx, dy := dirVec(a.Dir)
	tx, ty := int(a.X+dx*TS*0.8)/TS, int(a.Y+dy*TS*0.8)/TS
	for _, t := range a.Map.Objects {
		if t.Hidden || tableTop(t) == 0 {
			continue
		}
		if tx >= t.TX && tx < t.TX+max(1, t.TW) && ty >= t.TY && ty < t.TY+max(1, t.TH) {
			return t
		}
	}
	return nil
}

// putOnTable: something set down on a table's top (FIXES §21): it lies on
// the table, drawn on its top at the table's height, side by side with
// whatever's already there, and picked up from beside the table.
func (w *World) putOnTable(t *Object, id ItemID, n int) *Object {
	k := 0
	for _, o := range t.Map.Objects {
		if o.Kind == OItem && !o.Hidden && o.Table == t {
			if ItemID(o.Var) == id && id != IJournal {
				o.Stage += n
				return o
			}
			k++
		}
	}
	tw := max(1, t.TW)
	slots := max(1, tw*2)
	x := t.X - float64(tw*TS)/2 + float64(TS)/4 + float64(k%slots)*float64(TS)/2
	y := t.Y - 2 - float64(k/slots%2)*6
	o := &Object{Kind: OItem, Map: t.Map, X: x, Y: y, TX: int(x) / TS, TY: int(y) / TS, Bld: t.Bld, Var: int(id), Stage: n, Table: t}
	o.Art = single(groundItemImg(id), 8, 12)
	o.Name = Items[id].Name
	return w.AddObject(o)
}

// flames: a fire's tongues, in a box, by frame.
func flames(m *Img, x0, x1, base, tall, frame int) {
	for i, x := 0, x0; x <= x1; i, x = i+1, x+3 {
		h := tall/2 + (frame*5+i*7)%(tall/2+1)
		for y := 0; y < h; y++ {
			w := max(1, (h-y)/3)
			c := e.Hex(0xe0501a)
			switch {
			case y > h*2/3:
				c = e.Hex(0xffe070)
			case y > h/3:
				c = e.Hex(0xffa030)
			}
			m.HLine(x-w/2, x+w/2, base-y, c)
		}
	}
}

// stoneCourses: dressed stone, laid in courses, lit from the left.
func stoneCourses(m *Img, x0, y0, w, h int, r ramp6) {
	for y := y0; y < y0+h; y++ {
		row := (y - y0) / 4
		for x := x0; x < x0+w; x++ {
			c := r[rBase]
			lx := (x - x0 + (row%2)*4) % 8
			switch {
			case (y-y0)%4 == 3 || lx == 7:
				c = r[rShade]
			case (y-y0)%4 == 0 || lx == 0:
				c = r[rLight]
			}
			m.Set(x, y, c)
		}
	}
}

var stoneRamp = ramp6{e.Hex(0x2e2630), e.Hex(0x4e4650), e.Hex(0x6e6870), e.Hex(0x948e8c), e.Hex(0xb8b2aa), e.Hex(0xd8d2c8)}
var brickRamp = hueRamp(0xa85a3e)

// paintHearthN: a stone fireplace with a timber mantel, a fire burning.
func paintHearthN(frame int) *Img {
	m := e.NewImage(34, 39)
	stoneCourses(m, 1, 0, 32, 37, stoneRamp)
	// the mantel beam
	m.FillRect(0, 17, 34, 3, woodDark[rBase])
	m.HLine(0, 33, 17, woodDark[rLight])
	m.HLine(0, 33, 19, woodDark[rShade])
	// the fire's mouth: an arch, sooty inside
	for y := 21; y < 36; y++ {
		x0, x1 := 7, 26
		if y < 24 {
			x0, x1 = 9+(24-y), 24-(24-y)
		}
		m.HLine(x0, x1, y, e.Hex(0x1a1214))
	}
	m.HLine(7, 26, 35, e.Hex(0x3a2420)) // the hearth stone
	// logs and the fire
	m.HLine(10, 23, 34, woodDark[rBase])
	m.HLine(12, 21, 33, woodDark[rShade])
	flames(m, 11, 22, 32, 9, frame)
	// a pot hanging on its hook
	m.VLine(17, 21, 24, ironRamp[rShade])
	m.FillEllipse(14, 24, 7, 5, ironRamp[rDark])
	m.HLine(15, 19, 24, ironRamp[rBase])
	outlineRect(m, 0, 0, 34, 39, stoneRamp[rOut])
	floorShadow(m, 1, 32, 37)
	return m
}

// paintStoveN: an iron cooking stove, its fire door glowing when lit, a
// pot on top.
func paintStoveN(lit bool) *Img {
	m := e.NewImage(18, 24)
	// the top, seen from above, with a pot on it
	topBox(m, 0, 6, 18, 4, ironRamp)
	faceBox(m, 0, 10, 18, 11, ironRamp)
	m.FillEllipse(4, 1, 10, 7, e.Hex(0x5a4a44))
	m.FillEllipse(5, 1, 8, 3, e.Hex(0xc0703a))
	// the fire door
	m.FillRect(4, 13, 10, 5, ironRamp[rOut])
	if lit {
		m.FillRect(5, 14, 8, 3, e.Hex(0xff8a30))
		m.HLine(6, 11, 15, e.Hex(0xffd060))
	}
	m.FillRect(1, 21, 2, 2, ironRamp[rDark])
	m.FillRect(15, 21, 2, 2, ironRamp[rDark])
	outlineRect(m, 0, 0, 18, 24, ironRamp[rOut])
	floorShadow(m, 1, 16, 22)
	return m
}

// paintOvenN: a domed brick bread oven, fire in its mouth.
func paintOvenN(lit bool) *Img {
	m := e.NewImage(30, 30)
	m.FillEllipse(1, 1, 28, 30, brickRamp[rBase])
	for y := 0; y < 30; y++ {
		for x := 0; x < 30; x++ {
			if m.At(x, y)>>24 == 0 {
				continue
			}
			row := y / 3
			if y%3 == 2 || (x+row%2*3)%6 == 0 {
				m.Set(x, y, brickRamp[rShade])
			} else if x < 9 && y < 18 {
				m.Set(x, y, brickRamp[rLight])
			}
		}
	}
	m.FillRect(4, 23, 22, 5, stoneRamp[rBase]) // the stone footing
	m.HLine(4, 25, 23, stoneRamp[rLight])
	m.FillEllipse(9, 13, 12, 11, e.Hex(0x1a1214))
	if lit {
		m.FillEllipse(11, 18, 8, 5, e.Hex(0xff8a30))
		m.HLine(13, 16, 20, e.Hex(0xffd060))
	}
	outlineRect(m, 0, 0, 30, 30, brickRamp[rOut])
	floorShadow(m, 2, 27, 28)
	return m
}

// paintCounterN: a shop or tavern counter: its top, the panelled front.
func paintCounterN(tw int) *Img {
	wd := woodPlain
	W := tw * 16
	m := e.NewImage(W, 24)
	topBox(m, 0, 0, W, 8, woodPale)
	m.HLine(0, W-1, 4, woodPale[rBase])
	faceBox(m, 0, 8, W, 14, wd)
	m.HLine(0, W-1, 8, wd[rDark])
	for x := 5; x < W-3; x += 8 {
		m.FillRect(x-3, 11, 6, 8, wd[rShade])
		m.FillRect(x-2, 12, 4, 6, wd[rBase])
	}
	outlineRect(m, 0, 0, W, 24, wd[rOut])
	floorShadow(m, 1, W-2, 22)
	return m
}

// paintBarsN: a cell's iron grille: a top rail seen from above, round bars
// lit down their left sides, a rail across the middle, set into a stone
// sill (FIXES §24: a cell's bars, drawn as bars at the one scale).
func paintBarsN() *Img {
	m := e.NewImage(16, 29)
	topBox(m, 0, 0, 16, 2, ironRamp)
	m.HLine(0, 15, 2, ironRamp[rShade])
	for x := 1; x < 16; x += 3 {
		m.VLine(x, 3, 26, ironRamp[rBase])
		m.VLine(x+1, 3, 26, ironRamp[rShade])
		m.Set(x, 4, ironRamp[rHi])
	}
	m.HLine(0, 15, 14, ironRamp[rBase])
	m.HLine(0, 15, 15, ironRamp[rShade])
	m.FillRect(0, 26, 16, 2, stoneRamp[rBase]) // the sill
	m.HLine(0, 15, 26, stoneRamp[rLight])
	outlineRect(m, 0, 0, 16, 29, ironRamp[rOut])
	return m
}
