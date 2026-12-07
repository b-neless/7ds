package game

import (
	"math"
)

// Occupation behaviour. Every job is a loop of visible actions using real
// objects and real items: smiths smelt ore and hammer ingots, bakers knead
// and bake, cooks fill the stew pot, fishers sell their catch to the tavern.

func (w *World) planWork(a *Actor) *Activity {
	n := a.NPC
	var loop func(w *World, a *Actor) []*Step
	label := "working"
	switch n.Role {
	case RoleSmith:
		loop, label = w.smithLoop, "working the forge"
	case RoleBaker:
		loop, label = w.bakerLoop, "baking"
	case RoleInnkeeper:
		loop, label = w.innLoop, "running the tavern"
	case RoleCook:
		loop, label = w.cookLoop, "cooking"
	case RoleBard:
		loop, label = w.bardLoop, "performing"
	case RoleMerchant:
		loop, label = w.merchantLoop, "minding the shop"
	case RolePriest:
		loop, label = w.priestLoop, "tending the chapel"
	case RoleScholar:
		loop, label = w.scholarLoop, "studying"
	case RoleWarden:
		loop, label = w.wardenLoop, "on duty"
	case RoleFarmer:
		loop, label = w.farmerLoop, "working the fields"
	case RoleFisher:
		loop, label = w.fisherLoop, "fishing"
	case RoleHerbalist:
		loop, label = w.herbLoop, "tending herbs"
	case RoleWoodcutter:
		loop, label = w.woodLoop, "chopping wood"
	default:
		return w.planLeisure(a)
	}
	act := &Activity{Kind: ActWork, Label: label, Loop: loop, Until: n.BlockEnd(w), Interruptible: true, Bld: n.Work}
	return act
}

func sparks(o *Object) func(*World, *Actor, float64) {
	return func(w *World, a *Actor, dm float64) {
		if w.Rng.Chance(dm * 0.9) {
			w.Emit(o.Map, PSpark, o.X, o.Y-14, 10, 3, 0xffc040)
			w.Sound("clang", a)
		}
	}
}

func (w *World) smithLoop(_ *World, a *Actor) []*Step {
	b := a.NPC.Work
	if b == nil {
		return nil // no workplace now (it burned, or they left it): the day's work is over
	}
	if len(b.Waiting) > 0 {
		return w.keeperSteps(b)
	}
	furnace, anvil, quench := w.objIn(b, OFurnace), w.objIn(b, OAnvil), w.objIn(b, OQuench)
	crate := w.objIn(b, OCrate)
	if furnace == nil || anvil == nil || crate == nil {
		return []*Step{waitS(10)}
	}
	product := w.lowestStock(b)
	if crate.Items[IIronIngot] > 0 && product != INone {
		return []*Step{
			goObj(crate, SpUse), use(AnFarm, HNone, 2, func(w *World, a *Actor) bool {
				if crate.Items[IIronIngot] <= 0 {
					return false
				}
				crate.Items[IIronIngot]--
				a.Carry = IIronIngot
				return true
			}),
			goObj(furnace, SpUse), useTick(AnWork, HNone, 10, func(w *World, a *Actor, dm float64) {
				if w.Rng.Chance(dm * 0.5) {
					w.Emit(furnace.Map, PEmber, furnace.X, furnace.Y-20, 8, 2, 0xff8a30)
				}
			}, func(w *World, a *Actor) bool { a.Carry = INone; return true }),
			goObj(anvil, SpUse), useTick(AnWork, HHammer, 35, sparks(anvil), nil),
			goObj(quench, SpUse), useTick(AnWork, HHammer, 4, func(w *World, a *Actor, dm float64) {
				if w.Rng.Chance(dm * 2) {
					w.Emit(quench.Map, PSteam, quench.X, quench.Y-20, 8, 2, 0xffffff)
				}
			}, func(w *World, a *Actor) bool {
				b.Stock[product]++
				w.Sound("hiss", a)
				a.Say(pickStr(w, "That'll hold an edge.", "Good steel.", "Another one done.", "Ha! Fine work, if I say so."), 2.5)
				w.Say("%s forged a %s", a.Name, Items[product].Name)
				return true
			}),
		}
	}
	if crate.Items[IIronOre] > 0 {
		return []*Step{
			goObj(crate, SpUse), use(AnFarm, HNone, 2, func(w *World, a *Actor) bool {
				if crate.Items[IIronOre] <= 0 {
					return false
				}
				crate.Items[IIronOre]--
				a.Carry = IIronOre
				return true
			}),
			goObj(furnace, SpUse), useTick(AnWork, HHammer, 30, func(w *World, a *Actor, dm float64) {
				if w.Rng.Chance(dm * 0.4) {
					w.Emit(furnace.Map, PEmber, furnace.X, furnace.Y-20, 8, 3, 0xff8a30)
				}
			}, func(w *World, a *Actor) bool {
				a.Carry = INone
				crate.Items[IIronIngot]++
				return true
			}),
		}
	}
	// out of iron: grumble, sweep, mind the counter
	if w.Rng.Chance(0.3) {
		a.Say(pickStr(w, "No iron left. Where's that caravan?", "Can't forge air.", "If anyone brings me ore, I'll pay well."), 3)
	}
	if w.Rng.Chance(0.5) {
		x, y := w.insidePoint(b)
		return []*Step{goTo(b.Map, x, y), use(AnSweep, HBroom, 12, nil)}
	}
	return w.keeperSteps(b)
}

