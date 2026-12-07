package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// The overworld is a handcrafted village (Thistledown) surrounded by seeded,
// procedurally generated wilderness. Interiors share the overworld map
// (roofs fade away when you step inside); upper floors and the mine are
// separate maps joined by portals.

const (
	OverW = 112
	OverH = 84
)

func (w *World) put(m *Map, k ObjKind, tx, ty, tw, th int, art *Art) *Object {
	o := &Object{Kind: k, Map: m, TX: tx, TY: ty, TW: tw, TH: th, Art: art, Bld: -1}
	fw, fh := tw, th
	if fw == 0 {
		fw = 1
	}
	if fh == 0 {
		fh = 1
	}
	o.X = float64(tx*TS) + float64(fw*TS)/2
	o.Y = float64((ty + fh) * TS)
	if m.In(tx, ty) {
		o.Bld = m.BldAt(tx, ty)
	}
	return w.AddObject(o)
}

func (o *Object) addSpot(dx, dy float64, dir int, k SpotKind) *Object {
	o.Spots = append(o.Spots, &Spot{DX: dx, DY: dy, Dir: dir, Kind: k})
	return o
}

// useBelow adds a standing work spot on the tile below an object.
func (o *Object) useBelow() *Object { return o.addSpot(0, 14, DirUp, SpUse) }

// ---------------------------------------------------------------------------

func (w *World) addBuilding(m *Map, name string, kind BKind, x, y, bw, bh int, doors, windows, backWin []int, st BStyle) *Building {
	b := &Building{ID: len(w.Buildings), Name: name, Kind: kind, Map: m, X: x, Y: y, W: bw, H: bh, Doors: doors, Windows: windows, BackWindows: backWin, Style: st,
		Stock: map[ItemID]int{}, StockTarget: map[ItemID]int{}}
	b.DoorOpen = make([]float64, len(doors))
	w.Buildings = append(w.Buildings, b)
	floor := TFloorWood
	if kind == BChapel || kind == BWarden || kind == BForge {
		floor = TFloorStone
	}
	for yy := y; yy < y+bh; yy++ {
		for xx := x; xx < x+bw; xx++ {
			t := floor
			if yy <= y+1 || xx == x || xx == x+bw-1 || yy == y+bh-1 {
				t = TWall
			}
			m.Set(xx, yy, t)
			m.Bld[yy*m.W+xx] = int16(b.ID)
		}
	}
	for _, d := range doors {
		m.Set(x+d, y+bh-1, TDoorway)
	}
	if m.FloorStyle == nil {
		m.FloorStyle = map[int16]uint8{}
	}
	m.FloorStyle[int16(b.ID)] = floorStyleFor(kind, b.ID)
	b.Ext = PaintExteriorDS(bw, bh, doors, windows, st, false)
	b.BackWall = PaintBackWallDS(bw-2, st, backWin)
	b.BackNative = true
	return b
}

func styleFor(seed uint32, wall int, wallC, roofC uint32, roof int) BStyle {
	// inside: plaster over a panelled dado, plaster between dark timbers,
	// whitewashed stone, or panelled throughout (FIXES §30)
	inner, innerC := 0, uint32(0xe8dcc0)
	switch seed % 5 {
	case 1, 4:
		inner, innerC = 4, 0xece2c8
	case 2:
		inner, innerC = 2, 0xd4cec2
	case 3:
		inner, innerC = 1, 0xb08458
	}
	return BStyle{Wall: wall, WallC: wallC, TrimC: 0x5a3a24, Roof: roof, RoofC: roofC, Facade: 2, Chimney: -1, Seed: seed, Inner: inner, InnerC: innerC}
}

// GenerateWorld builds Thistledown, its interiors, the tavern's upper floor,
// and the old mine.
// resetWorldCaches lets go of everything cached against the last world's
// maps, buildings and art (a load or a new game makes a fresh world; the
// old one would otherwise be kept alive by these caches, a few hundred
// megabytes each time).
func resetWorldCaches() {
	scratch = map[*Map]*pathScratch{}
	halfCache = map[*Img]*Img{}
	backWallCache = map[*Building]*Img{}
	appleOverlays = map[*Art]*Img{}
	resetInventionGlobals()
}

