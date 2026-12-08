package game

import (
	"fmt"
	"math"
	"strings"
)

// A day in a live place out in the realm (WORLD BIRTH §8, §17; liveplace.go).
// The people living there live by their own day, in their own place, with
// what's there: nothing of the valley's (its tavern, its chapel, its fairs)
// reaches them. They sleep in their beds (or bedrolls), eat what's in the
// house, buy bread at the market or at the inn with the coin their work
// brings in, draw water at the well, go out to their work by its hours
// (beyond the gate to the fields, the woods or the water; into a workshop;
// to a market stall; into the inn's kitchen), come home with their pay,
// rest on their rest day, spend an evening at the inn now and then, and
// mind their children. A family without the coin goes hungry; one without
// a roof sleeps in the street where its things are.

// raiseRoom: one of a live place's insides, and its way in from the street
// (for its people only: you can't follow them in).
func (w *World) raiseRoom(lp *LivePlace, m *Map, lr *LiveRoom) *Map {
	id := lr.mapID(lp.Name)
	if r := w.Maps[id]; r != nil {
		return r
	}
	r := NewMap(id, lr.Name, 5, 5, TFloorWood)
	r.Indoor, r.Town = true, lp.Name
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			if x == 0 || y == 0 || x == 4 || y == 4 {
				r.Set(x, y, TWall)
			}
		}
	}
	w.AddMap(r)
	m.Portals = append(m.Portals, &Portal{From: m, TX: lr.DX, TY: lr.DY, To: r, ToX: 2, ToY: 2, Dir: DirUp, Name: lr.Name, NPCOnly: true})
	r.Portals = append(r.Portals, &Portal{From: r, TX: 2, TY: 3, To: m, ToX: lr.DX, ToY: lr.DY, Dir: DirDown, Name: lr.Name, NPCOnly: true})
	BakeGround(r)
	return r
}

// liveRoom: a live place's inside by key, made if it isn't yet.
func (w *World) liveRoom(lp *LivePlace, key, name string, dx, dy int) *Map {
	m := w.liveMap(lp)
	if m == nil {
		return nil
	}
	for _, lr := range lp.Rooms {
		if lr.Key == key {
			return w.raiseRoom(lp, m, lr)
		}
	}
	lr := &LiveRoom{Key: key, Name: name, DX: dx, DY: dy}
	lp.Rooms = append(lp.Rooms, lr)
	return w.raiseRoom(lp, m, lr)
}

// facadeDoor: the street tile at a town building's door.
func facadeDoor(b *Building) (int, int) {
	d := 0
	if len(b.Doors) > 0 {
		d = b.Doors[0]
	}
	return b.X + d, b.Y + b.H
}

// facadeNamed: a town building by (part of) its name.
func facadeNamed(m *Map, pred func(b *Building) bool) []int {
	var out []int
	for i, b := range m.Facades {
		if pred(b) {
			out = append(out, i)
		}
	}
	return out
}

// outdoorTrade: work done beyond the gate.
func outdoorTrade(work string) bool {
	switch work {
	case "farmer", "herder", "woodcutter", "fisher", "labourer", "carter", "adventurer":
		return true
	}
	return false
}

// workRoom: where someone's work is: beyond the gate, or inside one of the
// town's buildings, the same one every day.
func (w *World) workRoom(a *Actor) *Map {
	n := a.NPC
	lp := w.livePlace(n.Region)
	if lp == nil {
		return nil
	}
	m := w.liveMap(lp)
	if m == nil {
		return nil
	}
	if outdoorTrade(n.Occupation) {
		return w.liveRoom(lp, "out", "Beyond the gate", 2, m.townSpawnY()+1)
	}
	var cands []int
	switch n.Occupation {
	case "servant":
		cands = facadeNamed(m, func(b *Building) bool { return b.Kind == BTavern })
	case "scholar":
		cands = facadeNamed(m, func(b *Building) bool { return b.Kind == BLibrary || b.Kind == BWarden || b.Kind == BChapel })
	}
	if len(cands) == 0 {
		cands = facadeNamed(m, func(b *Building) bool { return b.Kind == BHouse })
	}
	if len(cands) == 0 {
		return nil
	}
	i := cands[int(hash01(fmt.Sprintf("workplace:%d", a.ID))*float64(len(cands)))%len(cands)]
	b := m.Facades[i]
	dx, dy := facadeDoor(b)
	name := "A workshop"
	switch b.Kind {
	case BTavern:
		name = b.Name + "'s kitchen"
	case BLibrary, BWarden, BChapel:
		name = b.Name
	}
	return w.liveRoom(lp, fmt.Sprintf("work:%d", i), name, dx, dy)
}