// lowestStock returns the product furthest below its target.
func (w *World) lowestStock(b *Building) ItemID {
	best, bd := INone, 0
	for id, t := range b.StockTarget {
		if d := t - b.Stock[id]; d > bd || (d == bd && d > 0 && id < best) {
			best, bd = id, d
		}
	}
	return best
}

func (w *World) bakerLoop(_ *World, a *Actor) []*Step {
	b := a.NPC.Work
	if b == nil {
		return nil // no workplace now (it burned, or they left it): the day's work is over
	}
	h := w.Hour()
	if len(b.Waiting) > 0 {
		return w.keeperSteps(b)
	}
	oven, knead, pantry := w.objIn(b, OOven), w.objIn(b, OKnead), w.objIn(b, OPantry)
	if oven == nil || knead == nil {
		return []*Step{waitS(10)}
	}
	if b.Stock[IBread] < b.StockTarget[IBread] || (b.Stock[IPie] < b.StockTarget[IPie] && w.Rng.Chance(0.3)) {
		product := IBread
		if b.Stock[IBread] >= b.StockTarget[IBread]/2 && b.Stock[IPie] < b.StockTarget[IPie] && w.Rng.Chance(0.4) {
			product = IPie
		}
		return []*Step{
			goObj(knead, SpUse), use(AnWork, HDough, 15, nil),
			goObj(oven, SpUse), useTick(AnIdle, HNone, 25, func(w *World, a *Actor, dm float64) {
				if w.Rng.Chance(dm * 0.3) {
					w.Emit(oven.Map, PEmber, oven.X, oven.Y-16, 6, 1, 0xff9a30)
				}
			}, func(w *World, a *Actor) bool {
				made := 4
				if product == IPie {
					made = 2
				}
				if pantry != nil && pantry.Items[IFlour] > 0 {
					pantry.Items[IFlour]--
				} else {
					made /= 2
					if w.Rng.Chance(0.5) {
						a.Say("Nearly out of flour...", 2.5)
					}
				}
				b.Stock[product] = min(b.Stock[product]+made, b.StockTarget[product]+4)
				a.Say(pickStr(w, "Mm, smell that.", "Fresh out of the oven!", "Perfect crust."), 2.5)
				return true
			}),
		}
	}
	if b.IsOpen(h) {
		return w.keeperSteps(b)
	}
	x, y := w.insidePoint(b)
	return []*Step{goTo(b.Map, x, y), use(AnSweep, HBroom, 10, nil)}
}

// ---- tavern

func (w *World) placeOrder(b *Building, a *Actor) *Order {
	item := IAle
	n := a.NPC
	if n != nil && n.Needs[NHunger] < 60 && b.Stock[IStew] > 0 && a.Coins >= w.Price(b, IStew, true) {
		item = IStew
	} else if a.Coins < w.Price(b, IAle, true) {
		return nil
	}
	for _, l := range n.Dislikes {
		if l == IAle {
			item = IBread
		}
	}
	o := &Order{Patron: a, Item: item, T: w.Clock}
	b.Orders = append(b.Orders, o)
	return o
}

func (w *World) planTavern(a *Actor, meal bool) *Activity {
	b := w.BuildingByKind(BTavern)
	if b == nil || !b.IsOpen(w.Hour()) {
		return nil
	}
	seat := w.findSeat(a, b, b.Map, a.X, a.Y, false, 0)
	if seat == nil {
		return nil
	}
	var order *Order
	stay := 60 + w.Rng.Float()*80
	if meal {
		stay = 30
	}
	act := newAct(ActTavern, "at the Gilded Kettle", goObj(seat, SpSit),
		fxS(func(w *World, a *Actor) bool {
			order = w.placeOrder(b, a)
			if order != nil && a.BubbleT <= 0 {
				a.Say(pickStr(w, "Marta! The usual!", "A mug when you've a moment!", "What's in the pot today?", "Something warm, please."), 2.5)
			}
			return true
		}),
		useTick(AnSit, HNone, 70, func(w *World, a *Actor, dm float64) {
			if order == nil || order.Served {
				a.NPC.Act.T = 1e9
			}
		}, func(w *World, a *Actor) bool {
			if order != nil && !order.Served {
				order.Gone = true
				a.Say(pickStr(w, "Forget it, then.", "Service is slow tonight.", "I'll be dying of thirst at this rate."), 3)
				a.NPC.Emo.Anger += 0.1
			}
			return true
		}),
		&Step{Kind: SUse, Anim: AnDrink, Dur: 20, Fx: func(w *World, a *Actor) bool {
			if order == nil || !order.Served {
				return true
			}
			n := a.NPC
			it := Items[order.Item]
			n.Needs[NHunger] = math.Min(100, n.Needs[NHunger]+it.Food*1.5)
			n.Needs[NFun] = math.Min(100, n.Needs[NFun]+15)
			n.Emo.Happy += 0.08
			a.Inv.Take(order.Item, 1)
			if order.Item == IAle {
				w.npcDrinks(a)
			}
			return true
		}, Tick: func(w *World, a *Actor, dm float64) {
			if order != nil && order.Item == IStew {
				a.SetAnim(AnSitEat, HBowl)
			} else if order != nil && order.Item == IBread {
				a.SetAnim(AnSitEat, HBread)
			}
		}},
		use(AnSit, HNone, stay, nil),
	)
	act.Bld = b
	return act
}