func GenerateWorld(seed uint64) *World {
	resetWorldCaches()
	w := &World{Seed: seed, Rng: e.NewRand(seed), ByName: map[string]*Actor{}, DayLen: 24 * 60, BodyPace: 2}
	w.Cond, pendingConditions = pendingConditions, DefaultConditions() // the kind of world asked for (worldcond.go)
	w.Weather = NewWeather()
	w.Crime = &CrimeState{}
	w.Admin = &AdminState{}
	w.Survival = 1
	m := NewMap("over", "Thistledown", OverW, OverH, TGrass)
	m.Seed = uint32(seed)
	w.Over = m
	w.AddMap(m)
	sd := uint32(seed)

	// --- terrain: plateau, cliffs and stairs to the chapel
	for y := 3; y <= 19; y++ {
		for x := 56; x <= 97; x++ {
			m.Set(x, y, TPlateau)
			m.Height[y*m.W+x] = 1
		}
	}
	for x := 56; x <= 97; x++ {
		m.Set(x, 20, TCliff)
		m.Set(x, 21, TCliff)
	}
	for y := 3; y <= 21; y++ {
		m.Set(55, y, TCliff)
		m.Set(98, y, TCliff)
	}
	for x := 55; x <= 98; x++ {
		m.Set(x, 2, TCliff)
	}
	for _, x := range []int{60, 61} {
		m.Set(x, 20, TStairs)
		m.Set(x, 21, TStairs)
	}
	// mine mouth in the cliff
	m.Set(90, 21, TCave)
	m.Set(90, 20, TCliff)

	// --- river Wend with a bridge on the main road
	for y := 0; y < OverH; y++ {
		cx := 17.0 + 3*math.Sin(float64(y)/9) + 1.5*math.Sin(float64(y)/4.3+1)
		for x := 0; x < 30; x++ {
			d := math.Abs(float64(x) + 0.5 - cx)
			if d < 1.2 {
				m.Set(x, y, TDeep)
			} else if d < 2.6 {
				m.Set(x, y, TWater)
			} else if d < 3.3 && m.At(x, y) == TGrass {
				m.Set(x, y, TSand)
			}
		}
	}

	// --- roads
	for x := 0; x < OverW; x++ {
		for _, y := range []int{45, 46} {
			if m.At(x, y).IsWater() || m.At(x, y) == TSand {
				m.Set(x, y, TBridge)
			} else {
				m.Set(x, y, TDirt)
			}
		}
		if m.At(x, 44).IsWater() {
			m.Set(x, 44, TBridge)
			m.Set(x, 47, TBridge)
		}
	}
	for y := 22; y < OverH; y++ {
		for _, x := range []int{60, 61} {
			if m.At(x, y) == TGrass {
				m.Set(x, y, TDirt)
			}
		}
	}
	for y := 4; y < 20; y++ {
		m.Set(60, y, TCobble)
		m.Set(61, y, TCobble)
	}
	// market square
	m.Fill(48, 38, 24, 15, TCobble)
	// road to the mine
	for x := 62; x <= 90; x++ {
		if m.At(x, 23) == TGrass {
			m.Set(x, 23, TDirt)
		}
	}
	m.Fill(90, 22, 1, 1, TDirt)

	// --- buildings
	tav := w.addBuilding(m, "The Gilded Kettle", BTavern, 48, 26, 12, 10, []int{5, 6}, []int{1, 3, 8, 10}, []int{4, 7},
		BStyle{Wall: 0, WallC: 0xeadfc4, TrimC: 0x5a3a24, Roof: 0, RoofC: 0xb4503c, Facade: 3, Chimney: 2, Sign: SignMug, Shutters: 0x3c6e5a, Flowers: true, Lanterns: true, Inner: 1, InnerC: 0xa8784a, Seed: sd + 1})
	tav.Public, tav.OpenFrom, tav.OpenTo = true, 9, 1
	bak := w.addBuilding(m, "Hettie's Ovens", BBakery, 34, 29, 9, 8, []int{4}, []int{1, 7}, []int{5},
		BStyle{Wall: 3, WallC: 0xc0705a, Roof: 1, RoofC: 0xd0a85a, Facade: 2, Chimney: 1, Sign: SignBread, Flowers: true, Inner: 3, InnerC: 0xb8664a, Seed: sd + 2})
	bak.Public, bak.OpenFrom, bak.OpenTo = true, 7, 15
	forge := w.addBuilding(m, "Ironvale Smithy", BForge, 72, 30, 9, 8, []int{2}, []int{5, 7}, nil,
		BStyle{Wall: 1, WallC: 0x9a948a, Roof: 2, RoofC: 0x5a6274, Facade: 2, Chimney: 1, Sign: SignAnvil, Inner: 2, InnerC: 0x8a847c, Seed: sd + 3})
	forge.Public, forge.OpenFrom, forge.OpenTo = true, 8, 18
	store := w.addBuilding(m, "Oswin's Goods", BStore, 64, 26, 8, 8, []int{3}, []int{1, 6}, []int{2},
		BStyle{Wall: 2, WallC: 0x9a6e48, Roof: 0, RoofC: 0x3c5a8a, Facade: 2, Chimney: -1, Sign: SignCoin, Shutters: 0xc8a040, Lanterns: true, Inner: 1, InnerC: 0xb08458, Seed: sd + 4})
	store.Public, store.OpenFrom, store.OpenTo = true, 8, 18
	chapel := w.addBuilding(m, "Chapel of the Dawn", BChapel, 64, 6, 10, 10, []int{4, 5}, []int{1, 8}, []int{2, 6},
		BStyle{Wall: 1, WallC: 0xd8d2c4, Roof: 2, RoofC: 0x4a5670, Facade: 3, Chimney: -1, Sign: 0, Tower: true, Inner: 2, InnerC: 0xc8c2b4, Seed: sd + 5})
	chapel.Public, chapel.OpenFrom, chapel.OpenTo = true, 6, 21
	lib := w.addBuilding(m, "Venn Archive", BLibrary, 40, 17, 9, 8, []int{3}, []int{1, 7}, []int{2, 5},
		BStyle{Wall: 1, WallC: 0xb8b0a0, Roof: 2, RoofC: 0x6a3a5a, Facade: 2, Chimney: 6, Sign: SignBook, Shutters: 0x5a3a6a, Inner: 1, InnerC: 0x8a5a3a, Seed: sd + 6})
	lib.Public, lib.OpenFrom, lib.OpenTo = true, 9, 18
	post := w.addBuilding(m, "Warden Post", BWarden, 86, 36, 10, 8, []int{4, 5}, []int{1, 8}, []int{3},
		BStyle{Wall: 1, WallC: 0xa8a090, Roof: 0, RoofC: 0x3c6eb8, Facade: 2, Chimney: 8, Sign: SignShield, Lanterns: true, Inner: 2, InnerC: 0x9a948a, Seed: sd + 7})
	post.Public, post.OpenFrom, post.OpenTo = true, 0, 24
	bram := w.addBuilding(m, "Ironvale House", BHouse, 82, 24, 8, 7, []int{4}, []int{1, 6}, []int{2},
		BStyle{Wall: 0, WallC: 0xf0e6cc, TrimC: 0x6a4a2e, Roof: 0, RoofC: 0x8a5a3a, Facade: 2, Chimney: 5, Shutters: 0xb83c3c, Flowers: true, Inner: 4, InnerC: 0xf0e0c0, Seed: sd + 8})
	nan := w.addBuilding(m, "Fairweather Cottage", BHouse, 64, 56, 7, 6, []int{3}, []int{1, 5}, []int{2},
		BStyle{Wall: 0, WallC: 0xf4ead8, TrimC: 0x5a3a24, Roof: 1, RoofC: 0xc8a050, Facade: 2, Chimney: 1, Shutters: 0x6a9ac0, Flowers: true, InnerC: 0xf4e4d4, Seed: sd + 9})
	farm := w.addBuilding(m, "Barrow Farmhouse", BFarmhouse, 24, 54, 8, 7, []int{4}, []int{1, 6}, []int{3},
		BStyle{Wall: 2, WallC: 0xa87a4a, Roof: 1, RoofC: 0xc09a4a, Facade: 2, Chimney: 2, Shutters: 0x4a7a3a, InnerC: 0xc89a68, Inner: 1, Seed: sd + 10})
	wen := w.addBuilding(m, "Wen's Cottage", BHouse, 6, 36, 6, 6, []int{2}, []int{4}, []int{1},
		BStyle{Wall: 2, WallC: 0x7a8a8a, Roof: 1, RoofC: 0xb09050, Facade: 2, Chimney: 3, Shutters: 0x3a6a9a, Inner: 2, InnerC: 0xd8d2c6, Seed: sd + 11})
	cabin := w.addBuilding(m, "Ashby Cabin", BCabin, 28, 10, 7, 6, []int{3}, []int{1, 5}, []int{2},
		BStyle{Wall: 2, WallC: 0x8a5a32, Roof: 0, RoofC: 0x4a6a3a, Facade: 2, Chimney: 5, InnerC: 0x9a6a3a, Inner: 1, Seed: sd + 12})
	empty := w.addBuilding(m, "Vacant Cottage", BHouse, 74, 56, 7, 6, []int{3}, []int{1, 5}, []int{2},
		BStyle{Wall: 0, WallC: 0xe0d8c8, TrimC: 0x4a3a2a, Roof: 0, RoofC: 0x7a6a5a, Facade: 2, Chimney: 1, Inner: 4, InnerC: 0xd8ccb8, Seed: sd + 13})
	empty.Locked = true

	// --- tavern upstairs
	up := NewMap("kettle_up", "The Gilded Kettle — rooms", 14, 11, TVoid)
	up.Indoor = true
	w.AddMap(up)
	upb := w.addBuilding(up, "The Gilded Kettle — rooms", BTavern, 1, 0, 12, 10, nil, nil, []int{1, 4, 7},
		BStyle{Wall: 0, WallC: 0xeadfc4, TrimC: 0x5a3a24, Roof: 0, RoofC: 0xb4503c, Facade: 2, Chimney: -1, Inner: 1, InnerC: 0xa8784a, Seed: sd + 21})
	upb.Public = false
	tav.Upstairs = up
	for _, x := range []int{4, 7, 10} {
		up.Set(x, 2, TWall)
		up.Set(x, 3, TWall)
		up.Set(x, 4, TWall)
	}

	// --- mine
	mine := w.genMine(sd + 31)

	// --- furnishing -------------------------------------------------------
	w.furnishTavern(m, tav, up, upb)
	w.furnishBakery(m, bak)
	w.furnishForge(m, forge)
	w.furnishStore(m, store)
	w.furnishChapel(m, chapel)
	w.furnishLibrary(m, lib)
	w.furnishWarden(m, post)
	w.furnishHouse(m, bram, [][3]int{{83, 26, 2}, {88, 26, 1}}, 86, 26, 87, 26, 85, 29, 0x7a4ab0)
	w.furnishHouse(m, nan, [][3]int{{65, 58, 1}, {69, 58, 1}}, 67, 58, 68, 58, 67, 60, 0x6a9ac0)
	w.furnishHouse(m, farm, [][3]int{{25, 56, 1}}, 27, 56, 30, 56, 28, 58, 0x5a8a3a)
	w.furnishHouse(m, wen, [][3]int{{7, 38, 1}}, 10, 38, 9, 38, 9, 40, 0x3a6a9a)
	w.furnishHouse(m, cabin, [][3]int{{29, 12, 1}}, 33, 12, 32, 12, 32, 14, 0x8a3a2a)
	w.furnishHouse(m, empty, [][3]int{{65 + 10, 58, 1}}, 77, 58, 78, 58, 77, 60, 0x9a9a9a)

	// --- portals
	m.Portals = append(m.Portals, &Portal{From: m, TX: 90, TY: 21, To: mine, ToX: 6, ToY: 3, Dir: DirDown, Name: "Old Mine"})
	mine.Portals = append(mine.Portals, &Portal{From: mine, TX: 6, TY: 2, To: m, ToX: 90, ToY: 22, Dir: DirDown, Name: "Thistledown"})
	cave := w.put(m, OCave, 89, 20, 0, 0, single(PaintCaveEntrance(), 32, 58))
	cave.X, cave.Y = 90*TS+16, 22*TS
	cave.Flat = false
	cave.SortDY = -40

	// --- outdoor props: square, roads, yards
	w.decorateSquare(m)
	w.decorateYards(m, forge, post, farm, wen, cabin, chapel)
	for _, b := range w.Buildings {
		if b.Map == m && len(b.Doors) > 0 {
			ox, oy := b.Outside()
			w.autoPath(m, ox, oy)
			for _, d := range b.Doors[1:] {
				w.autoPath(m, b.X+d, b.Y+b.H)
			}
		}
	}
	w.autoPath(m, 90, 22)
	w.wilderness(m, sd)

	w.GenerateHistory()
	w.placeRuins(m)
	w.placeWorkbenches(m)
	w.placeRelics(m, w.Maps["mine"])
	w.genBarrows(m, uint32(seed)+77)
	w.reshapeSquare(m)
	w.tidyBanks(m)
	w.plantMeadows(m)
	w.applySeason(true)
	w.openLedgers()
	w.spawnStrays(m)
	w.placeFarmHens(m)
	w.placeBoats(m)
	w.placeCart(m)
	w.placeAllotment(m)
	w.spawnForage()
	w.placeWashingLines(w.Over) // last, so nothing generated before it changes
	w.placeFarmSheep(w.Over)
	w.placeHayMeadow(w.Over)
	w.applyHay()
	w.noteWaters()
	w.notePlain()
	w.ecoDay()
	w.sinkFinds() // the country's animals, and the valley's share of them on the map
	w.wildFindsDay()
	w.placePrivies()
	w.placeLoft()
	w.initPigeons()
	return w
}

