package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Foraging and the river's fish. Each morning the woods and meadows offer
// something for the season: wild garlic and flowers in spring, berries in
// summer, mushrooms and hazelnuts in autumn. What isn't picked by the next
// morning is gone. The Wend holds more than trout: perch on summer and
// autumn days, eels after dark, salmon running in autumn and pike in the
// deep water you can only reach by boat. The journal's Codex keeps your
// fishing and foraging log.

func init() {
	def := func(id ItemID, name string, cat ItemCat, price int, desc string) *ItemDef {
		d := &ItemDef{Name: name, Cat: cat, Price: price, Desc: desc}
		Items[id] = d
		return d
	}
	def(IPerch, "Striped perch", CatFood, 7, "A bold summer fish from the Wend. Better cooked.").Food = 16
	def(IPike, "Wend pike", CatFood, 18, "A long, toothy hunter of the deep water.").Food = 30
	def(IEel, "River eel", CatFood, 10, "Slippery, and only about after dark.").Food = 20
	def(ISalmon, "Autumn salmon", CatFood, 16, "Running upriver in Emberfall. Rich and filling.").Food = 32
	def(IMushroom, "Wood mushrooms", CatFood, 4, "Brown caps from the autumn woods.").Food = 9
	def(IBerries, "Wild berries", CatFood, 3, "A handful from the summer hedges.").Food = 10
	def(IRamsons, "Wild garlic", CatFood, 3, "Spring leaves from the shady woods. Pungent.").Food = 6
	def(IHazelnuts, "Hazelnuts", CatFood, 4, "Autumn nuts, if you beat the squirrels to them.").Food = 8
	def(IForagerStew, "Forager's stew", CatFood, 14, "Mushrooms and wild garlic, simmered. Warms you through.").Food = 55
	def(ISalmonPie, "Salmon pie", CatFood, 30, "Autumn salmon under a flaky crust. A feast.").Food = 75
	def(IHazelCake, "Hazel honey cake", CatFood, 20, "Toasted hazelnuts in a honeyed crumb. A favourite gift.").Food = 40
	def(IEgg, "Egg", CatFood, 3, "Brown and still warm. Better cooked.").Food = 8
	def(IOmelette, "Garlic omelette", CatFood, 12, "Two eggs and a fistful of wild garlic.").Food = 38
	for _, id := range []ItemID{IPerch, IPike, IEel, ISalmon, IMushroom, IBerries, IRamsons, IHazelnuts} {
		Items[id].Held = HFish
		if id >= IMushroom {
			Items[id].Held = HNone
		}
	}
}

