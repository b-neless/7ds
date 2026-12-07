package game

import (
	"strings"
	"testing"
)

// Care for those left alone (BIRTH §122, §236): a child whose parents both
// die, with nobody grown at home, is taken in that day, by kin before
// neighbours, and the one who takes them in stands as their parent; an old
// widow living alone goes to live with a grown child; children keep their
// lessons while years pass unseen.
func TestChildrenAreTakenIn(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	var mother, father *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Spouse != 0 && a.NPC.Pron == "she" && w.AgeOf(a) < 45 {
			mother, father = a, w.actorByID(a.NPC.Spouse)
			break
		}
	}
	if mother == nil || father == nil {
		t.Skip("no couple")
	}
	child := w.Birth(mother, father)
	child.NPC.Born -= 7 * DaysPerYear
	// a grandmother elsewhere in the valley, with a house of her own
	var gran *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a != mother && a != father && !isChild(a) && a.NPC.Home != nil && a.NPC.Home != mother.NPC.Home && a.NPC.Home.Kind != BTavern && w.AgeOf(a) > 30 {
			gran = a
			break
		}
	}
	if gran == nil {
		t.Fatal("nobody to be a grandmother")
	}
	mother.NPC.Parents[0] = gran.ID
	// everyone else out of the child's house
	home := mother.NPC.Home
	for _, r := range append([]*Actor(nil), home.Residents...) {
		if r != mother && r != father && r != child {
			w.MoveHouse(r, gran.NPC.Home)
		}
	}
	w.KillActor(mother, "a fever", nil)
	w.KillActor(father, "a fall", nil)
	alive := func() []*Actor {
		var out []*Actor
		for _, a := range w.Actors {
			if a.NPC != nil && !a.NPC.Dead && !a.Removed {
				out = append(out, a)
			}
		}
		return out
	}
	if w.livingParent(child) || w.grownAtHome(child) {
		t.Fatal("the setup left someone with the child")
	}
	w.fosterDay(alive())
	if child.NPC.Guardian != gran.ID || child.NPC.Home != gran.NPC.Home {
		t.Fatalf("not taken in by their grandmother: guardian %d, home %v", child.NPC.Guardian, child.NPC.Home.Name)
	}
	if ps := w.parentsOf(child); len(ps) != 1 || ps[0] != gran {
		t.Fatal("the grandmother doesn't stand as the child's parent")
	}
	if !w.grownAtHome(child) || !gran.NPC.R(child.ID).Family {
		t.Fatal("no grown person at the new home, or not family")
	}
	found := false
	for _, h := range w.History {
		if strings.Contains(h.Text, "taken in by "+gran.Name) {
			found = true
		}
	}
	if !found {
		t.Fatal("not in the chronicle")
	}
	// with no kin, a household that knows them
	gran.NPC.Home.Residents = nil
	child.NPC.Guardian = 0
	w.KillActor(gran, "old age", nil)
	child.NPC.Home = home
	home.Residents = []*Actor{child}
	w.fosterDay(alive())
	gd := w.actorByID(child.NPC.Guardian)
	if gd == nil || gd.NPC.Home == nil || child.NPC.Home != gd.NPC.Home || !w.grownAtHome(child) {
		t.Fatal("a child with no kin left alone")
	}
	// lessons go on while years pass
	for w.IsRestDay() {
		w.DayOffset++
	}
	before := child.NPC.Lessons
	if _, b := w.teacher(); b != nil {
		w.lessonsUnseen()
		if child.NPC.Lessons <= before {
			t.Fatal("no lessons while years passed")
		}
	}
	// with nobody to keep lessons, taught at home, more slowly
	var teachers []*Actor
	for _, x := range w.Actors {
		if x.NPC != nil && (x.NPC.Role == RoleScholar || x.NPC.Role == RolePriest) && !x.Removed {
			x.Removed = true
			teachers = append(teachers, x)
		}
	}
	if _, b := w.teacher(); b != nil {
		t.Fatal("a teacher still about")
	}
	before = child.NPC.Lessons
	w.lessonsUnseen()
	if got := child.NPC.Lessons - before; got <= 0 || got >= 50.0/60*0.05 {
		t.Fatalf("taught at home: %.4f", got)
	}
	if act := w.planLesson(child); act == nil || !strings.Contains(act.Label, "home") {
		t.Fatal("no lessons at home")
	}
	for _, x := range teachers {
		x.Removed = false
	}
	// an old widow living alone goes to her grown son
	var son *Actor
	for _, a := range alive() {
		if a.NPC.Home != nil && a.NPC.Home.Kind != BTavern && !isChild(a) && a != gd && a.NPC.Home != gd.NPC.Home {
			son = a
			break
		}
	}
	var widow *Actor
	for _, a := range alive() {
		if a != son && a != gd && !isChild(a) && a.NPC.Home != nil && a.NPC.Home != son.NPC.Home && a.NPC.Home != child.NPC.Home {
			widow = a
			break
		}
	}
	if son == nil || widow == nil {
		t.Fatal("no widow and son to try")
	}
	if sp := w.actorByID(widow.NPC.Spouse); sp != nil {
		sp.NPC.Spouse = 0
	}
	widow.NPC.Spouse = 0
	widow.NPC.Born = w.dayIndex() - int(lifespan(raceOf(widow))*0.85*DaysPerYear)
	widow.NPC.Children = append(widow.NPC.Children, son.ID)
	for _, r := range append([]*Actor(nil), widow.NPC.Home.Residents...) {
		if r != widow {
			w.MoveHouse(r, son.NPC.Home)
		}
	}
	for i := 0; i < 2000 && widow.NPC.Home != son.NPC.Home; i++ {
		w.DayOffset++
		w.eldersMoveInDay([]*Actor{widow})
	}
	if widow.NPC.Home != son.NPC.Home {
		t.Fatal("an old widow alone never went to her son")
	}
}