// innRoom: the place's inn, inside.
func (w *World) innRoom(lp *LivePlace) *Map {
	m := w.liveMap(lp)
	if m == nil {
		return nil
	}
	for i, b := range m.Facades {
		if b.Kind == BTavern {
			dx, dy := facadeDoor(b)
			return w.liveRoom(lp, fmt.Sprintf("work:%d", i), b.Name+"'s kitchen", dx, dy)
		}
	}
	return nil
}

// innDoor: where you buy a loaf at the inn (the street at its door).
func (w *World) innDoor(m *Map) (float64, float64, bool) {
	for _, b := range m.Facades {
		if b.Kind == BTavern {
			dx, dy := facadeDoor(b)
			x, y := tileCenter(dx, dy)
			return x, y, true
		}
	}
	return 0, 0, false
}

// wageFactor: how well work pays in a place, by its wealth.
func (lp *LivePlace) wageFactor() float64 { return 0.7 + lp.Facts.S.Prosper/100*0.6 }

// breadPrice: a loaf in a live place: by the price of grain at its
// market, or the inn's price.
func (w *World) breadPrice(lp *LivePlace) int {
	if mk := w.econ().Markets[lp.Name]; mk != nil && mk.Price["grain"] > 0 {
		return int(math.Max(2, math.Min(10, math.Round(4*mk.Price["grain"]/goodBase["grain"]))))
	}
	return 4
}

// foodStall: the market stall that sells bread (the grain stall, or any).
func (w *World) foodStall(m *Map) *Object {
	var any *Object
	for _, o := range m.Objects {
		if o.Town != "market" || o.Hidden {
			continue
		}
		if o.Name == "Grain stall" {
			return o
		}
		if any == nil {
			any = o
		}
	}
	return any
}

// homeStore: where a live household keeps its food: the pantry, or the
// bundle of a household with no roof.
func (w *World) homeStore(a *Actor) *Object {
	n := a.NPC
	if n.Home != nil {
		return w.pantryOf(n.Home)
	}
	if lp := w.livePlace(n.Region); lp != nil {
		if m := w.liveMap(lp); m != nil {
			for _, o := range w.pitchObjs(m, n.House, OChest) {
				return o
			}
		}
	}
	return nil
}

// liveHomeSpot: where someone of a live place is at home: inside their house,
// or at their pitch.
func (w *World) liveHomeSpot(a *Actor) (*Map, float64, float64) {
	n := a.NPC
	if n.Home != nil {
		x, y := w.insidePoint(n.Home)
		return n.Home.Map, x, y
	}
	if h := w.liveHomeOf(a); h != nil {
		if lp := w.livePlace(n.Region); lp != nil {
			if m := w.liveMap(lp); m != nil {
				x, y := tileCenter(h.X+int(hash01(fmt.Sprintf("spot:%d:%d", a.ID, w.dayIndex()))*3), h.Y+1)
				return m, x, y
			}
		}
	}
	return a.Map, a.X, a.Y
}