// autoPath lays a dirt path from a door to the nearest existing road.
func (w *World) autoPath(m *Map, sx, sy int) {
	if !m.In(sx, sy) {
		return
	}
	if t := m.At(sx, sy); t == TDirt || t == TCobble || t == TBridge {
		return
	}
	type q struct{ x, y int }
	prev := map[int]int{}
	start := sy*m.W + sx
	prev[start] = -1
	queue := []q{{sx, sy}}
	goal := -1
	for len(queue) > 0 && goal < 0 {
		c := queue[0]
		queue = queue[1:]
		for _, d := range [][2]int{{0, 1}, {1, 0}, {-1, 0}, {0, -1}} {
			nx, ny := c.x+d[0], c.y+d[1]
			if !m.In(nx, ny) {
				continue
			}
			i := ny*m.W + nx
			if _, ok := prev[i]; ok {
				continue
			}
			t := m.At(nx, ny)
			if t == TDirt || t == TCobble || t == TBridge {
				prev[i] = c.y*m.W + c.x
				goal = i
				break
			}
			if t != TGrass && t != TPlateau && t != TSand || m.Bld[i] >= 0 {
				continue
			}
			prev[i] = c.y*m.W + c.x
			queue = append(queue, q{nx, ny})
		}
	}
	if goal < 0 {
		return
	}
	for i := prev[goal]; i >= 0; i = prev[i] {
		x, y := i%m.W, i/m.W
		if m.At(x, y) == TGrass || m.At(x, y) == TPlateau || m.At(x, y) == TSand {
			m.Set(x, y, TDirt)
		}
	}
}

// ---------------------------------------------------------------------------
// Furniture helpers

func (w *World) bed(m *Map, tx, ty int, double bool, col uint32) *Object {
	base, blanket := PaintBed(col, double)
	// separate base from blanket for occupant layering
	baseOnly := e.NewImage(base.W, base.H)
	for i, c := range base.Pix {
		if blanket.Pix[i]>>24 == 0 {
			baseOnly.Pix[i] = c
		}
	}
	tw := 1
	if double {
		tw = 2
	}
	o := w.put(m, OBed, tx, ty, tw, 2, single(baseOnly, base.W/2, 57))
	o.Over = blanket
	o.SortDY = -52
	if double {
		o.addSpot(-12, -15, DirDown, SpSleep).addSpot(12, -15, DirDown, SpSleep)
	} else {
		o.addSpot(0, -15, DirDown, SpSleep)
	}
	return o
}

func (w *World) chair(m *Map, tx, ty, dir int, table *Object) *Object {
	img := PaintChair(dir)
	o := w.put(m, OChair, tx, ty, 0, 0, single(img, 11, 30))
	o.Y -= 4
	switch dir {
	case DirUp:
		o.SortDY = 6
		o.addSpot(0, -2, DirUp, SpSit)
	case DirDown:
		o.SortDY = -8
		o.addSpot(0, 0, DirDown, SpSit)
	default:
		o.SortDY = -2
		o.addSpot(0, -1, dir, SpSit)
	}
	o.Table = table
	return o
}

func (w *World) table(m *Map, tx, ty, tw int, round bool) *Object {
	img := PaintTable(tw*TS-4, round)
	return w.put(m, OTable, tx, ty, tw, 1, single(img, img.W/2, 38))
}

func (w *World) counter(m *Map, kind ObjKind, tx, ty, tw int) *Object {
	img := PaintCounter(tw*TS, 0xc89464)
	o := w.put(m, kind, tx, ty, tw, 1, single(img, img.W/2, 38))
	o.addSpot(0, -38, DirDown, SpKeeper)
	for i := 0; i < tw; i++ {
		o.addSpot(float64(i*TS-(tw-1)*TS/2), 14, DirUp, SpCustomer)
	}
	return o
}

