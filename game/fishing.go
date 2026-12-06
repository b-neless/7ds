package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Fishing against the real waters. A line goes into a particular tile of a
// particular reach; what takes the bait is one of the fish living in that
// reach, chosen by how many of each there are and how keen each kind is at
// this hour, in this season and weather, on this bait and at this depth.
// A fish that's landed is gone from the water; one that gets away isn't.
// The cast reaches further, and the angler reads the water and plays the
// fish better, with practice. Every kind you land goes in the bestiary,
// with your best fish of it, where and when, and what you've learned it
// takes.

// FishNote: what you know of a kind of fish from catching it.
type FishNote struct {
	First    int            // the day you first landed one
	Caught   int            // landed
	Lost     int            // hooked and lost
	Released int            // let go alive
	Best     int            // heaviest, in ounces
	BestDay  int            `json:",omitempty"`
	BestAt   string         `json:",omitempty"` // the reach it came from
	Baits    map[string]int `json:",omitempty"` // what it took
	Hours    [4]int         // dawn, day, dusk, night
}

// fishTileAhead: the water a's line goes into, and whether there is any.
// From the bank a cast reaches further with practice, out to the deep.
func (w *World) fishTileAhead(a *Actor) (int, int, bool) {
	m := a.Map
	if m == nil || m.Indoor || m.Under {
		return 0, 0, false
	}
	if a.InBoat != nil {
		tx, ty := a.TileXY()
		return tx, ty, m.At(tx, ty).IsWater()
	}
	if h := w.iceHoleAhead(a); h != nil {
		return h.TX, h.TY, true
	}
	fx, fy := dirVec(a.Dir)
	tx, ty := a.TileXY()
	reach := tackleOf(a).Reach
	if a.P != nil {
		reach += int(math.Min(2, a.P.Skill("fishing")/30))
	}
	bx, by, ok := 0, 0, false
	for r := 1; r <= reach; r++ {
		nx, ny := tx+int(fx)*r, ty+int(fy)*r
		if !m.In(nx, ny) {
			break
		}
		if !m.At(nx, ny).IsWater() {
			break // the far bank, or ice
		}
		bx, by, ok = nx, ny, true
	}
	return bx, by, ok
}

// castAt: the cast into a tile of water.
func (w *World) castAt(m *Map, tx, ty int, bait ItemID) FishCast {
	x, y := tileCenter(tx, ty)
	h := w.Hour()
	rise, set := w.sunTimes()
	c := FishCast{Region: w.ecoRegionAt(m, x, y), Deep: m.At(tx, ty) == TDeep, Hour: int(h), Season: w.Season(), Bait: bait,
		Light: lightAt(h, rise, set), Pond: w.pondAt(m, tx, ty)}
	c.Ice = w.objAtTile(m, tx, ty) != nil && w.objAtTile(m, tx, ty).Kind == OIceHole
	k := w.Weather.Kind
	c.Rain = k == WRain || k == WStorm
	c.Bright = k == WClear && c.Season == 1 && h >= 10 && h < 16
	return c
}

// castFor: the cast a would make now.
func (w *World) castFor(a *Actor, bait ItemID) (FishCast, bool) {
	tx, ty, ok := w.fishTileAhead(a)
	if !ok || w.eco() == nil {
		return FishCast{Region: -1}, false
	}
	c := w.castAt(a.Map, tx, ty, bait)
	if w.iceHoleAhead(a) != nil {
		c.Ice = true
	}
	return c, c.Region >= 0 || c.Pond != nil
}

// FishCatch: what would take a's bait here and now (a look at the odds,
// for tests and the curious: nothing leaves the water).
func (w *World) FishCatch(a *Actor) ItemID {
	c, ok := w.castFor(a, IWorm)
	if !ok {
		return IFish
	}
	fi := w.eco().HookFish(c, w.amb())
	if fi < 0 {
		return IFish
	}
	return Fishes[fi].Item
}

// fishWeight: a typical fish of a kind out of the middle reach, in ounces.
func (w *World) fishWeight(id ItemID) int {
	if id == ILegendPike {
		return 560 + w.Rng.Intn(100)
	}
	fi := fishOfItem(id)
	if fi < 0 || w.eco() == nil {
		return 8
	}
	_, oz := w.eco().FishSize(3, fi, w.Rng) // the middle reach, by the village
	return oz
}

