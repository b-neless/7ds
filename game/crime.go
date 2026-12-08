package game

import (
	"fmt"
	"math"
)

// Crime and the Wardens. Only NPCs who actually see or hear a crime know
// about it; they shout, confront or go and report it, and news can also reach
// the Wardens through gossip. Notoriety rises only when a Warden learns of it.
//
// Notoriety levels:
//   0  no suspicion
//   1  Wardens investigate the scene
//   2  Wardens pursue you on sight
//   3  every Warden hunts you; shopkeepers refuse service
//   4  Knights from Kingsbridge are sent to the village
//   5  a full Kingsbridge response with bounty hunters

type CrimeKind int

const (
	CrimeTheft CrimeKind = iota
	CrimeTrespass
	CrimeAssault
	CrimeVandal
	CrimeResist
	CrimeKidnap
	CrimeMurder
	CrimeNuisance
)

var CrimeNames = []string{"theft", "trespassing", "assault", "vandalism", "resisting arrest", "kidnapping", "murder", "public nuisance"}
var crimeSeverity = []float64{0.8, 0.5, 1.6, 0.6, 1.5, 2.6, 4.5, 0.4}

type CrimeState struct {
	Level      float64
	LastSeen   float64
	Pursuing   bool
	Bounty     int
	Stolen     map[ItemID]int
	Arrest     *Actor
	Jailed     float64
	Offences   int
	knightsLvl int
	trespassT  float64
	lateT      float64 // lingering in a friend's home after they've said it's late
}

func (c *CrimeState) Stars() int { return int(math.Min(5, math.Floor(c.Level+0.0001))) }

// CrimeEvent registers a crime by the player at their position.
func (w *World) CrimeEvent(p *Actor, kind CrimeKind, obj *Object, victim *Actor) {
	if p == nil || p != w.Player || w.Admin.On(CheatNoCrime) {
		return
	}
	// what the Laws watch for (threads_laws.go)
	w.lawEvent("crime", p, victim)
	if kind == CrimeTheft {
		w.lawEvent("acquire", p, victim)
	}
	if victim != nil && kind != CrimeTrespass {
		w.lawEvent("betray", p, victim)
	}
	var owner *Actor
	if obj != nil && obj.Bld >= 0 && obj.Bld < len(w.Buildings) {
		owner = w.Buildings[obj.Bld].Owner
		if owner == nil && len(w.Buildings[obj.Bld].Residents) > 0 {
			owner = w.Buildings[obj.Bld].Residents[0]
		}
	}
	if obj != nil && obj.Owner != nil {
		owner = obj.Owner
	}
	if victim == nil {
		victim = owner
	}
	if obj != nil && obj.Kind == OCrop {
		victim = w.ByName["Gil Barrow"]
	}
	evk := map[CrimeKind]EvKind{CrimeTheft: EvTheft, CrimeAssault: EvAssault, CrimeVandal: EvVandal, CrimeTrespass: EvTheft, CrimeResist: EvAssault, CrimeKidnap: EvKidnap, CrimeMurder: EvMurder, CrimeNuisance: EvVandal}[kind]
	ev := w.NewEvent(evk, p, victim, w.placeName(p.X, p.Y), crimeSeverity[kind]*0.6, true)
	w.Crime.Offences++
	w.Say("Crime: %s by %s", CrimeNames[kind], p.Name)
	radius := 9.0 * TS
	if kind == CrimeAssault || kind == CrimeKidnap || kind == CrimeMurder {
		radius = 12 * TS
	}
	st := &Stimulus{Kind: StCrime, Map: p.Map, X: p.X, Y: p.Y, Radius: radius, NeedLOS: true, Actor: p, Victim: victim, Severity: crimeSeverity[kind], Event: ev, Crime: kind}
	if !p.hasFx("disguise") {
		w.Broadcast(st)
	} // under Minor Transformation's borrowed face, nobody who sees it knows it was you

	seen := false
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Knows[ev.ID] {
			seen = true
			break
		}
	}
	if !seen {
		// nobody saw: the victim will find out, and the Wardens will look into it
		w.unseenCrime(p, kind, victim)
	}
}

