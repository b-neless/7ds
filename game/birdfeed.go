package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Feeding the birds. Bird seed (grain rubbed out of a sheaf at the bench,
// or bought at the store) is scattered on the ground from your bag, or put
// out on a bird table or in a hanging seed feeder; a bird bath holds the
// water you carry to it. Food put out is real: it lies where it was put,
// birds that eat seed and live there find it in time (crows, magpies and
// jays soonest; nothing comes if no seed-eaters live there, and nothing is
// conjured up to eat it), they eat it a peck at a time until it's gone,
// and what they eat is food for the birds of that part of the valley. A
// table takes pigeons and crows as well as the small birds; a hanging
// feeder only the small ones. Left out, seed spoils in the wet after some
// days; a bath dries out, faster in summer. Nanette scatters crumbs from
// her bench of a morning.

// FoodPile: food on the ground for the birds.
type FoodPile struct {
	Map   string  `json:"m"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Kind  uint8   `json:"k"` // 0 seed, 1 crumbs
	Left  float64 `json:"l"` // pecks' worth
	Day   int     `json:"d"`
	Found float64 `json:"f,omitempty"` // game minutes the birds have had to find it
}

const handful = 30.0 // pecks in a handful of seed

func (fp *FoodPile) name() string {
	if fp.Kind == 1 {
		return "crumbs"
	}
	return "seed"
}

func init() {
	Items[IBirdSeed] = &ItemDef{Name: "Bird seed", Cat: CatMaterial, Price: 1, Desc: "A twist of grain and weed seed. Scatter it (use it) where the birds can see it, or put it on a bird table or in a feeder. Whatever eats seed and lives there will find it, in time."}
	Items[IBirdTable] = &ItemDef{Name: "Bird table", Cat: CatMaterial, Price: 6, Desc: "A tray on a post for putting seed out, out of the cats' reach. Pigeons and crows come to it as well as the little birds. Put it up in build mode."}
	Items[IHangingFeeder] = &ItemDef{Name: "Seed feeder", Cat: CatMaterial, Price: 6, Desc: "A little hanging hopper of seed with a perch at the bottom: only the small birds can get at it. Put it up in build mode."}
	Items[IBirdBath] = &ItemDef{Name: "Bird bath", Cat: CatMaterial, Price: 8, Desc: "A shallow stone basin on a pedestal. Carry water to it from the well or the river; the small birds come to drink and splash. It dries out, faster in summer."}
	finishItems(IBirdSeed, IBirdTable, IHangingFeeder, IBirdBath)
	outdoorKits = append(outdoorKits, IBirdTable, IHangingFeeder, IBirdBath)
	Recipes = append(Recipes,
		Recipe{IBirdSeed, 4, StBench, map[ItemID]int{IWheat: 1}, 1},
		Recipe{IBirdTable, 1, StBench, map[ItemID]int{IWood: 2}, 1},
		Recipe{IHangingFeeder, 1, StBench, map[ItemID]int{IWood: 1, IRope: 1}, 1},
		Recipe{IBirdBath, 1, StBench, map[ItemID]int{IStone: 3}, 1},
	)
}

// seedEater: will this kind come to seed? smallOnly: can it use a hanging
// feeder?
func seedEater(b *BirdDef) bool {
	return b.Food[BFSeeds] >= 0.15 || b.Key == "magpie" || b.Key == "jay"
}

// curious: the crows and their kind look into anything new.
func curious(b *BirdDef) bool {
	return b.Family == "Crow" || b.Key == "magpie" || b.Key == "jay" || b.Key == "raven" || b.Key == "crow"
}

// ScatterSeed: a handful on the ground in front of you.
func (w *World) ScatterSeed(a *Actor) string {
	m := a.Map
	if m == nil || m.Indoor || m.Under {
		return "Scatter it outdoors, where the birds are."
	}
	fx, fy := dirVec(a.Dir)
	x, y := a.X+fx*20, a.Y+fy*14
	tx, ty := int(x)/TS, int(y)/TS
	if t := m.At(tx, ty); t.IsWater() || !t.Walkable() || m.BldAt(tx, ty) >= 0 {
		return "Not there: on open ground."
	}
	a.Inv.Take(IBirdSeed, 1)
	a.PlayAnim(AnFarm, HNone, 0.8) // a sweep of the arm
	w.putFood(m, x, y, 0, handful)
	return "You scatter a handful of seed on the ground. If there are birds about that eat seed, they'll find it."
}

func (w *World) putFood(m *Map, x, y float64, kind uint8, n float64) *FoodPile {
	for _, fp := range w.BirdFood {
		if fp.Map == m.ID && fp.Kind == kind && dist(fp.X, fp.Y, x, y) < 12 {
			fp.Left += n
			fp.Day = w.Day()
			fp.Found = math.Max(fp.Found, w.feedHabit(m, x, y))
			return fp
		}
	}
	fp := &FoodPile{Map: m.ID, X: x, Y: y, Kind: kind, Left: n, Day: w.Day()}
	// where food is put out day after day, the birds come to expect it
	fp.Found = w.feedHabit(m, x, y)
	w.BirdFood = append(w.BirdFood, fp)
	return fp
}

// FeedSpot: a place food has been put out before.
type FeedSpot struct {
	Times int `json:"t"`
	Last  int `json:"l"`
}

// feedHabit: how well the birds know this spot as a place food turns up
// (game minutes' worth of finding it, already done), and note today's.
func (w *World) feedHabit(m *Map, x, y float64) float64 {
	if m != w.Over {
		return 0
	}
	tx, ty := int(x)/TS, int(y)/TS
	if w.FeedSpots == nil {
		w.FeedSpots = map[int]*FeedSpot{}
	}
	known := 0.0
	var here *FeedSpot
	for k, s := range w.FeedSpots {
		sx, sy := k%m.W, k/m.W
		if abs(sx-tx) <= 2 && abs(sy-ty) <= 2 {
			if w.Day()-s.Last <= 10 {
				known = math.Max(known, 60*float64(min(s.Times, 4)))
			}
			if sx == tx && sy == ty {
				here = s
			}
		}
	}
	if here == nil {
		here = &FeedSpot{}
		w.FeedSpots[ty*m.W+tx] = here
	}
	if here.Last != w.Day() {
		here.Times++
	}
	here.Last = w.Day()
	return known
}

// FillFeeder: seed from your bag onto the table or into the feeder.
func (w *World) FillFeeder(a *Actor, o *Object) string {
	what := "the bird table"
	if o.Kind == OHangingFeeder {
		what = "the feeder"
	}
	n := min(4, a.Inv.Count(IBirdSeed))
	have := o.Items[IBirdSeed]
	if n == 0 {
		if have > 0 {
			return fmt.Sprintf("There's seed in %s still (%s). You've no more bird seed on you.", what, pecksLeft(have))
		}
		return fmt.Sprintf("%s is empty, and you've no bird seed. Rub some out of a wheat sheaf at a bench, or buy it at the store.", capFirst(what))
	}
	if have >= 12 {
		return capFirst(what) + " is as full as it'll hold."
	}
	n = min(n, 12-have)
	a.Inv.Take(IBirdSeed, n)
	if o.Items == nil {
		o.Items = map[ItemID]int{}
	}
	o.Items[IBirdSeed] += n
	return fmt.Sprintf("You put %s of seed on %s.", plural(n, "a handful", fmt.Sprintf("%d handfuls", n)), what)
}

func pecksLeft(handfuls int) string {
	if handfuls <= 1 {
		return "a little"
	}
	return fmt.Sprintf("%d handfuls", handfuls)
}

// FillBirdBath: buckets from the well or river.
func (w *World) FillBirdBath(a *Actor, o *Object) string {
	if o.Stage >= 4 {
		return "The bath's full."
	}
	msg := w.FillTrough(a, o)
	if o.Stage == 8 {
		o.Stage = 6 // a shallow basin: six days' worth in spring
		return "You carry a bucket over and fill the bird bath."
	}
	return msg
}

// birdFoodTick, every game hour: the birds of each part of the valley find
// and eat what's put out where you aren't watching (where you are, the
// birds in sight do the eating, a peck at a time); seed spoils in the wet
// after a few days; baths dry out.
func (w *World) birdFoodTick() {
	if w.Eco == nil {
		return
	}
	near := func(m *Map, x, y float64) bool {
		p := w.Player
		return w.liveBirdsActive() && p.Map == m && math.Abs(p.X-x) < 20*TS && math.Abs(p.Y-y) < 15*TS
	}
	keep := w.BirdFood[:0]
	for _, fp := range w.BirdFood {
		m := w.Maps[fp.Map]
		if m == nil || fp.Left <= 0.01 {
			continue
		}
		if w.Day()-fp.Day > 5 && w.Weather.Rain > 0.3 || w.Day()-fp.Day > 12 {
			continue // spoilt in the wet, or blown into the grass
		}
		if !near(m, fp.X, fp.Y) {
			w.foodEatenUnseen(m, fp.X, fp.Y, &fp.Left, &fp.Found, false, 60)
		}
		keep = append(keep, fp)
	}
	w.BirdFood = keep
	for _, o := range w.Over.Objects {
		switch o.Kind {
		case OBirdTable, OHangingFeeder:
			if o.Items[IBirdSeed] > 0 && !near(o.Map, o.X, o.Y) {
				left := float64(o.Items[IBirdSeed]) * handful
				found := w.feederFound[o.ID]
				w.foodEatenUnseen(o.Map, o.X, o.Y, &left, &found, o.Kind == OHangingFeeder, 60)
				w.setFeederFound(o.ID, found)
				o.Items[IBirdSeed] = int(math.Ceil(left/handful - 0.001))
			}
		}
	}
}

// birdBathsDay: the water goes, faster in summer.
func (w *World) birdBathsDay() {
	for _, o := range w.Over.Objects {
		if o.Kind == OBirdBath && o.Stage > 0 {
			o.Stage--
			if w.Season() == 1 && o.Stage > 0 {
				o.Stage--
			}
		}
	}
}

// feederFound: how long the birds have had to find a feeder.
func (w *World) setFeederFound(id int, v float64) {
	if w.feederFound == nil {
		w.feederFound = map[int]float64{}
	}
	w.feederFound[id] = v
}

// seedEatersAt: the seed-eating birds of the part of the valley at (x, y)
// (the small ones only, if smallOnly), and how quickly they'd notice
// something new.
func (w *World) seedEatersAt(m *Map, x, y float64, smallOnly bool) (n float64, curiousN float64, rg *EcoRegion) {
	ri := w.ecoRegionAt(m, x, y)
	if ri < 0 {
		return 0, 0, nil
	}
	rg = w.Eco.Regions[ri]
	for bi, b := range Birds {
		if !seedEater(b) || smallOnly && b.Size > 1 || bi >= len(rg.Birds) {
			continue
		}
		c := rg.Birds[bi].count()
		n += c
		if curious(b) {
			curiousN += c
		}
	}
	return n, curiousN, rg
}

// findDelay: game minutes before the birds about find food put out.
func findDelay(n, curiousN float64) float64 {
	if n <= 0 {
		return math.Inf(1)
	}
	d := 240 / (1 + n/40)
	if curiousN > 0 {
		d = math.Min(d, 90/(1+curiousN/10))
	}
	return math.Max(10, d)
}

// foodEatenUnseen: mins of the birds finding and eating food at (x, y).
func (w *World) foodEatenUnseen(m *Map, x, y float64, left, found *float64, smallOnly bool, mins float64) {
	n, cu, rg := w.seedEatersAt(m, x, y, smallOnly)
	if rg == nil || n <= 0 || w.Daylight() < 0.3 {
		return
	}
	*found += mins
	if *found < findDelay(n, cu) {
		return
	}
	// a share of the land's seed-eaters come to it: a land's birds spread
	// over its ground, so the share is the neighbourhood's
	area := math.Max(400, float64((rg.X1-rg.X0)*(rg.Y1-rg.Y0)))
	visitors := math.Min(n, n*120/area+1)
	eat := math.Min(*left, visitors*0.6*mins/60*6)
	*left -= eat
	rg.Seeds += eat * 0.01 // what they eat is their food
}

// lbFoodSpot: a place put out with food, in sight.
type lbFoodSpot struct {
	X, Y, H   float64
	Pile      *FoodPile
	Obj       *Object
	SmallOnly bool
	Bath      bool
	Carrion   bool // a carcass: for the crows, ravens and buzzards
}

// lbFoods: the food and water put out about you that the birds know of.
func (w *World) lbFoods() []lbFoodSpot {
	p := w.Player
	m := p.Map
	var out []lbFoodSpot
	R := float64(lbRange * TS)
	for _, fp := range w.BirdFood {
		if fp.Map != m.ID || fp.Left <= 0.01 || math.Abs(fp.X-p.X) > R || math.Abs(fp.Y-p.Y) > R {
			continue
		}
		n, cu, _ := w.seedEatersAt(m, fp.X, fp.Y, false)
		if fp.Found < findDelay(n, cu) {
			continue
		}
		out = append(out, lbFoodSpot{X: fp.X, Y: fp.Y, H: m.GroundY(fp.X, fp.Y), Pile: fp})
	}
	for _, o := range m.Objects {
		if math.Abs(o.X-p.X) > R || math.Abs(o.Y-p.Y) > R || o.Hidden {
			continue
		}
		switch o.Kind {
		case OBirdTable, OHangingFeeder:
			if o.Items[IBirdSeed] <= 0 {
				continue
			}
			small := o.Kind == OHangingFeeder
			n, cu, _ := w.seedEatersAt(m, o.X, o.Y, small)
			if w.feederFound[o.ID] < findDelay(n, cu) {
				continue
			}
			h := 13 * kV
			if small {
				h = 15 * kV
			}
			out = append(out, lbFoodSpot{X: o.X, Y: o.Y, H: m.GroundY(o.X, o.Y) + h, Obj: o, SmallOnly: small})
		case OBirdBath:
			if o.Stage > 0 {
				out = append(out, lbFoodSpot{X: o.X, Y: o.Y, H: m.GroundY(o.X, o.Y) + 9*kV, Obj: o, SmallOnly: true, Bath: true})
			}
		case OCarcass:
			// the smell of it and the sight of the first crow down bring the rest
			out = append(out, lbFoodSpot{X: o.X, Y: o.Y, H: m.GroundY(o.X, o.Y), Obj: o, Carrion: true})
		}
	}
	return out
}

// lbFoodsFound: the birds about you find what's put out while you watch.
func (w *World) lbFoodsFound(mins float64) {
	p := w.Player
	m := p.Map
	for _, fp := range w.BirdFood {
		if fp.Map == m.ID && math.Abs(fp.X-p.X) < 20*TS && math.Abs(fp.Y-p.Y) < 15*TS && w.Daylight() >= 0.3 {
			fp.Found += mins
		}
	}
	for _, o := range m.Objects {
		if (o.Kind == OBirdTable || o.Kind == OHangingFeeder) && o.Items[IBirdSeed] > 0 && math.Abs(o.X-p.X) < 20*TS && w.Daylight() >= 0.3 {
			w.setFeederFound(o.ID, w.feederFound[o.ID]+mins)
		}
	}
}

// lbEat: a bird at the food takes a peck.
func (w *World) lbEat(b *LiveBird, f *lbFoodSpot) bool {
	bite := 0.4 + float64(Birds[b.Sp].Size)*0.3
	ri := w.ecoRegionAt(w.Player.Map, b.X, b.Y)
	switch {
	case f.Bath:
		if f.Obj.Stage <= 0 {
			return false
		}
		return true // a drink and a splash: the water goes by the day
	case f.Carrion:
		if f.Obj.Hidden || f.Obj.Map == nil {
			return false
		}
		f.Obj.Life -= bite * 20 // picked over, it goes sooner
		return true
	case f.Pile != nil:
		if f.Pile.Left <= 0.01 {
			return false
		}
		bite = math.Min(bite, f.Pile.Left)
		f.Pile.Left -= bite
	case f.Obj != nil:
		have := f.Obj.Items[IBirdSeed]
		if have <= 0 {
			return false
		}
		// a handful is taken a peck at a time; the count drops as handfuls go
		if w.feederPecks == nil {
			w.feederPecks = map[int]float64{}
		}
		w.feederPecks[f.Obj.ID] += bite
		if w.feederPecks[f.Obj.ID] >= handful {
			w.feederPecks[f.Obj.ID] -= handful
			f.Obj.Items[IBirdSeed]--
		}
	}
	if ri >= 0 {
		w.Eco.Regions[ri].Seeds += bite * 0.01
	}
	return true
}

// ---------------------------------------------------------------------
// Painting

func PaintBirdTable() *Img {
	m := e.NewImage(14, 30)
	m.FillRect(6, 10, 2, 19, e.Hex(0x6a4a2a))
	m.FillRect(4, 26, 6, 3, e.Hex(0x5a3a1e))
	m.FillRect(0, 7, 14, 3, e.Hex(0x9a6a3a))
	m.FillRect(0, 6, 1, 1, e.Hex(0x9a6a3a))
	m.FillRect(13, 6, 1, 1, e.Hex(0x9a6a3a))
	m.FillRect(2, 1, 10, 2, e.Hex(0x7a5232))
	m.FillRect(2, 3, 1, 4, e.Hex(0x7a5232))
	m.FillRect(11, 3, 1, 4, e.Hex(0x7a5232))
	m.Outline(cOutline)
	return m
}

func PaintSeedFeeder() *Img {
	m := e.NewImage(14, 32)
	m.FillRect(2, 2, 2, 29, e.Hex(0x6a4a2a))
	m.FillRect(2, 2, 9, 2, e.Hex(0x6a4a2a))
	m.VLine(9, 4, 7, e.Hex(0x8a7a5a))
	m.FillRect(7, 8, 5, 9, e.Hex(0xb89a62))
	m.FillRect(8, 10, 3, 5, e.Hex(0xd8c890))
	m.FillRect(6, 17, 7, 1, e.Hex(0x6a4a2a))
	m.Outline(cOutline)
	return m
}

func PaintBirdBath() *Img {
	m := e.NewImage(16, 18)
	m.FillRect(6, 6, 4, 9, e.Hex(0x9a968a))
	m.FillRect(4, 14, 8, 3, e.Hex(0x8a867a))
	m.FillEllipse(0, 2, 16, 5, e.Hex(0xaaa69a))
	m.FillEllipse(2, 3, 12, 3, e.Hex(0x6a8aa0))
	m.Outline(cOutline)
	return m
}

func paintBirdFeedIcon(m *Img, id ItemID) bool {
	switch id {
	case IBirdSeed:
		m.FillEllipse(3, 6, 10, 8, e.Hex(0xc8a868))
		m.FillRect(6, 3, 4, 4, e.Hex(0xa88848))
		for _, p := range [][2]int{{5, 9}, {8, 8}, {10, 10}, {7, 11}} {
			m.Set(p[0], p[1], e.Hex(0x6a5028))
		}
	case IBirdTable:
		m.VLine(8, 6, 15, e.Hex(0x6a4a2a))
		m.FillRect(2, 5, 12, 2, e.Hex(0x9a6a3a))
		m.FillRect(3, 1, 10, 1, e.Hex(0x7a5232))
	case IHangingFeeder:
		m.VLine(4, 1, 15, e.Hex(0x6a4a2a))
		m.FillRect(8, 5, 5, 8, e.Hex(0xb89a62))
		m.HLine(4, 10, 1, e.Hex(0x6a4a2a))
	case IBirdBath:
		m.FillEllipse(1, 4, 14, 5, e.Hex(0xaaa69a))
		m.FillEllipse(3, 5, 10, 3, e.Hex(0x6a8aa0))
		m.FillRect(6, 8, 4, 7, e.Hex(0x9a968a))
	default:
		return false
	}
	return true
}