// paintExtraIcon draws the icons for items defined outside items.go.
func paintExtraIcon(m *Img, id ItemID) {
	if paintPostIcon(m, id) || paintWildIcon(m, id) || paintGroomIcon(m, id) || paintLockIcon(m, id) || paintBugIcon(m, id) || paintTrapIcon(m, id) || paintCropIcon(m, id) || paintTreasureIcon(m, id) || paintArtisanIcon(m, id) || paintLostRingIcon(m, id) || paintLegendIcon(m, id) || paintBedrollIcon(m, id) || paintGoatIcon(m, id) || paintScarecrowIcon(m, id) || paintCampfireIcon(m, id) || paintFishTrapIcon(m, id) || paintWashIcon(m, id) || paintIceFishIcon(m, id) || paintSpoiledIcon(m, id) || paintFleeceIcon(m, id) || paintWormIcon(m, id) || paintFishKindIcon(m, id) || paintBaitIcon(m, id) || paintTackleIcon(m, id) || paintPondIcon(m, id) || paintTubIcon(m, id) || paintRiverFindIcon(m, id) || paintPenIcon(m, id) || paintCaptiveIcon(m, id) || paintParkSignIcon(m, id) || paintKeeperIcon(m, id) || paintPostIconMartial(m, id) || paintTreatiseIcon(m, id) || paintFenceIcon(m, id) || paintNestBoxIcon(m, id) || paintBirdFeedIcon(m, id) || paintTackIcon(m, id) || paintFlaskIcon(m, id) || paintWildIcon2(m, id) || paintHandIcon(m, id) || paintCampIcon(m, id) || paintManureIcon(m, id) || paintArrowIcon(m, id) || paintTradeIcon(m, id) || paintBrewIcon(m, id) || paintTextileIcon(m, id) || paintHouseholdIcon(m, id) || paintFalconryIcon(m, id) || paintPrefsIcon(m, id) {
		return
	}
	fish := func(body, belly, fin uint32, long float64) {
		w := int(11 * long)
		x0 := (16 - w - 3) / 2
		m.FillEllipse(x0, 5, w, 6, e.Hex(body))
		m.FillEllipse(x0+1, 8, w-2, 3, e.Hex(belly))
		m.FillRect(x0+w-1, 5, 4, 6, e.Hex(fin))
		m.Set(x0+2, 7, cOutline)
	}
	switch id {
	case IPerch:
		fish(0x8aa04a, 0xe0d890, 0xd8703a, 1)
		for x := 5; x < 11; x += 2 {
			m.VLine(x, 5, 8, e.Hex(0x4a5a2a))
		}
	case IPike:
		fish(0x5a7a4a, 0xc8d0a0, 0x4a6a3a, 1.2)
		for x := 3; x < 13; x += 3 {
			m.Set(x, 6, e.Hex(0xd0d890))
		}
	case IEel:
		for x := 1; x < 15; x++ {
			y := 8 + int(math.Round(math.Sin(float64(x)*0.7)*2))
			m.FillRect(x, y, 1, 3, e.Hex(0x4a4a3a))
			m.Set(x, y+2, e.Hex(0x8a8a6a))
		}
		m.Set(2, 8, e.Hex(0xe0e0c0))
	case ISalmon:
		fish(0xb0b8c0, 0xf0a0a0, 0x8a909a, 1.1)
		m.Set(7, 6, e.Hex(0x3a3a44))
		m.Set(10, 7, e.Hex(0x3a3a44))
	case IMushroom:
		for i, p := range [][2]int{{3, 6}, {9, 4}} {
			cap := e.Hex(0x9a5a2a)
			if i == 1 {
				cap = e.Hex(0xb06a32)
			}
			m.FillRect(p[0]+2, p[1]+3, 2, 6, e.Hex(0xf0e8d0))
			m.FillEllipse(p[0], p[1], 6, 4, cap)
			m.Set(p[0]+1, p[1]+1, e.Lighten(cap, 0.3))
		}
	case IBerries:
		for _, p := range [][2]int{{5, 8}, {8, 6}, {10, 9}, {7, 10}, {4, 11}} {
			m.FillCircle(p[0], p[1], 2, e.Hex(0x6a2a8a))
			m.Set(p[0]-1, p[1]-1, e.Hex(0xb070d0))
		}
		m.Line(8, 2, 8, 5, e.Hex(0x3a7a3a))
		m.FillEllipse(9, 1, 4, 3, e.Hex(0x5aa04a))
	case IRamsons:
		for i := 0; i < 3; i++ {
			m.FillEllipse(2+i*4, 3+i, 4, 11, e.Hex(0x4aa04a))
			m.VLine(4+i*4, 4+i, 12, e.Hex(0x7ac86a))
		}
		m.FillCircle(12, 3, 2, e.Hex(0xf8f8f0))
	case IHazelnuts:
		for _, p := range [][2]int{{5, 8}, {10, 7}, {7, 11}} {
			m.FillCircle(p[0], p[1], 3, e.Hex(0xa8743a))
			m.FillRect(p[0]-2, p[1]-3, 4, 2, e.Hex(0x7a9a4a))
			m.Set(p[0]-1, p[1], e.Hex(0xd0a060))
		}
	case IEgg:
		m.FillEllipse(4, 3, 8, 11, e.Hex(0xd8b088))
		m.FillEllipse(5, 4, 3, 4, e.Hex(0xf0d8b8))
	case IOmelette:
		m.FillEllipse(1, 7, 14, 7, e.Hex(0xd8d8d0))
		m.FillEllipse(3, 6, 10, 6, e.Hex(0xf0d050))
		m.Set(6, 8, e.Hex(0x5ab04a))
		m.Set(9, 7, e.Hex(0x5ab04a))
	case IForagerStew:
		m.FillEllipse(1, 7, 14, 8, e.Hex(0x6a5a4a))
		m.FillEllipse(2, 5, 12, 5, e.Hex(0x8a6a3a))
		m.Set(5, 6, e.Hex(0xb07a40))
		m.Set(8, 7, e.Hex(0x5ab04a))
		m.Set(10, 6, e.Hex(0xb07a40))
	case ISalmonPie:
		m.FillEllipse(1, 6, 14, 8, e.Hex(0xd09048))
		m.FillEllipse(3, 6, 10, 4, e.Hex(0xe8b068))
		m.Line(4, 8, 11, 8, e.Hex(0xf0a0a0))
	case IHazelCake:
		m.FillRect(2, 6, 12, 8, e.Hex(0xc8904a))
		m.FillRect(2, 5, 12, 2, e.Hex(0xe8c060))
		for _, x := range []int{4, 8, 11} {
			m.FillCircle(x, 5, 1, e.Hex(0x8a5a2a))
		}
	}
}

