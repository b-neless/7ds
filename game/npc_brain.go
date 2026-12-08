package game

import (
	"fmt"
	"math"
)

// Simulation tiers: NPCs near the player get full per-tick updates; NPCs on
// the same map but far away still move every tick but think less often;
// NPCs on other maps update at a quarter rate with coarse steps. Because
// distant NPCs keep walking real paths, they are always somewhere plausible
// when you arrive.

func (w *World) gameMinutes(dt float64) float64 { return dt * 1440 / w.DayLen }

func (w *World) updateNPCs(dt float64) {
	p := w.Player
	for _, a := range w.Actors {
		if a.NPC == nil || a.Removed {
			continue
		}
		if a.InTree != 0 {
			w.climbingDown(a) // called away from a tree: down first (npc_climb.go)
		}
		tier := 3
		if a.Map == p.Map {
			tier = 2
			if dist(a.X, a.Y, p.X, p.Y) < 24*TS {
				tier = 1
			}
		}
		a.NPC.Tier = tier
		mult := 1.0
		same, other := w.cond().farEvery() // the world's simulation detail (worldcond.go)
		switch {
		case tier == 3:
			if (w.Tick+a.ID)%other != 0 {
				continue
			}
			mult = float64(other)
		case tier == 2 && same > 1:
			if (w.Tick+a.ID)%same != 0 {
				continue
			}
			mult = float64(same)
		}
		w.updateNPC(a, dt*mult)
	}
}

