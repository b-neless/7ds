package game

import (
	"math"
)

// Plan builders turn an intention ("eat", "work", "relax") into concrete
// steps: walk to a free object, reserve it, use it with a visible animation,
// and apply the effect.

func goObj(o *Object, k SpotKind) *Step { return &Step{Kind: SGoObj, Obj: o, SpotK: k, Spot: -1} }
func goObjSpot(o *Object, i int) *Step {
	k := SpUse
	if i >= 0 && i < len(o.Spots) {
		k = o.Spots[i].Kind
	}
	return &Step{Kind: SGoObj, Obj: o, SpotK: k, Spot: i}
}
func goTo(m *Map, x, y float64) *Step { return &Step{Kind: SGo, Map: m, X: x, Y: y} }
func runTo(m *Map, x, y float64) *Step {
	return &Step{Kind: SGo, Map: m, X: x, Y: y, Run: true}
}
func use(an Anim, h Held, dur float64, fx func(*World, *Actor) bool) *Step {
	return &Step{Kind: SUse, Anim: an, Held: h, Dur: dur, Fx: fx}
}
func useTick(an Anim, h Held, dur float64, tick func(*World, *Actor, float64), fx func(*World, *Actor) bool) *Step {
	return &Step{Kind: SUse, Anim: an, Held: h, Dur: dur, Fx: fx, Tick: tick}
}
func waitS(dur float64) *Step               { return &Step{Kind: SWait, Dur: dur} }
func sayS(t string) *Step                   { return &Step{Kind: SSay, Text: t} }
func fxS(f func(*World, *Actor) bool) *Step { return &Step{Kind: SFx, Fx: f} }

func newAct(k ActKind, label string, steps ...*Step) *Activity {
	return &Activity{Kind: k, Label: label, Steps: steps, Interruptible: true}
}

// ---------------------------------------------------------------------------
// Queries

func (w *World) objIn(b *Building, k ObjKind) *Object {
	if b == nil {
		return nil
	}
	for _, o := range b.Map.Objects {
		if o.Kind == k && o.Bld == b.ID && !o.Hidden {
			return o
		}
	}
	return nil
}

func (w *World) objNamed(m *Map, name string) *Object {
	for _, o := range m.Objects {
		if o.Name == name {
			return o
		}
	}
	return nil
}

// findSeat returns the nearest free seat in a building (or anywhere on the
// map if b is nil), optionally only seats at a table.
func (w *World) findSeat(a *Actor, b *Building, m *Map, x, y float64, needTable bool, maxD float64) *Object {
	var best *Object
	bd := math.Inf(1)
	for _, o := range m.Objects {
		if o.Hidden || (o.Kind != OChair && o.Kind != OStool && o.Kind != OBench && o.Kind != OPew && o.Kind != OCampfire) {
			continue
		}
		if b != nil && o.Bld != b.ID {
			continue
		}
		if b == nil && o.Bld >= 0 && !m.Indoor {
			continue
		}
		if needTable && o.Table == nil {
			continue
		}
		if o.FreeSpot(SpSit, a) < 0 {
			continue
		}
		d := dist(o.X, o.Y, x, y)
		if maxD > 0 && d > maxD {
			continue
		}
		d += w.Rng.Float() * 40
		if d < bd {
			bd, best = d, o
		}
	}
	return best
}

func (w *World) insidePoint(b *Building) (float64, float64) {
	if cells := reachableInside(b); len(cells) > 0 {
		c := cells[w.Rng.Intn(len(cells))]
		return tileCenter(c.X, c.Y)
	}
	for i := 0; i < 40; i++ {
		tx := b.X + 1 + w.Rng.Intn(max(b.W-2, 1))
		ty := b.Y + 2 + w.Rng.Intn(max(b.H-3, 1))
		if b.Map.Walkable(tx, ty) && b.Map.PortalAt(tx, ty) == nil {
			return tileCenter(tx, ty)
		}
	}
	return b.Center()
}