// witnessCrime is an NPC's reaction to seeing a crime.
func (w *World) witnessCrime(a *Actor, st *Stimulus) {
	n := a.NPC
	ev := st.Event
	if n.Knows[ev.ID] {
		return
	}
	if a.Sleeping {
		if st.Crime != CrimeAssault {
			return
		}
		w.StandUp(a)
	}
	n.Knows[ev.ID] = true
	who := st.Actor
	r := n.R(who.ID)
	sev := st.Severity
	isVictim := st.Victim == a
	mk := MemTheft
	switch st.Crime {
	case CrimeAssault, CrimeResist:
		mk = MemAssault
	case CrimeVandal:
		mk = MemInsult
	}
	note := "caught you stealing"
	if mk == MemAssault {
		note = "saw you attack someone"
	}
	if isVictim {
		note = "you stole from me"
		if mk == MemAssault {
			note = "you attacked me"
		}
		sev *= 1.6
	}
	n.Remember(w, mk, who.ID, math.Min(1, sev*0.6), note).Event = ev.ID
	r.Aff = math.Max(-100, r.Aff-sev*18)
	r.Trust = math.Max(0, r.Trust-sev*20)
	n.Emo.Anger = math.Min(1, n.Emo.Anger+sev*0.3*(0.5+n.Tr.Temper))
	n.Emo.Fear = math.Min(1, n.Emo.Fear+sev*0.2*(1-n.Tr.Brave))
	n.Emo.Suspicion = 1
	a.FaceToward(who.X, who.Y)
	if n.Role == RoleWarden {
		w.Crime.Report(w, ev, a)
		a.Say(pickStr(w, "Halt! In the name of the Wardens!", "Stop right there!", "You're under arrest!"), 2.5)
		w.SetActivity(a, w.planPursue(a))
		return
	}
	shout := map[CrimeKind][]string{
		CrimeTheft:    {"Thief! THIEF!", "Hey! Put that back!", "Stop, thief!"},
		CrimeAssault:  {"Help! Wardens!", "Murder! Help!", "Somebody stop them!"},
		CrimeVandal:   {"Oi! What are you doing?!", "Stop that!"},
		CrimeTrespass: {"Get out of my house!", "You've no business here!"},
	}[st.Crime]
	if shout == nil {
		shout = []string{"Hey!"}
	}
	a.Say(shout[w.Rng.Intn(len(shout))], 2.6)
	w.Broadcast(&Stimulus{Kind: StShout, Map: a.Map, X: a.X, Y: a.Y, Radius: 10 * TS, Actor: a, Severity: sev})
	if n.Role == RoleChild {
		w.SetActivity(a, w.planFlee(a, who.X, who.Y))
		return
	}
	if st.Crime == CrimeAssault && isVictim && (n.Tr.Brave < 0.7 || a.HP < a.MaxHP*0.5) {
		w.SetActivity(a, w.planFlee(a, who.X, who.Y))
		n.ReportEv = ev
		return
	}
	if n.Tr.Brave*0.6+n.Tr.Temper*0.4 > 0.65 && st.Crime != CrimeAssault {
		w.SetActivity(a, w.planConfront(a, who))
		n.ReportEv = ev
		return
	}
	if act := w.planReport(a, ev); act != nil {
		w.SetActivity(a, act)
	}
}

func (w *World) planConfront(a, who *Actor) *Activity {
	act := newAct(ActConfront, "confronting a thief", &Step{Kind: SFollow, Who: who, Dur: 8, Fx: func(w *World, a *Actor) bool {
		a.Say(pickStr(w, "Hand it back, or I'm fetching the Wardens.", "I saw that. Give it back. Now.", "Shame on you!"), 3.5)
		a.PlayAnim(AnTalk, HNone, 1.5)
		return true
	}}, use(AnIdle, HNone, 4, nil))
	act.Loop = func(w *World, a *Actor) []*Step {
		if ev := a.NPC.ReportEv; ev != nil {
			a.NPC.ReportEv = nil
			if r := w.planReport(a, ev); r != nil {
				return r.Steps
			}
		}
		return nil
	}
	act.Until = w.Clock + 60
	return act
}

func (w *World) nearestWarden(a *Actor) *Actor {
	var best *Actor
	bd := math.Inf(1)
	for _, b := range w.Actors {
		if b.NPC == nil || b.NPC.Role != RoleWarden || b.KO || b.Removed {
			continue
		}
		d := dist(a.X, a.Y, b.X, b.Y)
		if b.Map != a.Map {
			d += 3000
		}
		if b.Sleeping {
			d += 1500
		}
		if d < bd {
			bd, best = d, b
		}
	}
	return best
}

