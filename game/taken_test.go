package game

import (
	"strings"
	"testing"
)

// A child taken (NO PREDETERMINED LIFE §14–§19, §102): only a hard,
// desperate, childless person with somewhere to hide a child ever takes
// one, and only a child out alone from a family with coin; a decent person
// in the same straits never does. Held, the child stays who they are. The
// family misses them; then the warden finds them, or coin is paid, or the
// taker relents, or leaves the valley with them; each outcome is
// consistent with the world.
func TestAChildTaken(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	alive := func() []*Actor {
		var out []*Actor
		for _, a := range w.Actors {
			if a.NPC != nil && !a.NPC.Dead && !a.Removed {
				out = append(out, a)
			}
		}
		return out
	}
	var mother, father *Actor
	for _, x := range alive() {
		if x.NPC.Spouse != 0 && x.NPC.Pron == "she" {
			mother, father = x, w.actorByID(x.NPC.Spouse)
			break
		}
	}
	if mother == nil {
		t.Skip("no couple")
	}
	kid := w.Birth(mother, father)
	kid.NPC.Born -= 7 * DaysPerYear
	mother.Coins, father.Coins = 150, 100
	var taker *Actor
	for _, x := range alive() {
		// someone living alone in a house: somewhere to keep a child out of sight
		if !isChild(x) && x != mother && x != father && x.NPC.Role != RoleWarden && x.NPC.Home != nil && isDwelling(x.NPC.Home) && len(x.NPC.Home.Residents) == 1 {
			taker = x
			break
		}
	}
	if taker == nil {
		t.Fatal("nobody living alone")
	}
	taker.NPC.Children = nil // and with no children of their own
	taker.Coins, taker.NPC.PoorDays = 0, DaysPerYear
	// out alone in a far meadow
	x, y := w.openMeadow(60, 40, 10, 4)
	cx, cy := tileCenter(x+2, y+2)
	alone := func() {
		w.Teleport(kid, w.Over, cx, cy)
		for _, o := range alive() {
			if o != kid && o.Map == w.Over && dist(o.X, o.Y, cx, cy) < 8*TS {
				w.Teleport(o, w.Over, cx+30*TS, cy)
			}
		}
	}
	alone()
	// a decent person in the same straits never would
	taker.NPC.Tr.Pious, taker.NPC.Tr.Generous, taker.NPC.Tr.Temper = 0.8, 0.6, 0.2
	for i := 0; i < 1500; i++ {
		w.DayOffset++
		kid.NPC.Born = w.dayIndex() - 7*DaysPerYear // (the test's days aren't growing them up)
		taker.NPC.PoorDays = DaysPerYear
		w.takenDay(alive())
	}
	if kid.NPC.Held != nil {
		t.Fatal("a decent person took a child")
	}
	// a hard one, given the chance
	taker.NPC.Tr.Pious, taker.NPC.Tr.Generous, taker.NPC.Tr.Temper = 0.1, 0.1, 0.9
	for i := 0; i < 3000 && kid.NPC.Held == nil; i++ {
		w.DayOffset++
		kid.NPC.Born = w.dayIndex() - 7*DaysPerYear
		taker.NPC.PoorDays = DaysPerYear
		alone()
		w.takenDay(alive())
	}
	h := kid.NPC.Held
	if h == nil || h.By != taker.ID {
		t.Fatalf("never taken, given every chance: hiding %v, child %v, isChild %v age %.1f indoor %v, taker away %q jailed %v", w.hidingPlace(taker) != nil, w.childToTake(taker, alive()) != nil, isChild(kid), w.AgeOf(kid), kid.Map.Indoor, taker.NPC.Away, taker.NPC.Jailed)
	}
	name, parents := kid.Name, kid.NPC.Parents
	if place := w.Buildings[h.Where-1]; w.BuildingAt(kid.Map, kid.X, kid.Y) != place {
		t.Fatal("not kept where they were taken")
	}
	coins := mother.Coins + father.Coins
	outcome := ""
	for i := 0; i < 400 && outcome == ""; i++ {
		w.DayOffset++
		w.takenDay(alive())
		switch {
		case kid.Removed:
			outcome = "away"
		case kid.NPC.Held == nil:
			outcome = "home"
		}
	}
	t.Logf("outcome: %s; %s", outcome, w.History[len(w.History)-1].Text)
	if kid.Name != name || kid.NPC.Parents != parents {
		t.Fatal("the child's identity changed")
	}
	switch outcome {
	case "home":
		if kid.NPC.Home != nil && w.BuildingAt(kid.Map, kid.X, kid.Y+TS) != kid.NPC.Home && dist2b(kid, kid.NPC.Home) > 4*TS {
			t.Fatal("released, but not brought home")
		}
		paid := mother.Coins+father.Coins < coins
		jailed := taker.NPC.Jailed
		if !paid && !jailed && !strings.Contains(w.History[len(w.History)-1].Text, "let go") {
			t.Fatalf("home with no cause: %q", w.History[len(w.History)-1].Text)
		}
	case "away":
		if kid.NPC.Missing == nil || !kid.NPC.Missing.Alive || !taker.Removed {
			t.Fatal("taken away, but not missing to the family, or the taker still here")
		}
	default:
		t.Fatal("four hundred days held, and nothing came of it")
	}
}