// reachableInside: the floor of a building you can walk to from its door
// (not the far side of the cell bars, nor a nook boxed in by furniture).
func reachableInside(b *Building) []pt {
	m := b.Map
	var q, out []pt
	seen := map[pt]bool{}
	for _, d := range b.Doors {
		p := pt{b.X + d, b.Y + b.H - 1}
		if m.Walkable(p.X, p.Y) && !seen[p] {
			q = append(q, p)
			seen[p] = true
		}
	}
	for len(q) > 0 {
		p := q[0]
		q = q[1:]
		if p.Y >= b.Y+2 && p.Y < b.Y+b.H-1 && m.PortalAt(p.X, p.Y) == nil {
			out = append(out, p)
		}
		for _, d := range [4]pt{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			n := pt{p.X + d.X, p.Y + d.Y}
			if n.X < b.X || n.X >= b.X+b.W || n.Y < b.Y || n.Y >= b.Y+b.H || seen[n] || !m.Walkable(n.X, n.Y) {
				continue
			}
			seen[n] = true
			q = append(q, n)
		}
	}
	return out
}

func (w *World) homeOf(a *Actor) *Building {
	if a.NPC != nil && a.NPC.Home != nil {
		return a.NPC.Home
	}
	return w.BuildingByKind(BTavern)
}

func (w *World) pantryOf(b *Building) *Object {
	if b == nil {
		return nil
	}
	for _, o := range b.Map.Objects {
		if o.Kind == OPantry && o.Bld == b.ID {
			return o
		}
	}
	return nil
}

func foodIn(items map[ItemID]int) ItemID {
	best, bv := INone, 0.0
	for id, n := range items {
		// equal food goes to the lower item number, so the map's order
		// never decides (one seed, one world)
		if n > 0 && Items[id] != nil && id != IAle && id != IFish && (Items[id].Food > bv || Items[id].Food == bv && bv > 0 && id < best) {
			best, bv = id, Items[id].Food
		}
	}
	return best
}

func (w *World) nearestBuildingOpen(a *Actor, kinds ...BKind) *Building {
	var best *Building
	bd := math.Inf(1)
	h := w.Hour()
	for _, b := range w.Buildings {
		if b.Map != w.Over {
			continue
		}
		ok := false
		for _, k := range kinds {
			if b.Kind == k {
				ok = true
			}
		}
		if !ok {
			continue
		}
		if !(b.IsOpen(h) || (a.NPC != nil && (a.NPC.Home == b || a.NPC.Work == b))) {
			continue
		}
		cx, cy := b.Center()
		d := dist(cx, cy, a.X, a.Y)
		if a.Map != b.Map {
			d += 2000
		}
		if d < bd {
			bd, best = d, b
		}
	}
	return best
}

// ---------------------------------------------------------------------------
// Basic needs

func (w *World) planSleep(a *Actor) *Activity {
	n := a.NPC
	wake := n.NextWake(w)
	sleep := useTick(AnIdle, HNone, 24*60, func(w *World, a *Actor, dm float64) {
		if a.Seat == nil {
			a.Sleeping = true
		}
		if w.Clock >= wake && n.Needs[NEnergy] > 45 {
			n.Act.T = 1e9
		}
	}, func(w *World, a *Actor) bool {
		w.StandUp(a)
		a.Sleeping = false
		if n.Needs[NEnergy] < 40 {
			a.Say(pickStr(w, "*yawn*", "Five more minutes...", "Is it morning already?"), 2.5)
		}
		return true
	})
	if n.Bed != nil {
		act := newAct(ActSleep, "sleeping", goObjSpot(n.Bed, n.BedSpot), sleep)
		act.Until = 0
		return act
	}
	h := w.homeOf(a)
	x, y := w.insidePoint(h)
	return newAct(ActSleep, "sleeping", goTo(h.Map, x, y), sleep)
}