func (w *World) serveSteps(a *Actor, b *Building) []*Step {
	var ord *Order
	for _, o := range b.Orders {
		if !o.Served && !o.Gone && o.Taken == nil && o.Patron.Alive() {
			ord = o
			break
		}
	}
	if ord == nil {
		return nil
	}
	ord.Taken = a
	var src *Object
	if ord.Item == IAle {
		src = w.objIn(b, OKeg)
	} else {
		src = w.objIn(b, OStove)
	}
	if src == nil {
		src = w.objIn(b, OCounter)
	}
	p := ord.Patron
	return []*Step{
		goObj(src, SpUse), use(AnFarm, HNone, 2, func(w *World, a *Actor) bool {
			if b.Stock[ord.Item] <= 0 {
				a.Say("We're out of that, love!", 2.5)
				ord.Gone = true
				return false
			}
			b.Stock[ord.Item]--
			a.Carry = ord.Item
			return true
		}),
		{Kind: SFollow, Who: p, Dur: 30, B: b, Lost: func(w *World, a *Actor) {
			// they went before it came: back on the shelf
			a.Carry = INone
			b.Stock[ord.Item]++
			ord.Gone = true
		}, Fx: func(w *World, a *Actor) bool {
			a.Carry = INone
			if ord.Gone || p.Removed {
				b.Stock[ord.Item]++
				return true
			}
			price := w.Price(b, ord.Item, true)
			if p.Coins >= price {
				p.Coins -= price
				w.payOwner(b, price)
			}
			p.Inv.Add(ord.Item, 1)
			ord.Served = true
			a.Say(pickStr(w, "Here you are!", "Enjoy, love.", "Mind, it's hot.", "On the house— no, I'm joking. Pay up."), 2.5)
			w.Sound("coin", a)
			return true
		}},
	}
}

func (w *World) cleanOrders(b *Building) {
	k := 0
	for _, o := range b.Orders {
		if o.Served || o.Gone || w.Clock-o.T > 120 {
			continue
		}
		b.Orders[k] = o
		k++
	}
	b.Orders = b.Orders[:k]
}

func (w *World) innLoop(_ *World, a *Actor) []*Step {
	b := a.NPC.Work
	if b == nil {
		return nil // no workplace now (it burned, or they left it): the day's work is over
	}
	w.cleanOrders(b)
	if st := w.serveSteps(a, b); st != nil {
		return st
	}
	if len(b.Waiting) > 0 {
		return w.keeperSteps(b)
	}
	if st := w.kegSteps(a, b); st != nil {
		return st
	}
	switch r := w.Rng.Intn(5); {
	case r == 0:
		// visit a seated patron for a chat
		for _, p := range w.Actors {
			if p.Seat != nil && p.Seat.Bld == b.ID && p != a && p.NPC != nil {
				return []*Step{{Kind: SFollow, Who: p, Dur: 20, B: b}, useTick(AnTalk, HNone, 6, func(w *World, a *Actor, dm float64) {
					if a.BubbleT <= 0 && w.Rng.Chance(dm*0.4) {
						a.Say(w.smallTalk(a, p), 3)
					}
					p.NPC.Needs[NSocial] += dm
				}, nil)}
			}
		}
		fallthrough
	case r == 1:
		t := w.objIn(b, OTable)
		if t != nil {
			x, y := t.X, t.Y+12
			return []*Step{goTo(b.Map, x, y), use(AnSweep, HNone, 6, nil)}
		}
		fallthrough
	case r == 2:
		if h := w.objIn(b, OHearth); h != nil {
			return []*Step{goObj(h, SpUse), use(AnWork, HNone, 4, func(w *World, a *Actor) bool {
				w.Emit(h.Map, PEmber, h.X, h.Y-20, 10, 6, 0xffa030)
				return true
			})}
		}
	}
	return w.keeperSteps(b)
}

