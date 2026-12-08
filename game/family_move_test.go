package game

import "testing"

// Your family moves house (BIRTH §152): told two days ahead; the old
// house's people due to say goodbye; on the day, the family and your bed
// go to the new house and you're walked there; the new neighbours come to
// say hello; the old house and its people stay.
func TestYourFamilyMoves(t *testing.T) {
	g := bornInValley(t, 3) // born to the Ironvales, in a house
	w := g.W
	p := w.Player
	a, b := w.actorByID(p.P.Parents[0]), w.actorByID(p.P.Parents[1])
	if a == nil || b == nil || a.NPC.Spouse != b.ID {
		t.Skip("not born to a married couple in this world")
	}
	from := a.NPC.Home
	if from == nil || !isDwelling(from) {
		// living over the Warden Post or the Archive: put them in a house
		for _, h := range w.Buildings {
			if isDwelling(h) && !h.Locked {
				from = h
				break
			}
		}
		w.MoveHouse(a, from)
	}
	if b.NPC.Home != from {
		w.MoveHouse(b, from)
	}
	if from.Owner == a || from.Owner == b {
		from.Owner = nil // living in someone else's house: grandparents', say
	}
	// another house's people crowd in with you, which frees their house
	var other *Building
	for _, h := range w.Buildings {
		if isDwelling(h) && h != from && !h.Locked && len(h.Residents) > 0 {
			other = h
			break
		}
	}
	if other == nil {
		t.Fatal("no other house")
	}
	for _, r := range append([]*Actor(nil), other.Residents...) {
		w.MoveHouse(r, from)
	}
	for _, x := range w.Actors {
		if len(from.Residents) > dwellingRoom(from) {
			break
		}
		if x.NPC != nil && !x.NPC.Dead && !x.Removed && x.NPC.Home != from && !isChild(x) && x.NPC.Role != RoleInnkeeper {
			w.MoveHouse(x, from)
		}
	}
	housemates := append([]*Actor(nil), from.Residents...)
	alive := func() []*Actor {
		var out []*Actor
		for _, x := range w.Actors {
			if x.NPC != nil && !x.NPC.Dead && !x.Removed {
				out = append(out, x)
			}
		}
		return out
	}
	for i := 0; i < 600 && p.P.FamilyMove == nil; i++ {
		w.DayOffset++
		w.homesChangeDay(alive())
		if a.NPC.Home != from {
			t.Fatal("your parents moved without a word to you")
		}
		if p.P.FamilyMove == nil && len(other.Residents) > 0 {
			break // another family took the empty house first: settle it directly
		}
	}
	if p.P.FamilyMove == nil {
		w.planFamilyMove(a, from)
	}
	fm := p.P.FamilyMove
	if fm == nil {
		t.Fatal("the family never settled on a move")
	}
	if a.NPC.Home != from {
		t.Fatal("moved before the day, without telling you")
	}
	to := w.Buildings[fm.To]
	farewells := 0
	for _, x := range housemates {
		if p.P.Greeters[x.ID] == "farewell" {
			farewells++
		}
	}
	if farewells == 0 {
		t.Fatal("nobody from the old house to say goodbye")
	}
	// the cradle they made for you, in the old house
	cr := w.objIn(from, OCradle)
	if cr == nil {
		tx, ty, ok := w.freeTileIn(from, nil)
		if !ok {
			t.Fatal("no room for a cradle")
		}
		cr = w.cradleObject(from.Map, tx, ty)
		cr.Placed, cr.Kit, cr.Owner = true, ICradleKit, a
	}
	// on the day
	x, y := from.Center()
	w.Teleport(p, from.Map, x, y)
	w.DayOffset += 2
	w.familyMoveDay()
	if a.NPC.Home != to || b.NPC.Home != to || w.homeOfParents(p) != to {
		t.Fatal("the family didn't move")
	}
	if cr.Owner == a && cr.Bld != to.ID {
		t.Fatal("the cradle they made was left behind")
	}
	bed := w.careAge(p) && w.objIn(to, OCradle) != nil // a baby's cradle comes too
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind == OBed && o.Owner == p {
				if o.Bld != to.ID {
					t.Fatal("your bed left behind")
				}
				bed = true
			}
		}
	}
	if !bed {
		t.Fatal("no bed or cradle for you in the new house")
	}
	// a little one is carried there, on foot, down the lane (no jump)
	for i := 0; i < 60*60*3 && dist2b(p, to) > 6*TS; i++ {
		x0, y0 := p.X, p.Y
		w.Step(tick)
		if p.Map == to.Map && dist(p.X, p.Y, x0, y0) > 2*TS {
			t.Fatalf("jumped %.1f tiles on the way", dist(p.X, p.Y, x0, y0)/TS)
		}
	}
	if dist2b(p, to) > 6*TS {
		t.Fatalf("not walked to the new house (care age %v, %.1f tiles off, carried %v)", w.careAge(p), dist2b(p, to)/TS, p.CarriedBy != nil)
	}
	stayed := 0
	for _, x := range housemates {
		if x.NPC.Home == from {
			stayed++
		}
	}
	if stayed == 0 {
		t.Fatal("the old house emptied: its people should stay")
	}
	// the new neighbours come to say hello
	var nb *Actor
	for id, v := range p.P.Greeters {
		if v == "welcome" {
			if c := w.actorByID(id); c != nil && (nb == nil || c.ID < nb.ID) {
				nb = c
			}
		}
	}
	if nb == nil {
		t.Fatal("no new neighbours to come and say hello")
	}
	if w.movingGreeting(nb) != whyWelcome {
		t.Fatal("a new neighbour with no hello")
	}
	fam := nb.NPC.R(p.ID).Fam
	w.arriveWith(nb, whyWelcome)
	if nb.NPC.R(p.ID).Fam <= fam || p.P.Greeters[nb.ID] != "" {
		t.Fatal("the hello didn't count, or would come again")
	}
}