func (w *World) planReport(a *Actor, ev *Event) *Activity {
	wd := w.nearestWarden(a)
	if wd == nil {
		return nil
	}
	act := newAct(ActReport, "reporting a crime", &Step{Kind: SFollow, Who: wd, Run: true, Dur: 240, Fx: func(w *World, a *Actor) bool {
		a.Say(pickStr(w, "Warden! "+w.eventText(ev, a), "Quick! "+w.eventText(ev, a), "You have to do something! "+w.eventText(ev, a)), 3.5)
		if wd.Sleeping {
			w.StandUp(wd)
		}
		wd.NPC.Knows[ev.ID] = true
		w.Crime.Report(w, ev, wd)
		wd.Say(pickStr(w, "Leave it to me.", "Right. I'll handle it.", "Which way did they go?"), 3)
		if w.Crime.Level >= 2 && wd.NPC.Act != nil && wd.NPC.Act.Kind != ActPursue {
			w.SetActivity(wd, w.planPursue(wd))
		} else {
			w.SetActivity(wd, w.planInvestigate(wd, w.Player.Map, w.Player.X, w.Player.Y))
		}
		return true
	}}, use(AnTalk, HNone, 3, nil))
	act.Interruptible = false
	return act
}

// Report raises notoriety when a Warden learns of a crime.
func (c *CrimeState) Report(w *World, ev *Event, warden *Actor) {
	if ev.Counted || ev.Who != w.Player.ID {
		return
	}
	ev.Counted = true
	sev := ev.Sal / 0.6
	add := sev
	if c.Level < 1 {
		add = math.Max(add, 1)
	}
	c.Level = math.Min(5, c.Level+add)
	c.LastSeen = w.Clock
	c.Bounty += int(sev * 25)
	if c.Level >= 2 {
		c.Pursuing = true
	}
	w.Toast(fmt.Sprint("The Wardens want you for ", CrimeNames[evCrime(ev)], ". Notoriety ", c.Stars()), 0xff6060)
	w.Say("Notoriety now %.1f", c.Level)
}

func evCrime(ev *Event) CrimeKind {
	switch ev.Kind {
	case EvAssault:
		return CrimeAssault
	case EvVandal:
		return CrimeVandal
	}
	return CrimeTheft
}

func (w *World) planPursue(a *Actor) *Activity {
	p := w.Player
	act := newAct(ActPursue, "chasing a criminal", &Step{Kind: SFollow, Who: p, Run: true, Dur: 300, Fx: func(w *World, a *Actor) bool {
		if w.isMinor(p) && w.Crime.Level >= 1 {
			w.childBroughtHome(a, p) // a child isn't arrested: taken home to their parents
			return true
		}
		if w.Crime.Level >= 1 && w.Crime.Arrest == nil && w.Crime.Jailed <= 0 {
			w.Crime.Arrest = a
			a.Say(pickStr(w, "That's enough. Pay your fine or come with me.", "You're coming with me.", "In the name of the Wardens— you're under arrest."), 4)
		}
		return true
	}})
	act.Interruptible = false
	act.Until = w.Clock + 300
	act.Target = p
	return act
}

// wardenLook: a warden on investigation spots the player.
func (w *World) wardenLook(a *Actor) {
	p := w.Player
	if w.Crime.Level < 2 || p.Map != a.Map {
		return
	}
	if dist(a.X, a.Y, p.X, p.Y) < 9*TS && w.LineOfSight(a.Map, a.X, a.Y-14, p.X, p.Y-14) {
		w.Crime.LastSeen = w.Clock
		if a.NPC.Act == nil || a.NPC.Act.Kind != ActPursue {
			a.Say("There! Stop!", 2)
			w.SetActivity(a, w.planPursue(a))
		}
	}
}