// ---- fishing

// logCatch notes a catch or a find in the player's log.
func logCatch(a *Actor, id ItemID, n int) {
	if a.P == nil {
		return
	}
	if a.P.Caught == nil {
		a.P.Caught = map[ItemID]int{}
	}
	a.P.Caught[id] += n
}

var fishKinds = append(fishItems(), ILegendPike)
var forageKinds = []ItemID{IRamsons, IFlowers, IBerries, IMushroom, IHazelnuts}
var huntKinds = []ItemID{IRabbitMeat, IVenison, IDeerHide, IBoarMeat, ITusk}

var bugKinds = []ItemID{IBugCabbageWhite, IBugRedAdmiral, IBugBumblebee, IBugLadybird, IBugDamselfly, IBugStagBeetle, IBugMoth, IBugGlowWorm}

// ---- foraging

// forageFor is what the season offers.
func forageFor(season int) []ItemID {
	switch season {
	case 0:
		return []ItemID{IRamsons, IRamsons, IFlowers}
	case 1:
		return []ItemID{IBerries, IBerries, IFlowers}
	case 2:
		return []ItemID{IMushroom, IMushroom, IHazelnuts}
	}
	return nil
}

var forageArt = map[ItemID]*Art{}

func forageSprite(id ItemID) *Art {
	if a, ok := forageArt[id]; ok {
		return a
	}
	if ov := propOverride("prop_forage_" + artSlug(Items[id].Name)); ov != nil {
		forageArt[id] = ov
		return ov
	}
	if im, ok := paintForageN(id); ok {
		a := nativeArt(7, 10, im) // (propsart3.go)
		forageArt[id] = a
		return a
	}
	// painted at the props' double scale: a clump on the ground
	m := e.NewImage(28, 22)
	if paintWildFind(m, id) {
		m.Outline(cOutline)
		a := single(m, 14, 20)
		forageArt[id] = a
		return a
	}
	switch id {
	case IEgg:
		m.FillEllipse(6, 12, 16, 8, e.Hex(0xc8a85a)) // a scrape of straw
		m.FillEllipse(9, 6, 9, 12, e.Hex(0xd8b088))
		m.FillEllipse(10, 7, 4, 5, e.Hex(0xf4e0c4))
	case IRamsons:
		for i := 0; i < 5; i++ {
			x := 3 + i*5
			m.FillEllipse(x, 4+(i%2)*3, 5, 14, e.Hex(0x3a9a3a))
			m.VLine(x+2, 6+(i%2)*3, 16, e.Hex(0x6ac85a))
		}
		for _, p := range [][2]int{{6, 3}, {16, 2}, {22, 5}} {
			m.FillCircle(p[0], p[1], 2, e.Hex(0xf8f8f0))
		}
	case IFlowers:
		for i, c := range []uint32{0xe86a9a, 0xf0d040, 0xa070e0, 0xf8f8f0} {
			x := 4 + i*6
			m.VLine(x+1, 8, 20, e.Hex(0x3a8a3a))
			m.FillCircle(x+1, 7, 3, e.Hex(c))
			m.Set(x+1, 7, e.Hex(0xf8e070))
		}
	case IBerries:
		m.FillEllipse(1, 4, 26, 17, e.Hex(0x3a7a32))
		m.FillEllipse(4, 4, 18, 9, e.Hex(0x5aa048))
		for _, p := range [][2]int{{6, 10}, {12, 8}, {18, 11}, {9, 14}, {16, 15}, {21, 7}} {
			m.FillCircle(p[0], p[1], 2, e.Hex(0x6a2a8a))
			m.Set(p[0]-1, p[1]-1, e.Hex(0xc080e0))
		}
	case IMushroom:
		for i, p := range [][3]int{{4, 8, 8}, {13, 5, 10}, {21, 10, 6}} {
			cap := e.Hex(0x9a5a2a)
			if i == 1 {
				cap = e.Hex(0xb46c34)
			}
			m.FillRect(p[0]+p[2]/2-1, p[1]+4, 3, 20-p[1]-4, e.Hex(0xf0e8d0))
			m.FillEllipse(p[0], p[1], p[2], 6, cap)
			m.FillRect(p[0]+2, p[1]+1, 2, 1, e.Lighten(cap, 0.35))
		}
	case IHazelnuts:
		m.FillEllipse(2, 12, 24, 8, e.Hex(0x7a9a4a))
		for _, p := range [][2]int{{8, 12}, {14, 10}, {19, 13}} {
			m.FillCircle(p[0], p[1], 3, e.Hex(0xa8743a))
			m.Set(p[0]-1, p[1]-1, e.Hex(0xd8a868))
		}
	}
	m.Outline(cOutline)
	a := single(m, 14, 20)
	forageArt[id] = a
	return a
}