func (w *World) cookLoop(_ *World, a *Actor) []*Step {
	b := a.NPC.Work
	if b == nil {
		return nil // no workplace now (it burned, or they left it): the day's work is over
	}
	w.cleanOrders(b)
	pending := 0
	for _, o := range b.Orders {
		if !o.Served && o.Taken == nil {
			pending++
		}
	}
	if pending >= 2 || (pending == 1 && w.Rng.Chance(0.4)) {
		if st := w.serveSteps(a, b); st != nil {
			return st
		}
	}
	stove, pantry := w.objIn(b, OStove), w.objIn(b, OPantry)
	if stove == nil {
		return []*Step{waitS(10)}
	}
	if b.Stock[IStew] >= b.StockTarget[IStew] {
		if st := w.cookInvented(a, b, stove, pantry); st != nil {
			return st // a dish of someone's own (inventions.go)
		}
	}
	if b.Stock[IStew] < b.StockTarget[IStew] {
		return []*Step{goObj(stove, SpUse), useTick(AnCook, HNone, 30, func(w *World, a *Actor, dm float64) {
			if w.Rng.Chance(dm * 0.6) {
				w.Emit(stove.Map, PSteam, stove.X, stove.Y-34, 10, 1, 0xffffff)
			}
			if w.amb().Chance(dm * 0.3) {
				w.Sound("sizzle", a)
			}
		}, func(w *World, a *Actor) bool {
			made := 1
			if pantry != nil {
				for _, ing := range []ItemID{IFish, ICarrot, ICabbage} {
					if pantry.Items[ing] > 0 {
						pantry.Items[ing]--
						made += 2
						break
					}
				}
			}
			b.Stock[IStew] += made
			if made == 1 {
				a.Say("Thin stew tonight. We need fish or veg.", 3)
			} else {
				a.Say(pickStr(w, "Stew's on!", "Just a pinch more salt...", "Aunt Marta, stew's ready!"), 2.5)
			}
			return true
		})}
	}
	x, y := w.insidePoint(b)
	return []*Step{goTo(b.Map, x, y), use(AnSweep, HBroom, 10, nil)}
}

func (w *World) bardLoop(_ *World, a *Actor) []*Step {
	h := w.Hour()
	play := func(dur float64) *Step {
		return useTick(AnPlay, HNone, dur, func(w *World, a *Actor, dm float64) {
			if w.Rng.Chance(dm * 0.8) {
				w.Emit(a.Map, PNote, a.X+6, a.Y-26, 0, 1, []uint32{0xffe060, 0xa0e0ff, 0xffa0d0}[w.Rng.Intn(3)])
			}
			if w.amb().Chance(dm * 0.06) {
				w.bardSings(a)
			}
			for _, b := range w.Actors {
				if b.NPC != nil && b != a && b.Map == a.Map && dist(a.X, a.Y, b.X, b.Y) < 6*TS {
					b.NPC.Needs[NFun] = math.Min(100, b.NPC.Needs[NFun]+dm*0.4)
					if w.Rng.Chance(dm*0.004) && b.Coins > 3 && b.NPC.Role != RoleChild {
						b.Coins--
						a.Coins++
						w.Emit(a.Map, PStar, a.X, a.Y-10, 5, 2, 0xffe060)
					}
				}
			}
		}, nil)
	}
	if h < 18.5 && !w.Weather.Raining() {
		x, y := tileCenter(58, 44)
		if w.Festival {
			x, y = tileCenter(60, 43)
		}
		return []*Step{goTo(w.Over, x, y), {Kind: SFace, X: x, Y: y + 50}, play(50)}
	}
	t := w.BuildingByKind(BTavern)
	stage := w.objIn(t, OStage)
	if stage == nil {
		return []*Step{waitS(10)}
	}
	return []*Step{goObj(stage, SpUse), play(45), use(AnIdle, HNone, 5, nil)}
}

func (w *World) merchantLoop(_ *World, a *Actor) []*Step {
	b := a.NPC.Work
	if b == nil {
		return nil // no workplace now (it burned, or they left it): the day's work is over
	}
	if len(b.Waiting) > 0 {
		return w.keeperSteps(b)
	}
	switch w.Rng.Intn(4) {
	case 0:
		shelves := w.ObjectsIn(b, OShelf)
		if len(shelves) > 0 {
			s := shelves[w.Rng.Intn(len(shelves))]
			return []*Step{goObj(s, SpUse), use(AnFarm, HNone, 8, func(w *World, a *Actor) bool {
				w.restock(b)
				return true
			})}
		}
	case 1:
		ox, oy := b.Outside()
		x, y := tileCenter(ox, oy+1)
		return []*Step{goTo(b.Map, x, y), useTick(AnTalk, HNone, 10, func(w *World, a *Actor, dm float64) {
			if a.BubbleT <= 0 && w.Rng.Chance(dm*0.25) {
				a.Say(pickStr(w, "Apples! Rope! Lamp oil!", "Finest goods this side of Kingsbridge!", "Fair prices, friends, fair prices!", "Seeds for your garden, torches for the mine!"), 3)
			}
		}, nil)}
	}
	return w.keeperSteps(b)
}