func (w *World) updateCrime(dt float64) {
	c := w.Crime
	p := w.Player
	if c.Jailed > 0 {
		return
	}
	// wardens notice a wanted player on sight
	if c.Level >= 2 && w.Tick%15 == 0 {
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Role == RoleWarden && !a.Sleeping && !a.KO && a.Map == p.Map {
				if (c.Level >= 3 || a.NPC.Tier == 1) && a.NPC.Act != nil && a.NPC.Act.Kind != ActPursue {
					w.wardenLook(a)
				}
			}
		}
	}
	// notoriety slowly fades if you lie low
	if c.Level > 0 && w.Clock-c.LastSeen > 240 {
		c.Level = math.Max(0, c.Level-w.gameMinutes(dt)*0.003)
		if c.Level < 1 {
			c.Pursuing = false
		}
	}
	// reinforcements from Kingsbridge
	if c.Stars() >= 4 && c.knightsLvl < c.Stars() {
		c.knightsLvl = c.Stars()
		n := 2
		if c.Stars() >= 5 {
			n = 3
		}
		for i := 0; i < n; i++ {
			w.spawnKnight(c.Stars())
		}
		w.Toast("Knights from Kingsbridge have arrived to hunt you!", 0xff4040)
	}
	if c.Stars() < 4 {
		c.knightsLvl = 0
	}
	w.checkTrespass(dt)
}

// checkTrespass: lingering in someone's home while they're there.
func (w *World) checkTrespass(dt float64) {
	p := w.Player
	b := w.BuildingAt(p.Map, p.X, p.Y)
	c := w.Crime
	if b == nil || b.Kind == BTavern || b.Kind == BChapel || b.Kind == BWarden || (b.Public && b.IsOpen(w.Hour())) || b.Owner == p || w.homeOfSpouse(p) == b || bornInWorld(p) && w.homeOfChild(p) == b {
		c.trespassT, c.lateT = 0, 0
		return
	}
	w.lateGuest(b, dt)
	var owner *Actor
	for _, r := range b.Residents {
		if !r.Sleeping && !r.KO && w.BuildingAt(r.Map, r.X, r.Y) == b && r.NPC.R(p.ID).Aff < 40 {
			owner = r
		}
	}
	if owner == nil {
		c.trespassT = 0
		return
	}
	c.trespassT += dt
	if c.trespassT > 0.5 && c.trespassT-dt <= 0.5 {
		owner.Say(pickStr(w, "Excuse me? This is my home.", "What are you doing in here?", "You can't just walk in here!"), 3)
		owner.FaceToward(p.X, p.Y)
	}
	if c.trespassT > 9 {
		c.trespassT = -30
		w.CrimeEvent(p, CrimeTrespass, nil, owner)
	}
}

// ResolveArrest handles the player's choice when a warden catches them.
// choice: 0 pay fine, 1 go to jail, 2 resist.
func (w *World) ResolveArrest(choice int) {
	c := w.Crime
	wd := c.Arrest
	p := w.Player
	c.Arrest = nil
	fine := w.Fine()
	switch choice {
	case 0:
		if p.Coins >= fine {
			p.Coins -= fine
			w.confiscate()
			c.Level, c.Pursuing, c.Bounty = 0, false, 0
			if wd != nil {
				wd.Say("Fine paid. Don't let me catch you again.", 3)
				wd.NPC.Act = nil
				wd.NPC.Remember(w, MemArrested, p.ID, 0.5, "paid a fine")
			}
			w.Toast("You paid a fine of "+itoa(fine)+" coins.", 0xffd060)
			return
		}
		fallthrough
	case 1:
		w.Jail(wd)
	case 2:
		if wd != nil {
			w.CrimeEvent(p, CrimeResist, nil, wd)
			c.Level = math.Min(5, c.Level+1)
			for _, a := range w.Actors {
				if a.NPC != nil && a.NPC.Role == RoleWarden && a.Map == p.Map && !a.KO {
					w.SetActivity(a, w.planArrestFight(a))
				}
			}
		}
	}
}

func (w *World) Fine() int { return 20 + w.Crime.Bounty }

func (w *World) confiscate() {
	p := w.Player
	for id, n := range w.Crime.Stolen {
		take := min(n, p.Inv.Count(id))
		p.Inv.Take(id, take)
	}
	w.Crime.Stolen = map[ItemID]int{}
}

