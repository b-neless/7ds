package game

import (
	"fmt"
	"math"
	"sort"
)

// Care for those left alone (BIRTH §122, §236). Found measuring a hundred
// years: now and then both of a child's parents die and nobody grown is
// left in the house, and the child simply carried on there by themselves.
// Now, as in any village:
//
//   - a child with no parent and no grown person at home is taken in within
//     the day: by their kin first (a grandparent, an aunt or uncle, a grown
//     brother or sister), else by a household that knows them, the one with
//     the fewest children of its own. Whoever takes them in stands as their
//     guardian: the child lives there, is looked after there, and asks
//     their leave as a child asks a parent's;
//   - an old widowed parent living alone goes, sooner or later, to live with
//     a grown child who has a home: the family welcomes a relative;
//   - while years pass unseen, children still sit their lessons on working
//     mornings, as they would have.

// fosterDay: children left with nobody are taken in.
func (w *World) fosterDay(alive []*Actor) {
	for _, c := range alive {
		n := c.NPC
		if n == nil || !isChild(c) || w.AgeOf(c) >= adultAge(raceOf(c)) || w.livingParent(c) || w.grownAtHome(c) {
			continue
		}
		if g := w.actorByID(n.Guardian); g != nil && g.NPC != nil && !g.NPC.Dead {
			continue // already taken in (and only away a while)
		}
		g := w.fosterer(c, alive)
		if g == nil {
			g = w.chapelFor(c) // the chapel takes in foundlings it knows of (giving_up.go)
		}
		if g == nil {
			continue // nobody: tried again tomorrow
		}
		w.takeInChild(g, c)
	}
	// you, the same as any child (NO PREDETERMINED LIFE §1, §4, §8)
	if p := w.Player; p != nil && p.P != nil && bornInWorld(p) && w.isMinor(p) && !w.livingParent(p) && !w.grownAtHome(p) {
		if g := w.actorByID(p.P.Guardian); p.P.Guardian != 0 && g != nil && g.NPC != nil && !g.NPC.Dead {
			return
		}
		g := w.fosterer(p, alive)
		if g == nil {
			g = w.chapelFor(p)
		}
		if g != nil {
			w.takeInPlayer(g)
		}
	}
}

// takeInPlayer: someone takes you in. Your birth parents stay your
// parents; they become your guardian, and their house your home.
func (w *World) takeInPlayer(g *Actor) {
	p := w.Player
	if p.P.Origin == "" {
		p.P.Origin = "orphaned" // both your parents died (giving_up.go overrides)
	}
	old := w.homeOfChild(p)
	p.P.Guardian = g.ID
	to := g.NPC.Home
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind == OBed && o.Owner == p {
				o.Owner = nil
			}
		}
	}
	w.claimChildBed(p, to)
	for _, x := range []*Actor{g, w.actorByID(g.NPC.Spouse)} {
		if x == nil || x.NPC == nil {
			continue
		}
		r := x.NPC.R(p.ID)
		r.Family = true
		r.Aff, r.Fam = math.Max(r.Aff, 45), math.Max(r.Fam, 60)
	}
	g.NPC.Remember(w, MemChild, p.ID, 0.6, "took in "+firstName(p.Name))
	if w.careAge(p) {
		// a little one is fetched: they come, pick you up, and carry you
		// home (FIXES §10-16); nobody is moved by the telling
		w.SetActivity(g, w.planCarryHome(g, p, to))
		w.Toast(firstName(g.Name)+" is coming for you, to take you home with them.", 0xf0e0c0)
	} else if old != nil && p.Map == old.Map && (w.BuildingAt(p.Map, p.X, p.Y) == old || dist2b(p, old) < 8*TS) && len(to.Doors) > 0 {
		dx, dy := to.DoorTile(0)
		x, y := tileCenter(dx, dy+1)
		w.Teleport(p, to.Map, x, y)
	}
	if w.careAge(p) {
	} else {
		w.Message("A new home", fmt.Sprintf("%s has taken you in. You'll live at %s now.", g.Name, to.Name))
	}
	w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s, with no parent left to raise them, was taken in by %s.", p.Name, g.Name), p.ID, g.ID)
}