// biteOdds: the chance of a bite on this cast, with the rise and the
// angler's craft.
func (w *World) biteOdds(a *Actor, c FishCast) float64 {
	odds := w.eco().BiteChance(c)
	if w.theRise() && !c.Ice {
		odds = 1 - (1-odds)*0.75 // they're feeding
	}
	if a.P != nil {
		odds = 1 - (1-odds)*(1-math.Min(0.2, a.P.Skill("fishing")/250)) // knowing where they lie
	}
	return odds
}

// landChance: the chance of bringing a hooked fish to the bank. Big fish
// fight; practice and a boat help.
func landChance(a *Actor, f *FishDef, oz int) float64 {
	p := 0.93 - 0.4*float64(oz)/f.MaxOz
	if a.P != nil {
		p += math.Min(0.12, a.P.Skill("fishing")/250)
	}
	if a.InBoat != nil {
		p += 0.04
	}
	p *= tackleOf(a).Land
	if oz >= 64 && a.Inv != nil && a.Inv.Count(ILandingNet) == 0 && a.NPC == nil {
		p *= 0.85 // hauled up the bank by the line, a big fish often tears free
	}
	return clampF(p, 0.3, 0.98)
}

// biteFor: the float sits, or something takes the bait. Returns the
// cast, the water it went into and the kind that bit (-1: nothing).
func (w *World) biteFor(a *Actor, bait ItemID) (FishCast, int, int, int) {
	ec := w.eco()
	c, ok := w.castFor(a, bait)
	tx, ty, _ := w.fishTileAhead(a)
	if ok && c.Pond == nil {
		if s := w.snag(tx, ty); s != nil {
			w.landSnag(a, s)
			return c, tx, ty, -1
		}
	}
	if !ok || ec == nil || !w.Rng.Chance(w.biteOdds(a, c)) {
		w.Float(a.Map, a.X, a.Y-36, pickAmb(w, "Nothing's biting.", "Not a nibble.", "The float sits still."), 0xc0c0c0)
		if a.P != nil {
			a.P.GrowSkill("fishing", 0.03)
		}
		return c, tx, ty, -1
	}
	return c, tx, ty, ec.HookFish(c, w.Rng)
}

// resolveCast: the simple way: a bite, and the odds of landing it, played
// out at once. Returns what was landed.
func (w *World) resolveCast(a *Actor, bait ItemID) ItemID {
	c, _, _, fi := w.biteFor(a, bait)
	if fi < 0 {
		return INone
	}
	f := Fishes[fi]
	age, oz := w.eco().sizeOf(c, fi, w.Rng)
	if !w.Rng.Chance(landChance(a, f, oz)) {
		msg := "It got away..."
		if float64(oz) > f.AvgOz*2.5 && oz >= 48 {
			msg = "Something big... and the line goes slack."
		}
		w.Float(a.Map, a.X, a.Y-36, msg, 0xc0c0c0)
		w.noteFish(a, fi, 0, c, "", false)
		w.spendFly(a, bait, false)
		if a.P != nil {
			a.P.GrowSkill("fishing", 0.15)
		}
		return INone
	}
	return w.landFish(a, c, fi, oz, age, bait)
}

// landFish: a fish on the bank: out of its water and into your bag (or
// keepnet), logged, and practice gained.
func (w *World) landFish(a *Actor, c FishCast, fi, oz int, age float64, bait ItemID) ItemID {
	ec := w.eco()
	f := Fishes[fi]
	if ec == nil || ec.takeCast(c, fi) == 0 {
		w.Float(a.Map, a.X, a.Y-36, "It got away...", 0xc0c0c0)
		return INone
	}
	id := f.Item
	w.spendFly(a, bait, true)
	a.Inv.Add(id, 1)
	logCatch(a, id, 1)
	w.derbyCatch(a, id, oz)
	w.hobby("fishing", 0.5)
	where := ""
	if rg := ec.waterOf(c); rg != nil {
		where = rg.Name
	}
	w.noteFish(a, fi, oz, c, where, true)
	if a.P != nil {
		a.P.GrowSkill("fishing", 0.5+math.Min(1.5, float64(oz)/f.AvgOz*0.3))
		a.P.Live = append(a.P.Live, LiveFish{Item: id, Clock: w.Clock, Oz: oz, Age: age})
		if len(a.P.Live) > 12 {
			a.P.Live = a.P.Live[len(a.P.Live)-12:]
		}
	}
	if w.fishClosed(c.Region) && a == w.Player {
		w.closedWaterSeen(a, c.Region)
	}
	w.Float(a.Map, a.X, a.Y-36, fmt.Sprintf("+%s (%s)", Items[id].Name, weightStr(oz)), 0xa0d0ff)
	return id
}