func (w *World) container(m *Map, kind ObjKind, tx, ty int, img *Img, items map[ItemID]int) *Object {
	o := w.put(m, kind, tx, ty, 1, 1, single(img, img.W/2, img.H-2))
	o.Items = items
	o.useBelow()
	return o
}

func (w *World) wallLamp(m *Map, tx, ty int) *Object {
	o := w.put(m, OCandle, tx, ty, 0, 0, single(PaintCandle(), 6, 29))
	o.Light, o.LightC = 70, 0xffc070
	o.Lit = true
	return o
}

func (w *World) furnishTavern(m *Map, b *Building, up *Map, upb *Building) {
	h := w.put(m, OHearth, 50, 28, 2, 1, &Art{Frames: []*Img{PaintHearth(0, true), PaintHearth(1, true), PaintHearth(2, true)}, OX: 34, OY: 74})
	h.Lit, h.Light, h.LightC, h.AnimRate = true, 120, 0xff9a40, 6
	h.useBelow()
	c := w.counter(m, OCounter, 55, 30, 4)
	c.Name = "Bar"
	for _, x := range []int{56, 57} {
		k := w.put(m, OKeg, x, 28, 1, 1, single(PaintKeg(), 14, 29))
		k.useBelow()
	}
	w.put(m, OShelf, 58, 28, 1, 1, single(PaintShelf(0, 3), 17, 57))
	stage := w.put(m, ORug, 52, 28, 0, 0, single(PaintRug(0x8a2a3a, 60, 40), 30, 38))
	stage.Flat = true
	stage.X += 16
	st := w.put(m, OStage, 53, 28, 0, 0, nil)
	st.addSpot(0, -6, DirDown, SpUse)
	for _, p := range [][2]int{{51, 30}, {51, 33}, {55, 33}} {
		t := w.table(m, p[0], p[1], 1, true)
		w.chair(m, p[0]-1, p[1], DirRight, t)
		w.chair(m, p[0]+1, p[1], DirLeft, t)
	}
	for _, x := range []int{56, 57} {
		s := w.put(m, OStool, x, 31, 0, 0, single(PaintStool(), 9, 19))
		s.addSpot(0, -6, DirUp, SpSit)
		s.Table = c
	}
	w.container(m, OPantry, 57, 32, PaintBarrel(false), map[ItemID]int{IFish: 4, ICarrot: 6, ICabbage: 3})
	stove := w.put(m, OStove, 58, 32, 1, 1, single(PaintStove(0), 18, 46))
	stove.Lit, stove.Light, stove.LightC, stove.Steam = true, 50, 0xff8a30, true
	stove.useBelow()
	w.wallLamp(m, 54, 28)
	w.wallLamp(m, 49, 33)
	pl := w.put(m, OPlant, 49, 30, 0, 0, single(PaintPlant(), 9, 25))
	_ = pl
	// stairs to the rooms upstairs
	sobj := w.put(m, OStairs, 49, 28, 1, 0, single(PaintStairsUp(), 17, 54))
	sobj.TW = 0
	sobj.SortDY = -30
	m.Portals = append(m.Portals, &Portal{From: m, TX: 49, TY: 28, To: up, ToX: 6, ToY: 7, Dir: DirUp, Name: "Upstairs"})
	b.Stock[IAle], b.StockTarget[IAle] = 30, 30
	b.Stock[IStew], b.StockTarget[IStew] = 6, 12
	w.seedKegs(b, true)
	b.Stock[IBread], b.StockTarget[IBread] = 2, 4

	// upstairs rooms: Marta, Pip, Lark, guest (player)
	cols := []uint32{0xb83c3c, 0x3c6eb8, 0x3aa0a8, 0x5a8a3a}
	for i, x := range []int{2, 5, 8, 11} {
		w.bed(up, x, 2, false, cols[i])
	}
	for _, x := range []int{3, 6, 9} {
		w.container(up, OChest, x, 3, PaintChest(), map[ItemID]int{})
	}
	w.put(up, OWardrobe, 11, 6, 1, 1, single(PaintWardrobe(), 17, 59))
	w.wallLamp(up, 3, 6)
	w.wallLamp(up, 9, 6)
	rug := w.put(up, ORug, 5, 6, 0, 0, single(PaintRug(0x3c5a8a, 90, 36), 45, 34))
	rug.Flat = true
	rug.X += 16
	ds := w.put(up, OStairs, 6, 8, 1, 0, single(PaintStairsDown(), 17, 33))
	ds.TW = 0
	ds.Flat = true
	up.Portals = append(up.Portals, &Portal{From: up, TX: 6, TY: 8, To: m, ToX: 49, ToY: 29, Dir: DirDown, Name: "Taproom"})
	_ = upb
}

func (w *World) furnishBakery(m *Map, b *Building) {
	ov := w.put(m, OOven, 35, 31, 2, 1, single(PaintOven(true), 30, 58))
	ov.Lit, ov.Light, ov.LightC, ov.Steam = true, 90, 0xff9a40, true
	ov.useBelow()
	k := w.put(m, OKnead, 38, 31, 1, 1, single(PaintTable(28, false), 14, 38))
	k.useBelow()
	w.put(m, OShelf, 41, 31, 1, 1, single(PaintShelf(1, 5), 17, 57))
	w.counter(m, OCounter, 39, 33, 3)
	w.bed(m, 35, 34, false, 0xd0a040)
	w.container(m, OPantry, 37, 34, PaintSack(), map[ItemID]int{IFlour: 6, IHoney: 1, IBread: 2})
	w.wallLamp(m, 41, 35)
	b.Stock[IBread], b.StockTarget[IBread] = 8, 20
	b.Stock[IPie], b.StockTarget[IPie] = 1, 4
}

func (w *World) furnishForge(m *Map, b *Building) {
	f := w.put(m, OFurnace, 73, 32, 2, 1, &Art{Frames: []*Img{PaintFurnace(true, 0), PaintFurnace(true, 1), PaintFurnace(true, 2)}, OX: 26, OY: 66})
	f.Lit, f.Light, f.LightC, f.AnimRate = true, 110, 0xff7a30, 5
	f.useBelow()
	a := w.put(m, OAnvil, 76, 33, 1, 1, single(PaintAnvil(), 17, 24))
	a.useBelow()
	q := w.put(m, OQuench, 78, 32, 1, 1, single(PaintBarrel(true), 11, 27))
	q.useBelow()
	w.put(m, ORack, 79, 32, 1, 1, single(PaintWeaponRack(), 21, 45))
	w.counter(m, OCounter, 77, 35, 3)
	w.container(m, OCrate, 73, 35, PaintCrate(), map[ItemID]int{IIronIngot: 3, IIronOre: 4, IFirewood: 6})
	b.Stock[ISword], b.StockTarget[ISword] = 2, 3
	b.Stock[IAxe], b.StockTarget[IAxe] = 1, 2
	b.Stock[IPickaxe], b.StockTarget[IPickaxe] = 1, 2
	b.Stock[IHammer], b.StockTarget[IHammer] = 1, 1
	b.Stock[ISpear], b.StockTarget[ISpear] = 1, 1
	b.Stock[IDagger], b.StockTarget[IDagger] = 1, 2
}