func (w *World) updateNPC(a *Actor, dt float64) {
	n := a.NPC
	dm := w.gameMinutes(dt)
	a.Moving = false
	if n.Dead || a.Removed {
		return
	}
	if a.hopDur > 0 {
		return // in mid-air
	}
	if a.CarriedBy != nil || a.Behind != nil || n.Held != nil || n.Frozen || a.hasFx("stone") || (w.Admin != nil && w.Admin.FreezeNPCs) || a == w.Possessed {
		if a.KO && a.CarriedBy == nil {
			a.KOT -= dm
		}
		return
	}
	if a.Restrained && !a.KO {
		a.SetAnim(AnHurt, HNone)
		if w.Rng.Chance(0.003) {
			a.Say(pickStr(w, "Untie me!", "Someone help!", "You'll regret this."), 3)
		}
		return
	}
	if w.updateJailed(a) && n.Act == nil {
		w.updateNeeds(a, dm)
		return
	}
	w.updateNeeds(a, dm)
	if a.HurtT > 0 {
		a.HurtT -= dt
	}
	if a.AnimLock > 0 {
		a.AnimLock -= dt
	}
	a.AnimT += dt
	a.trackStride()
	w.npcFootfall(a) // heard walking (acoustics.go)
	if a.BubbleT > 0 {
		a.BubbleT -= dt
	}
	if a.KO {
		a.KOT -= dm
		if a.KOT <= 0 {
			a.KO = false
			a.HP = a.MaxHP * 0.4
			n.Injured = true
			a.Say("Ugh... my head...", 3)
			n.Act = nil
		}
		return
	}
	if a.Cb.Stagger > 0 {
		a.Cb.Stagger -= dt
	}
	w.applyKnockback(a, dt)
	if n.Magic.Awake {
		w.npcMagic(a, dt) // their own power, as they'd use it (threads_ai.go)
	}
	if a.Talking != nil {
		if a.Talking.Removed || dist(a.X, a.Y, a.Talking.X, a.Talking.Y) > 6*TS || a.Talking.Map != a.Map {
			a.Talking = nil
		} else {
			if a.Seat == nil {
				a.FaceToward(a.Talking.X, a.Talking.Y)
			}
			if a.Seat != nil {
				a.SetAnim(AnSitTalk, HNone)
			} else {
				a.SetAnim(AnIdle, HNone)
			}
			return
		}
	}
	if n.Conv != nil {
		w.updateConv(a, dt)
		return
	}
	n.think -= dm
	if n.Act == nil || n.Act.Done || n.Act.Failed {
		// a plan that fails at once, the same plan again and again, is a
		// loop; one that got somewhere before failing isn't
		failed := n.Act != nil && n.Act.Failed && w.Clock-n.Act.Start < 1
		label := ""
		if n.Act != nil {
			label = n.Act.Label
		}
		w.endActivity(a)
		switch {
		case !failed:
			n.failLabel = ""
		case label != n.failLabel:
			n.failLabel, n.failSince = label, w.Clock
		}
		if failed && w.Clock-n.failSince >= 30 {
			// the same plan has failed over and over for half an hour
			// (somewhere they can't get to): stand a while and think
			// again, rather than retrying every tick
			n.failLabel = ""
			w.Unstick(a) // (stood where they can't get out of, inside the furniture: out onto the floor)
			w.SetActivity(a, newAct(ActIdle, "at a loss", waitS(10)))
		} else {
			w.chooseActivity(a)
		}
	} else if n.think <= 0 {
		n.think = 6 + w.Rng.Float()*6
		w.reconsider(a)
	}
	if n.Act != nil {
		w.runActivity(a, dt, dm)
	}
	w.ambientSocial(a)
	w.sickAmbient(a)
	if w.Tick%60 == int(a.ID%60) {
		w.companionCheck(a)
	}
	// wardens on duty notice monsters by themselves
	if n.Role == RoleWarden && !a.Sleeping && (w.Tick+a.ID)%30 == 0 && n.Act != nil && n.Act.Kind != ActRespond && n.Act.Kind != ActPursue {
		if m := w.monsterNear(a, 9*TS); m != nil {
			a.Say(pickStr(w, "Wolf! Stand back!", "Beast in the village!", "I've got it!"), 2.5)
			w.SetActivity(a, w.planRespond(a, m))
		}
	}
	// default animation
	if a.AnimLock <= 0 {
		cur := (*Step)(nil)
		if n.Act != nil {
			cur = n.Act.Cur()
		}
		using := cur != nil && cur.Kind == SUse && cur.begun
		if !using {
			switch {
			case a.Moving && a.Running:
				a.SetAnim(AnRun, a.Held)
			case a.Moving:
				if a.Carry != INone {
					a.SetAnim(AnCarry, HNone)
				} else {
					held := HNone
					if n.Role == RoleWarden {
						held = HSpear
						if w.IsNight() && a.Map == w.Over {
							held = HTorch
						}
					} else if w.carriesLight(a) {
						held = HTorch // lighting their way home
					}
					a.SetAnim(AnWalk, held)
				}
			case a.Seat != nil:
				a.SetAnim(AnSit, HNone)
			default:
				a.SetAnim(AnIdle, HNone)
			}
		}
	}
	a.Running = false
}