// You can be taken too (NO PREDETERMINED LIFE §1, §102): the same hard,
// desperate person, the same chance, if you're out alone. Held, your taker
// catches you at the door while awake and near; asleep, you can slip out.
func TestYouCanBeTaken(t *testing.T) {
	g := bornGame(t, 777)
	w := g.W
	p := w.Player
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	age := func() { p.P.BornAt = w.absMinute() - 7*DaysPerYear*1440*growScale(p) }
	age()
	alive := func() []*Actor {
		var out []*Actor
		for _, a := range w.Actors {
			if a.NPC != nil && !a.NPC.Dead && !a.Removed {
				out = append(out, a)
			}
		}
		return out
	}
	for _, id := range p.P.Parents {
		if a := w.actorByID(id); a != nil {
			a.Coins = 200
		}
	}
	var taker *Actor
	for _, x := range alive() {
		if !isChild(x) && x.NPC.Role != RoleWarden && x.NPC.Home != nil && isDwelling(x.NPC.Home) && len(x.NPC.Home.Residents) == 1 && x.ID != p.P.Parents[0] && x.ID != p.P.Parents[1] {
			taker = x
			break
		}
	}
	if taker == nil {
		t.Fatal("nobody living alone")
	}
	taker.NPC.Children = nil
	taker.NPC.Tr.Pious, taker.NPC.Tr.Generous, taker.NPC.Tr.Temper = 0.1, 0.1, 0.9
	x, y := w.openMeadow(60, 40, 10, 4)
	cx, cy := tileCenter(x+2, y+2)
	for i := 0; i < 3000 && p.P.Held == nil; i++ {
		w.DayOffset++
		age()
		taker.NPC.PoorDays, taker.Coins = DaysPerYear, 0
		w.Teleport(p, w.Over, cx, cy)
		for _, o := range alive() {
			if o.Map == w.Over && dist(o.X, o.Y, cx, cy) < 8*TS {
				w.Teleport(o, w.Over, cx+30*TS, cy)
			}
		}
		w.takenDay(alive())
	}
	h := p.P.Held
	if h == nil || h.By != taker.ID {
		t.Fatalf("you were never taken, given every chance: hiding %v, child %v, minor %v born %v age %.1f indoor %v, away %q journey %v", w.hidingPlace(taker) != nil, w.childToTake(taker, alive()) != nil, w.isMinor(p), bornInWorld(p), w.AgeOf(p), p.Map.Indoor, p.P.Away, p.P.Journey != nil)
	}
	place := w.Buildings[h.Where-1]
	if w.BuildingAt(p.Map, p.X, p.Y) != place {
		t.Fatal("not kept where you were taken")
	}
	// out the door with your taker awake and near: pulled back in
	tx, ty := place.Center()
	w.Teleport(taker, place.Map, tx+TS, ty)
	taker.Sleeping = false
	w.Teleport(p, w.Over, cx, cy)
	w.heldPlayerTick()
	if p.P.Held == nil || w.BuildingAt(p.Map, p.X, p.Y) != place {
		t.Fatal("walked out past a waking taker")
	}
	// asleep: you slip out
	taker.Sleeping = true
	w.Teleport(p, w.Over, cx, cy)
	w.heldPlayerTick()
	if p.P.Held != nil || taker.NPC.Holding != 0 {
		t.Fatal("couldn't slip away while they slept")
	}
}