func (w *World) priestLoop(_ *World, a *Actor) []*Step {
	b := a.NPC.Work
	if b == nil {
		return nil // no workplace now (it burned, or they left it): the day's work is over
	}
	h := w.Hour()
	if w.IsRestDay() && h >= serviceStart-0.1 && h < serviceEnd-0.2 {
		if st := w.sermonSteps(a); st != nil {
			return st
		}
	}
	if h >= 11.8 && h < 12.3 && w.Day() != b.lastBell {
		b.lastBell = w.Day()
		rope := w.objIn(b, OBellRope)
		if rope != nil {
			return []*Step{goObj(rope, SpUse), use(AnWave, HNone, 4, func(w *World, a *Actor) bool {
				w.Sound("bell", nil)
				w.Broadcast(&Stimulus{Kind: StBell, Global: true})
				return true
			})}
		}
	}
	// heal anyone lying on the cot
	if cot := w.objNamed(b.Map, "Healing cot"); cot != nil && cot.Spots[0].Res != nil {
		p := cot.Spots[0].Res
		return []*Step{{Kind: SFollow, Who: p, Dur: 15}, useTick(AnPray, HNone, 10, func(w *World, a *Actor, dm float64) {
			if w.Rng.Chance(dm * 0.8) {
				w.Emit(p.Map, PMagic, p.X, p.Y-10, 6, 2, 0xfff0a0)
			}
		}, nil)}
	}
	switch w.Rng.Intn(4) {
	case 0:
		x, y := w.insidePoint(b)
		return []*Step{goTo(b.Map, x, y), use(AnSweep, HBroom, 12, nil)}
	case 1:
		for _, g := range w.Over.Objects {
			if g.Kind == OGrave && w.Rng.Chance(0.3) {
				return []*Step{goTo(g.Map, g.X, g.Y+16), {Kind: SFace, X: g.X, Y: g.Y}, use(AnPray, HNone, 8, nil)}
			}
		}
	}
	alt := w.objIn(b, OAltar)
	if alt == nil {
		return []*Step{waitS(10)}
	}
	return []*Step{goObj(alt, SpUse), use(AnPray, HNone, 35, nil)}
}

func (w *World) scholarLoop(_ *World, a *Actor) []*Step {
	b := a.NPC.Work
	if b == nil {
		return nil // no workplace now (it burned, or they left it): the day's work is over
	}
	shelves := w.ObjectsIn(b, OBookshelf)
	desk := w.objIn(b, OChair)
	if len(shelves) == 0 || desk == nil {
		return []*Step{waitS(10)}
	}
	s := shelves[w.Rng.Intn(len(shelves))]
	return []*Step{
		goObj(s, SpUse), use(AnFarm, HNone, 3, func(w *World, a *Actor) bool { a.Carry = IBook; return true }),
		goObj(desk, SpSit), useTick(AnRead, HNone, 50, func(w *World, a *Actor, dm float64) {
			a.Carry = INone
			if a.BubbleT <= 0 && w.Rng.Chance(dm*0.04) {
				a.Say(pickStr(w, "Fascinating...", "That can't be right.", "The glyphs repeat. Why?", "Hm. The Hollowing again."), 3)
			}
		}, nil),
	}
}

func (w *World) wardenLoop(_ *World, a *Actor) []*Step {
	n := a.NPC
	b := n.Work
	r := w.Rng.Intn(10)
	if n.Title == "Warden Captain" && r < 3 {
		desk := w.objIn(b, OChair)
		if desk != nil {
			return []*Step{goObj(desk, SpSit), use(AnRead, HNone, 40, nil)}
		}
	}
	if r < 2 && !w.IsNight() {
		var dummies []*Object
		for _, o := range w.Over.Objects {
			if o.Kind == ODummy {
				dummies = append(dummies, o)
			}
		}
		if len(dummies) > 0 {
			d := dummies[w.Rng.Intn(len(dummies))]
			return []*Step{goObj(d, SpUse), useTick(AnAttack, HSword, 20, func(w *World, a *Actor, dm float64) {
				if w.Rng.Chance(dm * 1.2) {
					d.HitT = 0.12
					w.Sound("thwack", a)
					w.Emit(d.Map, PDust, d.X, d.Y-20, 14, 3, 0xd8b860)
				}
			}, nil)}
		}
	}
	if r < 4 {
		x, y := tileCenter(97, 45+w.Rng.Intn(2))
		return []*Step{goTo(w.Over, x, y), {Kind: SFace, X: x + 100, Y: y}, use(AnIdle, HSpear, 25, nil)}
	}
	// patrol the next few waypoints
	var st []*Step
	for i := 0; i < 3 && len(n.Patrol) > 0; i++ {
		p := n.Patrol[n.PatrolI%len(n.Patrol)]
		n.PatrolI++
		x, y := tileCenter(p.X, p.Y)
		st = append(st, goTo(w.Over, x, y), useTick(AnIdle, HSpear, 2+w.Rng.Float()*3, func(w *World, a *Actor, dm float64) {
			if w.Rng.Chance(dm * 0.5) {
				a.Dir = w.Rng.Intn(4)
			}
		}, nil))
	}
	return st
}