// noteFish: the bestiary's angling log.
func (w *World) noteFish(a *Actor, fi, oz int, c FishCast, where string, landed bool) {
	if a != w.Player || a.P == nil {
		return
	}
	p := a.P
	if p.Angling == nil {
		p.Angling = map[string]*FishNote{}
	}
	f := Fishes[fi]
	n := p.Angling[f.Key]
	if n == nil {
		if !landed {
			return // you never saw what it was
		}
		n = &FishNote{First: w.Day()}
		p.Angling[f.Key] = n
		w.Toast("New in your bestiary: "+lower(f.Name)+", landed from "+where+".", 0xd8c898)
	}
	if !landed {
		n.Lost++
		return
	}
	n.Caught++
	if n.Baits == nil {
		n.Baits = map[string]int{}
	}
	bait := "a bare hook"
	if c.Bait != INone {
		bait = lower(Items[c.Bait].Name)
	}
	n.Baits[bait]++
	n.Hours[c.Light]++
	if oz > n.Best {
		if n.Best > 0 {
			w.Toast(fmt.Sprintf("Your best %s yet: %s.", f.Key, weightStr(oz)), 0xffe080)
		}
		n.Best, n.BestDay, n.BestAt = oz, w.Day(), where
	}
}

// --------------------------------------------------------------------------
// The village's fishers, traps and holes, against the same water

// npcCast: a villager's line into a tile; what they land (INone if nothing).
func (w *World) npcCast(a *Actor, m *Map, tx, ty int, odds float64) (ItemID, int) {
	ec := w.eco()
	if ec == nil {
		return INone, 0
	}
	bait := INone
	if a.Inv.Take(IWorm, 1) || a.NPC != nil {
		bait = IWorm // villagers dig a tin of worms before they go
	}
	c := w.castAt(m, tx, ty, bait)
	if c.Region < 0 || !w.Rng.Chance(ec.BiteChance(c)*odds) {
		return INone, 0
	}
	fi := ec.HookFish(c, w.Rng)
	if fi < 0 {
		return INone, 0
	}
	age, oz := ec.FishSize(c.Region, fi, w.Rng)
	if !w.Rng.Chance(landChance(a, Fishes[fi], oz)) || ec.TakeFish(c.Region, fi, 1) == 0 {
		return INone, 0
	}
	w.noteAngler(a, fi)
	// when the catches have gone thin, the fishers put the small ones
	// back to grow on and spawn
	if a.NPC != nil && a.NPC.Role == RoleFisher && w.fishingPoor() && float64(oz) < Fishes[fi].AvgOz {
		ec.ReturnFish(c.Region, fi, age)
		if a.BubbleT <= 0 {
			a.Say(pickAmb(w, "Too small. Grow on, little one.", "Back you go. Come back bigger.", "Not this year."), 2)
		}
		return INone, 0
	}
	return Fishes[fi].Item, oz
}

// spotWater: the water a bank spot faces.
func spotWater(o *Object) (int, int) {
	return o.TX + dirOfSpot(o), o.TY
}

// trapCatch: what swims into a willow trap overnight: eels and crayfish
// mostly, and the small fish of the bottom.
func (ec *Eco) trapCatch(rg *EcoRegion, r *e.Rand) int {
	if rg == nil || len(rg.Fish) != len(Fishes) || rg.Water <= 0 {
		return -1
	}
	trap := map[string]float64{"eel": 1, "crayfish": 1.2, "gudgeon": 0.4, "perch": 0.25, "roach": 0.25, "burbot": 0.4, "minnow": 0.15, "tench": 0.3}
	ws := make([]float64, len(Fishes))
	tot := 0.0
	for fi, f := range Fishes {
		n := rg.Fish[fi].hookable(f)
		if n < 1 {
			continue
		}
		ws[fi] = n / rg.Water * trap[f.Key]
		tot += ws[fi]
	}
	if tot <= 0 || !r.Chance(1-math.Exp(-tot*1.2)) {
		return -1
	}
	x := r.Float() * tot
	for fi, wt := range ws {
		if x < wt {
			return fi
		}
		x -= wt
	}
	return -1
}

