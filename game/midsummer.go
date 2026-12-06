package game

import (
	"math"
)

// Midsummer Eve. When the Midsummer Games are done the village doesn't go
// home: at dusk a bonfire is lit in the square and they dance round it
// till late, sparks going up into the short night. The young and the bold
// take a run and leap the fire for luck, to cheers, and so can you (use
// the fire). Half past eleven it's left to burn down and everyone goes
// home. Rain puts it off, as it does the Games.

const (
	midsummerFire = 20.0 // the fire's lit
	midsummerEnd  = 23.5 // and they go home
	hopTime       = 0.55 // seconds in the air over the fire
)

// midsummerEvening: the fire's lit and the dancing's on.
func (w *World) midsummerEvening() bool {
	return w.FestivalToday() == 1 && w.Festival && w.Hour() >= midsummerFire
}

// festFire: the square's bonfire, whichever festival it's for.
func (w *World) festFire() *Object {
	for _, o := range w.festObjs {
		if o.Kind == OCampfire {
			return o
		}
	}
	return nil
}

// placeBonfire builds a festival bonfire near the middle of the square.
func (w *World) placeBonfire(name string) *Object {
	m := w.Over
	free := func(x, y int) bool { return m.Walkable(x, y) && w.objAtTile(m, x, y) == nil }
	fx, fy, ok := 60, 45, false
	for r := 0; r < 4 && !ok; r++ {
		for dy := -r; dy <= r && !ok; dy++ {
			for dx := -r; dx <= r && !ok; dx++ {
				// room all round it to dance and to leap
				if free(60+dx, 45+dy) && free(61+dx, 45+dy) && free(59+dx, 45+dy) && free(60+dx, 44+dy) && free(60+dx, 46+dy) {
					fx, fy, ok = 60+dx, 45+dy, true
				}
			}
		}
	}
	if !ok {
		return nil
	}
	fire := w.put(m, OCampfire, fx, fy, 1, 1, &Art{Frames: []*Img{PaintBonfire(0), PaintBonfire(1), PaintBonfire(2), PaintBonfire(3)}, OX: 22, OY: 50})
	fire.AnimRate = 8
	fire.Light, fire.LightC, fire.Lit = 160, 0xffa040, true
	fire.Name = name
	return fire
}

// midsummerTick runs each game minute on Midsummer: the fire's lit at
// dusk, sparks fly, and now and then someone leaps it.
func (w *World) midsummerTick() {
	if !w.midsummerEvening() {
		return
	}
	fire := w.festFire()
	if fire == nil {
		if fire = w.placeBonfire("Midsummer fire"); fire == nil {
			return
		}
		w.festObjs = append(w.festObjs, fire)
		w.Sound("fire", nil)
		if p := w.Player; p != nil && p.Map == w.Over && dist(p.X, p.Y, fire.X, fire.Y) < 20*TS {
			w.Toast("The Midsummer fire is lit in the square!", 0xffb050)
		}
	}
	r := w.amb()
	w.EmitAmb(fire.Map, PSpark, fire.X+r.FRange(-8, 8), fire.Y-20, 30, 3, 0xffc060)
	if !w.Rng.Chance(0.2) {
		return
	}
	// a leaper: someone young enough and bold enough, dancing nearby
	var near []*Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Removed || a.Sleeping || a.KO || a.hopDur > 0 || a.Map != fire.Map || isChild(a) || n.Role == RoleElder {
			continue
		}
		if n.Act != nil && n.Act.Kind == ActFestival && dist(a.X, a.Y, fire.X, fire.Y) < 5*TS && w.Rng.Chance(0.3+0.6*n.Tr.Brave) {
			near = append(near, a)
		}
	}
	if len(near) == 0 {
		return
	}
	a := near[w.Rng.Intn(len(near))]
	if w.leapFire(a, fire) {
		a.Say(pickAmb(w, "Hup!", "For luck!", "Watch this!", "Midsummer!"), 1.8)
	}
}

// leapFire: a run, a jump, the flames under your feet and down the far
// side. Whoever's watching cheers.
func (w *World) leapFire(a *Actor, fire *Object) bool {
	dx, dy := fire.X-a.X, (fire.Y-8)-a.Y
	d := math.Hypot(dx, dy)
	if d < 4 {
		dx, dy, d = 1, 0, 1
	}
	land := 1.4 * TS
	tx, ty := fire.X+dx/d*land, fire.Y-8+dy/d*land
	if !w.Over.Walkable(int(tx)/TS, int(ty)/TS) {
		return false
	}
	if d > 1.6*TS {
		// take your run-up from just this side of it
		a.X, a.Y = fire.X-dx/d*land, fire.Y-8-dy/d*land
	}
	w.startHop(a, tx, ty, hopTime)
	w.EmitAmb(fire.Map, PSpark, fire.X, fire.Y-12, 20, 10, 0xffd070)
	w.Sound("fire", a)
	for _, b := range w.Actors {
		if b != a && b.NPC != nil && !b.Sleeping && b.Map == fire.Map && dist(b.X, b.Y, fire.X, fire.Y) < 8*TS && b.BubbleT <= 0 && w.amb().Chance(0.3) {
			b.Say(pickAmb(w, "Hurrah!", "Clean over!", "Ha! Good luck to you!", "Mind your breeches!"), 1.8)
		}
	}
	return true
}