// regionPlan: what someone living out in the realm does next.
func (w *World) regionPlan(a *Actor, blk ActKind) *Activity {
	n := a.NPC
	lp := w.livePlace(n.Region)
	if lp == nil || w.liveMap(lp) == nil {
		return w.planWander(a)
	}
	switch {
	case n.Injured || n.Sick.bedridden():
		return w.regionRest(a)
	case n.Needs[NEnergy] < 6 && blk != ActWork:
		return w.regionSleep(a)
	case n.Needs[NHunger] < 25 && blk != ActSleep:
		if act := w.regionEat(a, lp); act != nil {
			return act
		}
	case n.Thirst > 72 && blk != ActSleep:
		return w.regionDrink(a)
	case w.wantsPrivy(a) && blk != ActSleep:
		return w.regionPrivy(a)
	case n.Chill > 70 && blk != ActWork && blk != ActSleep:
		if act := w.regionWarm(a); act != nil {
			return act
		}
	case n.Grime > 80 && blk != ActWork && blk != ActSleep && (w.Hour() < 9 || w.Hour() > 18):
		return w.regionWash(a)
	}
	if act := w.expectantDay(a, lp, blk); act != nil {
		return act
	}
	switch blk {
	case ActSleep:
		return w.regionSleep(a)
	case ActMorning, ActLunch:
		if n.Needs[NHunger] < 75 {
			if act := w.regionEat(a, lp); act != nil {
				return act
			}
		}
		if blk == ActMorning {
			return w.regionAtHome(a, "starting the day", 30)
		}
	case ActWork:
		if n.Role == RoleChild || isChild(a) {
			return w.regionPlay(a)
		}
		if lp.Facts.S.Kind == "camp" {
			return w.campWork(a, lp) // the common work, every day but the rest day's evening (livecamp.go)
		}
		if lp.Facts.S.Kind == "sea" && a.NPC.Occupation == "sailor" && !w.IsRestDay() {
			if act := w.regionWork(a, lp); act != nil {
				return act // working the ship (ships.go)
			}
		}
		if lp.Facts.S.Kind == "road" || lp.Facts.S.Kind == "wild" || lp.Facts.S.Kind == "sea" {
			return w.roadDay(a, lp) // no work on the road or at the camp (liveroad.go)
		}
		if !w.IsRestDay() {
			if act := w.regionWork(a, lp); act != nil {
				return act
			}
		}
	case ActPlay:
		return w.regionPlay(a)
	case ActGoHome:
		return w.regionAtHome(a, "at home", 60)
	}
	return w.regionLeisure(a, lp)
}

// regionAtHome: some time at home (a seat if there's one).
func (w *World) regionAtHome(a *Actor, label string, dur float64) *Activity {
	if a.NPC.Home != nil {
		if act := w.planGoHome(a, dur); act != nil {
			act.Label = label
			return act
		}
	}
	m, x, y := w.liveHomeSpot(a)
	return newAct(ActGoHome, label, goTo(m, x, y), use(AnIdle, HNone, dur, nil))
}

// regionSleep: to bed: their own, or the floor of the house, or their
// bedroll in the street.
func (w *World) regionSleep(a *Actor) *Activity {
	n := a.NPC
	if n.Bed != nil {
		return w.planSleep(a) // their bed (or bedroll)
	}
	wake := n.NextWake(w)
	m, x, y := w.liveHomeSpot(a)
	sleep := useTick(AnIdle, HNone, 24*60, func(w *World, a *Actor, dm float64) {
		a.Sleeping = true
		if w.Clock >= wake && n.Needs[NEnergy] > 45 {
			n.Act.T = 1e9
		}
	}, func(w *World, a *Actor) bool {
		a.Sleeping = false
		return true
	})
	act := newAct(ActSleep, "sleeping", goTo(m, x, y), sleep)
	act.Until = 0
	return act
}

// regionRest: lying down, unwell or hurt.
func (w *World) regionRest(a *Actor) *Activity {
	n := a.NPC
	done := func(w *World, a *Actor) bool {
		w.StandUp(a)
		a.Sleeping = false
		return true
	}
	tick := func(w *World, a *Actor, dm float64) { a.Sleeping = true }
	if n.Bed != nil {
		return newAct(ActHeal, "resting, unwell", goObjSpot(n.Bed, n.BedSpot), useTick(AnIdle, HNone, 180, tick, done))
	}
	m, x, y := w.liveHomeSpot(a)
	return newAct(ActHeal, "resting, unwell", goTo(m, x, y), useTick(AnIdle, HNone, 180, tick, done))
}