// eatSteps: sit somewhere and eat an item the NPC already carries.
func (w *World) eatSteps(a *Actor, food ItemID, b *Building) []*Step {
	var seat *Object
	if b != nil {
		seat = w.findSeat(a, b, b.Map, a.X, a.Y, true, 0)
		if seat == nil {
			seat = w.findSeat(a, b, b.Map, a.X, a.Y, false, 0)
		}
	}
	if seat == nil {
		seat = w.findSeat(a, nil, a.Map, a.X, a.Y, false, 14*TS)
	}
	eat := use(AnEat, Items[food].Held, 16+w.Rng.Float()*8, func(w *World, a *Actor) bool {
		n := a.NPC
		if a.Inv.Take(food, 1) || a.Carry == food {
			n.Needs[NHunger] = math.Min(100, n.Needs[NHunger]+Items[food].Food*1.5+10)
			n.Emo.Happy += 0.05
			for _, l := range n.Likes {
				if l == food {
					n.Emo.Happy += 0.1
				}
			}
		}
		a.Carry = INone
		return true
	})
	var st []*Step
	if seat != nil {
		st = append(st, goObj(seat, SpSit))
	}
	return append(st, eat, use(AnIdle, HNone, 4, nil))
}

func (w *World) planEat(a *Actor) *Activity {
	n := a.NPC
	home := w.homeOf(a)
	if f := a.Inv.FirstFood(); f != INone && f != IFish {
		b := home
		if w.BuildingAt(a.Map, a.X, a.Y) != nil {
			b = w.BuildingAt(a.Map, a.X, a.Y)
		}
		if b != nil && b.Map != a.Map {
			b = nil
		}
		return newAct(ActEat, "eating", w.eatSteps(a, f, b)...)
	}
	// home pantry
	if p := w.pantryOf(home); p != nil {
		if f := foodIn(p.Items); f != INone {
			cx, cy := home.Center()
			if d := dist(cx, cy, a.X, a.Y); d < 30*TS || w.Hour() < 9 || w.Hour() > 18 || n.Needs[NHunger] > 15 {
				take := use(AnFarm, HNone, 2, func(w *World, a *Actor) bool {
					if p.Items[f] <= 0 {
						return false
					}
					p.Items[f]--
					a.Inv.Add(f, 1)
					return true
				})
				st := append([]*Step{goObj(p, SpUse), take}, w.eatSteps(a, f, home)...)
				return newAct(ActEat, "having a meal at home", st...)
			}
		}
	}
	// tavern meal
	if t := w.BuildingByKind(BTavern); t != nil && t.IsOpen(w.Hour()) && a.Coins >= 9 && t.Stock[IStew] > 0 {
		return w.planTavern(a, true)
	}
	// buy bread at the bakery
	if bk := w.BuildingByKind(BBakery); bk != nil && bk.IsOpen(w.Hour()) && a.Coins >= 5 && bk.Stock[IBread] > 0 {
		if act := w.planBuy(a, bk, IBread, 2); act != nil {
			act.Kind = ActEat
			act.Label = "buying bread"
			act.Steps = append(act.Steps, w.eatSteps(a, IBread, nil)...)
			return act
		}
	}
	// nothing to eat: complain and carry on
	n.Emo.Sad = math.Min(1, n.Emo.Sad+0.1)
	return nil
}

func (w *World) planMorning(a *Actor) *Activity {
	n := a.NPC
	if n.Needs[NHunger] < 85 {
		if act := w.planEat(a); act != nil {
			act.Kind = ActMorning
			act.Label = "having breakfast"
			return act
		}
	}
	home := w.homeOf(a)
	x, y := w.insidePoint(home)
	act := newAct(ActMorning, "getting ready for the day", goTo(home.Map, x, y), use(AnIdle, HNone, 8+w.Rng.Float()*10, nil))
	if st := w.objIn(home, OStove); st != nil && w.Rng.Chance(0.5) {
		act.Steps = []*Step{goObj(st, SpUse), useTick(AnWork, HNone, 10, func(w *World, a *Actor, dm float64) {
			if w.Rng.Chance(dm * 0.3) {
				w.Emit(st.Map, PSteam, st.X, st.Y-30, 10, 1, 0xffffff)
			}
		}, nil)}
		act.Label = "making porridge"
	}
	return act
}