func (w *World) updateNeeds(a *Actor, dm float64) {
	n := a.NPC
	w.npcSober(a, dm)
	asleep := a.Sleeping
	act := ActIdle
	if n.Act != nil {
		act = n.Act.Kind
	}
	n.Needs[NHunger] -= dm * 0.11 * (1 - 0.35*n.Low) // a low mood takes the appetite
	w.npcReliefTick(a, dm)
	w.bodyTick(a, dm) // thirst, grime and cold (npc_body.go)
	if asleep {
		n.Needs[NHunger] += dm * 0.06
		n.Needs[NEnergy] += dm * 0.22 * (1 - 0.3*n.Low) // and the sleep is poorer
		n.Needs[NComfort] += dm * 0.1
	} else {
		n.Needs[NEnergy] -= dm * 0.075
	}
	if n.Conv == nil && a.Talking == nil {
		n.Needs[NSocial] -= dm * (0.04 + 0.06*n.Tr.Social)
	} else {
		n.Needs[NSocial] += dm * 2.5
	}
	switch act {
	case ActWork:
		n.Needs[NFun] -= dm * 0.05
		n.Needs[NComfort] -= dm * 0.03
	case ActTavern, ActFestival, ActPlay, ActRelax, ActRead, ActStroll:
		n.Needs[NFun] += dm * 0.25 * (1 - 0.6*n.Low + 0.3*n.Bright) // pastimes give less when low
		n.Needs[NComfort] += dm * 0.08
	default:
		n.Needs[NFun] -= dm * 0.03
	}
	if a.Seat != nil && !asleep {
		n.Needs[NComfort] += dm * 0.15
	}
	if h := n.Home; h != nil && h.Dirt > 0.4 && w.BuildingAt(a.Map, a.X, a.Y) == h {
		n.Needs[NComfort] -= dm * 0.06 * h.Dirt // a muddy floor
	}
	if w.Weather.Raining() && a.Map == w.Over && w.BuildingAt(a.Map, a.X, a.Y) == nil {
		n.Needs[NComfort] -= dm * 0.3
	}
	for i := range n.Needs {
		n.Needs[i] = math.Max(0, math.Min(100, n.Needs[i]))
	}
	// emotions drift back to the personality baseline
	e := &n.Emo
	base := n.Tr.Cheer*0.5 + 0.1
	needAvg := (n.Needs[NHunger] + n.Needs[NEnergy] + n.Needs[NSocial] + n.Needs[NFun] + n.Needs[NComfort]) / 500
	target := base*0.6 + needAvg*0.5 - e.Sad*0.3 - n.Low*0.3 + n.Bright*0.15 + w.seasonMood(a)
	e.Happy += (target - e.Happy) * math.Min(1, dm*0.01)
	k := math.Min(1, dm*0.008)
	e.Anger -= e.Anger * k
	e.Fear -= e.Fear * k * 1.5
	e.Sad -= e.Sad * k * 0.5
	if e.Sad < n.Low*0.5 {
		e.Sad = n.Low * 0.5 // the low keeps the sadness from going far
	}
	e.Stress += ((1-needAvg)*0.5 + n.Uneasy*0.3 - e.Stress) * k
	e.Suspicion -= e.Suspicion * k * 0.5
	e.Embarrass -= e.Embarrass * k * 3
}

func (w *World) endActivity(a *Actor) {
	n := a.NPC
	w.releaseSpots(a)
	a.Toy = toyNone
	if n.Act != nil && n.Act.Bld != nil {
		w.removeWaiting(n.Act.Bld, a)
	}
	if a.Carry != INone && (n.Act == nil || n.Act.Kind != ActDeliver) {
		a.Carry = INone
	}
	a.HasGoal = false
}

func (w *World) releaseSpots(a *Actor) {
	keep := a.res[:0]
	for _, s := range a.res {
		if s.Res != a {
			continue
		}
		if a.Seat != nil && a.Seat.Spots[a.SeatSpot] == s {
			keep = append(keep, s)
			continue
		}
		s.Res = nil
	}
	a.res = keep
}

// SetActivity replaces an NPC's current activity.
func (w *World) SetActivity(a *Actor, act *Activity) {
	n := a.NPC
	if n.Act != nil && n.Act != act {
		w.endActivity(a)
	}
	if act == nil {
		n.Act = nil
		return
	}
	act.Start = w.Clock
	n.Act = act
	n.think = 6 + w.Rng.Float()*6
	n.LastDecision = act.Label
	if act.Label == "" {
		act.Label = ActNames[act.Kind]
		n.LastDecision = act.Label
	}
	n.History = append(n.History, fmt.Sprintf("%s %s", w.TimeString(), act.Label))
	if len(n.History) > 30 {
		n.History = n.History[len(n.History)-30:]
	}
}

// outdoorsAct reports whether an activity keeps the NPC out in the weather.
func outdoorsAct(k ActKind) bool {
	switch k {
	case ActRelax, ActStroll, ActPlay, ActFestival, ActGrave, ActWander:
		return true
	}
	return false
}

// outdoorsFor reports whether doing k keeps this NPC outside.
func (w *World) outdoorsFor(a *Actor, k ActKind) bool {
	if outdoorsAct(k) {
		return true
	}
	if k == ActWork {
		switch a.NPC.Role {
		case RoleFarmer, RoleWoodcutter, RoleHerbalist, RoleFisher:
			return true
		}
	}
	return false
}

