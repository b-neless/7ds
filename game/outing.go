package game

import (
	"fmt"
	"math"
)

// Family outings (BIRTH §107, §108, §109). Now and then on a rest day a
// parent takes their child out: fishing at the river (if there's a rod
// in the house; the parent fishes the real water, and a child old enough
// for a rod gets one lent to try), round the market stalls, for a walk on
// the open meadow, to the grandparents' house, or to watch a tournament
// on its day. They really go. The parent sets off on foot, a little one
// in their arms, an older one walking alongside; if the child falls
// behind they stop, call, and go back for them, and if the child won't
// come at all the outing is called off for another day. There, they stay
// a while; then everyone walks home, and both remember the day. Nothing
// is summed up while everyone stays at home.

// Outing: one under way (or planned for today).
type Outing struct {
	Parent, Child int
	Kind          string
	Day           int
	Hour          float64
	X, Y          float64 // where, on the valley map
	Stage         int     // 0 planned, 1 going, 2 there, 3 coming home, 4 done, -1 off
	Until         float64 // absolute minute the time there ends
	Lent          bool    // a rod lent to the child
	Waited        float64 // minutes spent waiting on the child
	Got           int     // fish caught
	Who           int     // grandparent visited
}

var outingWords = map[string][2]string{
	"fishing":      {"We're going fishing! Come on, the river's waiting.", "went fishing with"},
	"market":       {"Let's go and see the market. Stay close.", "went round the market with"},
	"meadow":       {"It's a fine day for a walk. Come on!", "went for a walk on the meadow with"},
	"grandparents": {"We're going to see your grandparents. Best behaviour!", "visited the grandparents with"},
	"tourney":      {"There's a tournament today! Let's go and watch.", "watched the tournament with"},
	"archive":      {"We're going to see Mira at the Archive. She'll know what that was.", "was taken to Mira at the Archive by"},
}

// outingPlan, each morning: on a rest day, a parent may decide on one.
func (w *World) outingPlan() {
	p := w.Player
	if w.Outing != nil || p == nil || !bornInWorld(p) || p.Removed || w.Over == nil {
		return
	}
	if mo := w.actorByID(p.P.Parents[0]); mo != nil && regionOf(mo) != "" {
		return // the valley's days out (its river, its market, its Archive): a family out in the realm has its own place's days instead
	}
	if w.archiveVisit(p) {
		return // a parent who saw something odd wants it looked at, any day
	}
	if !w.IsRestDay() {
		return
	}
	age := w.ageYears(p) / growScale(p)
	if age < 0.3 || age > 12 || !w.Rng.Chance(0.4) {
		return
	}
	var par *Actor
	for _, id := range p.P.Parents {
		if a := w.actorByID(id); a != nil && a.NPC != nil && !a.NPC.Dead && !a.Removed && a.NPC.Away == "" && a.NPC.Home != nil {
			par = a
			break
		}
	}
	if par == nil {
		return
	}
	var kinds []string
	home := par.NPC.Home
	hx, hy := home.DoorTile(0)
	at := &Actor{Map: w.Over}
	at.X, at.Y = tileCenter(hx, hy+1)
	if w.familyRod(par) != INone && age >= 2 {
		kinds = append(kinds, "fishing")
	}
	if len(w.ObjectsOf(w.Over, OStall)) > 0 {
		kinds = append(kinds, "market")
	}
	kinds = append(kinds, "meadow")
	if g := w.grandparentHome(p); g != nil {
		kinds = append(kinds, "grandparents")
	}
	if w.tourneyToday() != nil && age >= 3 {
		kinds = append(kinds, "tourney", "tourney") // a day out not to miss
	}
	o := &Outing{Parent: par.ID, Child: p.ID, Kind: kinds[w.Rng.Intn(len(kinds))], Day: w.dayIndex(), Hour: 9.5 + w.Rng.Float()*1.5}
	ok := true
	switch o.Kind {
	case "fishing":
		o.X, o.Y, _, ok = w.bankSpot(at)
	case "market":
		st := w.ObjectsOf(w.Over, OStall)
		s := st[w.Rng.Intn(len(st))]
		o.X, o.Y = s.X, s.Y+TS
	case "meadow":
		o.X, o.Y, ok = w.openGround(at, 24)
	case "grandparents":
		g := w.grandparentHome(p)
		gx, gy := g.NPC.Home.DoorTile(0)
		o.X, o.Y = tileCenter(gx, gy+1)
		o.Who = g.ID
	case "tourney":
		if sp := w.spectatorSpots(w.tourneyToday()); len(sp) > 0 {
			o.X, o.Y = tileCenter(sp[len(sp)/2].X, sp[len(sp)/2].Y)
		}
	}
	if ok && o.X > 0 {
		w.Outing = o
	}
}