func (w *World) furnishStore(m *Map, b *Building) {
	w.put(m, OShelf, 65, 28, 1, 1, single(PaintShelf(0, 11), 17, 57)).useBelow()
	w.put(m, OShelf, 66, 28, 1, 1, single(PaintShelf(2, 12), 17, 57)).useBelow()
	w.put(m, OShelf, 69, 28, 1, 1, single(PaintShelf(0, 13), 17, 57)).useBelow()
	w.counter(m, OCounter, 66, 30, 3)
	w.bed(m, 70, 31, false, 0x8a5a36)
	// in the corner by the door, clear of the way round behind the counter
	w.container(m, OCrate, 65, 32, PaintCrate(), map[ItemID]int{IIronOre: 2})
	w.container(m, OPantry, 69, 31, PaintBarrel(false), map[ItemID]int{IApple: 4, IBread: 1})
	w.wallLamp(m, 70, 28)
	for id, n := range map[ItemID]int{IApple: 10, ICarrot: 6, ISeeds: 10, ISeedPumpkin: 4, ISeedStrawberry: 4, ISeedBean: 6, ITorch: 6, IPotion: 2, IFlowers: 3, IFlour: 4, IMilk: 4, IHoney: 2, IBook: 2, IRing: 1, IStaff: 1, IBedroll: 1, IRodHazel: 2, IHooks: 4, IKeepnet: 1, ILandingNet: 1, IBirdSeed: 8, IEmptyFlask: 3, INeedle: 2, IFleece: 2, ICookingPot: 1, IJournal: 2, IArrow: 30, IRagDoll: 1, ISpinTop: 2, IToyBall: 2, IToyCart: 1} {
		b.Stock[id] = n
		b.StockTarget[id] = n
	}
	b.Back = copyStock(b.StockTarget) // a delivery's worth in the back room
}

func (w *World) furnishChapel(m *Map, b *Building) {
	al := w.put(m, OAltar, 68, 8, 2, 1, single(PaintAltar(), 30, 44))
	al.addSpot(-8, 14, DirUp, SpUse).addSpot(8, 14, DirUp, SpUse)
	al.Light, al.LightC, al.Lit = 90, 0xffd890, true
	for _, y := range []int{10, 12} {
		for _, x := range []int{65, 70} {
			p := w.put(m, OPew, x, y, 2, 1, single(PaintBench(true), 25, 26))
			p.addSpot(-12, -2, DirUp, SpSit).addSpot(12, -2, DirUp, SpSit)
		}
	}
	br := w.put(m, OBellRope, 65, 8, 0, 0, nil)
	br.addSpot(0, -4, DirUp, SpUse)
	w.bed(m, 72, 13, false, 0xe8e0cc)
	w.container(m, OPantry, 71, 13, PaintSack(), map[ItemID]int{IBread: 2, IHerb: 4})
	w.wallLamp(m, 66, 14)
	w.wallLamp(m, 72, 8)
	cot := w.bed(m, 65, 13, false, 0xf0f0f0)
	cot.Name = "Healing cot"
	b.HearthLit = true
}

func (w *World) furnishLibrary(m *Map, b *Building) {
	for i, x := range []int{41, 42, 46, 47} {
		w.put(m, OBookshelf, x, 19, 1, 1, single(PaintBookshelf(uint32(i)+50), 17, 61)).useBelow()
	}
	d := w.put(m, ODesk, 43, 20, 2, 1, single(PaintDesk(), 26, 38))
	d.Lit, d.Light, d.LightC = true, 60, 0xffd080
	w.chair(m, 43, 21, DirUp, d)
	t := w.table(m, 42, 23, 1, true)
	w.chair(m, 41, 23, DirRight, t)
	w.chair(m, 43, 23, DirLeft, t)
	w.bed(m, 47, 22, false, 0x5a3a6a)
	w.container(m, OPantry, 46, 21, PaintBarrel(false), map[ItemID]int{IBread: 1, IApple: 2})
	b.Stock[IBook], b.StockTarget[IBook] = 3, 3
}

func (w *World) furnishWarden(m *Map, b *Building) {
	d := w.put(m, ODesk, 87, 38, 2, 1, single(PaintDesk(), 26, 38))
	d.Lit, d.Light, d.LightC = true, 60, 0xffd080
	w.chair(m, 88, 39, DirUp, d)
	w.put(m, ORack, 90, 38, 1, 1, single(PaintWeaponRack(), 21, 45))
	w.bed(m, 92, 38, false, 0x3c6eb8)
	w.bed(m, 94, 38, false, 0x3c6eb8)
	w.bed(m, 94, 41, false, 0x2e3a4c)
	t := w.table(m, 92, 41, 1, false)
	w.chair(m, 91, 41, DirRight, t)
	w.chair(m, 93, 41, DirLeft, t)
	w.container(m, OPantry, 90, 41, PaintBarrel(false), map[ItemID]int{IBread: 3, IApple: 3})
	// cell
	for _, p := range [][2]int{{89, 41}, {89, 42}, {87, 40}, {88, 40}} {
		bar := w.put(m, OBars, p[0], p[1], 1, 1, single(PaintBars(false), 16, 54))
		bar.Name = "Cell door"
	}
	w.wallLamp(m, 91, 38)
}

// furnishHouse places beds, a stove, a pantry and a table with chairs.
func (w *World) furnishHouse(m *Map, b *Building, beds [][3]int, sx, sy, px, py, tx, ty int, blanket uint32) {
	for _, bd := range beds {
		w.bed(m, bd[0], bd[1], bd[2] == 2, blanket)
	}
	st := w.put(m, OStove, sx, sy, 1, 1, single(PaintStove(0), 18, 46))
	st.Light, st.LightC, st.Steam = 45, 0xff8a30, true
	st.useBelow()
	w.container(m, OPantry, px, py, PaintBarrel(false), map[ItemID]int{IBread: 2, IApple: 2, ICarrot: 1})
	// keep the square inside each door clear, or nobody gets in or out
	inner := func(x, y int) bool {
		for i := range b.Doors {
			if dx, dy := b.DoorTile(i); x == dx && y == dy-1 {
				return true
			}
		}
		return false
	}
	right := true
	if inner(tx, ty) {
		// a small cottage: the table goes in the front corner with one chair
		tx, right = b.X+b.W-2, false
	}
	t := w.table(m, tx, ty, 1, true)
	if !inner(tx-1, ty) {
		w.chair(m, tx-1, ty, DirRight, t)
	}
	if right && !inner(tx+1, ty) {
		w.chair(m, tx+1, ty, DirLeft, t)
	}
	w.wallLamp(m, b.X+1, b.Y+b.H-2)
	r := w.put(m, ORug, tx, ty-1, 0, 0, single(PaintRug(blanket, 54, 30), 27, 28))
	r.Flat = true
	w.furnishMore(m, b)
}