// regionEat: something to eat: what they carry, what's in the house, or
// a loaf bought with their own coin (and a few for the house, if its store
// is low and they can).
func (w *World) regionEat(a *Actor, lp *LivePlace) *Activity {
	n := a.NPC
	if f := a.Inv.FirstFood(); f != INone && f != IFish {
		b := w.BuildingAt(a.Map, a.X, a.Y)
		if b != nil && b.Map != a.Map {
			b = nil
		}
		return newAct(ActEat, "eating", w.eatSteps(a, f, b)...)
	}
	if st := w.homeStore(a); st != nil {
		if f := foodIn(st.Items); f != INone && f != IFish {
			take := use(AnFarm, HNone, 2, func(w *World, a *Actor) bool {
				if st.Items[f] <= 0 {
					return false
				}
				st.Items[f]--
				a.Inv.Add(f, 1)
				return true
			})
			steps := append([]*Step{goObj(st, SpUse), take}, w.eatSteps(a, f, n.Home)...)
			return newAct(ActEat, "having a meal at home", steps...)
		}
	}
	if st := w.commonStore(lp); st != nil {
		// a founding's camp: the common store
		if f := foodIn(st.Items); f != INone && f != IFish {
			take := use(AnFarm, HNone, 2, func(w *World, a *Actor) bool {
				if st.Items[f] <= 0 {
					return false
				}
				st.Items[f]--
				a.Inv.Add(f, 1)
				return true
			})
			steps := append([]*Step{goObj(st, SpUse), take}, w.eatSteps(a, f, nil)...)
			return newAct(ActEat, "a meal from the common store", steps...)
		}
	}
	if act := w.regionBuyFood(a, lp, true); act != nil {
		return act
	}
	// nothing in the house and no coin: a child asks, a grown-up goes without
	n.Emo.Sad = math.Min(1, n.Emo.Sad+0.1)
	if isChild(a) && a.BubbleT <= 0 && w.amb().Chance(0.3) {
		a.Say(pickAmb(w, "I'm hungry.", "Is there anything to eat?", "When's supper?"), 3)
	}
	return nil
}

// regionBuyFood: to the market stall (or the inn's door, where there's no
// market) for bread, paid for with their own coin. Eats one if hungry;
// what's over goes home to the store.
func (w *World) regionBuyFood(a *Actor, lp *LivePlace, eat bool) *Activity {
	if isChild(a) {
		return nil
	}
	m := w.liveMap(lp)
	staple := w.stapleOf(lp)
	price := w.stapleprice(lp, staple)
	if a.Coins < price {
		return nil
	}
	var to *Step
	where := "at the market"
	if st := w.foodStall(m); st != nil {
		x, y := tileCenter(st.TX, st.TY+1)
		to = goTo(m, x, y)
	} else if x, y, ok := w.innDoor(m); ok {
		to, where = goTo(m, x, y), "at the inn"
	} else {
		return nil
	}
	store := w.homeStore(a)
	want := 1
	if store != nil {
		people := 0
		for _, o := range w.Actors {
			if o.NPC != nil && !o.NPC.Dead && !o.Removed && o.NPC.Region == lp.Name && o.NPC.House == a.NPC.House {
				people++
			}
		}
		if have := countFood(store.Items); have < 2*people {
			want = min(2*people-have+1, a.Coins/price)
		}
	}
	buy := use(AnIdle, HNone, 3, func(w *World, a *Actor) bool {
		n := min(want, a.Coins/price)
		if n <= 0 {
			return false
		}
		a.Coins -= n * price
		a.Inv.Add(staple, n)
		if mk := w.econ().Markets[lp.Name]; mk != nil {
			mk.Stock["grain"] = math.Max(0, mk.Stock["grain"]-0.1*float64(n)) // the town's grain, eaten
		}
		return true
	})
	steps := []*Step{to, buy}
	label := "buying " + strings.ToLower(Items[staple].Name) + " " + where
	if eat {
		steps = append(steps, w.eatSteps(a, staple, nil)...)
	}
	if store != nil {
		// the rest home to the store
		steps = append(steps, goObj(store, SpUse), use(AnFarm, HNone, 2, func(w *World, a *Actor) bool {
			if k := a.Inv.Count(staple); k > 0 {
				a.Inv.Take(staple, k)
				if store.Items == nil {
					store.Items = map[ItemID]int{}
				}
				store.Items[staple] += k
			}
			return true
		}))
	}
	act := newAct(ActShop, label, steps...)
	if eat {
		act.Kind = ActEat
	}
	return act
}

// countFood: how many meals are in a store.
func countFood(items map[ItemID]int) int {
	k := 0
	for id, c := range items {
		if d := Items[id]; d != nil && d.Food > 0 && id != IFish {
			k += c
		}
	}
	return k
}