// Households change (BIRTH §122, §152): the dead come off their house's
// roll and a house whose people have all died is free again; a married
// couple in a crowded house who don't own it move out with their young
// children, to an empty house that becomes theirs; the old house and its
// people stay.
func TestHouseholdsChange(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	var houses []*Building
	for _, b := range w.Buildings {
		if isDwelling(b) && !b.Locked {
			houses = append(houses, b)
		}
	}
	if len(houses) < 2 {
		t.Fatal("too few houses")
	}
	crowded, empty := houses[0], houses[1]
	// the second house: its only resident and owner dies
	for _, r := range append([]*Actor(nil), empty.Residents...) {
		w.MoveHouse(r, crowded)
	}
	var lone *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !isChild(a) && a.NPC.Spouse == 0 && !a.NPC.Dead {
			lone = a
			break
		}
	}
	w.MoveHouse(lone, empty)
	empty.Owner = lone
	lone.NPC.Children = nil
	w.KillActor(lone, "a fever", nil)
	for _, r := range empty.Residents {
		if r == lone {
			t.Fatal("the dead still on the house's roll")
		}
	}
	alive := func() []*Actor {
		var out []*Actor
		for _, a := range w.Actors {
			if a.NPC != nil && !a.NPC.Dead && !a.Removed {
				out = append(out, a)
			}
		}
		return out
	}
	// a married couple crowded in with others, not the owners
	var a, b *Actor
	for _, x := range alive() {
		if x.NPC.Spouse != 0 && !isChild(x) {
			if y := w.actorByID(x.NPC.Spouse); y != nil && !y.NPC.Dead {
				a, b = x, y
				break
			}
		}
	}
	if a == nil {
		t.Skip("no married couple")
	}
	kid := w.Birth(a, b)
	if a.NPC.Pron != "she" && b.NPC.Pron == "she" {
		kid = w.Birth(b, a)
	}
	for _, x := range []*Actor{a, b, kid} {
		if x != nil {
			w.MoveHouse(x, crowded)
		}
	}
	if crowded.Owner == a || crowded.Owner == b {
		crowded.Owner = nil
	}
	for _, x := range alive() {
		if len(crowded.Residents) > dwellingRoom(crowded) {
			break
		}
		if x != a && x != b && x != kid && x.NPC.Home != empty {
			w.MoveHouse(x, crowded)
		}
	}
	for _, bd := range w.Buildings {
		if bd.Kind == BTavern {
			for _, x := range append([]*Actor(nil), bd.Residents...) {
				if x.NPC != nil && x.NPC.Role != RoleInnkeeper && x != bd.Owner && !isChild(x) {
					w.MoveHouse(x, crowded) // lodgers would take the empty house first
				}
			}
		}
	}
	var single []*Actor // nobody single is turned out
	for _, x := range crowded.Residents {
		if x.NPC.Spouse == 0 && !isChild(x) {
			single = append(single, x)
		}
	}
	moved := false
	for i := 0; i < 400 && !moved; i++ {
		w.DayOffset++
		w.homesChangeDay(alive())
		moved = a.NPC.Home != crowded
	}
	if !moved || a.NPC.Home != b.NPC.Home || a.NPC.Home == nil {
		t.Fatal("the couple never moved out of the crowded house")
	}
	if kid != nil && kid.NPC.Home != a.NPC.Home {
		t.Fatal("their child was left behind")
	}
	if to := a.NPC.Home; to.Owner != a && to.Owner != b && to.Owner != nil && to.Owner.NPC.Home == to {
		t.Fatal("moved into somebody's lived-in house")
	}
	for _, x := range single {
		if x.NPC.Home != crowded {
			t.Fatalf("%s, single, was moved out", x.Name)
		}
	}
}