func (w *World) farmerLoop(_ *World, a *Actor) []*Step {
	if st := w.shearSteps(a); st != nil {
		return st // shearing mornings
	}
	var crops []*Object
	for _, o := range w.Over.Objects {
		if o.Kind == OCrop && !o.Hidden && !o.Planted && !w.fallowRow(o) {
			crops = append(crops, o) // Gil's field, not other folk's sowing (and not resting)
		}
	}
	crate := w.objNamedKind(w.Over, OCrate, 32, 59)
	produce := 0
	if crate != nil {
		produce = crate.Items[ICarrot] + crate.Items[ICabbage] + crate.Items[IWheat]
	}
	// market mornings: load a basket from the produce crate and sell it
	if h := w.Hour(); h >= 8 && h < 12 && crate != nil {
		for _, id := range []ItemID{ICarrot, ICabbage} {
			if a.Inv.Count(id) < 2 && crate.Items[id] >= 3 {
				crate.Items[id] -= 2
				a.Inv.Add(id, 2)
			}
		}
		if st := w.hawkSteps(a, "Produce stall", 1); st != nil && w.Rng.Chance(0.6) {
			return st
		}
	}
	if p := w.pantryOf(w.BuildingByKind(BTavern)); p != nil && crate != nil && w.Hour() > 13 && p.Items[IWheat] < 6 && crate.Items[IWheat] >= 4 {
		return w.deliverSteps(a, crate, []ItemID{IWheat}, w.BuildingByKind(BTavern), 4) // grain for the Kettle's brewing
	}
	if produce >= 8 && w.Hour() > 13 {
		return w.deliverSteps(a, crate, []ItemID{ICarrot, ICabbage}, w.BuildingByKind(BTavern), 4)
	}
	return w.fieldSteps(a, crops, crate)
}

// fieldSteps: harvest ripe crops first, then water the thirsty (Gil, or a
// hand working for him).
func (w *World) fieldSteps(a *Actor, crops []*Object, crate *Object) []*Step {
	var st []*Step
	n := 0
	for _, c := range shuffleObjs(w, crops) {
		if n >= 4 {
			break
		}
		c := c
		if c.Stage >= 3 {
			st = append(st, goObj(c, SpUse), use(AnFarm, HNone, 5, func(w *World, a *Actor) bool {
				if c.Stage < 3 {
					return true
				}
				c.Stage, c.Growth = 0, 0
				c.Art = cropArt(c.Var, 0)
				n := 2
				if w.soilAt(c) < 0.45 {
					n = 1 // tired ground
				}
				w.workSoil(c)
				c.Fed = false
				if crate != nil {
					if c.Var == 0 {
						crate.Items[IWheat] += n
					} else {
						crate.Items[[]ItemID{ICarrot, ICabbage}[w.Rng.Intn(2)]] += n
					}
				}
				return true
			}))
			n++
		} else if !c.Lit {
			st = append(st, goObj(c, SpUse), useTick(AnFarm, HCan, 4, func(w *World, a *Actor, dm float64) {
				if w.Rng.Chance(dm * 2) {
					w.Emit(c.Map, PSplash, c.X, c.Y-4, 2, 1, 0xa0d0ff)
				}
			}, func(w *World, a *Actor) bool { c.Lit = true; return true }))
			n++
		}
	}
	if len(st) == 0 {
		x, y := tileCenter(30+w.Rng.Intn(18), 60)
		st = append(st, goTo(w.Over, x, y), use(AnFarm, HNone, 15, nil))
	}
	return st
}

func shuffleObjs(w *World, l []*Object) []*Object {
	out := append([]*Object(nil), l...)
	for i := len(out) - 1; i > 0; i-- {
		j := w.Rng.Intn(i + 1)
		out[i], out[j] = out[j], out[i]
	}
	return out
}

func (w *World) objNamedKind(m *Map, k ObjKind, tx, ty int) *Object {
	for _, o := range m.Objects {
		if o.Kind == k && o.TX == tx && o.TY == ty {
			return o
		}
	}
	return nil
}