// regionWork: a working day: out through the gate or into the workshop
// for the hours of their trade, home with the day's pay (by their trade
// and the place's wealth). A merchant keeps a stall in the square.
func (w *World) regionWork(a *Actor, lp *LivePlace) *Activity {
	n := a.NPC
	if n.Occupation == "" || n.Occupation == "none" {
		return w.regionLookForWork(a, lp)
	}
	m := w.liveMap(lp)
	end := n.BlockEnd(w)
	start := w.Clock
	pay := func(w *World, a *Actor) bool {
		hrs := math.Min(10, math.Max(0, (w.Clock-start)/60))
		a.Coins += int(math.Round(tradeWage(n.Occupation) * lp.wageFactor() * hrs / 9))
		return true
	}
	shift := useTick(AnIdle, HNone, math.Max(30, end-w.Clock), func(w *World, a *Actor, dm float64) {
		if n.BlockAt(w.Hour()) != ActWork {
			n.Act.T = 1e9
		}
	}, pay)
	if h := w.tutoring(a); h != nil && w.Hour() < 11 && !w.IsRestDay() {
		// a tutor's mornings: teaching the children of a comfortable house
		if b := w.liveHomeBld(h); b != nil {
			x, y := w.insidePoint(b)
			teach := useTick(AnTalk, HNone, math.Max(20, 11*60-w.Clock+math.Floor(w.Clock/1440)*1440), func(w *World, a *Actor, dm float64) {
				if w.Hour() >= 11 {
					n.Act.T = 1e9
				}
			}, func(w *World, a *Actor) bool {
				a.Coins += int(math.Round(tradeWage("scholar") * lp.wageFactor() / 3))
				return true
			})
			return newAct(ActWork, "teaching the "+h.Family+" children", goTo(b.Map, x, y), teach)
		}
	}
	if n.Occupation == "servant" && n.Home != nil && n.Home.Map == m {
		if h := w.liveHomeOf(a); h != nil && h.Servant == a.ID {
			// in service in the house they live in: its cooking and cleaning
			x, y := w.insidePoint(n.Home)
			return newAct(ActWork, "keeping the house", goTo(n.Home.Map, x, y), shift)
		}
	}
	if n.Occupation == "noble" && n.Home != nil && n.Home.Map == m {
		// a great house's business: its rents, its stewards, its letters (nobles.go)
		x, y := w.insidePoint(n.Home)
		return newAct(ActWork, "seeing to the estate's business", goTo(n.Home.Map, x, y), shift)
	}
	if royalWork(n.Occupation) && n.Home != nil && n.Home.Map == m {
		// the crown's people at court, in the palace: audiences, petitions,
		// councils (royals.go)
		x, y := w.insidePoint(n.Home)
		label := "at court"
		if n.Occupation == "ruler" {
			label = "holding court"
		}
		return newAct(ActWork, label, goTo(n.Home.Map, x, y), shift)
	}
	if n.Occupation == "sailor" && lp.Facts.S.Kind == "sea" {
		// at sea: working the ship (ships.go)
		x, y := m.townSpawn[0]+float64((int(hash01(fmt.Sprintf("deck:%d", a.ID))*7)-3)*TS), m.townSpawn[1]-TS
		return newAct(ActWork, "working the ship", goTo(m, x, y), shift)
	}
	if n.Occupation == "merchant" || tradesTravelling(n.Occupation) {
		if st := w.foodStall(m); st != nil {
			x, y := tileCenter(st.TX+1, st.TY+1)
			return newAct(ActWork, "minding a stall in the market", goTo(m, x, y), shift)
		}
	}
	r := w.workRoom(a)
	if r == nil {
		return nil
	}
	label := "at work"
	if outdoorTrade(n.Occupation) {
		label = map[string]string{"farmer": "out in the fields", "herder": "out with the herds", "woodcutter": "out in the woods",
			"fisher": "out on the water", "labourer": "out labouring", "carter": "out on the roads"}[n.Occupation]
	}
	x, y := tileCenter(2, 1)
	return newAct(ActWork, label, goTo(r, x, y), shift)
}

// regionLookForWork: someone out of work asks after it at the notice
// board or about the square; now and then they find some.
func (w *World) regionLookForWork(a *Actor, lp *LivePlace) *Activity {
	n := a.NPC
	m := w.liveMap(lp)
	var nb *Object
	for _, o := range m.Objects {
		if o.Town == "notices" {
			nb = o
			break
		}
	}
	if nb == nil {
		return nil
	}
	x, y := tileCenter(nb.TX, nb.TY+1)
	return newAct(ActWork, "looking for work", goTo(m, x, y), use(AnIdle, HNone, 60, func(w *World, a *Actor) bool {
		if hash01(fmt.Sprintf("hired:%d:%d", a.ID, w.dayIndex())) < 0.08 {
			n.Occupation = []string{"labourer", "servant", "carter"}[int(hash01(fmt.Sprintf("job:%d:%d", a.ID, w.dayIndex()))*3)%3]
			n.Title = capFirst(n.Occupation)
			n.Role = tradeRole(n.Occupation)
			n.Sched = schedFor(n.Role, 0, false)
			if f := w.folkIdx().byID[a.ID]; f != nil {
				f.Work = n.Occupation
			}
			a.Say("Work at last.", 3)
		}
		return true
	}))
}