// --------------------------------------------------------------------------
// What shows on the water

// surfaceFeeders: how many fish might show at the surface of a reach now,
// against an ordinary river.
func (ec *Eco) surfaceFeeders(ri, light, season int) float64 {
	if ri < 0 || ri >= len(ec.Regions) || len(ec.Regions[ri].Fish) != len(Fishes) || ec.Regions[ri].Water <= 0 {
		return 0
	}
	rg := ec.Regions[ri]
	n, k := 0.0, 0.0
	for fi, f := range Fishes {
		if f.Diet[FInsects] < 0.4 || f.Deep > 0.6 {
			continue
		}
		n += rg.Fish[fi].Adult * fishActivity(f, light, season)
		k += f.Waters[WRiver] * f.Density * rg.Water
	}
	if k <= 0 {
		return 0
	}
	return n / k
}

// glimmer: how many glimmerdace a reach holds against its fill.
func (ec *Eco) glimmer(ri int) float64 {
	fi := fishIdx("glimmerdace")
	if fi < 0 || ri < 0 || ri >= len(ec.Regions) || len(ec.Regions[ri].Fish) != len(Fishes) || ec.Regions[ri].Water <= 0 {
		return 0
	}
	return ec.Regions[ri].Fish[fi].Adult / (ec.Regions[ri].Water * Fishes[fi].Density)
}

// glimmerdaceGlow: on summer nights the glimmerdace shoals drift as faint
// green lights in the shallows, as many as there are fish.
func (w *World) glimmerdaceGlow() {
	p := w.Player
	ec := w.Eco
	if p == nil || ec == nil || p.Map != w.Over || w.Season() == 3 {
		return
	}
	h := w.Hour()
	if h > 3.5 && h < 21.5 {
		return
	}
	r := w.amb()
	m := w.Over
	for tries := 0; tries < 6; tries++ {
		x, y := p.X+r.FRange(-280, 280), p.Y+r.FRange(-160, 160)
		if m.At(int(x)/TS, int(y)/TS) != TWater {
			continue
		}
		if !r.Chance(math.Min(1, ec.glimmer(w.ecoRegionAt(m, x, y))) * 0.5) {
			return
		}
		w.Parts = append(w.Parts, &Particle{Kind: PRing, Map: m, X: x, Y: y, Z: 0, Life: 2.2, Max: 2.2, Size: 1, Col: 0x9affc0})
		return
	}
}

// --------------------------------------------------------------------------
// The bestiary's fish

// fishRows: the fish, after the beasts; unknown kinds are locked.
func (w *World) fishRows() ([]string, []int) {
	order := make([]int, len(Fishes))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool { return Fishes[order[i]].Name < Fishes[order[j]].Name })
	var rows []string
	var idx []int
	for _, fi := range order {
		f := Fishes[fi]
		label := "~ ???"
		if w.fishNote(f.Key) != nil {
			label = "~ " + f.Name
		}
		if w.Eco != nil && w.Eco.FishStatus(fi) == "Extinct" {
			label += " (extinct)"
		}
		rows = append(rows, label)
		idx = append(idx, -1-fi)
	}
	return rows, idx
}

func (w *World) fishNote(key string) *FishNote {
	p := w.Player
	if p == nil || p.P == nil || p.P.Angling == nil {
		return nil
	}
	return p.P.Angling[key]
}

// FishStatus: how a kind stands in the country's waters.
func (ec *Eco) FishStatus(fi int) string {
	f := Fishes[fi]
	if _, ok := ec.Extinct["fish:"+f.Key]; ok || !ec.fishAlive(fi) {
		return "Extinct"
	}
	all, valley := ec.fishCount(fi)
	mean, peak, n := 0.0, 0, 0
	for i := len(ec.History) - 1; i >= 0; i-- {
		y := ec.History[i]
		if len(y.FishPop) != len(Fishes) {
			continue
		}
		if n < 5 {
			mean += float64(y.FishPop[fi])
			n++
		}
		if y.FishPop[fi] > peak {
			peak = y.FishPop[fi]
		}
	}
	if n > 0 {
		mean /= float64(n)
	}
	s := "Common"
	switch {
	case all < 30 || peak > 0 && float64(all) < float64(peak)*0.12:
		s = "Endangered"
	case all < 150 || peak > 0 && float64(all) < float64(peak)*0.3:
		s = "Scarce"
	case mean > 0 && float64(all) < mean*0.7:
		s = "Declining"
	case mean > 0 && float64(all) > mean*1.3:
		s = "Thriving"
	}
	if valley == 0 && ec.fishValleyKind(fi) {
		s += "; none in the Wend"
	}
	return s
}