// planCarryHome: someone going to a little one, wherever they are, picking
// them up, and carrying them home to their own house.
func (w *World) planCarryHome(x, c *Actor, to *Building) *Activity {
	var steps []*Step
	if c.CarriedBy != x {
		steps = append(steps, &Step{Kind: SFollow, Who: c, Dur: 240, Fx: func(w *World, x *Actor) bool {
			return dist(x.X, x.Y, c.X, c.Y) < 1.2*TS && x.Map == c.Map
		}}, fxS(func(w *World, x *Actor) bool {
			if c.CarriedBy != nil && c.CarriedBy != x {
				w.handTo(c.CarriedBy, c, x)
			} else {
				w.takeChild(x, c)
			}
			return true
		}))
	}
	if to != nil {
		hx, hy := to.Center()
		steps = append(steps, goTo(to.Map, hx, hy))
	}
	act := newAct(ActRespond, "fetching "+littleName(c)+" home", steps...)
	act.Target = c
	act.Interruptible = false
	act.Until = w.Clock + 300
	return act
}

// livingParent: a parent still alive, here or away (a parent off on an
// expedition or living elsewhere is still a parent).
func (w *World) livingParent(c *Actor) bool {
	for _, id := range w.parentIDs(c) {
		if a := w.actorByID(id); id != 0 && a != nil && (a.NPC == nil || !a.NPC.Dead) {
			return true
		}
	}
	return false
}

// grownAtHome: someone grown lives where this child lives.
func (w *World) grownAtHome(c *Actor) bool {
	h := w.homeOfChild(c)
	if h == nil {
		return false
	}
	for _, r := range h.Residents {
		if r != c && r.NPC != nil && !r.NPC.Dead && !r.Removed && r.NPC.Away == "" && !isChild(r) {
			return true
		}
	}
	return false
}

// kinToRaise: grandparents, aunts and uncles, grown brothers and sisters.
func (w *World) kinToRaise(c *Actor) []*Actor {
	var out []*Actor
	seen := map[int]bool{c.ID: true}
	add := func(id int) {
		if id == 0 || seen[id] {
			return
		}
		seen[id] = true
		if a := w.actorByID(id); a != nil && a.NPC != nil && !a.NPC.Dead && !a.Removed && a.NPC.Away == "" && !a.NPC.Jailed && w.AgeOf(a) >= adultAge(raceOf(a)) {
			out = append(out, a)
		}
	}
	var parents [2]int
	copy(parents[:], w.parentIDs(c))
	var grand []int
	for _, pid := range parents {
		if pid == 0 {
			continue
		}
		if pa := w.actorByID(pid); pa != nil && pa.NPC != nil {
			grand = append(grand, pa.NPC.Parents[0], pa.NPC.Parents[1])
		} else if l := w.Lineage[pid]; l != nil {
			grand = append(grand, l.Parents[0], l.Parents[1])
		}
	}
	for _, id := range grand {
		add(id)
	}
	// aunts and uncles: the grandparents' other children
	for _, a := range w.Actors {
		if a.NPC == nil {
			continue
		}
		for _, g := range grand {
			if g != 0 && (a.NPC.Parents[0] == g || a.NPC.Parents[1] == g) && a.ID != parents[0] && a.ID != parents[1] {
				add(a.ID)
			}
		}
	}
	// grown brothers and sisters
	for _, a := range w.Actors {
		if a.NPC == nil || a == c {
			continue
		}
		for _, pid := range parents {
			if pid != 0 && (a.NPC.Parents[0] == pid || a.NPC.Parents[1] == pid) {
				add(a.ID)
			}
		}
	}
	return out
}

// fosterer: kin with a home first, else a household willing to: one that
// knows the child or is generous by nature, with room among its own
// children. Nobody is made up for it, and if nobody will, nobody does.
func (w *World) fosterer(c *Actor, alive []*Actor) *Actor {
	return w.carerFor(c, alive, false)
}