// regionPlay: a child's day: about the house if they're small, about the
// streets near home if they're older.
func (w *World) regionPlay(a *Actor) *Activity {
	if w.careAge(a) {
		return newAct(ActIdle, "being looked after", use(AnIdle, HNone, 30, nil))
	}
	m, hx, hy := w.liveHomeSpot(a)
	small := w.AgeOf(a) < adultAge(raceOf(a))*0.35
	reach := 7
	if small {
		reach = 2
	}
	if small && a.NPC.Home != nil {
		x, y := w.insidePoint(a.NPC.Home)
		return newAct(ActPlay, "playing at home", goTo(a.NPC.Home.Map, x, y), use(AnIdle, HNone, 15+w.Rng.Float()*15, nil))
	}
	tx, ty := int(hx)/TS, int(hy)/TS
	for i := 0; i < 20; i++ {
		x, y := tx+w.Rng.Intn(2*reach+1)-reach, ty+w.Rng.Intn(2*reach+1)-reach
		if m.Walkable(x, y) && m.BldAt(x, y) < 0 && m.PortalAt(x, y) == nil {
			px, py := tileCenter(x, y)
			act := newAct(ActPlay, "playing in the street", goTo(m, px, py), use(AnIdle, HNone, 10+w.Rng.Float()*15, nil))
			act.Until = w.Clock + 40
			return act
		}
	}
	return newAct(ActPlay, "playing", use(AnIdle, HNone, 15, nil))
}

// regionLeisure: free hours: food for the house if its store is low, the
// inn of an evening if they've the coin, a sit on the square, a walk
// about, or home.
func (w *World) regionLeisure(a *Actor, lp *LivePlace) *Activity {
	n := a.NPC
	m := w.liveMap(lp)
	h := w.Hour()
	if !isChild(a) {
		if st := w.homeStore(a); st != nil && countFood(st.Items) < 2 && h >= 7 && h < 19 {
			if act := w.regionBuyFood(a, lp, false); act != nil {
				return act
			}
		}
		if h >= 18 && h < 22.5 && a.Coins >= 6 && n.Needs[NSocial] < 60 && hash01(fmt.Sprintf("inn:%d:%d", a.ID, w.dayIndex())) < 0.35 {
			if r := w.innRoom(lp); r != nil {
				x, y := tileCenter(2, 1)
				return newAct(ActTavern, "an evening at the inn", goTo(r, x, y), use(AnIdle, HNone, 60+w.Rng.Float()*60, func(w *World, a *Actor) bool {
					a.Coins -= 3
					n.Needs[NSocial] = math.Min(100, n.Needs[NSocial]+40)
					n.Needs[NFun] = math.Min(100, n.Needs[NFun]+30)
					return true
				}))
			}
		}
	}
	if h >= 9 && h < 18 && w.Rng.Chance(0.3) {
		for _, o := range m.Objects {
			if o.Kind == OBench && o.FreeSpot(SpSit, a) >= 0 {
				return newAct(ActRelax, "sitting in the square", goObj(o, SpSit), use(AnSit, HNone, 20+w.Rng.Float()*20, func(w *World, a *Actor) bool {
					n.Needs[NSocial] = math.Min(100, n.Needs[NSocial]+10)
					return true
				}))
			}
		}
	}
	if h >= 8 && h < 20 && w.Rng.Chance(0.3) {
		return w.planWander(a)
	}
	return w.regionAtHome(a, "at home", 40+w.Rng.Float()*40)
}