func (w *World) rainproof(a *Actor) bool {
	n := a.NPC
	if t := w.tourneyToday(); t != nil && w.tourneyOn() && (a.Name == t.Sponsor || t.entered(a.ID) && !t.isOut(a.ID)) {
		return true // they'll fight in the rain
	}
	if t := w.tourneyToday(); t != nil && w.tourneyOn() {
		switch w.tourneyWatchWhy(t, a) {
		case "family", "teacher":
			return true // and their people will watch in it
		}
	}
	if n.Role == RoleWarden && n.BlockAt(w.Hour()) == ActWork {
		return true
	}
	return n.Role == RoleFisher && w.Weather.Kind == WRain && n.Tr.Brave > 0.4
}

func (w *World) chooseActivity(a *Actor) {
	n := a.NPC
	h := w.Hour()
	blk := n.BlockAt(h)
	if ca := w.carePlan(a, blk); ca != nil {
		w.SetActivity(a, ca) // a baby's day, lying in, a child handed on (infancy.go)
		return
	}
	if n.Region != "" {
		w.SetActivity(a, w.regionPlan(a, blk)) // their own day, out in the realm (live_life.go)
		return
	}
	var act *Activity
	rest := w.IsRestDay()
	switch {
	case n.Companion && w.Player != nil:
		act = w.planCompanion(a)
	case n.Injured:
		act = w.planHeal(a)
	case n.Sick.bedridden():
		if act = w.planSickbed(a); act == nil {
			act = w.planSleep(a)
		}
	case n.Needs[NEnergy] < 6 && blk != ActWork:
		act = w.planSleep(a)
	case n.Needs[NHunger] < 20 && blk != ActSleep:
		act = w.planEat(a)
	case w.wantsPrivy(a) && blk != ActSleep:
		act = w.planPrivy(a)
	}
	if act == nil {
		if c := w.activeCeremonyFor(a); c != nil {
			act = w.planCeremony(a, c)
		}
	}
	if act == nil && !n.Jailed {
		act = w.bodyPlan(a, blk) // a drink, a fire, a wash
	}
	if act == nil && n.MendFor != 0 && blk != ActSleep && blk != ActWork && w.Hour() >= 8 && w.Hour() < 18 && !w.Weather.Raining() {
		act = w.planMend(a)
	}
	if act == nil && n.CoverDay == w.dayIndex() && blk != ActSleep {
		act = w.planStandIn(a)
	}
	if act == nil && n.Wage > 0 && !n.Jailed {
		act = w.planLabour(a)
	}
	if act == nil && w.mootLive() {
		act = w.planMoot(a)
	}
	if act == nil && len(w.Hearings) > 0 && !n.Jailed {
		act = w.planHearing(a)
	}
	if act == nil && len(w.Demos) > 0 && blk != ActSleep {
		act = w.planDemo(a)
	}
	if act == nil {
		if v := w.visitFor(a); v != nil && !v.Told || v != nil && w.playerAtHome() {
			act = w.planCall(a, v)
		}
	}
	if act == nil && blk != ActSleep {
		if h := w.happeningFor(a); h != nil && h.Kind == "cat" {
			act = w.planCatWatch(a, h)
		}
	}
	if act == nil && blk != ActSleep && w.derbyOn() {
		act = w.planDerby(a)
	}
	if act == nil && blk != ActSleep && a.NPC.Faith != "" && w.gatheringNow(a.NPC.Faith) {
		act = w.planGathering(a) // the faithful's Restday rite (faith_valley.go)
	}
	if act == nil && blk != ActSleep && w.dayIndex() <= w.SalvageUntil {
		act = w.planSalvage(a) // after a flood (flood_salvage.go)
	}
	if act == nil && blk != ActSleep && w.auctionOn() {
		act = w.planAuction(a)
	}
	if act == nil && blk != ActSleep && w.tourneyOn() {
		act = w.planTourney(a)
	}
	if act == nil && blk != ActSleep && w.mowingOn() {
		act = w.planMowing(a)
	}
	if act == nil && w.serviceTime() {
		act = w.planService(a)
	}
	if act == nil && blk != ActSleep && w.picnicWeather() {
		act = w.planPicnic(a)
	}
	if act == nil && len(w.Projects) > 0 && blk != ActSleep {
		act = w.planBuilderShift(a) // a hired builder's morning at the site
	}
	if act == nil && w.Park != nil && w.Park.Keeper != nil && w.Park.Keeper.Who == a.ID && blk != ActSleep {
		act = w.planKeeperRound(a) // the morning round of the troughs
	}
	if act == nil && blk != ActSleep && blk != ActMorning && !(blk == ActWork && !rest && n.Work != nil) && len(w.Dwellings) > 0 && w.dwellingOf(a) != nil && w.Rng.Chance(0.75) {
		act = w.planSettling(a) // free hours go into the home they're building
	}
	if act == nil {
		act = w.washChores(a, blk)
	}
	if act == nil {
		act = w.snowChores(a, blk)
	}
	if act == nil {
		switch blk {
		case ActSleep:
			act = w.planSleep(a)
		case ActMorning:
			act = w.planMorning(a)
		case ActLunch:
			if n.Needs[NHunger] < 75 {
				act = w.planEat(a)
			}
			if act == nil {
				act = w.planLeisure(a)
			}
		case ActWork:
			worksRest := n.Role == RoleInnkeeper || n.Role == RoleCook || n.Role == RoleBard || n.Role == RolePriest || n.Role == RoleWarden
			if rest && !worksRest {
				act = w.planLeisure(a)
			} else {
				act = w.planWork(a)
			}
		case ActPlay:
			if n.Role == RoleChild {
				act = w.schoolMorning(a)
			}
			if act == nil {
				act = w.planPlay(a)
			}
		case ActGoHome:
			act = w.planGoHome(a, 60)
		default:
			act = w.planLeisure(a)
		}
	}
	if act == nil {
		act = w.planWander(a)
	}
	if w.Weather.Raining() && w.outdoorsFor(a, act.Kind) && !w.rainproof(a) {
		if s := w.planShelter(a); s != nil {
			act = s
		}
	}
	w.SetActivity(a, act)
}