// carerFor: as fosterer; asked says a parent is asking them directly (a
// minder while they're away), so they needn't have heard anything.
func (w *World) carerFor(c *Actor, alive []*Actor, asked bool) *Actor {
	for _, k := range w.kinToRaise(c) {
		if k.NPC.Home != nil && k.NPC.Home.Kind != BTavern {
			return k
		}
	}
	var best *Actor
	bs := 10.0 // below this, nobody who'd say yes: the child waits, and is asked after again tomorrow
	for _, a := range alive {
		n := a.NPC
		if n == nil || a == c || n.Home == nil || n.Home.Kind == BTavern || n.Jailed || n.Away != "" || w.AgeOf(a) < adultAge(raceOf(a))+4 || w.AgeOf(a)/lifespan(raceOf(a)) > 0.85 {
			continue
		}
		if !asked && !w.knowsChildAlone(a, c) {
			continue // nobody can help a child they don't know about (§38)
		}
		kids := 0
		for _, r := range n.Home.Residents {
			if r.NPC != nil && w.AgeOf(r) < adultAge(raceOf(r)) {
				kids++
			}
		}
		if kids >= 5 {
			continue
		}
		s := n.Tr.Generous*20 - float64(kids)*8
		if r := n.Rel[c.ID]; r != nil {
			s += r.Aff*0.3 + r.Fam*0.2
		}
		if n.Spouse != 0 {
			s += 10 // two to raise them
		}
		if s > bs || s == bs && (best == nil || a.ID < best.ID) {
			best, bs = a, s
		}
	}
	return best
}

// takeInChild: the child goes to live with them.
func (w *World) takeInChild(g, c *Actor) {
	n := c.NPC
	n.Guardian = g.ID
	w.MoveHouse(c, g.NPC.Home)
	if w.careAge(c) && !w.can(c, CapWalk) {
		w.SetActivity(g, w.planCarryHome(g, c, g.NPC.Home)) // fetched and carried, not moved by the telling
	}
	for _, x := range []*Actor{g, w.actorByID(g.NPC.Spouse)} {
		if x == nil || x.NPC == nil {
			continue
		}
		r, cr := x.NPC.R(c.ID), n.R(x.ID)
		r.Family, cr.Family = true, true
		r.Aff, cr.Aff = math.Max(r.Aff, 45), math.Max(cr.Aff, 40)
		r.Fam, cr.Fam = math.Max(r.Fam, 60), math.Max(cr.Fam, 60)
	}
	n.Remember(w, MemHelped, g.ID, 0.8, "taken in by "+firstName(g.Name)+" when I'd nobody left")
	g.NPC.Remember(w, MemChild, c.ID, 0.6, "took in "+firstName(c.Name))
	w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s, with no parent left to raise them, was taken in by %s.", c.Name, g.Name), c.ID, g.ID)
}