// regionDrink: water from home, or the well.
func (w *World) regionDrink(a *Actor) *Activity {
	n := a.NPC
	drunk := func(w *World, a *Actor) bool {
		n.Thirst = 0
		return true
	}
	if h := n.Home; h != nil {
		x, y := w.insidePoint(h)
		return newAct(ActEat, "a drink at home", goTo(h.Map, x, y), use(AnDrink, HNone, 3, drunk))
	}
	if well := w.townWell(a.Map); well != nil {
		return newAct(ActEat, "a drink at the well", goTo(well.Map, well.X, well.Y+TS), use(AnDrink, HNone, 3, drunk))
	}
	return newAct(ActEat, "a drink", use(AnDrink, HNone, 3, drunk))
}

// townWell: a live place's well or fountain.
func (w *World) townWell(m *Map) *Object {
	lp := w.livePlaceOf(m)
	if lp == nil {
		return nil
	}
	lm := w.liveMap(lp)
	if lm == nil {
		return nil
	}
	for _, o := range lm.Objects {
		if o.Town == "well" || o.Town == "fountain" {
			return o
		}
	}
	return nil
}

// regionPrivy: the chamber pot at home; out in the streets, the town's
// privies or pits as its custom keeps; or the corner where their things
// are, for a family with no roof.
func (w *World) regionPrivy(a *Actor) *Activity {
	n := a.NPC
	done := func(w *World, a *Actor) bool {
		n.Relief = 0
		return true
	}
	if h := n.Home; h != nil {
		x, y := w.insidePoint(h)
		return newAct(ActWander, "using the chamber pot", goTo(h.Map, x, y), use(AnIdle, HNone, 3, done))
	}
	var best *Object
	bd := 1e18
	for _, o := range a.Map.Objects {
		if (o.Town == "pit" || o.Town == "privy" || o.Town == "latrine") && !o.Hidden {
			if d := dist(o.X, o.Y, a.X, a.Y); d < bd {
				best, bd = o, d
			}
		}
	}
	if best != nil {
		return newAct(ActWander, "going to the privy", goTo(a.Map, best.X, best.Y+TS/2), use(AnIdle, HNone, 3, done))
	}
	m, x, y := w.liveHomeSpot(a)
	return newAct(ActWander, "stepping into a corner", goTo(m, x, y), use(AnIdle, HNone, 3, done))
}

// regionWarm: in by their own hearth.
func (w *World) regionWarm(a *Actor) *Activity {
	n := a.NPC
	if n.Home == nil {
		return nil
	}
	st := w.objIn(n.Home, OStove)
	if st == nil {
		return nil
	}
	return newAct(ActRelax, "warming up by the fire", goObj(st, SpUse), useTick(AnIdle, HNone, 25, func(w *World, a *Actor, dm float64) {
		n.Chill = math.Max(0, n.Chill-dm*4)
		n.Wet = math.Max(0, n.Wet-dm*0.05)
	}, nil))
}

// regionWash: a wash at the well or at home.
func (w *World) regionWash(a *Actor) *Activity {
	n := a.NPC
	done := func(w *World, a *Actor) bool {
		n.Grime, n.Soiled = 0, false
		return true
	}
	if well := w.townWell(a.Map); well != nil && n.Home == nil {
		return newAct(ActMorning, "washing at the well", goTo(well.Map, well.X, well.Y+TS), use(AnFarm, HNone, 8, done))
	}
	m, x, y := w.liveHomeSpot(a)
	return newAct(ActMorning, "washing", goTo(m, x, y), use(AnFarm, HNone, 8, done))
}

// reconsiderRegion: someone of a live place breaks off what they're doing
// only for their own day's reasons (their work hours over, bedtime,
// hunger), never for the valley's bells and fairs.
func (w *World) reconsiderRegion(a *Actor) {
	n := a.NPC
	cur := n.Act
	if cur == nil || !cur.Interruptible {
		return
	}
	blk := n.BlockAt(w.Hour())
	if c := a.CarryingActor; c != nil && w.careAge(c) && cur.Kind == ActWork && w.handOnMinder(a, c) != nil {
		cur.Done = true // a baby in their arms and someone at home to take them: not off to work with them
		return
	}
	switch cur.Kind {
	case ActWork:
		if blk != ActWork {
			cur.Done = true
		}
	case ActSleep:
	case ActEat, ActHeal:
	default:
		if blk == ActSleep && cur.Kind != ActSleep && n.Needs[NEnergy] < 70 {
			cur.Done = true
		} else if n.Needs[NHunger] < 12 && cur.Kind != ActShop {
			cur.Done = true
		}
	}
}