// fishPage: what the bestiary says of a kind of fish.
func (w *World) fishPage(fi int) (string, []string) {
	f := Fishes[fi]
	n := w.fishNote(f.Key)
	ec := w.Eco
	if n == nil {
		if ec != nil && ec.FishStatus(fi) == "Extinct" {
			return "???", []string{"Whatever swam here once is gone now: the last of them died before you ever landed one."}
		}
		return "???", []string{"You haven't landed one of these yet. Fish every water you can find, at every hour."}
	}
	status := "Unknown"
	if ec != nil {
		status = ec.FishStatus(fi)
	}
	lines := []string{fmt.Sprintf("Fish. Standing: %s.", status)}
	caught := fmt.Sprintf("First landed on day %d; %d landed", n.First, n.Caught)
	if n.Released > 0 {
		caught += fmt.Sprintf(", %d let go", n.Released)
	}
	if n.Lost > 0 {
		caught += fmt.Sprintf(", %d lost", n.Lost)
	}
	lines = append(lines, caught+".")
	if n.Best > 0 {
		lines = append(lines, fmt.Sprintf("Your best: %s, from %s on day %d.", weightStr(n.Best), n.BestAt, n.BestDay))
	}
	lines = append(lines, f.Lore)
	if l := w.fishLessonLine(fi); l != "" {
		lines = append(lines, l)
	}
	var waters []string
	for k := WRiver; k <= WTarn; k++ {
		if f.Waters[k] >= 0.5 {
			waters = append(waters, waterKindNames[k])
		}
	}
	facts := []string{"lives in " + strings.Join(waters, " and ")}
	if n.Caught >= 3 {
		facts = append(facts, fmt.Sprintf("grows to %s or more; most are %s", weightStr(int(f.MaxOz*0.7)), weightStr(int(f.AvgOz))))
	}
	lines = append(lines, capFirst(strings.Join(facts, "; "))+".")
	// what you've learned by catching them
	if n.Caught >= 5 {
		names := []string{"at dawn", "by day", "at dusk", "at night"}
		best, bi := 0, -1
		for i, c := range n.Hours {
			if c > best {
				best, bi = c, i
			}
		}
		if bi >= 0 {
			lines = append(lines, "You've had most of yours "+names[bi]+".")
		}
	}
	if len(n.Baits) > 0 && n.Caught >= 2 {
		var bs []string
		keys := make([]string, 0, len(n.Baits))
		for b := range n.Baits {
			keys = append(keys, b)
		}
		sort.Strings(keys)
		for _, b := range keys {
			bs = append(bs, fmt.Sprintf("%s (%d)", b, n.Baits[b]))
		}
		lines = append(lines, "Taken on: "+strings.Join(bs, ", ")+".")
	}
	return f.Name, lines
}

// --------------------------------------------------------------------------
// The fishers' reckoning: which reach has been giving fish lately

// tallyFishing: a fisher's casts and catch, for the reach they were in.
func (w *World) tallyFishing(m *Map, tx, ty, casts, got int) {
	x, y := tileCenter(tx, ty)
	ri := w.ecoRegionAt(m, x, y)
	if ri < 0 || ri >= 9 {
		return
	}
	for len(w.FishTally) < 9 {
		w.FishTally = append(w.FishTally, [2]float64{})
	}
	w.FishTally[ri][0] += float64(casts)
	w.FishTally[ri][1] += float64(got)
}

// fishTallyDay: old outings count for less.
func (w *World) fishTallyDay() {
	for i := range w.FishTally {
		w.FishTally[i][0] *= 0.95
		w.FishTally[i][1] *= 0.95
	}
}

// fishersReach: the valley reach the fishers think best, from their own
// catches; a reach nobody's tried lately gets a look now and then.
func (w *World) fishersReach() int {
	ec := w.Eco
	if ec == nil {
		return -1
	}
	best, bs := -1, -1.0
	for ri := 0; ri < 9 && ri < len(ec.Regions); ri++ {
		if ec.Regions[ri].Water < 20 || w.fishClosed(ri) {
			continue
		}
		score := 0.5 // untried: worth a look
		if ri < len(w.FishTally) && w.FishTally[ri][0] >= 2 {
			score = (w.FishTally[ri][1] + 0.5) / (w.FishTally[ri][0] + 1)
		}
		score += w.Rng.Float() * 0.15
		if score > bs {
			best, bs = ri, score
		}
	}
	return best
}