func (w *World) planHeal(a *Actor) *Activity {
	cot := w.freeCot(a)
	if a.NPC.Role == RoleTraveller {
		w.noteTravellerHurt(a)
		if tc := w.travellersCot(a); tc != nil {
			cot = tc // the cot kept for travellers (travrest.go)
		}
	}
	if cot == nil {
		ch := w.BuildingByKind(BChapel)
		if cot = w.objNamed(ch.Map, "Healing cot"); cot == nil {
			a.NPC.Injured = false
			return nil
		}
	}
	return newAct(ActHeal, "seeking a healer", goObj(cot, SpSleep), useTick(AnIdle, HNone, 90, func(w *World, a *Actor, dm float64) {
		a.Sleeping = true
		heal := 0.3
		if al := w.ByName["Brother Aldo"]; al != nil && dist(al.X, al.Y, a.X, a.Y) < 4*TS {
			heal = 1.5
		}
		a.HP = math.Min(a.MaxHP, a.HP+dm*heal)
	}, func(w *World, a *Actor) bool {
		a.HP = a.MaxHP
		a.NPC.Injured = false
		w.StandUp(a)
		a.Say("Much better. Bless you, Brother.", 3)
		return true
	}))
}

// ---------------------------------------------------------------------------
// Shopping

// planBuy walks to a shop counter, waits for the keeper and buys an item.
func (w *World) planBuy(a *Actor, b *Building, item ItemID, n int) *Activity {
	var counter *Object
	for _, o := range b.Map.Objects {
		if (o.Kind == OCounter || o.Kind == OStall) && o.Bld == b.ID {
			counter = o
			break
		}
	}
	if counter == nil {
		return nil
	}
	if b.Stock[item] <= 0 || a.Coins < w.Price(b, item, true) {
		// sold out, or more than they've got: no use going (and asking
		// again the moment they've been turned away)
		return nil
	}
	buy := &Step{Kind: SWaitKeeper, B: b, Dur: 40, Fx: func(w *World, a *Actor) bool {
		got := 0
		for i := 0; i < n; i++ {
			if w.Purchase(a, b, item) {
				got++
			}
		}
		if got == 0 {
			a.Say(pickStr(w, "Sold out? Again?", "Too dear for me today."), 3)
			return false
		}
		return true
	}}
	return newAct(ActShop, "shopping at "+b.Name, goObj(counter, SpCustomer), buy)
}

func (w *World) addWaiting(b *Building, a *Actor) {
	for _, x := range b.Waiting {
		if x == a {
			return
		}
	}
	b.Waiting = append(b.Waiting, a)
}

func (w *World) removeWaiting(b *Building, a *Actor) {
	for i, x := range b.Waiting {
		if x == a {
			b.Waiting = append(b.Waiting[:i], b.Waiting[i+1:]...)
			return
		}
	}
}

// keeperAtCounter returns the worker standing at the building's counter.
func (w *World) keeperAtCounter(b *Building) *Actor {
	for _, o := range b.Map.Objects {
		if (o.Kind != OCounter && o.Kind != OStall) || o.Bld != b.ID {
			continue
		}
		for _, s := range o.Spots {
			if s.Kind == SpKeeper && s.Res != nil && s.Res.Alive() {
				x, y := o.X+s.DX, o.Y+s.DY
				if dist(s.Res.X, s.Res.Y, x, y) < 20 {
					return s.Res
				}
			}
		}
	}
	return nil
}

func (w *World) keeperSteps(b *Building) []*Step {
	var counter *Object
	for _, o := range b.Map.Objects {
		if (o.Kind == OCounter || o.Kind == OStall) && o.Bld == b.ID {
			counter = o
			break
		}
	}
	if counter == nil {
		return nil
	}
	return []*Step{goObjSpot(counter, 0), useTick(AnIdle, HNone, 8, func(w *World, a *Actor, dm float64) {
		if len(b.Waiting) > 0 {
			c := b.Waiting[0]
			a.FaceToward(c.X, c.Y)
			if n := a.NPC; n != nil && w.Rng.Chance(dm*0.15) && a.BubbleT <= 0 {
				a.Say(pickStr(w, "What'll it be?", "Right with you.", "Good day! Looking for something?", "Coin first, friend."), 2.5)
			}
		}
	}, nil)}
}