// eldersMoveInDay: an old widowed parent living alone goes to live with a
// grown child who has a home (a few times a year it's thought of).
func (w *World) eldersMoveInDay(alive []*Actor) {
	for _, a := range alive {
		n := a.NPC
		if n == nil || n.Spouse != 0 || n.Home == nil || w.AgeOf(a)/lifespan(raceOf(a)) < 0.8 || n.Away != "" || n.Jailed {
			continue
		}
		alone := true
		for _, r := range n.Home.Residents {
			if r != a && r.NPC != nil && !r.NPC.Dead && !r.Removed {
				alone = false
			}
		}
		if !alone || hash01(fmt.Sprintf("elder:%d:%d", a.ID, w.dayIndex())) >= 0.02 {
			continue
		}
		var kids []*Actor
		for _, id := range n.Children {
			k := w.actorByID(id)
			if k != nil && k.NPC != nil && !k.NPC.Dead && !k.Removed && k.NPC.Away == "" && k.NPC.Home != nil && k.NPC.Home != n.Home && k.NPC.Home.Kind != BTavern && w.AgeOf(k) >= adultAge(raceOf(k)) {
				kids = append(kids, k)
			}
		}
		if len(kids) == 0 {
			continue
		}
		sort.Slice(kids, func(i, j int) bool {
			ri, rj := n.R(kids[i].ID).Aff, n.R(kids[j].ID).Aff
			return ri > rj || ri == rj && kids[i].ID < kids[j].ID
		})
		k := kids[0]
		old := n.Home
		w.MoveHouse(a, k.NPC.Home)
		n.Remember(w, MemHelped, k.ID, 0.6, "went to live with "+firstName(k.Name))
		k.NPC.Remember(w, MemHelped, a.ID, 0.4, firstName(a.Name)+" came to live with us")
		w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s, widowed and getting on, left %s to live with %s.", a.Name, old.Name, k.Name), a.ID, k.ID)
		if p := w.Player; p != nil && p.P != nil && w.livesWithPlayer(k) {
			w.Toast(firstName(a.Name)+" has come to live with you.", 0xffe0c0)
		}
	}
}

// livesWithPlayer: someone of the player's own household.
func (w *World) livesWithPlayer(a *Actor) bool {
	p := w.Player
	if p == nil || p.P == nil || a.NPC == nil || a.NPC.Home == nil {
		return false
	}
	h := w.petHome() // your own house, or your spouse's
	if bornInWorld(p) && w.isMinor(p) {
		h = w.homeOfParents(p) // a child's home is their family's
	}
	return h != nil && h == a.NPC.Home
}

// lessonsUnseen: a working morning's lessons for each child of school age
// while years pass unseen, where there's a teacher (schooling.go).
func (w *World) lessonsUnseen() {
	if w.IsRestDay() {
		return
	}
	_, school := w.teacher()
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || n.Role != RoleChild || n.Master != 0 || w.AgeOf(a) < 5 {
			continue
		}
		switch {
		case school != nil:
			n.Lessons += 50.0 / 60 * 0.05 // as planLesson's fifty minutes
		case w.grownAtHome(a):
			n.Lessons += 50.0 / 60 * homeLessonRate // as planHomeLesson's
		}
	}
}

// homeLessonRate: what an hour of being taught at home is worth, against
// the schoolroom's 0.05: half as much.
const homeLessonRate = 0.025

// planHomeLesson (BIRTH §123): with no scholar or priest to keep lessons,
// a child is taught at home by whoever grown is there: letters and sums at
// the table, slower than in a schoolroom.
func (w *World) planHomeLesson(a *Actor) *Activity {
	h := a.NPC.Home
	if h == nil || !w.grownAtHome(a) {
		return nil
	}
	x, y := h.Center()
	return newAct(ActLesson, "at lessons at home", goTo(h.Map, x+w.amb().FRange(-12, 12), y+w.amb().FRange(-8, 8)),
		useTick(AnSitRead, HNone, 50, func(w *World, a *Actor, dm float64) {
			if w.grownAtHome(a) {
				a.NPC.Lessons += dm / 60 * homeLessonRate
			}
			if a.BubbleT <= 0 && w.amb().Chance(dm*0.01) {
				a.Say(pickAmb(w, "A, B, C... what comes after?", "Is that a seven or a one?", "*copies the letters slowly*"), 2)
			}
		}, nil))
}

// leaveHome: off their house's roll of residents (a death; MoveHouse does
// it for a move). Their grave and the chronicle remember them; the house
// is free for the living.
func (w *World) leaveHome(a *Actor) {
	if a.NPC == nil || a.NPC.Home == nil {
		return
	}
	h := a.NPC.Home
	for i, r := range h.Residents {
		if r == a {
			h.Residents = append(h.Residents[:i], h.Residents[i+1:]...)
			break
		}
	}
}