// fishingPoor: the fishers' catches lately are thin everywhere they've tried.
func (w *World) fishingPoor() bool {
	casts, got := 0.0, 0.0
	for _, t := range w.FishTally {
		casts += t[0]
		got += t[1]
	}
	return casts >= 20 && got/casts < 0.2
}

// bankIn: a dry bank tile in a valley reach with open water beside it,
// and that water.
func (w *World) bankIn(ri int) (bx, by, wx, wy int, ok bool) {
	ec := w.Eco
	if ec == nil || ri < 0 || ri >= 9 {
		return
	}
	rg := ec.Regions[ri]
	m := w.Over
	var cands [][4]int
	for y := rg.Y0; y < rg.Y1; y++ {
		for x := rg.X0; x < rg.X1; x++ {
			if !m.Walkable(x, y) || m.At(x, y).IsWater() || m.BldAt(x, y) >= 0 || w.objAtTile(m, x, y) != nil {
				continue
			}
			for _, d := range [][2]int{{1, 0}, {-1, 0}} {
				if m.At(x+d[0], y+d[1]).IsWater() && !m.pond[(y+d[1])*m.W+x+d[0]] {
					cands = append(cands, [4]int{x, y, x + d[0], y + d[1]})
					break
				}
			}
		}
	}
	if len(cands) == 0 {
		return
	}
	c := cands[w.Rng.Intn(len(cands))]
	return c[0], c[1], c[2], c[3], true
}

// fishInBag: how many fish someone's carrying.
func fishInBag(a *Actor) int {
	n := 0
	for _, f := range Fishes {
		n += a.Inv.Count(f.Item)
	}
	return n
}

// fishItems: every kind of fish, as items.
func fishItems() []ItemID {
	var ids []ItemID
	for _, f := range Fishes {
		ids = append(ids, f.Item)
	}
	return ids
}

// lightNow: dawn, day, dusk or night, now.
func (w *World) lightNow() int {
	rise, set := w.sunTimes()
	return lightAt(w.Hour(), rise, set)
}

// releaseFish: a fish let go alive goes back into the water it came from.
func (w *World) releaseFish(a *Actor, id ItemID, tx, ty int) {
	fi := fishOfItem(id)
	ec := w.Eco
	if fi < 0 || ec == nil {
		return
	}
	x, y := tileCenter(tx, ty)
	ec.ReturnFish(w.ecoRegionAt(w.Over, x, y), fi, Fishes[fi].Mature+1)
}

// --------------------------------------------------------------------------
// Catch and release, and the fishers' closed water

// LiveFish: a fish in the keepnet, alive for a while yet.
type LiveFish struct {
	Item  ItemID
	Clock float64 // when it was landed
	Oz    int
	Age   float64
}

const keepnetMinutes = 90

// liveFish: the freshest live fish of a kind in a's keepnet (-1 if none).
func (w *World) liveFish(a *Actor, id ItemID) int {
	if a.P == nil {
		return -1
	}
	for i := len(a.P.Live) - 1; i >= 0; i-- {
		l := a.P.Live[i]
		if l.Item == id && w.Clock-l.Clock <= keepnetTime(a) && a.Inv.Count(id) > 0 {
			return i
		}
	}
	return -1
}

// byWater: a is at the water's edge (or on it).
func (w *World) byWaterEdge(a *Actor) (int, int, bool) {
	if a.Map != w.Over {
		return 0, 0, false
	}
	if tx, ty, ok := w.fishTileAhead(a); ok {
		return tx, ty, true
	}
	tx, ty := a.TileXY()
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if a.Map.At(tx+d[0], ty+d[1]).IsWater() {
			return tx + d[0], ty + d[1], true
		}
	}
	return 0, 0, false
}

// canRelease: a live fish of this kind, and water to put it in.
func (w *World) canRelease(a *Actor, id ItemID) bool {
	if fishOfItem(id) < 0 || w.liveFish(a, id) < 0 {
		return false
	}
	_, _, ok := w.byWaterEdge(a)
	return ok
}