// reconsider lets urgent needs or events preempt the current activity.
func (w *World) reconsider(a *Actor) {
	n := a.NPC
	cur := n.Act
	if cur == nil || !cur.Interruptible {
		return
	}
	if n.Region != "" {
		w.reconsiderRegion(a) // their own day's reasons only (live_life.go)
		return
	}
	h := w.Hour()
	blk := n.BlockAt(h)
	if w.washRain(a) {
		return // the rain's caught the washing out
	}
	// the bell's gone for service: off to the chapel
	if w.serviceTime() && cur.Label != "at the Restday service" && w.goesToService(a) {
		switch cur.Kind {
		case ActIdle, ActMorning, ActRelax, ActStroll, ActWander, ActSocial, ActTavern, ActPlay, ActRead, ActShop, ActLeisure:
			cur.Done = true
			return
		}
	}
	// the mowing or the derby's starting: down tools and go (once)
	if w.calledAway(a) {
		switch cur.Kind {
		case ActIdle, ActMorning, ActRelax, ActStroll, ActWander, ActSocial, ActPlay, ActRead, ActShop, ActLeisure, ActWork:
			cur.Done = true
			return
		}
	}
	// a wedding or a funeral to be at
	if cur.Kind != ActCeremony && cur.Kind != ActFlee && cur.Kind != ActRespond && w.activeCeremonyFor(a) != nil {
		cur.Done = true
		return
	}
	// calling on the player this evening
	if cur.Kind != ActVisit && cur.Kind != ActCeremony && cur.Kind != ActFlee && cur.Kind != ActRespond && cur.Kind != ActWork {
		if v := w.visitFor(a); v != nil && !v.Told {
			cur.Done = true
			return
		}
	}
	// minding a sick neighbour's counter comes before your own work
	if w.standInShop(a) == nil && cur.Interruptible && cur.Kind != ActSleep && cur.Kind != ActEat && blk != ActSleep && w.coverDue(a) {
		cur.Done = true
		return
	}
	// schedule changed (e.g. work hours ended)
	switch cur.Kind {
	case ActWork:
		if w.standInShop(a) != nil {
			break // the shop's hours, not theirs
		}
		if w.Weather.Raining() && w.outdoorsFor(a, ActWork) && !w.rainproof(a) && w.BuildingAt(a.Map, a.X, a.Y) == nil {
			cur.Done = true
			return
		}
		if blk != ActWork || (w.IsRestDay() && n.Role != RoleInnkeeper && n.Role != RoleCook && n.Role != RoleBard && n.Role != RolePriest && n.Role != RoleWarden) {
			cur.Done = true
			return
		}
	case ActSleep:
		if blk != ActSleep && n.Needs[NEnergy] > 50 && !n.Sick.bedridden() {
			cur.Done = true
			return
		}
	case ActTavern, ActRelax, ActStroll, ActRead, ActPray, ActSocial, ActGrave, ActWander, ActPlay, ActFestival:
		if blk == ActWork || blk == ActSleep || blk == ActGoHome {
			if !(w.IsRestDay() && blk == ActWork) {
				cur.Done = true
				return
			}
		}
	case ActShelter:
		if !w.Weather.Raining() {
			cur.Done = true
			return
		}
	}
	if n.Sick.bedridden() && cur.Kind != ActSleep && cur.Kind != ActEat && cur.Kind != ActHeal {
		cur.Done = true // too ill to be up
		return
	}
	if n.Needs[NHunger] < 18 && cur.Kind != ActEat && cur.Kind != ActTavern && cur.Kind != ActSleep {
		cur.Done = true
		return
	}
	if n.Needs[NEnergy] < 5 && cur.Kind != ActSleep {
		cur.Done = true
		return
	}
	if w.Weather.Raining() && w.outdoorsFor(a, cur.Kind) && !w.rainproof(a) && w.BuildingAt(a.Map, a.X, a.Y) == nil {
		cur.Done = true
		return
	}
	if w.Festival && (blk == ActLeisure || blk == ActPlay) && cur.Kind != ActFestival && w.Rng.Chance(0.4) {
		cur.Done = true
	}
}