// familyRod: a rod in the parent's hands or their home.
func (w *World) familyRod(par *Actor) ItemID {
	for _, r := range []ItemID{IRodHazel, IRodAsh} {
		if par.Inv.Count(r) > 0 {
			return r
		}
		if c := w.homeChest(par.NPC.Home); c != nil && c.Items[r] > 0 {
			return r
		}
	}
	return INone
}

// homeChest: a home's chest, if it has one.
func (w *World) homeChest(b *Building) *Object {
	if b == nil {
		return nil
	}
	for _, o := range b.Map.Objects {
		if o.Kind == OChest && w.BuildingAt(b.Map, o.X, o.Y) == b {
			return o
		}
	}
	return nil
}

// grandparentHome: a living grandparent of the child with a home in the
// valley (not the child's own).
func (w *World) grandparentHome(p *Actor) *Actor {
	for _, id := range p.P.Parents {
		par := w.actorByID(id)
		if par == nil || par.NPC == nil {
			continue
		}
		for _, gid := range par.NPC.Parents {
			g := w.actorByID(gid)
			if g != nil && g.NPC != nil && !g.NPC.Dead && !g.Removed && g.NPC.Home != nil && g.NPC.Home != par.NPC.Home && g.NPC.Home.Map == w.Over {
				return g
			}
		}
	}
	return nil
}

// outingTick, each minute: the outing goes on.
func (w *World) outingTick() {
	o := w.Outing
	if o == nil {
		return
	}
	par, child := w.actorByID(o.Parent), w.actorByID(o.Child)
	if par == nil || child == nil || par.NPC == nil || par.NPC.Dead || par.Removed || child.Removed || child != w.Player || o.Day != w.dayIndex() && o.Stage == 0 {
		w.endOuting(par, false)
		return
	}
	busy := par.NPC.Act != nil && par.NPC.Act.Label != "" && len(par.NPC.Act.Label) > 7 && par.NPC.Act.Label[:7] == "outing:"
	carried := child.CarriedBy == par
	d := dist(par.X, par.Y, child.X, child.Y)
	switch o.Stage {
	case 0:
		if w.Hour() < o.Hour || par.Sleeping || par.Map != w.Over && par.Map != child.Map {
			return
		}
		o.Stage = 1
		par.Say(outingWords[o.Kind][0], 4)
		if child == w.Player {
			w.Toast(fmt.Sprintf("%s is taking you out: %s.", w.babyNameFor(child, par), o.Kind), 0xf0e0c0)
		}
		w.outingWalk(par, child, o.X, o.Y)
	case 1, 3:
		walkable := w.can(child, CapWalk)
		if !carried && (!walkable || child.CarriedBy != nil && child.CarriedBy != par) {
			// a little one is carried there
			if !busy || d > 2*TS {
				w.outingFetch(par, child, true)
			}
			return
		}
		if !carried && d > 8*TS {
			// fallen behind: stop, call, go back for them
			o.Waited++
			if o.Waited > 45 {
				w.endOuting(par, false)
				return
			}
			if !busy || par.NPC.Act.Label != "outing: fetching" {
				par.Say(pickStr(w, "Come on! Keep up!", fmt.Sprintf("%s! This way!", firstName(child.Name)), "Don't dawdle!"), 3)
				w.outingFetch(par, child, false)
			}
			return
		}
		tx, ty := o.X, o.Y
		if o.Stage == 3 {
			hx, hy := par.NPC.Home.DoorTile(0)
			tx, ty = tileCenter(hx, hy+1)
		}
		if dist(par.X, par.Y, tx, ty) < 1.5*TS && par.Map == w.Over {
			if o.Stage == 1 {
				o.Stage = 2
				o.Until = w.absMinute() + 50 + w.Rng.Float()*40
				w.outingThere(par, child)
			} else {
				w.endOuting(par, true)
			}
			return
		}
		if !busy || par.NPC.Act.Label == "outing: fetching" && d < 3*TS {
			w.outingWalk(par, child, tx, ty)
		}
	case 2:
		if w.absMinute() >= o.Until {
			o.Stage = 3
			par.Say(pickStr(w, "Home time.", "Right, home we go.", "That's enough for today. Home!"), 3)
			if o.Lent {
				w.takeBackRod(par, child)
			}
			hx, hy := par.NPC.Home.DoorTile(0)
			x, y := tileCenter(hx, hy+1)
			w.outingWalk(par, child, x, y)
			return
		}
		if !busy {
			w.outingThere(par, child)
		}
	}
}