// homesChangeDay (BIRTH §122, §152): the households of the valley change as
// families do. Also found measuring centuries: the dead stayed on their
// houses' rolls, so a house whose people had all died looked lived in and
// no settler could have it; and a family grew to a dozen in one cottage
// while the farmhouse they'd inherited stood empty. Now:
//
//   - the dead come off the roll (an older save is put right here too);
//   - a house's owner who died with no heir leaves it free;
//   - in a crowded house, a married couple who aren't its owners move out
//     with their young children: to a house one of them owns and nobody
//     lives in, else to an empty house with no owner, which becomes theirs,
//     else to one whose owner lives elsewhere and lets it them. Settlers
//     lodging at the inn take an empty house with no owner when one comes
//     free.
//     The old house and its people stay where they are.
func (w *World) homesChangeDay(alive []*Actor) {
	for _, b := range w.Buildings {
		keep := b.Residents[:0]
		for _, r := range b.Residents {
			if r != nil && (r.NPC == nil || !r.NPC.Dead) {
				keep = append(keep, r)
			}
		}
		b.Residents = keep
		if o := b.Owner; o != nil && o.NPC != nil && o.NPC.Dead && len(b.Residents) == 0 {
			b.Owner = nil
		}
	}
	if hash01(fmt.Sprintf("homes:%d", w.dayIndex())) >= 0.05 {
		return // (hashed, not drawn: the world's other chances run as before)
	}
	for _, b := range w.Buildings {
		inn := b.Kind == BTavern
		if !inn && (!isDwelling(b) || len(b.Residents) <= dwellingRoom(b)) {
			continue
		}
		// a couple of the house who aren't its owners (or, lodging at the
		// inn, a settler: a room at the inn is no home; visitors lodging there,
		// a guild's factor or a traveller passing through, stay visitors)
		for _, a := range b.Residents {
			n := a.NPC
			if n == nil || a == b.Owner || isChild(a) || w.keepsHouse(a, b) || inn && !n.Settler {
				continue // the inn's own people live over it; visitors lodge
			}
			if w.familyOfPlayerChild(a) {
				w.planFamilyMove(a, b) // your own family: played out for you (family_move.go)
				continue
			}
			if n.Spouse == 0 {
				if inn && n.Settler {
					if to := w.houseFor(a, a); to != nil && to.Owner == nil {
						w.MoveHouse(a, to)
						a.NPC.Act, a.Path = nil, nil
						to.Owner = a
						w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s left their room at %s for %s, a house of their own.", a.Name, b.Name, to.Name), a.ID)
						return
					}
				}
				continue
			}
			sp := w.actorByID(n.Spouse)
			if sp == nil || sp.NPC == nil || sp.NPC.Home != b || sp == b.Owner || w.keepsHouse(sp, b) {
				continue
			}
			to := w.houseFor(a, sp)
			if to == nil {
				continue
			}
			w.familyMoves(a, sp, b, to)
			return // one family a day
		}
	}
}

// keepsHouse: someone whose living is the house they live in: the
// innkeeper, the cook, anyone who works there.
func (w *World) keepsHouse(a *Actor, b *Building) bool {
	return a.NPC.Role == RoleInnkeeper || a.NPC.Work == b
}

func isDwelling(b *Building) bool {
	return b.Kind == BHouse || b.Kind == BCabin || b.Kind == BFarmhouse
}

// dwellingRoom: how many a house sleeps comfortably (two to a bed), at
// least four.
func dwellingRoom(b *Building) int {
	beds := 0
	if b.Map != nil {
		for _, o := range b.Map.Objects {
			if o.Kind == OBed && o.Bld == b.ID {
				beds += max(1, len(o.Spots))
			}
		}
	}
	return max(4, beds*2)
}

// houseFor: a house for a couple setting up on their own: one of theirs
// standing empty, else an empty house with no owner, else one whose owner
// lives elsewhere and will let it.
func (w *World) houseFor(a, b *Actor) *Building {
	var free, let *Building
	for _, h := range w.Buildings {
		if !isDwelling(h) || len(h.Residents) > 0 || h.Locked || w.houseSpoken(h) {
			continue
		}
		switch o := h.Owner; {
		case o == a || o == b:
			return h // their own, standing empty
		case o == nil:
			if free == nil {
				free = h
			}
		case o.NPC != nil && !o.NPC.Dead && o.NPC.Home != nil && o.NPC.Home != h && let == nil:
			let = h
		}
	}
	if free != nil {
		return free
	}
	return let
}