// ReleaseFish: let a live fish go back into the water you're by. It joins
// the fish of that reach again.
func (w *World) ReleaseFish(a *Actor, id ItemID) string {
	fi := fishOfItem(id)
	if fi < 0 {
		return ""
	}
	i := w.liveFish(a, id)
	if i < 0 {
		return "It's long dead: there's no letting it go now."
	}
	tx, ty, ok := w.byWaterEdge(a)
	if !ok {
		return "You need to be at the water to let it go."
	}
	l := a.P.Live[i]
	a.P.Live = append(a.P.Live[:i], a.P.Live[i+1:]...)
	a.Inv.Take(id, 1)
	x, y := tileCenter(tx, ty)
	if p := w.pondAt(a.Map, tx, ty); p != nil {
		w.stockPond(p, fi, l.Age)
	} else if ec := w.eco(); ec != nil {
		ec.ReturnFish(w.ecoRegionAt(a.Map, x, y), fi, l.Age)
	}
	if n := w.fishNote(Fishes[fi].Key); n != nil {
		n.Released++
	}
	if a.P != nil {
		a.P.GrowSkill("fishing", 0.1)
	}
	w.Emit(a.Map, PSplash, x, y, 0, 3, 0xa0d0ff)
	w.Sound("splash", a)
	return fmt.Sprintf("You slip the %s (%s) back into the water. It hangs a moment in the shallows, then it's gone.", Fishes[fi].Key, weightStr(l.Oz))
}

// fishClosed: the fishers have agreed to leave a reach be for now.
func (w *World) fishClosed(ri int) bool {
	if ri < 0 || w.FishClosed == nil {
		return false
	}
	until, ok := w.FishClosed[ri]
	return ok && w.Day() < until
}

// fishClosingDay: when the catches have been thin a while, the fishers
// rest the reach that's worst fished till the spawning's done, and put
// it on the notice board.
func (w *World) fishClosingDay() {
	if w.FishClosed == nil {
		w.FishClosed = map[int]int{}
	}
	for _, ri := range sortedInts(w.FishClosed) {
		if until := w.FishClosed[ri]; w.Day() >= until {
			delete(w.FishClosed, ri)
			if ri < len(w.FishTally) {
				w.FishTally[ri] = [2]float64{} // a fresh reckoning for the rested water
			}
			if ec := w.Eco; ec != nil && ri < len(ec.Regions) {
				w.PostNotice(fmt.Sprintf("Day %d: the fishers have opened %s again. Fish it gently.", w.Day(), ec.Regions[ri].Name))
			}
		}
	}
	if !w.fishingPoor() || len(w.FishClosed) > 0 || w.Eco == nil {
		return
	}
	worst, wr := -1, 2.0
	for ri, t := range w.FishTally {
		if ri < len(w.Eco.Regions) && t[0] >= 8 && t[1]/t[0] < wr {
			worst, wr = ri, t[1]/t[0]
		}
	}
	if worst < 0 {
		return
	}
	// rest it for the next spawning season and the one after
	days := DaysPerSeason*2 + (DaysPerSeason - w.SeasonDay())
	w.FishClosed[worst] = w.Day() + days
	name := w.Eco.Regions[worst].Name
	w.PostNotice(fmt.Sprintf("Day %d: by the fishers' agreement, no fishing in %s for %d days, so the fish may spawn and the young grow on. Wen Lo.", w.Day(), name, days))
	w.Say("The fishers have closed %s to fishing for %d days", name, days)
}

// closedWaterSeen: fishing a closed reach costs you the fishers' goodwill
// if one of them sees it.
func (w *World) closedWaterSeen(a *Actor, ri int) {
	for _, o := range w.Actors {
		if o.NPC == nil || o.NPC.Role != RoleFisher || o.NPC.Dead || o.Map != a.Map || dist(o.X, o.Y, a.X, a.Y) > 260 {
			continue
		}
		r := o.NPC.R(a.ID)
		r.Respect = math.Max(-100, r.Respect-4)
		o.Say(pickAmb(w, "Oi! This water's closed!", "We agreed to rest this stretch!", "Leave them be till they've spawned!"), 3)
		return
	}
	w.Toast("This stretch is closed to fishing by the fishers' agreement till they've spawned.", 0xe0c0a0)
}

func sortedInts[V any](m map[int]V) []int {
	ks := make([]int, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Ints(ks)
	return ks
}