// furnishMore: the rest of a family's things, along the back wall where
// there's room and no way is blocked: a washstand they wash at
// (npc_body.go), a chest of linen and spare clothes, and a shelf of
// crockery.
func (w *World) furnishMore(m *Map, b *Building) {
	free := func(tx, ty int) bool {
		if !b.Inside(tx, ty) || !m.Walkable(tx, ty) || w.objAtTile(m, tx, ty) != nil {
			return false
		}
		for i := range b.Doors {
			dx, dy := b.DoorTile(i)
			if abs(tx-dx) <= 1 && ty >= dy-2 {
				return false // the way in stays clear
			}
		}
		// never wall off a neighbour: the tiles either side stay open or wall
		for _, d := range [][2]int{{0, 1}} {
			if nx, ny := tx+d[0], ty+d[1]; b.Inside(nx, ny) && w.objAtTile(m, nx, ny) != nil && !w.objAtTile(m, nx, ny).Flat {
				return false
			}
		}
		return true
	}
	var spots [][2]int
	ty := b.Y + 2 // the back wall's row
	for tx := b.X + 1; tx < b.X+b.W-1; tx++ {
		if free(tx, ty) && (len(spots) == 0 || tx-spots[len(spots)-1][0] >= 2) {
			spots = append(spots, [2]int{tx, ty})
		}
	}
	put := []func(tx, ty int){
		func(tx, ty int) {
			o := w.put(m, OWashstand, tx, ty, 1, 1, single(PaintWashstand(), 11, 33))
			o.useBelow()
		},
		func(tx, ty int) {
			w.container(m, OChest, tx, ty, PaintChest(), map[ItemID]int{ICloth: 2})
		},
		func(tx, ty int) {
			o := w.put(m, OShelf, tx, ty, 1, 1, single(PaintShelf(0, uint32(tx*31+ty)), 17, 57))
			o.useBelow()
		},
	}
	for i, sp := range spots {
		if i < len(put) {
			put[i](sp[0], sp[1])
		}
	}
}

// ---------------------------------------------------------------------------

func (w *World) lamp(m *Map, tx, ty int) {
	o := w.put(m, OLamp, tx, ty, 0, 0, &Art{Frames: []*Img{PaintLampPost(false), PaintLampPost(true)}, OX: 8, OY: 54})
	o.Light, o.LightC = 110, 0xffd080
}

func (w *World) decorateSquare(m *Map) {
	well := w.put(m, OWell, 56, 41, 2, 1, single(PaintWell(), 26, 60))
	well.addSpot(0, 14, DirUp, SpUse).addSpot(-20, 4, DirRight, SpUse)
	nb := w.put(m, ONotice, 64, 40, 1, 1, single(PaintNoticeBoard(), 23, 48))
	nb.useBelow()
	stalls := []struct {
		x, y  int
		col   uint32
		goods int
		name  string
	}{{51, 49, 0xb83c3c, 0, "Produce stall"}, {68, 49, 0x3c9a5a, 1, "Herb stall"}, {55, 50, 0x3c6eb8, 4, "Fish stall"}, {64, 50, 0xd88a2a, 3, "Woodware stall"}}
	for _, s := range stalls {
		o := w.put(m, OStall, s.x, s.y, 2, 1, &Art{Frames: []*Img{PaintStall(s.col, s.goods, 0), PaintStall(s.col, s.goods, 1)}, OX: 38, OY: 64})
		o.Name = s.name
		o.AnimRate = 0.7
		o.addSpot(0, -40, DirDown, SpKeeper).addSpot(-10, 14, DirUp, SpCustomer).addSpot(14, 14, DirUp, SpCustomer)
		o.Var = s.goods
	}
	for _, p := range [][2]int{{50, 42}, {50, 46}, {69, 42}, {69, 46}} {
		bn := w.put(m, OBench, p[0], p[1], 2, 1, single(PaintBench(true), 25, 26))
		bn.addSpot(-12, -2, DirDown, SpSit).addSpot(12, -2, DirDown, SpSit)
	}
	for _, p := range [][2]int{{48, 38}, {71, 38}, {48, 52}, {71, 52}, {53, 41}, {67, 41}, {53, 49}, {67, 49}, {62, 37}, {58, 53}, {36, 44}, {82, 44}, {60, 24}, {60, 34}, {96, 47}, {24, 44}} {
		w.lamp(m, p[0], p[1])
	}
	for _, p := range [][3]int{{47, 36, 0xb83c3c}, {72, 36, 0x3c6eb8}} {
		w.put(m, OBanner, p[0], p[1], 0, 0, &Art{Frames: []*Img{PaintBanner(uint32(p[2]), 0), PaintBanner(uint32(p[2]), 1), PaintBanner(uint32(p[2]), 2), PaintBanner(uint32(p[2]), 3)}, OX: 5, OY: 66}).AnimRate = 5
	}
	for _, p := range [][2]int{{58, 50}, {62, 50}} {
		w.put(m, OCrate, p[0], p[1], 1, 1, single(PaintCrate(), 13, 25))
	}
	w.put(m, OBarrel, 63, 50, 1, 1, single(PaintBarrel(false), 11, 27))
	// (the handcart by the market is an actor now: see placeCart)
	w.put(m, OSign, 63, 47, 0, 0, single(PaintSign(), 14, 41)).Name = "Signpost: ←Wend Bridge  →Kingsbridge  ↑Chapel"
	// flower beds along the square
	for i := 0; i < 10; i++ {
		x := 48 + i*2 + (i/5)*4
		f := w.put(m, OFlowers, x, 37, 0, 0, &Art{Frames: []*Img{PaintFlowers([]uint32{0xe05a7a, 0xf0d040, 0xa060e0, 0xf08a3a}[i%4], uint32(i), 0), PaintFlowers([]uint32{0xe05a7a, 0xf0d040, 0xa060e0, 0xf08a3a}[i%4], uint32(i), 1)}, OX: 12, OY: 16})
		f.AnimRate = 1.2
		f.Flat = true
	}
}