// LeapFire: the player's own leap.
func (w *World) LeapFire(a *Actor, fire *Object) string {
	if !w.midsummerEvening() || a.P == nil {
		return ""
	}
	if a.Riding != nil || a.CarryingActor != nil || a.Hauling != nil {
		return "Not like that. Get down and put that down first."
	}
	if !w.leapFire(a, fire) {
		return "There's no room to land on the far side."
	}
	pd := a.P
	if pd.LeapDay == w.today1() {
		return "Over again! The square cheers anyway."
	}
	pd.LeapDay = w.today1()
	w.AddFame(1)
	for _, b := range w.Actors {
		if b.NPC != nil && b.Map == fire.Map && dist(b.X, b.Y, fire.X, fire.Y) < 8*TS {
			r := b.NPC.R(a.ID)
			r.Aff = math.Min(100, r.Aff+1)
			r.Fam = math.Min(100, r.Fam+1)
		}
	}
	if !pd.LeptFire {
		pd.LeptFire = true
		w.ChronicleKind(HPlayer, 1, a.Name+" leapt the Midsummer fire for the first time, to cheers from the square.", a.ID)
	}
	if drunkLevel(pd.Drink) >= 2 {
		return "You take a wild run at it and clear it, just, landing in a heap on the far side. Your eyebrows are a little shorter. The square roars."
	}
	return "You take a run at it and leap. Heat on your shins, sparks round your ears, and down the far side to a cheer. Luck for the year, they say."
}

// startHop: an actor in the air, from where they are to (tx, ty).
func (w *World) startHop(a *Actor, tx, ty, dur float64) {
	a.hopFX, a.hopFY, a.hopTX, a.hopTY = a.X, a.Y, tx, ty
	a.hopT, a.hopDur = 0, dur
	a.SetAnim(AnRun, HNone)
}

// updateHops carries leapers through the air (dt in real seconds).
func (w *World) updateHops(dt float64) {
	for _, a := range w.Actors {
		if a.hopDur <= 0 {
			continue
		}
		a.hopT += dt
		t := math.Min(1, a.hopT/a.hopDur)
		a.X = a.hopFX + (a.hopTX-a.hopFX)*t
		a.Y = a.hopFY + (a.hopTY-a.hopFY)*t
		if t >= 1 {
			a.hopDur, a.hopT = 0, 0
			a.HasGoal = false
			w.landJump(a)
		}
	}
}

// hopLift: how high in the air someone is, in world units.
func (a *Actor) hopLift() float64 {
	if a.hopDur <= 0 {
		return 0
	}
	return math.Sin(math.Min(1, a.hopT/a.hopDur)*math.Pi) * 22
}

// planFireDance: round the fire, facing it, dancing or watching.
func (w *World) planFireDance(a *Actor, fire *Object) *Activity {
	ang := w.Rng.Float() * 2 * math.Pi
	rad := w.Rng.FRange(2.4, 3.4) * TS
	x, y := fire.X+math.Cos(ang)*rad, fire.Y-8+math.Sin(ang)*rad*0.8
	if !w.Over.Walkable(int(x)/TS, int(y)/TS) {
		return nil
	}
	an := w.danceAnimFor(a, "festival")
	if a.NPC.Role == RoleElder || w.Rng.Chance(0.3) {
		an = AnIdle // watching the fire
	}
	act := newAct(ActFestival, "dancing round the Midsummer fire", goTo(w.Over, x, y), &Step{Kind: SFace, X: fire.X, Y: fire.Y},
		useTick(an, HNone, 20+w.Rng.Float()*20, func(w *World, a *Actor, dm float64) {
			a.NPC.Needs[NFun] = math.Min(100, a.NPC.Needs[NFun]+dm*0.6)
			if a.BubbleT <= 0 && w.amb().Chance(dm*0.03) {
				a.Say(pickAmb(w, "Midsummer!", "Higher! Higher!", "Shortest night of the year.", "Look at the sparks go up."), 2)
			}
		}, nil))
	if an == AnIdle {
		act.Label = "watching the Midsummer fire"
	}
	act.Until = w.Clock + 40
	return act
}