// spawnForage clears yesterday's finds and scatters today's.
func (w *World) spawnForage() {
	m := w.Over
	if m == nil {
		return
	}
	keep := m.Objects[:0]
	for _, o := range m.Objects {
		if o.Kind != OForage || ItemID(o.Var) == IEgg || w.keepWindfall(o) || isWildFind(o) {
			keep = append(keep, o) // eggs stay where they were laid; branches lie a few days
		}
	}
	m.Objects = keep
	kinds := forageFor(w.Season())
	if len(kinds) == 0 {
		return
	}
	r := w.amb()
	want := 10
	for tries := 0; tries < 4000 && want > 0; tries++ {
		tx, ty := 3+r.Intn(m.W-6), 3+r.Intn(m.H-6)
		if m.At(tx, ty) != TGrass || !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 || w.objAt(m, tx, ty) {
			continue
		}
		// out in the wilds: not the square, not anyone's garden path
		if math.Hypot(float64(tx)-60, float64(ty)-45.5) < 14 {
			continue
		}
		trees := 0
		for _, o := range m.Objects {
			if o.Kind == OTree && math.Abs(float64(o.TX-tx)) <= 3 && math.Abs(float64(o.TY-ty)) <= 3 {
				trees++
			}
		}
		id := kinds[r.Intn(len(kinds))]
		if id != IFlowers && trees < 2 {
			continue // woodland finds grow by trees
		}
		o := w.put(m, OForage, tx, ty, 0, 0, forageSprite(id))
		o.Var = int(id)
		o.Name = Items[id].Name
		want--
	}
}

// PickForage gathers a find.
func (w *World) PickForage(a *Actor, o *Object) string {
	id := ItemID(o.Var)
	n := 1 + w.amb().Intn(2) + basketBonus(a)
	a.Inv.Add(id, n)
	logCatch(a, id, n)
	sting := w.pickedWild(a, o)
	w.RemoveObject(o)
	w.Sound("pickup", a)
	return fmt.Sprintf("You gather %s.", itemCount(id, n)) + sting
}

// logRows: the Codex's fishing and foraging log.
func logRows(a *Actor) []string {
	var out []string
	add := func(title string, kinds []ItemID) {
		out = append(out, title)
		for _, id := range kinds {
			n := 0
			if a.P != nil {
				n = a.P.Caught[id]
			}
			if n > 0 {
				line := fmt.Sprintf("  %s: %d", Items[id].Name, n)
				if a.P != nil && a.P.inCabinet(id) {
					line += "  (in the Archive)"
				}
				out = append(out, line)
			} else {
				out = append(out, "  ? (not yet)")
			}
		}
	}
	add("Fish of the waters", fishKinds)
	add("Foraging", forageKinds)
	add("Hunting", huntKinds)
	add("Insects", bugKinds)
	return out
}
