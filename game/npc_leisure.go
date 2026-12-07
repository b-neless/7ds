package game

import (
	"math"
)

// Free time: utility scoring across the things a villager could do with an
// evening, weighted by personality, needs, time of day and weather.

type option struct {
	score float64
	plan  func() *Activity
}

func (w *World) planLeisure(a *Actor) *Activity {
	n := a.NPC
	h := w.Hour()
	tr := n.Tr
	var opts []option
	add := func(s float64, f func() *Activity) { opts = append(opts, option{s + w.Rng.Float()*14, f}) }
	if t := w.tourneyAhead(a, 3); t != nil || n.TrainUntil > 0 && w.dayIndex() <= n.TrainUntil {
		add(45+tr.Brave*35+tr.Diligent*15, func() *Activity { return w.planTourneyPractice(a) })
	}
	if w.tourneyAhead(a, 1) != nil && h >= 17 && h < 21 {
		add(95, func() *Activity { return w.tourneyEveSupper(a) })
	}
	out := 1 - 0.7*n.Low // going out, when low, appeals less
	if w.IsNight() {
		out *= 1 - 0.8*n.Uneasy // and after a fright, not after dark
	}
	tav := w.BuildingByKind(BTavern)
	if w.Festival {
		add(85*(1-0.8*n.Low)+20*n.Bright, func() *Activity { return w.planFestival(a) })
	}
	if tav != nil && tav.IsOpen(h) && h > 11 && n.Role != RoleChild && a.Coins >= 5 && !(n.Work == tav && n.Role != RoleBard) {
		s := 18 + tr.Social*35 + (100-n.Needs[NFun])*0.2
		if h > 17 {
			s += 25
		}
		if n.Needs[NHunger] < 50 {
			s += 15
		}
		add(s*out, func() *Activity { return w.planTavern(a, false) })
	}
	add(20+(100-n.Needs[NComfort])*0.25, func() *Activity { return w.planRelax(a) })
	w.initBelief(a)
	if ch := w.BuildingByKind(BChapel); ch != nil && ch.IsOpen(h) && n.Faith == "dawn" {
		add(n.Devotion*48, func() *Activity { return w.planPray(a) })
	}
	if n.Faith != "" && n.Faith != "dawn" {
		add(n.Devotion*40, func() *Activity { return w.planObservance(a) })
	}
	add((tr.Curious*28+boolf(n.Role == RoleScholar)*30)*(1-0.5*n.Low), func() *Activity { return w.planRead(a) })
	add((16+tr.Curious*16+boolf(!w.IsNight())*8)*out, func() *Activity { return w.planStroll(a) })
	if w.Park != nil {
		if s := w.parkScore(a); s >= 0 {
			add(s*out, func() *Activity { return w.planParkVisit(a) })
		}
	}
	if f := w.bestFriendNearby(a); f != nil {
		add((tr.Social*40+(100-n.Needs[NSocial])*0.3)*out, func() *Activity { return w.planVisit(a, f) })
	}
	if a.Map == w.Over && n.Role != RoleChild {
		add((10+tr.Curious*15)*out, func() *Activity { return w.planFavourite(a) })
	}
	if w.coldOutside() && w.BuildingAt(a.Map, a.X, a.Y) == nil {
		add(25+(100-n.Needs[NComfort])*0.25, func() *Activity { return w.planWarmUp(a) })
	}
	if f := w.lowFriend(a); f != nil && n.Low < 0.3 && n.Role != RoleChild {
		// a friend's been low: call round
		add(40+n.R(f.ID).Aff*0.3+tr.Social*15, func() *Activity {
			act := w.planVisit(a, f)
			act.Label = "calling on " + firstName(f.Name) + ", who's been low"
			return act
		})
	}
	if home := w.homeOf(a); home != nil && home.Dirt > 0.3 && n.Role != RoleChild {
		add(20+tr.Diligent*45+home.Dirt*20, func() *Activity { return w.planSweep(a, home) })
	}
	if home := w.homeOf(a); home != nil {
		p := w.pantryOf(home)
		if p != nil && foodCount(p.Items) < 2 && a.Coins > 12 {
			add(55, func() *Activity { return w.planStockUp(a, home) })
		}
		s := 10 + (100-n.Needs[NEnergy])*0.3 + n.Low*55 // home, when low
		if h > 20 {
			s += 30
		}
		add(s, func() *Activity { return w.planGoHome(a, 50) })
	}
	if a.Name == "Nanette Fairweather" && h < 11 && w.Day() != n.gravesDay() {
		add(70, func() *Activity { return w.planGrave(a) })
	}
	if n.Role == RoleChild {
		add(60, func() *Activity { return w.planPlay(a) })
	}
	if w.Season() == 2 && n.Role != RoleChild && !w.gale() && len(w.windfallLeft()) > 0 {
		add(30+(1-tr.Social)*20, func() *Activity { return w.planWindfall(a, 3, "gathering windfall") }) // free firewood
	}
	if n.Role != RoleChild && w.grinderHere() && !w.grindServed[a] {
		s := 15.0
		switch n.Role {
		case RoleCook, RoleInnkeeper, RoleBaker, RoleFarmer, RoleWoodcutter, RoleFisher:
			s = 45 // the kitchen knife, the hatchet, the gutting knife
		}
		add(s, func() *Activity { return w.planGrinding(a) })
	}
	if n.Role != RoleChild && w.doorstepWeather() {
		add(40+tr.Social*15+boolf(n.Role == RoleElder || n.Age > 45)*35, func() *Activity { return w.planDoorstep(a) })
	}
	if w.hot() && n.Role != RoleChild {
		add(45+(100-n.Needs[NComfort])*0.2, func() *Activity { return w.planShade(a) })
		add(40, func() *Activity { return w.planCoolWell(a) })
	}
	if w.marketDay() && h >= 8 && h < 15 && n.Role != RoleChild && a.Coins >= 5 {
		add(40+tr.Social*25, func() *Activity { return w.planMarket(a) })
	}
	// try options in descending score until one is feasible
	for len(opts) > 0 {
		bi := 0
		for i, o := range opts {
			if o.score > opts[bi].score {
				bi = i
			}
		}
		if act := opts[bi].plan(); act != nil {
			if act.Until == 0 {
				act.Until = w.Clock + 60 + w.Rng.Float()*60
			}
			return act
		}
		opts = append(opts[:bi], opts[bi+1:]...)
	}
	return w.planWander(a)
}