// Jail locks the player in the Warden Post cell for 8 hours.
func (w *World) Jail(wd *Actor) {
	p := w.Player
	c := w.Crime
	w.confiscate()
	post := w.BuildingByKind(BWarden)
	x, y := tileCenter(87, 41)
	w.Teleport(p, post.Map, x, y)
	c.Jailed = 8 * 60
	if k := w.guildPerk("thieves"); k > 0 {
		c.Jailed *= 1 - 0.2*k // the guild has friends at the post
	}
	c.Level, c.Pursuing, c.Bounty = 0, false, 0
	if w.Records == nil {
		w.Records = map[int][]*Conviction{}
	}
	w.Records[p.ID] = append(w.Records[p.ID], &Conviction{Day: w.dayIndex(), Crime: "a night in the cells"})
	w.compensationOrders()
	ev := w.NewEvent(EvArrest, p, nil, "Warden Post", 0.7, false)
	for _, a := range w.Actors {
		if a.NPC != nil && (a.NPC.Role == RoleWarden || dist(a.X, a.Y, p.X, p.Y) < 10*TS) {
			a.NPC.Knows[ev.ID] = true
			if a.NPC.Role == RoleWarden {
				a.NPC.Remember(w, MemArrested, p.ID, 0.6, "spent a night in the cells")
				if a.NPC.Act != nil && (a.NPC.Act.Kind == ActPursue || a.NPC.Act.Kind == ActRespond) {
					a.NPC.Act = nil
				}
			}
		}
	}
	if wd != nil {
		wd.Say("In you go. Think about what you've done.", 3)
	}
	w.Toast("You were thrown in the cells.", 0xff8080)
}

func (w *World) planArrestFight(a *Actor) *Activity {
	act := w.planRespond(a, w.Player)
	act.Kind = ActPursue
	act.Label = "subduing a criminal"
	return act
}

func (w *World) spawnKnight(level int) {
	l := Look{Race: Human, Build: 2, Height: 2, Skin: 0xe2ad80, Hair: HairShort, HairC: 0x2b2424, Eye: 0x7d8a96, Top: TopArmor, C1: 0xb83c3c, C2: 0xe0c060, Hat: HatHelm, HatC: 0xe0c060, Cape: true, CapeC: 0x7a2a2a, Pants: 0x5a5a62, Boots: 0x2a2a30}
	a := &Actor{ID: w.NewID(), Name: "Kingsbridge Knight", Kind: KKnight, Map: w.Over, Speed: 64, Inv: NewInv(), Size: 5}
	a.Sheet = NewSheet(l)
	a.MaxHP = 260 + float64(level-4)*120
	a.HP = a.MaxHP
	a.Valor = 1400 + float64(level-4)*900
	n := &NPC{Role: RoleWarden, Title: "Knight of Kingsbridge", Pron: "they", Tr: Traits{Brave: 1, Diligent: 1, Temper: 0.6}, Rel: map[int]*Rel{}, Knows: map[int]bool{}, Told: map[int]map[int]bool{}, Greeted: map[int]float64{}}
	n.Sched = []Block{{0, 24, ActWork}}
	a.NPC = n
	x, y := tileCenter(OverW-2, 45+w.Rng.Intn(2))
	a.X, a.Y = x, y
	w.Actors = append(w.Actors, a)
	w.SetActivity(a, w.planPursue(a))
}

func itoa(n int) string { return fmt.Sprint(n) }

// childBroughtHome: a Warden who catches a child doesn't arrest them or
// fine them: they march the child home, and the parents hear of it (and
// aren't pleased). The child's notoriety goes with it: it's the parents'
// business now.
func (w *World) childBroughtHome(wd, p *Actor) {
	wd.Say(pickStr(w, "Right, young one. Home with you, and your parents will hear of this.", "That's enough of that. Come on: home."), 4)
	w.Crime.Level, w.Crime.Pursuing, w.Crime.Bounty, w.Crime.Arrest = 0, false, 0, nil
	if home := w.homeOfChild(p); home != nil && p.CarriedBy == nil {
		hx, hy := home.DoorTile(0)
		x, y := tileCenter(hx, hy+1)
		w.Teleport(p, home.Map, x, y)
		w.Unstick(p)
	}
	for _, par := range w.playerParents() {
		if par.NPC == nil || par.NPC.Dead {
			continue
		}
		r := par.NPC.R(p.ID)
		r.Aff = math.Max(-100, r.Aff-4)
		par.NPC.Remember(w, MemBrokenPromise, p.ID, 0.3, fmt.Sprintf("had %s brought home by a Warden, on %s", firstName(p.Name), w.DateString()))
	}
	w.rememberChildhood(p, wd.ID, "was marched home by")
	w.Toast("A Warden marches you home to your parents. They are not pleased.", 0xffb080)
}