// runActivity executes the current step of an NPC's plan.
func (w *World) runActivity(a *Actor, dt, dm float64) {
	n := a.NPC
	act := n.Act
	st := act.Cur()
	if st == nil {
		if act.Loop != nil && (act.Until == 0 || w.Clock < act.Until) {
			steps := act.Loop(w, a)
			if len(steps) == 0 {
				act.Done = true
				return
			}
			act.Steps, act.I, act.T = steps, 0, 0
			return
		}
		act.Done = true
		return
	}
	if act.Until > 0 && w.Clock >= act.Until && act.Interruptible {
		act.Done = true
		return
	}
	next := func() {
		act.I++
		act.T = 0
	}
	speed := a.Speed
	if a.Riding != nil {
		speed *= w.npcRidePace(a) // in the saddle (ride_family.go)
	}
	if n := a.NPC; n != nil && n.Needs[NEnergy] < 20 && !st.Run {
		speed *= 0.85 // dragging their feet
	}
	if st.Run {
		speed *= 1.8
		a.Running = true
	}
	switch st.Kind {
	case SGo:
		if !st.begun {
			st.begun = true
			w.releaseSpots(a) // off somewhere else: the last spot is free
			if !w.GoTo(a, st.Map, st.X, st.Y) {
				act.Failed = true
				return
			}
		}
		if w.Navigate(a, dt, speed) {
			next()
		} else if a.PathFail {
			act.Failed = true
		}
	case SGoObj:
		o := st.Obj
		if o == nil || o.Hidden {
			act.Failed = true
			return
		}
		if !st.begun {
			st.begun = true
			idx := st.Spot
			if idx < 0 || idx >= len(o.Spots) || (o.Spots[idx].Res != nil && o.Spots[idx].Res != a) {
				idx = o.FreeSpot(st.SpotK, a)
			}
			if idx < 0 {
				// someone else is at it: wait a few minutes for a turn
				// rather than giving up and asking again every moment
				st.begun = false
				act.T += dm
				if act.T > spotWait {
					act.Failed = true
					return
				}
				if a.Seat == nil {
					a.HasGoal = false
					a.SetAnim(AnIdle, HNone)
					a.FaceToward(o.X, o.Y)
				}
				return
			}
			act.T = 0
			// one place at a time: whatever spot the last step used is free now
			w.releaseSpots(a)
			st.Spot = idx
			if a.Seat == o && a.SeatSpot == idx {
				next()
				return
			}
			w.reserve(a, o.Spots[idx])
			x, y := o.SpotPos(idx)
			if !w.GoToSpot(a, o.Map, x, y) {
				if a.Seat != o {
					o.Spots[idx].Res = nil
				}
				act.Failed = true
				return
			}
		}
		if s := o.Spots[st.Spot]; s.Res != a {
			act.Failed = true
			return
		}
		if w.Navigate(a, dt, speed) {
			s := o.Spots[st.Spot]
			if s.Kind == SpSit || s.Kind == SpSleep {
				w.SitOn(a, o, st.Spot)
			} else {
				a.X, a.Y = o.SpotPos(st.Spot)
				a.Dir = s.Dir
			}
			next()
		} else if a.PathFail {
			if a.Seat != o {
				o.Spots[st.Spot].Res = nil
			}
			act.Failed = true
		}
	case SUse:
		if !st.begun {
			st.begun = true
			a.SetAnim(seatedAnim(a, st.Anim), st.Held)
		}
		if a.AnimLock <= 0 {
			a.SetAnim(seatedAnim(a, st.Anim), st.Held)
		}
		if st.Tick != nil {
			st.Tick(w, a, dm)
		}
		act.T += dm
		if act.T >= st.Dur {
			if st.Fx != nil && !st.Fx(w, a) {
				act.Failed = true
				return
			}
			next()
		}
	case SWait:
		if st.Tick != nil {
			st.Tick(w, a, dm)
		}
		act.T += dm
		if act.T >= st.Dur {
			next()
		}
	case SSay:
		a.Say(st.Text, 3.2)
		next()
	case SFx:
		if st.Fx != nil && !st.Fx(w, a) {
			act.Failed = true
			return
		}
		next()
	case SFace:
		a.FaceToward(st.X, st.Y)
		next()
	case SWaitKeeper:
		b := st.B
		if !st.begun {
			st.begun = true
			w.addWaiting(b, a)
		}
		act.T += dm
		k := w.keeperAtCounter(b)
		if k != nil {
			w.removeWaiting(b, a)
			if st.Fx != nil && !st.Fx(w, a) {
				act.Failed = true
				return
			}
			next()
		} else if act.T > st.Dur {
			w.removeWaiting(b, a)
			a.Say(pickStr(w, "Nobody's minding the shop?", "I'll come back later.", "Hello? ...No one?"), 3)
			act.Failed = true
		}
	case SFollow:
		t := st.Who
		if t == nil || t.Removed || t.Map != a.Map && w.portalRoute(a.Map, t.Map) == nil {
			act.Failed = true
			return
		}
		if st.B != nil && w.BuildingAt(t.Map, t.X, t.Y) != st.B {
			// they've gone: no chasing them home
			if st.Lost != nil {
				st.Lost(w, a)
				a.HasGoal = false
				next()
				return
			}
			act.Failed = true
			return
		}
		act.T += dm
		if !a.HasGoal || act.T > 1.5 || st.Map != t.Map {
			act.T = 0
			st.Map = t.Map
			w.GoTo(a, t.Map, t.X, t.Y)
		}
		d := dist(a.X, a.Y, t.X, t.Y)
		if t.Map == a.Map && d < 26 {
			a.HasGoal = false
			a.FaceToward(t.X, t.Y)
			if st.Fx != nil && !st.Fx(w, a) {
				act.Failed = true
				return
			}
			next()
			return
		}
		w.Navigate(a, dt, speed)
		if st.Dur > 0 && w.Clock-act.Start > st.Dur {
			act.Failed = true
		}
	}
}