func boolf(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func foodCount(items map[ItemID]int) int {
	n := 0
	for id, c := range items {
		if Items[id] != nil && Items[id].Food > 0 {
			n += c
		}
	}
	return n
}

func (n *NPC) gravesDay() int { return n.graveDay }

func (w *World) planRelax(a *Actor) *Activity {
	n := a.NPC
	var seat *Object
	if w.IsNight() && w.Rng.Chance(0.5) {
		for _, o := range w.Over.Objects {
			if o.Kind == OCampfire && o.FreeSpot(SpSit, a) >= 0 {
				seat = o
			}
		}
	}
	if seat == nil {
		seat = w.findSeat(a, nil, w.Over, 60*TS, 44*TS, false, 0)
	}
	if seat == nil {
		return nil
	}
	dur := 40 + w.Rng.Float()*40
	isNan := a.Name == "Nanette Fairweather"
	return newAct(ActRelax, "relaxing", goObj(seat, SpSit), useTick(AnSit, HNone, dur, func(w *World, a *Actor, dm float64) {
		n.Needs[NComfort] = math.Min(100, n.Needs[NComfort]+dm*0.3)
		if isNan && w.Rng.Chance(dm*0.08) {
			// the crusts from her breakfast, for the birds: real crumbs on
			// the ground, there for whatever comes (once a day)
			ox := w.Rng.FRange(-30, 30)
			sx, sy := w.Rng.FRange(-60, 60), w.Rng.FRange(-30, -10)
			w.Rng.FRange(30, 50)
			if a.Map == w.Over && w.nanCrumbs != w.Day() {
				w.nanCrumbs = w.Day()
				w.putFood(a.Map, a.X+ox*0.5+sx*0.1, a.Y+16+sy*0.1, 1, 20)
			}
			if a.BubbleT <= 0 {
				a.Say(pickStr(w, "Here, little ones.", "Shoo, greedy thing.", "Crumbs for everyone."), 2.5)
			}
		}
	}, nil))
}

func (w *World) planPray(a *Actor) *Activity {
	ch := w.BuildingByKind(BChapel)
	seat := w.findSeat(a, ch, ch.Map, a.X, a.Y, false, 0)
	if seat == nil {
		return nil
	}
	return newAct(ActPray, "praying at the chapel", goObj(seat, SpSit), useTick(AnSit, HNone, 30+w.Rng.Float()*20, func(w *World, a *Actor, dm float64) {
		a.NPC.Emo.Sad = math.Max(0, a.NPC.Emo.Sad-dm*0.01)
		a.NPC.Emo.Stress = math.Max(0, a.NPC.Emo.Stress-dm*0.01)
	}, nil))
}

func (w *World) planRead(a *Actor) *Activity {
	b := w.homeOf(a)
	if lib := w.BuildingByKind(BLibrary); lib != nil && lib.IsOpen(w.Hour()) && w.Rng.Chance(0.6) {
		b = lib
	}
	seat := w.findSeat(a, b, b.Map, a.X, a.Y, false, 0)
	if seat == nil {
		return nil
	}
	return newAct(ActRead, "reading", goObj(seat, SpSit), use(AnRead, HNone, 40+w.Rng.Float()*30, nil))
}

var strollPOIs = []pt{{60, 43}, {56, 45}, {24, 47}, {14, 44}, {61, 12}, {70, 18}, {40, 60}, {95, 46}, {85, 50}, {50, 54}, {36, 42}, {66, 52}, {80, 20}}

func (w *World) planStroll(a *Actor) *Activity {
	var st []*Step
	for i := 0; i < 2; i++ {
		p := strollPOIs[w.Rng.Intn(len(strollPOIs))]
		x, y := tileCenter(p.X, p.Y)
		x += w.Rng.FRange(-20, 20)
		st = append(st, goTo(w.Over, x, y), useTick(AnIdle, HNone, 4+w.Rng.Float()*6, func(w *World, a *Actor, dm float64) {
			if w.Rng.Chance(dm * 0.3) {
				a.Dir = w.Rng.Intn(4)
			}
		}, nil))
	}
	return newAct(ActStroll, "taking a stroll", st...)
}

func (w *World) planWander(a *Actor) *Activity {
	for i := 0; i < 20; i++ {
		tx, ty := a.TileXY()
		tx += w.Rng.Intn(9) - 4
		ty += w.Rng.Intn(9) - 4
		if a.Map.Walkable(tx, ty) {
			x, y := tileCenter(tx, ty)
			act := newAct(ActWander, "pottering about", goTo(a.Map, x, y), use(AnIdle, HNone, 5+w.Rng.Float()*8, nil))
			act.Until = w.Clock + 20
			return act
		}
	}
	act := newAct(ActIdle, "idling", waitS(10))
	act.Until = w.Clock + 10
	return act
}

func (w *World) planGoHome(a *Actor, dur float64) *Activity {
	home := w.homeOf(a)
	if home == nil {
		return nil
	}
	seat := w.findSeat(a, home, home.Map, a.X, a.Y, false, 0)
	if seat != nil {
		act := newAct(ActGoHome, "at home", goObj(seat, SpSit), use(AnSit, HNone, dur, nil))
		return act
	}
	x, y := w.insidePoint(home)
	return newAct(ActGoHome, "at home", goTo(home.Map, x, y), use(AnIdle, HNone, dur, nil))
}

func (w *World) planShelter(a *Actor) *Activity {
	b := w.nearestBuildingOpen(a, BTavern, BChapel, BStore, BBakery, BHouse, BFarmhouse, BCabin, BLibrary, BWarden, BForge)
	if b == nil {
		return nil
	}
	if a.NPC.Home != nil {
		hx, hy := a.NPC.Home.Center()
		bx, by := b.Center()
		if dist(hx, hy, a.X, a.Y) < dist(bx, by, a.X, a.Y)*1.6 {
			b = a.NPC.Home
		}
	}
	if a.BubbleT <= 0 {
		a.Say(pickStr(w, "Rain! Inside, quick!", "Ugh, I'm soaked.", "Here it comes...", "Not again."), 2.5)
	}
	seat := w.findSeat(a, b, b.Map, a.X, a.Y, false, 0)
	var st []*Step
	if seat != nil {
		st = []*Step{goObj(seat, SpSit), use(AnSit, HNone, 90, nil)}
	} else {
		x, y := w.insidePoint(b)
		st = []*Step{goTo(b.Map, x, y), use(AnIdle, HNone, 90, nil)}
	}
	st[0].Run = true
	act := newAct(ActShelter, "sheltering from the rain", st...)
	act.Until = w.Clock + 120
	return act
}

func (w *World) planFlee(a *Actor, fx, fy float64) *Activity {
	home := w.homeOf(a)
	b := home
	if b == nil || b.Map != a.Map {
		b = w.nearestBuildingOpen(a, BTavern, BChapel, BWarden, BStore)
	}
	if b == nil {
		// just run away from the threat
		dx, dy := a.X-fx, a.Y-fy
		l := math.Hypot(dx, dy) + 0.01
		x, y := a.X+dx/l*8*TS, a.Y+dy/l*8*TS
		act := newAct(ActFlee, "fleeing", runTo(a.Map, x, y), use(AnIdle, HNone, 10, nil))
		act.Interruptible = false
		return act
	}
	x, y := w.insidePoint(b)
	act := newAct(ActFlee, "fleeing to safety", runTo(b.Map, x, y), use(AnIdle, HNone, 30, nil))
	act.Interruptible = false
	act.Until = w.Clock + 60
	return act
}

func (w *World) planGrave(a *Actor) *Activity {
	g := w.objNamed(w.Over, "Grave of Harl Fairweather")
	if g == nil {
		return nil
	}
	a.NPC.graveDay = w.Day()
	return newAct(ActGrave, "visiting Harl's grave", goObj(g, SpUse), use(AnPray, HNone, 12, func(w *World, a *Actor) bool {
		a.Say(pickStr(w, "Morning, Harl. The roses came up lovely.", "Tam's growing like a weed, Harl.", "I still set two cups out, you know."), 4)
		a.NPC.Emo.Sad = math.Max(0, a.NPC.Emo.Sad-0.2)
		return true
	}))
}

func (w *World) bestFriendNearby(a *Actor) *Actor {
	n := a.NPC
	var best *Actor
	bs := 30.0
	for _, b := range w.Actors {
		if b == a || b.NPC == nil || b.Map != a.Map || b.Sleeping || b.Removed {
			continue
		}
		r := n.R(b.ID)
		if r.Aff < bs || dist(a.X, a.Y, b.X, b.Y) > 30*TS || !w.canChat(b) {
			continue
		}
		if w.BuildingAt(b.Map, b.X, b.Y) != nil && w.BuildingAt(b.Map, b.X, b.Y).Kind != BTavern {
			continue
		}
		bs, best = r.Aff, b
	}
	return best
}

func (w *World) planVisit(a *Actor, f *Actor) *Activity {
	act := newAct(ActSocial, "visiting "+firstName(f.Name), &Step{Kind: SFollow, Who: f, Dur: 40, Fx: func(w *World, a *Actor) bool {
		if w.canChat(f) {
			w.StartConv(a, f)
		}
		return true
	}}, use(AnIdle, HNone, 3, nil))
	act.Target = f
	return act
}

func (w *World) planStockUp(a *Actor, home *Building) *Activity {
	h := w.Hour()
	shop := w.BuildingByKind(BBakery)
	item := IBread
	if shop == nil || !shop.IsOpen(h) || shop.Stock[IBread] < 2 {
		shop = w.BuildingByKind(BStore)
		item = IApple
	}
	if shop == nil || !shop.IsOpen(h) {
		return nil
	}
	act := w.planBuy(a, shop, item, 3)
	if act == nil {
		return nil
	}
	p := w.pantryOf(home)
	act.Label = "buying food for home"
	act.Steps = append(act.Steps, goObj(p, SpUse), use(AnFarm, HNone, 2, func(w *World, a *Actor) bool {
		c := a.Inv.Count(item)
		if c > 0 {
			a.Inv.Take(item, c)
			if p.Items == nil {
				p.Items = map[ItemID]int{}
			}
			p.Items[item] += c
		}
		return true
	}))
	return act
}

func (w *World) planPlay(a *Actor) *Activity {
	n := a.NPC
	if w.Festival {
		return w.planFestival(a)
	}
	if w.Season() == 3 && w.iceOn() && w.Weather.Snow < 0.7 && w.amb().Chance(0.3) {
		if act := w.planIcePlay(a); act != nil {
			return act
		}
	}
	if w.Season() == 3 && w.Weather.Snow < 0.7 && w.amb().Chance(0.7) {
		return w.planSnowPlay(a)
	}
	if w.hot() && w.Rng.Chance(0.6) {
		if act := w.planPaddle(a); act != nil {
			return act
		}
	}
	if w.Season() == 2 && !w.gale() && w.Rng.Chance(0.35) {
		if act := w.planWindfall(a, 2, "gathering sticks"); act != nil {
			return act
		}
	}
	if w.haycocksOut() && w.Rng.Chance(0.3) {
		if act := w.planHayPlay(a); act != nil {
			return act
		}
	}
	if !w.IsNight() && w.amb().Chance(0.15) {
		if act := w.planClimbTree(a); act != nil {
			return act // up a tree (npc_climb.go)
		}
	}
	if act := w.childGame(a); act != nil {
		return act
	}
	// Bea likes to watch the Wardens train
	if a.Name == "Bea Ironvale" && w.Rng.Chance(0.3) {
		x, y := tileCenter(87+w.Rng.Intn(3), 51)
		return newAct(ActPlay, "watching the Wardens train", goTo(w.Over, x, y), useTick(AnAttack, HNone, 25, func(w *World, a *Actor, dm float64) {
			if a.BubbleT <= 0 && w.Rng.Chance(dm*0.05) {
				a.Say(pickStr(w, "Hyah! Take that!", "One day I'll be a Warden.", "Captain Rhea could beat a bear."), 2.5)
			}
		}, nil))
	}
	var st []*Step
	for i := 0; i < 4; i++ {
		x := float64(50*TS) + w.Rng.Float()*float64(20*TS)
		y := float64(39*TS) + w.Rng.Float()*float64(12*TS)
		s := runTo(w.Over, x, y)
		st = append(st, s, useTick(AnIdle, HNone, 1+w.Rng.Float()*3, func(w *World, a *Actor, dm float64) {
			if a.BubbleT <= 0 && w.Rng.Chance(dm*0.2) {
				a.Say(pickStr(w, "Can't catch me!", "Tag! You're it!", "Wait for me!", "Race you to the well!", "Ha ha!"), 1.8)
			}
		}, nil))
	}
	_ = n
	act := newAct(ActPlay, "playing", st...)
	act.Until = w.Clock + 40
	return act
}

func (w *World) planFestival(a *Actor) *Activity {
	if w.midsummerEvening() {
		if fire := w.festFire(); fire != nil {
			if act := w.planFireDance(a, fire); act != nil {
				return act
			}
		}
	}
	x := float64(55*TS) + w.Rng.Float()*float64(10*TS)
	y := float64(41*TS) + w.Rng.Float()*float64(8*TS)
	dance := w.Rng.Chance(0.6)
	an := AnIdle
	if dance {
		an = w.danceAnimFor(a, "festival") // a dance they know
	}
	act := newAct(ActFestival, "at "+w.FestivalName(), goTo(w.Over, x, y), useTick(an, HNone, 30+w.Rng.Float()*30, func(w *World, a *Actor, dm float64) {
		a.NPC.Needs[NFun] = math.Min(100, a.NPC.Needs[NFun]+dm*0.5)
		if w.Rng.Chance(dm * 0.05) {
			w.Emit(a.Map, PHeart, a.X, a.Y-30, 0, 1, 0)
		}
	}, nil))
	act.Until = w.Clock + 60
	return act
}

// ---------------------------------------------------------------------------
// Reactions to stimuli

func (w *World) Broadcast(st *Stimulus) {
	for _, a := range w.Actors {
		if a.NPC == nil || a.Removed || a.KO {
			continue
		}
		if a == st.Actor {
			continue
		}
		if w.perceives(a, st) {
			w.react(a, st)
		}
	}
}

func (w *World) perceives(a *Actor, st *Stimulus) bool {
	if st.Global {
		return true
	}
	if st.Actor != nil && st.Actor == w.Player && (w.Admin.On(CheatInvisible) || w.Admin.On(CheatNoCrime) && st.Kind == StCrime) {
		return false
	}
	if a.Map != st.Map {
		return false
	}
	r := st.Radius
	if a.Sleeping {
		r *= 0.3
	}
	if st.NeedLOS && w.IsNight() && st.Map == w.Over {
		r *= 0.65
	}
	if st.Actor != nil && st.Actor == w.Player {
		r *= w.sneakFactor(a, st.Actor)
	}
	if (st.Actor != nil && len(st.Actor.Fx) > 0 || len(a.Fx) > 0) && !a.hasFx("truth2") {
		r *= fxNotice(a, st) // unseen, faded, hushed, or blinded by magic (threads_fx.go)
	}
	if dist(a.X, a.Y, st.X, st.Y) > r {
		return false
	}
	if st.NeedLOS && !w.LineOfSight(a.Map, a.X, a.Y-14, st.X, st.Y-14) {
		return false
	}
	return true
}

// LineOfSight walks the line between two points checking walls, cliffs and rock.
func (w *World) LineOfSight(m *Map, x0, y0, x1, y1 float64) bool {
	d := dist(x0, y0, x1, y1)
	steps := int(d/8) + 1
	for i := 1; i < steps; i++ {
		t := float64(i) / float64(steps)
		x, y := x0+(x1-x0)*t, y0+(y1-y0)*t
		switch m.At(int(x)/TS, int(y)/TS) {
		case TWall, TRock, TVoid:
			return false
		case TCliff:
			if m.At(int(x0)/TS, int(y0)/TS) != TPlateau && m.At(int(x1)/TS, int(y1)/TS) != TPlateau {
				return false
			}
		}
	}
	return true
}

func (w *World) react(a *Actor, st *Stimulus) {
	n := a.NPC
	warden := n.Role == RoleWarden
	child := n.Role == RoleChild
	switch st.Kind {
	case StCrime:
		w.witnessCrime(a, st)
	case StShout:
		if a.Sleeping && st.Severity < 0.8 {
			return
		}
		if warden && (n.Act == nil || (n.Act.Kind != ActPursue && n.Act.Kind != ActRespond && n.Act.Kind != ActInvestigate)) {
			if a.Sleeping {
				w.StandUp(a)
			}
			tx, ty := st.Target()
			w.SetActivity(a, w.planInvestigate(a, st.Map, tx, ty))
		} else if !warden {
			// pass the alarm along: news travels by voice
			if st.Severity >= 0.8 && w.Clock-n.relayT > 3 && n.Role != RoleChild {
				n.relayT = w.Clock
				tx, ty := st.Target()
				if a.BubbleT <= 0 {
					a.Say(pickStr(w, "Wardens! Trouble by the "+w.placeName(tx, ty)+"!", "Help! Someone fetch the Wardens!"), 2.5)
				}
				w.Broadcast(&Stimulus{Kind: StShout, Map: a.Map, X: a.X, Y: a.Y, TX: tx, TY: ty, Radius: 16 * TS, Actor: a, Severity: st.Severity * 0.95})
				// one brave soul runs to fetch a Warden
				if n.Tr.Brave >= 0.5 && n.Role != RoleElder && (w.alarmRunner == nil || w.alarmRunner.NPC.Act == nil || w.alarmRunner.NPC.Act.Kind != ActReport) {
					if act := w.planFetchWarden(a, st.Map, tx, ty); act != nil {
						w.alarmRunner = a
						w.SetActivity(a, act)
					}
				}
			}
			n.Emo.Fear = math.Min(1, n.Emo.Fear+0.15*st.Severity)
			a.FaceToward(st.X, st.Y)
			if a.BubbleT <= 0 && w.Rng.Chance(0.5) {
				a.Say(pickStr(w, "What's going on?", "Did someone shout?", "Wardens!"), 2)
			}
		}
	case StMonster:
		if a.Sleeping {
			return
		}
		n.Emo.Fear = math.Min(1, n.Emo.Fear+0.3*st.Severity)
		if n.Act != nil && (n.Act.Kind == ActFlee || n.Act.Kind == ActRespond) {
			return
		}
		fighter := warden || n.Companion || (n.Tr.Brave > 0.7 && !child && n.Role != RoleElder && a.HP > a.MaxHP*0.5)
		if fighter && st.Actor != nil {
			w.SetActivity(a, w.planRespond(a, st.Actor))
			if a.BubbleT <= 0 {
				a.Say(pickStr(w, "Wolves! To me!", "Get behind me!", "Not in my village!"), 2.5)
			}
		} else if n.Emo.Fear > 0.25 {
			if a.BubbleT <= 0 {
				a.Say(pickStr(w, "Wolves! Run!", "Help! Wardens!", "Get inside!", "Eek!"), 2.5)
				w.Broadcast(&Stimulus{Kind: StShout, Map: a.Map, X: a.X, Y: a.Y, TX: st.X, TY: st.Y, Radius: 16 * TS, Actor: a, Severity: 0.9})
			}
			w.SetActivity(a, w.planFlee(a, st.X, st.Y))
			n.Remember(w, MemWolves, 0, 0.6, "wolves came into the village")
		}
	case StFire:
		if a.Sleeping {
			return
		}
		n.Emo.Fear = math.Min(1, n.Emo.Fear+0.2)
		if n.Act != nil && (n.Act.Kind == ActDouse || n.Act.Kind == ActFlee) {
			return
		}
		if (warden || n.Tr.Brave > 0.55) && !child && n.Role != RoleElder {
			if act := w.planDouse(a); act != nil {
				if a.BubbleT <= 0 {
					a.Say(pickStr(w, "Fire! Fetch water!", "Buckets, now!", "Fire by the "+w.placeName(st.X, st.Y)+"!"), 2.5)
				}
				w.SetActivity(a, act)
			}
		} else {
			a.Say(pickStr(w, "Fire! FIRE!", "Something's burning!"), 2.5)
			w.SetActivity(a, w.planFlee(a, st.X, st.Y))
		}
	case StSpell:
		if a.Sleeping {
			return
		}
		a.FaceToward(st.X, st.Y)
		if st.Severity > 0.5 {
			n.Emo.Fear = math.Min(1, n.Emo.Fear+0.25*st.Severity*(1-n.Tr.Brave))
			if st.Actor != nil {
				r := n.R(st.Actor.ID)
				r.Respect = math.Min(100, r.Respect+st.Severity*4)
				n.Remember(w, MemSpell, st.Actor.ID, st.Severity*0.4, "showed formidable magic")
			}
			if a.BubbleT <= 0 && w.Rng.Chance(0.6) {
				a.Say(pickStr(w, "By the Dawn...", "What was THAT?", "Careful with that!", "Now that's magic!", "Stars above!"), 2.5)
			}
			if child {
				a.Say(pickStr(w, "Whoa! Do it again!", "Teach me that!"), 2.5)
			}
		}
	case StBell:
		if !a.Sleeping && a.BubbleT <= 0 && w.Rng.Chance(0.25) {
			a.Say(pickStr(w, "Noon bell already?", "Time for a bite.", "There's the bell."), 2)
		}
		if n.Needs[NHunger] < 70 {
			n.think = 0
		}
	case StRainStart, StFestival:
		n.think = 0
	case StCombat:
		if warden && !a.Sleeping && (n.Act == nil || (n.Act.Kind != ActPursue && n.Act.Kind != ActRespond && n.Act.Kind != ActInvestigate)) {
			if st.Actor != nil && st.Actor.Mon != nil {
				w.SetActivity(a, w.planRespond(a, st.Actor))
			} else {
				w.SetActivity(a, w.planInvestigate(a, st.Map, st.X, st.Y))
			}
		}
	case StTransform:
		n.Emo.Fear = math.Min(1, n.Emo.Fear+0.35*(1-n.Tr.Brave))
		n.Emo.Suspicion = math.Min(1, n.Emo.Suspicion+0.3)
		if a.BubbleT <= 0 {
			if child {
				a.Say("Whoaaa!", 2)
			} else {
				a.Say(pickStr(w, "What are you?!", "Stay back!", "Dawn preserve us..."), 2.5)
			}
		}
	}
}

func (w *World) planInvestigate(a *Actor, m *Map, x, y float64) *Activity {
	act := newAct(ActInvestigate, "investigating a disturbance", runTo(m, x, y), useTick(AnIdle, HSpear, 8, func(w *World, a *Actor, dm float64) {
		if w.Rng.Chance(dm * 0.6) {
			a.Dir = w.Rng.Intn(4)
		}
		w.wardenLook(a)
		if m := w.monsterNear(a, 10*TS); m != nil {
			w.SetActivity(a, w.planRespond(a, m))
		}
	}, nil))
	act.Interruptible = true
	return act
}

func (w *World) planFetchWarden(a *Actor, m *Map, tx, ty float64) *Activity {
	wd := w.nearestWarden(a)
	if wd == nil || wd.Map != a.Map {
		return nil
	}
	act := newAct(ActReport, "running for the Wardens", &Step{Kind: SFollow, Who: wd, Run: true, Dur: 120, Fx: func(w *World, a *Actor) bool {
		a.Say("Wolves by the "+w.placeName(tx, ty)+"! Hurry!", 3)
		if wd.Sleeping {
			w.StandUp(wd)
		}
		if wd.NPC.Act == nil || (wd.NPC.Act.Kind != ActRespond && wd.NPC.Act.Kind != ActPursue) {
			wd.Say("On my way!", 2)
			w.SetActivity(wd, w.planInvestigate(wd, m, tx, ty))
		}
		return true
	}}, use(AnIdle, HNone, 2, nil))
	act.Interruptible = false
	return act
}

func (w *World) monsterNear(a *Actor, r float64) *Actor {
	for _, m := range w.Actors {
		if m.Mon != nil && !m.Removed && m.Map == a.Map && dist(m.X, m.Y, a.X, a.Y) < r && w.LineOfSight(a.Map, a.X, a.Y-14, m.X, m.Y-10) {
			return m
		}
	}
	return nil
}

func (w *World) planRespond(a *Actor, target *Actor) *Activity {
	act := newAct(ActRespond, "fighting", &Step{Kind: SFollow, Who: target, Run: true, Dur: 30, Fx: func(w *World, a *Actor) bool {
		return true
	}})
	act.Target = target
	act.Interruptible = false
	act.Loop = func(w *World, a *Actor) []*Step {
		if target.Removed || target.KO || !target.Alive() {
			a.Say(pickStr(w, "That's the last of them.", "Stay down.", "Everyone alright?"), 2.5)
			return nil
		}
		// knowing when to stop: badly hurt, they give up the fight
		if steps := w.selfPreservation(a, target); steps != nil {
			return steps
		}
		return []*Step{{Kind: SFollow, Who: target, Run: true, Dur: 30, Fx: func(w *World, a *Actor) bool {
			w.NPCAttack(a, target)
			return true
		}}, use(AnIdle, HSword, 0.6, nil)}
	}
	act.Until = w.Clock + 90
	return act
}

func (w *World) planDouse(a *Actor) *Activity {
	var well *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OWell {
			well = o
		}
	}
	if well == nil || len(w.Fires) == 0 {
		return nil
	}
	act := &Activity{Kind: ActDouse, Label: "fighting a fire", Interruptible: false}
	act.Loop = func(w *World, a *Actor) []*Step {
		var f *FireCell
		bd := 1e9
		for _, c := range w.Fires {
			x, y := tileCenter(c.TX, c.TY)
			if d := dist(x, y, a.X, a.Y); c.Map == a.Map && d < bd {
				bd, f = d, c
			}
		}
		if f == nil {
			a.Say("It's out. Thank the Dawn.", 2.5)
			return nil
		}
		fx, fy := tileCenter(f.TX, f.TY)
		return []*Step{goObj(well, SpUse), use(AnFarm, HNone, 2, func(w *World, a *Actor) bool { a.Carry = INone; a.Held = HBucket; return true }),
			{Kind: SGo, Map: w.Over, X: fx, Y: fy + 24, Run: true}, use(AnWork, HBucket, 1, func(w *World, a *Actor) bool {
				for _, c := range w.Fires {
					if dist(float64(c.TX*TS+16), float64(c.TY*TS+16), fx, fy) < 40 {
						c.Life = 0
					}
				}
				w.Emit(a.Map, PSplash, fx, fy, 4, 10, 0xa0d0ff)
				w.Emit(a.Map, PSteam, fx, fy, 6, 6, 0xffffff)
				return true
			})}
	}
	act.Until = w.Clock + 120
	return act
}

func (w *World) placeName(x, y float64) string {
	tx, ty := int(x)/TS, int(y)/TS
	switch {
	case tx < 24:
		return "river"
	case ty > 55 && tx < 50:
		return "farm"
	case ty < 22:
		return "chapel hill"
	case tx > 80:
		return "east gate"
	case tx >= 48 && tx <= 72 && ty >= 36 && ty <= 53:
		return "square"
	}
	return "village"
}

func firstName(s string) string {
	for i, c := range s {
		if c == ' ' {
			if s[:i] == "Captain" || s[:i] == "Brother" || s[:i] == "Old" {
				return s
			}
			return s[:i]
		}
	}
	return s
}