// familyMoves: a couple and their young children move house.
func (w *World) familyMoves(a, b *Actor, from, to *Building) {
	movers := []*Actor{a, b}
	for _, r := range from.Residents {
		if r.NPC == nil || !isChild(r) {
			continue
		}
		for _, pid := range r.NPC.Parents {
			if pid == a.ID || pid == b.ID {
				movers = append(movers, r)
				break
			}
		}
	}
	for _, m := range movers {
		w.MoveHouse(m, to)
		m.NPC.Act, m.Path = nil, nil
	}
	// what's theirs goes with them: the cradle they made, their own things
	if from.Map != nil {
		for _, o := range append([]*Object(nil), from.Map.Objects...) {
			if o.Bld != from.ID || !o.Placed || o.Owner == nil || o.Hidden {
				continue
			}
			for _, m := range movers {
				if o.Owner == m {
					w.carryOver(o, to)
					break
				}
			}
		}
	}
	switch o := to.Owner; {
	case o == nil:
		to.Owner = a
	case o != a && o != b:
		// let to them: a year's rent to the owner, as they can
		rent := min(a.Coins, 12)
		a.Coins -= rent
		o.Coins += rent
		if o.NPC != nil {
			o.NPC.R(a.ID).Aff += 2
		}
	}
	// goodbyes: those they leave behind remember it
	for _, r := range from.Residents {
		if r.NPC != nil {
			r.NPC.Remember(w, MemHelped, a.ID, 0.2, firstName(a.Name)+"'s family moved to "+to.Name)
		}
	}
	w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s and %s moved their family out of a crowded %s into %s.", a.Name, b.Name, from.Name, to.Name), a.ID, b.ID)
}

// familyOfPlayerChild: a parent of the player while the player is a child
// at home: your own family's move is played out for you (family_move.go).
func (w *World) familyOfPlayerChild(a *Actor) bool {
	p := w.Player
	if p == nil || p.P == nil || !bornInWorld(p) || !w.isMinor(p) {
		return false
	}
	return p.P.Parents[0] == a.ID || p.P.Parents[1] == a.ID
}

// carryOver: a piece of furniture taken to a new home and set down there.
func (w *World) carryOver(o *Object, to *Building) {
	tx, ty, ok := w.freeTileIn(to, nil)
	if !ok || to.Map != o.Map {
		return // no room: it stays where it was, theirs to fetch
	}
	o.TX, o.TY = tx, ty
	o.X = float64(tx*TS) + TS/2
	o.Y = float64((ty + 1) * TS)
	o.Bld = to.ID
	w.ShowObject(o)
}

// knowsChildAlone (NO PREDETERMINED LIFE §3, §38): whether someone would
// know a child has nobody: they've heard one of the child's parents died
// (word of a death reaches friends first, then spreads as gossip), or they
// live near enough to hear the child or notice the house gone quiet. Kin
// are told, and needn't pass this. A family dying out past the woods, with
// no friends and no kin, may leave a child nobody knows about.
func (w *World) knowsChildAlone(a, c *Actor) bool {
	parents := w.parentIDs(c)
	for _, ev := range w.Events {
		if ev.Kind == EvDeath && a.NPC.Knows[ev.ID] {
			for _, pid := range parents {
				if pid != 0 && ev.Victim == pid {
					return true
				}
			}
		}
	}
	home := w.homeOfChild(c)
	if home == nil || a.NPC.Home == nil || home.Map != a.NPC.Home.Map {
		return false
	}
	hx, hy := home.Center()
	ax, ay := a.NPC.Home.Center()
	return math.Hypot(hx-ax, hy-ay) < 15*TS
}