// deliverSteps carries goods from a container to a buyer's pantry and gets paid.
func (w *World) deliverSteps(a *Actor, from *Object, items []ItemID, to *Building, n int) []*Step {
	dst := w.pantryOf(to)
	if dst == nil {
		dst = w.objIn(to, OCrate)
	}
	if dst == nil {
		return []*Step{waitS(10)}
	}
	var carried = map[ItemID]int{}
	var st []*Step
	if from != nil {
		st = append(st, goObj(from, SpUse), use(AnFarm, HNone, 2, func(w *World, a *Actor) bool {
			got := 0
			for _, id := range items {
				for from.Items[id] > 0 && got < n {
					from.Items[id]--
					carried[id]++
					got++
				}
			}
			if got == 0 {
				return false
			}
			a.Carry = items[0]
			return true
		}))
	} else {
		st = append(st, fxS(func(w *World, a *Actor) bool {
			got := 0
			for _, id := range items {
				for a.Inv.Count(id) > 0 && got < n {
					a.Inv.Take(id, 1)
					carried[id]++
					got++
				}
			}
			if got == 0 {
				return false
			}
			a.Carry = items[0]
			return true
		}))
	}
	st = append(st, goObj(dst, SpUse), use(AnFarm, HNone, 3, func(w *World, a *Actor) bool {
		total := 0
		for id, c := range carried {
			if dst.Items == nil {
				dst.Items = map[ItemID]int{}
			}
			dst.Items[id] += c
			total += c * Items[id].Price / 2
		}
		a.Carry = INone
		if to.Owner != nil && to.Owner.Coins >= total {
			to.Owner.Coins -= total
			to.recordCost(total)
			a.Coins += total
		} else {
			a.Coins += total / 2
		}
		w.Say("%s delivered goods to %s", a.Name, to.Name)
		a.Say(pickStr(w, "Fresh delivery!", "That's the lot.", "Pleasure doing business."), 2.5)
		return true
	}))
	return st
}

func (w *World) fisherLoop(_ *World, a *Actor) []*Step {
	if st := w.hawkSteps(a, "Fish stall", 2); st != nil && w.Rng.Chance(0.7) {
		return st
	}
	if fishInBag(a) >= 4 && w.Hour() >= 13 {
		return w.deliverSteps(a, nil, fishItems(), w.BuildingByKind(BTavern), 6)
	}
	spots := w.ObjectsOf(w.Over, OFishSpot)
	if w.flooding() && a.NPC.Home != nil {
		// nobody fishes the Wend in flood: mend nets at home till it's down
		x, y := w.insidePoint(a.NPC.Home)
		return []*Step{goTo(a.NPC.Home.Map, x, y), useTick(AnWork, HNone, 40, func(w *World, a *Actor, dm float64) {
			if a.BubbleT <= 0 && w.amb().Chance(dm*0.01) {
				a.Say(pickAmb(w, "Not going near it while it's up.", "The river'll keep."), 2.5)
			}
		}, nil)}
	}
	if len(spots) == 0 {
		return []*Step{waitS(10)}
	}
	// the reach that's been fishing best lately, now and then another to
	// see how it's doing
	ri := w.fishersReach()
	s := spots[w.Rng.Intn(len(spots))]
	if st := w.iceFisherSteps(a, s); st != nil {
		return st
	}
	var st []*Step
	var tx, ty int
	if ri == w.ecoRegionAt(w.Over, s.X, s.Y) || ri < 0 {
		tx, ty = spotWater(s)
		st = append(st, goObj(s, SpUse))
	} else {
		bx, by, wx, wy, ok := w.bankIn(ri)
		if !ok {
			tx, ty = spotWater(s)
			st = append(st, goObj(s, SpUse))
		} else {
			x, y := tileCenter(bx, by)
			fx, fy := tileCenter(wx, wy)
			tx, ty = wx, wy
			st = append(st, goTo(w.Over, x, y), &Step{Kind: SFace, X: fx, Y: fy})
		}
	}
	return append(st, useTick(AnFish, HRod, 40, func(w *World, a *Actor, dm float64) {
		if w.Rng.Chance(dm * 0.2) {
			dx, _ := dirVec(a.Dir)
			w.Emit(a.Map, PSplash, a.X+dx*28, a.Y+4, 0, 2, 0xa0d0ff)
		}
	}, func(w *World, a *Actor) bool {
		got := 0
		for cast := 0; cast < 4; cast++ {
			if id, _ := w.npcCast(a, w.Over, tx, ty, 0.9); id != INone {
				a.Inv.Add(id, 1)
				got++
			}
		}
		w.tallyFishing(a.Map, tx, ty, 4, got)
		switch {
		case got >= 2:
			a.Say(pickStr(w, "There's a beauty.", "Got one!", "Supper for someone.", "They're biting today."), 2.5)
		case got == 0 && w.fishingPoor():
			a.Say(pickStr(w, "Nothing. Again.", "The Wend's fished thin.", "Where've they all gone?"), 2.5)
		}
		return true
	}))
}