func (w *World) decorateYards(m *Map, forge, post, farm, wen, cabin, chapel *Building) {
	// training yard
	for _, x := range []int{84, 87, 90} {
		d := w.put(m, ODummy, x, 49, 1, 1, single(PaintDummy(false), 14, 46))
		d.addSpot(0, 16, DirUp, SpUse)
		d.HP = 1e9
	}
	for x := 82; x <= 93; x++ {
		if x != 87 && x != 88 {
			w.put(m, OFence, x, 52, 1, 1, single(PaintFenceH(), 16, 25))
		}
	}
	w.ensureChampionsBoard()
	// smithy yard
	wp := w.put(m, OWoodpile, 80, 39, 1, 1, single(PaintCharcoalHeap(), 16, 23))
	wp.Name = "Charcoal heap"
	// farm: fields of wheat and cabbages
	for y := 62; y <= 71; y++ {
		for x := 30; x <= 48; x++ {
			m.Set(x, y, TFarm)
		}
	}
	for y := 62; y <= 71; y += 2 {
		for x := 31; x <= 47; x += 2 {
			kind := 0
			if x > 40 {
				kind = 1
			}
			c := w.put(m, OCrop, x, y, 0, 0, nil)
			c.Var = kind
			c.Stage = w.Rng.Intn(4)
			c.Growth = float64(c.Stage)
			c.Art = cropArt(kind, c.Stage)
			c.addSpot(0, -4, DirDown, SpUse)
		}
	}
	for x := 29; x <= 49; x++ {
		w.put(m, OFence, x, 61, 1, 1, single(PaintFenceH(), 16, 25))
	}
	for _, p := range [][2]int{{33, 58}, {35, 58}} {
		w.put(m, OHay, p[0], p[1], 1, 1, single(PaintHay(), 16, 23))
	}
	w.container(m, OCrate, 32, 59, PaintCrate(), map[ItemID]int{ICarrot: 6, ICabbage: 4, IWheat: 6})
	// Elsie's herb garden behind the Ironvale house
	for _, x := range []int{82, 84, 86} {
		g := w.put(m, OGarden, x, 32, 0, 0, withPlant(&Art{Frames: []*Img{PaintFlowers(0x9ad0b0, uint32(x), 0), PaintFlowers(0x9ad0b0, uint32(x), 1)}, OX: 12, OY: 16}, plantFlower))
		g.AnimRate = 1
		g.addSpot(0, 6, DirUp, SpUse)
	}
	// fishing spots along the river bank
	for _, p := range [][3]int{{14, 38, DirLeft}, {21, 52, DirRight}, {13, 30, DirRight}, {22, 41, DirLeft}} {
		tx, ty := p[0], p[1]
		// find a dry bank tile next to water
		bank := func(x, y int) bool {
			return m.At(x, y).Walkable() && (m.At(x-1, y).IsWater() || m.At(x+1, y).IsWater()) && m.BldAt(x, y) < 0
		}
		for r := 0; r < 6; r++ {
			if bank(tx, ty) {
				break
			}
			if p[2] == DirLeft {
				tx++
			} else {
				tx--
			}
		}
		if !bank(tx, ty) {
			// the river wanders: the nearest bank along the row, then the rows either side
			tx = -1
			apart := func(x, y int) bool { // not on top of another spot
				for _, o := range w.ObjectsOf(m, OFishSpot) {
					if abs(o.TX-x) <= 3 && abs(o.TY-y) <= 3 {
						return false
					}
				}
				return true
			}
		search:
			for r := 0; r < 14; r++ {
				for _, dy := range []int{0, 1, -1, 2, -2, 3, -3, 4, -4} {
					for _, x := range []int{p[0] + r, p[0] - r} {
						if bank(x, p[1]+dy) && apart(x, p[1]+dy) {
							tx, ty = x, p[1]+dy
							break search
						}
					}
				}
			}
			if tx < 0 {
				continue
			}
		}
		fs := w.put(m, OFishSpot, tx, ty, 0, 0, nil)
		d := DirLeft
		if m.At(tx+1, ty).IsWater() {
			d = DirRight
		}
		fs.addSpot(0, -8, d, SpUse)
	}
	// woodcutter's stumps and log pile
	for _, p := range [][2]int{{36, 13}, {26, 16}} {
		s := w.put(m, OStump, p[0], p[1], 1, 1, single(PaintRock(9, 0, false), 16, 24))
		s.Art = single(paintStump(), 11, 15)
		s.Kind = OWoodpile
		s.Name = "Chopping stump"
		s.useBelow()
	}
	w.container(m, OCrate, 34, 15, PaintCrate(), map[ItemID]int{IFirewood: 8, IWood: 3})
	// graveyard by the chapel
	for i := 0; i < 8; i++ {
		x, y := 77+(i%4)*2, 9+(i/4)*3
		g := w.put(m, OGrave, x, y, 1, 1, single(PaintGrave(uint32(i)), 9, 21))
		if i == 2 {
			g.Name = "Grave of Harl Fairweather"
			g.useBelow()
		}
	}
	// campfire at the edge of the woods, used by travellers and Dorrin
	cf := w.put(m, OCampfire, 40, 12, 1, 1, &Art{Frames: []*Img{PaintCampfire(0), PaintCampfire(1), PaintCampfire(2), PaintCampfire(3)}, OX: 15, OY: 26})
	cf.AnimRate, cf.Light, cf.LightC, cf.Lit = 8, 110, 0xff8a30, true
	cf.addSpot(0, 18, DirUp, SpSit).addSpot(-24, 0, DirRight, SpSit)
	// wanderers' bench by the river
	bn := w.put(m, OBench, 24, 49, 2, 1, single(PaintBench(true), 25, 26))
	bn.addSpot(-12, -2, DirDown, SpSit).addSpot(12, -2, DirDown, SpSit)
	_ = forge
	_ = post
	_ = farm
	_ = wen
	_ = cabin
	_ = chapel
}

func paintStump() *Img {
	m := e.NewImage(22, 16)
	m.FillEllipse(1, 4, 20, 11, e.Hex(0x6e4a30))
	m.FillEllipse(2, 1, 18, 9, e.Hex(0xc89a68))
	m.FillEllipse(6, 3, 10, 5, e.Hex(0xb08050))
	m.Outline(cOutline)
	return m
}

var cropCache = map[[2]int]*Art{}

func cropArt(kind, stage int) *Art {
	k := [2]int{kind, stage}
	if a, ok := cropCache[k]; ok {
		return a
	}
	a := single(PaintCrop(kind, stage), 16, 32)
	cropCache[k] = a
	return a
}