func (w *World) outingWalk(par, child *Actor, x, y float64) {
	act := newAct(ActSocial, "outing: walking", goTo(w.Over, x, y))
	act.Interruptible = false
	w.SetActivity(par, act)
}

// outingFetch: back for the child (and pick them up, if they're small).
func (w *World) outingFetch(par, child *Actor, pickUp bool) {
	act := newAct(ActSocial, "outing: fetching", &Step{Kind: SFollow, Who: child, Fx: func(w *World, a *Actor) bool {
		if pickUp {
			w.takeChild(a, child)
		}
		return true
	}})
	act.Interruptible = false
	w.SetActivity(par, act)
}

// outingThere: the time spent where they went.
func (w *World) outingThere(par, child *Actor) {
	o := w.Outing
	var act *Activity
	switch o.Kind {
	case "fishing":
		rod := w.familyRod(par)
		if rod != INone && par.Inv.Count(rod) == 0 {
			if c := w.homeChest(par.NPC.Home); c != nil && c.Items[rod] > 0 {
				c.Items[rod]--
				par.Inv.Add(rod, 1) // taken from home for the day
			}
		}
		if !o.Lent && w.can(child, CapTools) && child.Inv.Count(IRodHazel)+child.Inv.Count(IRodAsh) == 0 {
			child.Inv.Add(IRodHazel, 1)
			o.Lent = true
			par.Say("Here, you try. Cast it out, gently, and wait.", 4)
			w.Toast(fmt.Sprintf("%s lends you a little rod. (Use it facing the water.)", w.babyNameFor(child, par)), 0xf0e0c0)
		}
		tx, ty := w.fishTileNear(o.X, o.Y)
		act = newAct(ActSocial, "outing: fishing", useTick(AnFish, HRod, 30, nil, func(w *World, a *Actor) bool {
			if id, _ := w.npcCast(a, w.Over, tx, ty, 0.8); id != INone {
				a.Inv.Add(id, 1)
				o.Got++
				a.Say(pickStr(w, "Look at that one!", "Got one! See?", "There. That's how."), 3)
			}
			return true
		}))
	case "archive":
		mira := w.actorByID(o.Who)
		if mira != nil && mira.NPC != nil && dist(mira.X, mira.Y, child.X, child.Y) < 12*TS && !mira.Sleeping {
			msg := w.assessMagic(mira, child)
			mira.Say(msg, 6)
			if child == w.Player {
				w.Toast("Mira: "+msg, 0xd0d8ff)
			}
			child.P.SignSeenBy = 0
			if child.P.MagicKnown {
				w.magicAmbition(par, child)
			}
		} else {
			par.Say("She's not here. Another day.", 3)
		}
		act = newAct(ActSocial, "outing: at the Archive", use(AnIdle, HNone, 15, nil))
	case "grandparents":
		g := w.actorByID(o.Who)
		if g != nil && g.NPC != nil && !g.NPC.Dead && dist(g.X, g.Y, child.X, child.Y) < 10*TS {
			g.Say(pickStr(w, fmt.Sprintf("Look how big %s's getting!", firstName(child.Name)), "Come here and give your old gran a hug.", "There's my favourite."), 4)
			d := w.devOf(child)
			if d.Familiar == nil {
				d.Familiar = map[int]float64{}
			}
			d.Familiar[g.ID] = math.Min(1, d.Familiar[g.ID]+0.08)
		}
		act = newAct(ActSocial, "outing: visiting", use(AnIdle, HNone, 30, nil))
	case "market":
		act = newAct(ActSocial, "outing: at the market", use(AnIdle, HNone, 20, func(w *World, a *Actor) bool {
			// something small from a stall, paid for
			if b := w.BuildingByKind(BStore); b != nil && a.Coins > 20 && b.Stock[IApple] > 0 && w.Rng.Chance(0.5) {
				b.Stock[IApple]--
				a.Coins -= Items[IApple].Price
				child.Inv.Add(IApple, 1)
				a.Say("Here, an apple for you.", 3)
			}
			return true
		}))
	default:
		act = newAct(ActSocial, "outing: "+o.Kind, use(AnIdle, HNone, 20, nil))
	}
	act.Interruptible = false
	w.SetActivity(par, act)
}