func (w *World) herbLoop(_ *World, a *Actor) []*Step {
	h := w.Hour()
	if a.Inv.Count(IHerb) >= 4 && w.Rng.Chance(0.3) {
		return w.deliverSteps(a, nil, []ItemID{IHerb}, w.BuildingByKind(BChapel), 2)
	}
	if h < 10 {
		gardens := w.ObjectsOf(w.Over, OGarden)
		if len(gardens) > 0 {
			g := gardens[w.Rng.Intn(len(gardens))]
			return []*Step{goObj(g, SpUse), use(AnFarm, HNone, 15, func(w *World, a *Actor) bool {
				a.Inv.Add(IHerb, 1)
				return true
			})}
		}
	}
	if st := w.hawkSteps(a, "Herb stall", 1); st != nil {
		return st
	}
	return []*Step{waitS(10)}
}

func (w *World) woodLoop(_ *World, a *Actor) []*Step {
	if w.Hour() < 13 && w.Season() == 2 && !w.gale() {
		// after a gale: out with the barrow for the windfall
		if act := w.planWindfall(a, 5, "gathering windfall"); act != nil {
			if a.NPC.Act != nil {
				a.NPC.Act.Label = act.Label
			}
			return act.Steps
		}
	}
	if a.NPC.Act != nil && a.NPC.Act.Label == "gathering windfall" {
		a.NPC.Act.Label = "chopping wood"
	}
	if a.Inv.Count(IFirewood) < 3 && w.Hour() >= 9 && w.Hour() < 12 {
		// take an armful from the woodpile to sell
		if c := w.objNamedKind(w.Over, OCrate, 34, 15); c != nil && c.Items[IFirewood] >= 6 {
			c.Items[IFirewood] -= 4
			a.Inv.Add(IFirewood, 4)
		}
	}
	if st := w.hawkSteps(a, "Woodware stall", 1); st != nil && w.Rng.Chance(0.6) {
		return st
	}
	crate := w.objNamedKind(w.Over, OCrate, 34, 15)
	if crate != nil && crate.Items[IFirewood] >= 10 && w.Hour() > 12 {
		if w.Rng.Chance(0.5) {
			return w.deliverSteps(a, crate, []ItemID{IFirewood}, w.BuildingByKind(BForge), 5)
		}
		return w.deliverSteps(a, crate, []ItemID{IFirewood}, w.BuildingByKind(BBakery), 4)
	}
	// sometimes fell a real tree at the forest edge
	if w.Rng.Chance(0.25) {
		var best *Object
		bd := 1e9
		for _, o := range w.Over.Objects {
			if o.Kind == OTree && !o.Hidden && o.Var != 3 && treeGrown(o, 0.9) {
				d := dist(o.X, o.Y, a.X, a.Y)
				if d < bd && d > 3*TS && o.Y < 22*TS && !w.spareTree(a, o) {
					bd, best = d, o
				}
			}
		}
		if best != nil && bd < 16*TS {
			t := best
			x, y := t.X, t.Y+12
			return []*Step{goTo(t.Map, x, y), {Kind: SFace, X: t.X, Y: t.Y}, useTick(AnWork, HAxe, 25, func(w *World, a *Actor, dm float64) {
				if w.Rng.Chance(dm * 1.2) {
					w.Sound("chop", a)
					w.Emit(t.Map, PDebris, t.X, t.Y-10, 8, 2, 0xc89a68)
					t.HitT = 0.1
				}
			}, func(w *World, a *Actor) bool {
				if t.Hidden {
					return true
				}
				wood, fire := timberOf(t)
				w.FellTree(t)
				if crate != nil {
					crate.Items[IWood] += wood
					crate.Items[IFirewood] += fire
				}
				a.Say("Tim-berrr!", 2.5)
				return true
			})}
		}
	}
	stumps := []*Object{}
	for _, o := range w.Over.Objects {
		if o.Kind == OWoodpile && o.Name == "Chopping stump" {
			stumps = append(stumps, o)
		}
	}
	if len(stumps) == 0 {
		return []*Step{waitS(10)}
	}
	s := stumps[w.Rng.Intn(len(stumps))]
	return []*Step{goObj(s, SpUse), useTick(AnWork, HAxe, 30, func(w *World, a *Actor, dm float64) {
		if w.Rng.Chance(dm * 1.2) {
			w.Sound("chop", a)
			w.Emit(s.Map, PDebris, s.X, s.Y-6, 6, 2, 0xc89a68)
		}
	}, func(w *World, a *Actor) bool {
		if crate != nil {
			crate.Items[IFirewood] += 3
		}
		return true
	})}
}

// FellTree removes a tree, leaves a stump and schedules regrowth.
func (w *World) FellTree(t *Object) {
	w.treeFelled(t)
	w.treeFelledUnder(t)
	w.HideObject(t)
	t.Respawn = 60 * 24 * stumpDays // the stump stands till new growth comes
	w.Emit(t.Map, PLeaf, t.X, t.Y-40, 30, 16, 0x52a04c)
	w.Shake = math.Max(w.Shake, 2)
	w.Sound("fall", nil)
}