// wilderness fills everything outside the village with seeded forest,
// meadows, rocks and flowers.
func (w *World) wilderness(m *Map, sd uint32) {
	r := e.NewRand(uint64(sd) + 777)
	occupied := func(x, y int) bool {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if m.BldAt(x+dx, y+dy) >= 0 {
					return true
				}
			}
		}
		i := y*m.W + x
		return m.Block[i] > 0
	}
	inVillage := func(x, y int) bool {
		dx, dy := (float64(x)-62)/40, (float64(y)-44)/27
		return dx*dx+dy*dy < 1
	}
	treeAt := map[int]bool{}
	keep := map[int]bool{}
	for _, o := range m.Objects {
		ox, oy := int(o.X)/TS, int(o.Y-1)/TS
		for dy := -1; dy <= 2; dy++ {
			for dx := -1; dx <= 1; dx++ {
				keep[(oy+dy)*m.W+ox+dx] = true
			}
		}
	}
	near := func(x, y, rr int) bool {
		for dy := -rr; dy <= rr; dy++ {
			for dx := -rr; dx <= rr; dx++ {
				if treeAt[(y+dy)*m.W+x+dx] {
					return true
				}
			}
		}
		return false
	}
	for y := 1; y < m.H-1; y++ {
		for x := 1; x < m.W-1; x++ {
			t := m.At(x, y)
			if t != TGrass && t != TPlateau {
				continue
			}
			if occupied(x, y) || keep[y*m.W+x] || m.At(x, y+1) == TDirt || m.At(x, y-1) == TDirt || m.At(x+1, y) == TDirt || m.At(x-1, y) == TDirt || m.At(x, y+1) == TCliff {
				continue
			}
			// Woods grow as solid masses with clean edges, trees packed in
			// staggered rows (every other tile, so paths still thread
			// through), and the valley's rim is a wall of trees. Between
			// the woods lie open meadows with only the odd lone tree.
			n := e.FBM(float64(x)*0.07, float64(y)*0.07, 3, sd+40)
			rim := x < 3 || y < 3 || x >= m.W-3 || y >= m.H-3
			lattice := y%2 == 0 && x%2 == (y/2)%2
			density := 0.0
			switch {
			case inVillage(x, y):
				density = 0.012
				if t == TPlateau {
					density = 0.025
				}
			case (n > 0.5 || rim) && lattice:
				density = 0.94
			case n > 0.46 && lattice:
				density = 0.45 // the ragged fringe of a wood
			default:
				density = 0.008
			}
			if x > 26 && x < 52 && y > 54 && y < 74 {
				density = 0.01 // around the farm
			}
			if r.Float() < density && !near(x, y, 1) {
				kind := 0
				switch v := e.ValueNoise(float64(x)*0.05, float64(y)*0.05, sd+3); {
				case y < 18 || v > 0.62:
					kind = 1
				case v < 0.3:
					kind = 2
				}
				if inVillage(x, y) && r.Chance(0.25) {
					kind = 3
				}
				if r.Chance(0.05) {
					kind = 4
				}
				o := w.put(m, OTree, x, y, 1, 1, TreeArt(kind, uint32(x*131+y)))
				o.Var = kind
				o.HP, o.MaxHP = 40, 40
				o.AnimRate = 0.5 + r.Float()*0.4
				o.Anim = r.Float() * 10
				treeAt[y*m.W+x] = true
				continue
			}
			v := r.Float()
			// meadow plants come in patches, not sprinkled evenly
			gn := e.ValueNoise(float64(x)*0.16, float64(y)*0.16, sd+61)
			fn := e.ValueNoise(float64(x)*0.13, float64(y)*0.13, sd+62)
			switch {
			case gn > 0.66 && !inVillage(x, y):
				g := w.put(m, OGrass, x, y, 0, 0, withPlant(&Art{Frames: []*Img{PaintTallGrass(uint32(x*9+y), 0), PaintTallGrass(uint32(x*9+y), 1)}, OX: 18, OY: 31}, plantGrass))
				g.AnimRate = 0.8 + r.Float()*0.5
				g.Anim = r.Float() * 5
				m.ensureBloom()
				m.Bloom[y*m.W+x] = bloomDeepGrass
				continue
			case fn > 0.72 && v < 0.4:
				col := []uint32{0xe05a7a, 0xf0d040, 0xf4f0f0, 0xa060e0, 0x6a9ae8}[int(fn*997)%5]
				f := w.put(m, OFlowers, x, y, 0, 0, withPlant(&Art{Frames: []*Img{PaintFlowers(col, uint32(x*5+y), 0), PaintFlowers(col, uint32(x*5+y), 1)}, OX: 12, OY: 16}, plantFlower))
				f.AnimRate = 1 + r.Float()
				f.Flat = true
				f.Anim = r.Float() * 5
				continue
			}
			switch {
			case v < 0.012:
				o := w.put(m, OBush, x, y, 1, 1, withPlant(single(PaintBush(uint32(x*7+y), r.Chance(0.3)), 17, 25), plantBush))
				o.Var = 0
			case v < 0.018:
				o := w.put(m, ORock, x, y, 1, 1, single(PaintRock(uint32(x*3+y), 0, false), 16, 25))
				o.HP, o.MaxHP = 30, 30
			}
		}
	}
}

// genMine carves a cave level with ore veins and torches.
func (w *World) genMine(sd uint32) *Map {
	mw, mh := 48, 40
	m := NewMap("mine", "Old Thistle Mine", mw, mh, TRock)
	m.Under = true
	m.Seed = sd
	w.AddMap(m)
	r := e.NewRand(uint64(sd))
	cells := make([]bool, mw*mh)
	for y := 1; y < mh-1; y++ {
		for x := 1; x < mw-1; x++ {
			cells[y*mw+x] = r.Chance(0.55)
		}
	}
	for it := 0; it < 5; it++ {
		next := make([]bool, len(cells))
		for y := 1; y < mh-1; y++ {
			for x := 1; x < mw-1; x++ {
				n := 0
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						if cells[(y+dy)*mw+x+dx] {
							n++
						}
					}
				}
				next[y*mw+x] = n >= 5
			}
		}
		cells = next
	}
	for y := 0; y < mh; y++ {
		for x := 0; x < mw; x++ {
			if cells[y*mw+x] {
				m.Set(x, y, TCave)
			}
		}
	}
	// guaranteed tunnels linking the entrance to the deep chamber
	carve := func(x0, y0, x1, y1 int) {
		x, y := x0, y0
		for x != x1 || y != y1 {
			m.Fill(x-1, y-1, 3, 2, TCave)
			if x != x1 && (y == y1 || r.Chance(0.5)) {
				if x < x1 {
					x++
				} else {
					x--
				}
			} else if y < y1 {
				y++
			} else {
				y--
			}
		}
	}
	m.Fill(4, 2, 5, 4, TCave)
	carve(6, 4, 22, 18)
	carve(22, 18, 40, 32)
	carve(22, 18, 10, 30)
	carve(22, 18, 38, 8)
	m.Fill(35, 28, 10, 8, TCave)
	for x := 0; x < mw; x++ {
		m.Set(x, 0, TRock)
		m.Set(x, mh-1, TRock)
	}
	for y := 0; y < mh; y++ {
		m.Set(0, y, TRock)
		m.Set(mw-1, y, TRock)
	}
	m.Set(6, 2, TCave)
	ladder := w.put(m, OStairs, 6, 2, 0, 0, single(PaintStairsUp(), 17, 54))
	ladder.SortDY = -30
	// ore veins and torches
	ores := []struct {
		item ItemID
		col  uint32
		n    int
	}{{ICopperOre, 0x4ab08a, 14}, {IIronOre, 0xc07a4a, 12}, {ICrystal, 0x8ad0ff, 5}}
	for _, ore := range ores {
		placed := 0
		for tries := 0; tries < 2000 && placed < ore.n; tries++ {
			x, y := 2+r.Intn(mw-4), 2+r.Intn(mh-4)
			if m.At(x, y) != TCave || m.Block[y*mw+x] > 0 || m.At(x, y-1) != TRock {
				continue
			}
			if ore.item == ICrystal && x+y < 50 {
				continue
			}
			o := w.put(m, OOre, x, y, 1, 1, single(PaintRock(uint32(x*17+y), ore.col, true), 16, 25))
			o.Items = map[ItemID]int{ore.item: 1}
			o.HP, o.MaxHP = 25, 25
			if ore.item == ICrystal {
				o.Light, o.LightC, o.Lit = 50, 0x8ad0ff, true
				o.HP, o.MaxHP = 45, 45
			}
			placed++
		}
	}
	for i := 0; i < 34; i++ {
		for tries := 0; tries < 200; tries++ {
			x, y := 2+r.Intn(mw-4), 2+r.Intn(mh-4)
			if m.At(x, y) == TCave && m.At(x, y-1) == TRock && m.Block[y*mw+x] == 0 {
				t := w.put(m, OCandle, x, y, 0, 0, single(paintWallTorch(), 6, 28))
				t.Light, t.LightC, t.Lit = 120, 0xffa040, true
				t.Name = "Torch"
				break
			}
		}
	}
	for i := 0; i < 30; i++ {
		x, y := 2+r.Intn(mw-4), 2+r.Intn(mh-4)
		if m.At(x, y) == TCave && m.Block[y*mw+x] == 0 {
			w.put(m, ORock, x, y, 1, 1, single(PaintRock(uint32(i+99), 0, true), 16, 25)).HP = 30
		}
	}
	return m
}

func paintWallTorch() *Img {
	m := e.NewImage(12, 30)
	m.FillRect(5, 10, 2, 10, e.Hex(0x6a4428))
	m.FillCircle(6, 7, 3, e.Hex(0xff9a30))
	m.FillCircle(6, 6, 1, e.Hex(0xfff0a0))
	m.Outline(cOutline)
	return m
}