// You, orphaned as a child (NO PREDETERMINED LIFE §1, §4, §8, §100, §103):
// both parents dead and nobody grown at home, someone real takes you in if
// anyone will, kin first; your birth parents stay your parents, they stand
// in for them, their house is your home and they're among your carers. If
// nobody would, nobody is made up: no one appears, and you wait alone.
func TestYouCanBeOrphaned(t *testing.T) {
	g := bornGame(t, 777)
	w := g.W
	p := w.Player
	alive := func() []*Actor {
		var out []*Actor
		for _, a := range w.Actors {
			if a.NPC != nil && !a.NPC.Dead && !a.Removed {
				out = append(out, a)
			}
		}
		return out
	}
	home := w.homeOfChild(p)
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	// first, a valley where nobody would: no kin, nobody generous, nobody who knows you
	for _, a := range alive() {
		a.NPC.Tr.Generous = 0
		delete(a.NPC.Rel, p.ID)
	}
	for _, k := range w.kinToRaise(p) {
		k.NPC.Away = "Kingsbridge"
	}
	birth := p.P.Parents
	for _, id := range birth {
		if a := w.actorByID(id); a != nil {
			w.KillActor(a, "a fever", nil)
		}
	}
	for _, r := range append([]*Actor(nil), home.Residents...) {
		if r.NPC != nil && !isChild(r) {
			r.NPC.Away = "Kingsbridge" // nobody grown left in the house
			r.Removed = true
		}
	}
	if w.livingParent(p) || w.grownAtHome(p) {
		t.Fatal("the setup left someone with you")
	}
	actors := len(w.Actors)
	for _, a := range alive() {
		if a.NPC.Spouse != 0 {
			if sp := w.actorByID(a.NPC.Spouse); sp != nil {
				sp.NPC.Spouse = 0 // no couples to add their warmth either
			}
			a.NPC.Spouse = 0
		}
	}
	w.fosterDay(alive())
	if p.P.Guardian != 0 || len(w.Actors) != actors {
		t.Fatalf("someone took you in, or was made up to: guardian %d, %d people from %d", p.P.Guardian, len(w.Actors), actors)
	}
	if len(w.playerParents()) != 0 {
		t.Fatal("parents where there are none")
	}
	// a generous neighbour who knows the family
	var nb *Actor
	for _, a := range alive() {
		if !isChild(a) && a.NPC.Home != nil && a.NPC.Home != home && a.NPC.Home.Kind != BTavern && a.NPC.Away == "" && w.AgeOf(a) > 25 && w.AgeOf(a) < 60 {
			nb = a
			break
		}
	}
	if nb == nil {
		t.Fatal("no neighbour")
	}
	nb.NPC.Tr.Generous = 1
	nb.NPC.R(p.ID).Aff, nb.NPC.R(p.ID).Fam = 40, 40
	if !w.knowsChildAlone(nb, p) {
		// willing, but they haven't heard: nobody comes (§3, §38)
		w.fosterDay(alive())
		if p.P.Guardian != 0 {
			t.Fatal("taken in by someone who didn't know")
		}
		for _, ev := range w.Events {
			if ev.Kind == EvDeath && (ev.Victim == birth[0] || ev.Victim == birth[1]) {
				nb.NPC.Knows[ev.ID] = true // word reaches them
			}
		}
	}
	w.fosterDay(alive())
	if p.P.Guardian != nb.ID {
		t.Fatalf("not taken in by the neighbour who'd have you: guardian %d", p.P.Guardian)
	}
	if p.P.Parents != birth {
		t.Fatal("your birth parents were overwritten")
	}
	if ps := w.playerParents(); len(ps) != 1 || ps[0] != nb || w.homeOfParents(p) != nb.NPC.Home {
		t.Fatal("the guardian doesn't stand in for your parents")
	}
	carer := false
	for _, c := range w.carersOf(p) {
		if c == nb {
			carer = true
		}
	}
	if !carer || !w.grownAtHome(p) {
		t.Fatal("not among your carers, or nobody grown at your new home")
	}
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	if g.W.Player.P.Guardian != nb.ID {
		t.Fatal("the guardian lost in a load")
	}
}

// A ward inherits (NO PREDETERMINED LIFE §27): a woman with no husband or
// children of her own who took in a child leaves her house to that child.
func TestWardsInherit(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	var owner *Actor
	var house *Building
	for _, b := range w.Buildings {
		if isDwelling(b) && len(b.Residents) > 0 && b.Residents[0].NPC != nil && !isChild(b.Residents[0]) {
			owner, house = b.Residents[0], b
			house.Owner = owner // her own house
			break
		}
	}
	if owner == nil {
		t.Fatal("nobody grown living in a house")
	}
	if sp := w.actorByID(owner.NPC.Spouse); sp != nil {
		sp.NPC.Spouse = 0
	}
	owner.NPC.Spouse, owner.NPC.Children = 0, nil
	var ward *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && isChild(a) && !a.NPC.Dead {
			ward = a
			break
		}
	}
	if ward == nil {
		t.Fatal("no child")
	}
	ward.NPC.Guardian = owner.ID
	w.Inherit(owner, house)
	if house.Owner != ward {
		t.Fatalf("the house went to %v, not the child she raised", house.Owner)
	}
}