// fishTileNear: the water beside a bank spot.
func (w *World) fishTileNear(x, y float64) (int, int) {
	tx, ty := int(x)/TS, int(y)/TS
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {2, 0}, {-2, 0}} {
		if w.Over.At(tx+d[0], ty+d[1]).IsWater() {
			return tx + d[0], ty + d[1]
		}
	}
	return tx, ty
}

// takeBackRod: the lent rod back to the parent.
func (w *World) takeBackRod(par, child *Actor) {
	o := w.Outing
	o.Lent = false
	if child.Inv.Count(IRodHazel) > 0 {
		child.Inv.Take(IRodHazel, 1)
		par.Inv.Add(IRodHazel, 1)
		if child == w.Player {
			w.Toast("You hand the little rod back.", 0xd0d0c0)
		}
		return
	}
	par.Say("Where's the rod got to? ...Never mind.", 3)
}

// endOuting: home again (done), or called off.
func (w *World) endOuting(par *Actor, done bool) {
	o := w.Outing
	w.Outing = nil
	if o == nil {
		return
	}
	child := w.actorByID(o.Child)
	if par != nil && par.NPC != nil && par.NPC.Act != nil && len(par.NPC.Act.Label) > 7 && par.NPC.Act.Label[:7] == "outing:" {
		par.NPC.Act = nil
	}
	if o.Lent && par != nil && child != nil {
		w.takeBackRod(par, child)
	}
	if par == nil || child == nil || par.NPC == nil {
		return
	}
	if !done {
		if o.Stage > 0 {
			par.Say(pickStr(w, "Another day, then.", "We'll go some other time."), 3)
		}
		return
	}
	what := outingWords[o.Kind][1] + " " + w.babyNameFor(child, par)
	if o.Kind == "fishing" && o.Got > 0 {
		what += fmt.Sprintf(" (%d caught)", o.Got)
	}
	w.rememberChildhood(child, par.ID, what)
	par.NPC.Remember(w, MemChild, child.ID, 0.4, fmt.Sprintf("took %s out (%s), on %s", firstName(child.Name), o.Kind, w.DateString()))
	r := par.NPC.R(child.ID)
	r.Aff = math.Min(100, r.Aff+4)
	switch o.Kind {
	case "fishing":
		w.hobby("fishing", 1)
	case "meadow":
		w.hobby("garden", 0.4)
	case "tourney":
		w.hobby("fighting", 0.6)
	}
	par.Say(pickStr(w, "That was a good day.", "Did you enjoy that?", "We'll do that again."), 3)
}

// archiveVisit: a parent who saw a sign of magic takes the child to Mira
// at the Archive, an afternoon when she's at her work (BIRTH §137-141).
func (w *World) archiveVisit(p *Actor) bool {
	mira := w.ByName["Mira Venn"]
	if mira == nil || mira.NPC == nil || mira.NPC.Work == nil || p.P.SignSeenBy == 0 || p.P.MagicKnown || w.IsRestDay() ||
		p.P.Codex[fmt.Sprintf("assess:%d", w.dayIndex()/DaysPerSeason)] {
		return false
	}
	s := w.actorByID(p.P.SignSeenBy)
	if s == nil || s.NPC == nil || s.NPC.Dead || s.NPC.Home == nil || regionOf(s) != "" {
		return false // (Mira's the valley's: a parent out in the realm can't walk the child to her)
	}
	o := &Outing{Parent: s.ID, Child: p.ID, Kind: "archive", Day: w.dayIndex(), Hour: 14.5, Who: mira.ID}
	dx, dy := mira.NPC.Work.DoorTile(0)
	o.X, o.Y = tileCenter(dx, dy+1)
	w.Outing = o
	return true
}