// spotWait: game minutes an NPC waits for a busy spot before giving up.
const spotWait = 4

func seatedAnim(a *Actor, an Anim) Anim {
	if a.Seat == nil {
		return an
	}
	switch an {
	case AnEat:
		return AnSitEat
	case AnDrink:
		return AnSitDrink
	case AnRead:
		return AnSitRead
	case AnTalk:
		return AnSitTalk
	case AnIdle:
		return AnSit
	}
	return an
}

func pickStr(w *World, opts ...string) string { return opts[w.Rng.Intn(len(opts))] }

// ambientSocial handles greetings and spontaneous conversations.
func (w *World) ambientSocial(a *Actor) {
	n := a.NPC
	if (w.Tick+a.ID)%20 == 0 {
		w.ambientGesture(a)
		w.villagersDance(a)
		w.ambientBody(a)
		w.ambientHum(a)
		w.ambientAvoid(a)
		w.airQuarrel(a)
	}
	if (w.Tick+a.ID)%20 > 3 || a.Sleeping || n.Conv != nil || a.Talking != nil {
		return
	}
	if n.Act != nil && (n.Act.Label == "at the Restday service" || n.Act.Label == "telling a tale by the fire") {
		return // hush: not while Aldo's preaching, or in the middle of a tale
	}
	for _, b := range w.Actors {
		if b == a || b.Map != a.Map || b.Removed || b.KO || b.Sleeping {
			continue
		}
		d := dist(a.X, a.Y, b.X, b.Y)
		if d > 3.2*TS {
			continue
		}
		if w.BuildingAt(a.Map, a.X, a.Y) != w.BuildingAt(b.Map, b.X, b.Y) {
			continue
		}
		// greeting
		last, ok := n.Greeted[b.ID]
		if (!ok || w.Clock-last > 240) && d < 2.6*TS {
			n.Greeted[b.ID] = w.Clock
			if b.NPC != nil {
				b.NPC.Greeted[a.ID] = w.Clock
			}
			if line := w.greetLine(a, b); line != "" && a.BubbleT <= 0 {
				if !w.quietGreeting(a, b) {
					a.Say(line, 2.6)
				}
				if a.Seat == nil && !a.Moving && a.AnimLock <= 0 {
					a.PlayAnim(AnWave, HNone, 0.6) // a nod or a wave, said or not
				}
				if b == w.Player {
					r := n.R(b.ID)
					r.Fam = math.Min(100, r.Fam+1)
				}
			}
			continue
		}
		// a proper chat
		if b.NPC != nil && w.canChat(a) && w.canChat(b) && d < 2.2*TS {
			want := (100-n.Needs[NSocial])/100*0.6 + n.Tr.Social*0.4 + n.R(b.ID).Aff/200
			want *= w.chatDamp(a, b)
			if w.Rng.Float() < want*0.5 {
				w.StartConv(a, b)
				return
			}
		}
	}
}

func (w *World) canChat(a *Actor) bool {
	n := a.NPC
	if n == nil || n.Conv != nil || a.Talking != nil || a.Sleeping || a.KO || w.Clock < n.ConvCool {
		return false
	}
	if n.Act == nil {
		return true
	}
	switch n.Act.Kind {
	case ActTavern, ActRelax, ActStroll, ActPlay, ActFestival, ActLeisure, ActWander, ActLunch, ActMorning, ActGoHome, ActShop:
		return true
	case ActEat:
		return a.Seat != nil
	case ActWork:
		// shopkeepers chat with customers; others only on quiet moments
		return n.Tr.Social > 0.6 && w.Rng.Chance(0.3)
	}
	return false
}
