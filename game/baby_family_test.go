package game

import (
	"strings"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// A baby sees who's who: their family named over their heads as Mum, Dad,
// their sister; the family tree in the journal; their own age and how
// they are (health, fed, rested, clean, cosy, warm) on the screen.
func TestBabyKnowsTheirFamily(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	ps := w.playerParents()
	if len(ps) == 0 {
		t.Skip("no parents in this world")
	}
	for _, par := range ps {
		k := w.kinWord(p, par)
		if k != "Mum" && k != "Dad" && k != "Parent" && k != "Guardian" {
			t.Fatalf("%s is your %q", par.Name, k)
		}
		if !closeKin(k) {
			t.Fatal("a parent isn't close family")
		}
		if w.kinWord(par, p) == "" {
			t.Fatal("and you aren't their child")
		}
	}
	tree := w.familyTree(p)
	found := map[int]bool{}
	for _, r := range tree {
		for _, n := range r {
			found[n.id] = true
		}
	}
	for _, par := range ps {
		if !found[par.ID] {
			t.Fatalf("%s isn't in the family tree", par.Name)
		}
	}
	// a stranger isn't family
	for _, a := range w.Actors {
		if a.NPC != nil && !found[a.ID] && w.kinWord(p, a) != "" && closeKin(w.kinWord(p, a)) {
			t.Fatalf("%s is called your %s but isn't in the tree", a.Name, w.kinWord(p, a))
		}
	}
	if s := w.ageLabel(p); !strings.Contains(s, "newborn") && !strings.Contains(s, "day") {
		t.Fatalf("a newborn's age: %q", s)
	}
	ageTo(g, 0.3)
	if s := w.ageLabel(p); !strings.Contains(s, "month") {
		t.Fatalf("a baby of a few months: %q", s)
	}
	// the HUD draws, and the family tree page draws
	fb := e.NewImage(ScreenW, ScreenH)
	g.drawInfantHUD(fb)
	g.UI.open(&InfantJournal{})
	jm := g.UI.top().(*InfantJournal)
	for i, tname := range infantTabs {
		if tname == "Family" {
			jm.tab = i
		}
	}
	g.Draw(fb)
	g.UI.open(&FamilyTreeMenu{})
	g.Draw(fb)
}

// A carer doesn't keep a content baby in their arms all day: held a good
// while, awake and happy at home, they're put down to play; and looking
// in on a baby who's happy and safe, they leave them be.
func TestBabyPutDownToPlay(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	ageTo(g, 0.35)
	ps := w.playerParents()
	if len(ps) == 0 {
		t.Skip("no parents")
	}
	home := w.homeOfChild(p)
	if home == nil {
		t.Skip("no home")
	}
	// awake, fed, clean, held for an hour at home
	m := ps[0]
	x, y := home.Center()
	w.Teleport(m, home.Map, x, y)
	if p.CarriedBy != nil && p.CarriedBy != m {
		w.DropActor(p.CarriedBy)
	}
	if p.CarriedBy == nil {
		p.Map, p.X, p.Y = m.Map, m.X+8, m.Y
		if !w.takeChild(m, p) {
			t.Fatal("couldn't lift the baby")
		}
	}
	c := w.ensureCare(p)
	p.Sleeping = false
	c.Hunger, c.Energy, c.Clean, c.Comfort, c.Crying, c.Asked = 90, 90, 90, 90, false, 0
	c.HeldAt = w.Clock - 60
	for _, par := range ps {
		delete(w.LyingIn, par.ID) // (months on: long up and about)
	}
	m.NPC.Act = nil
	w.Clock = float64(int(w.Clock/1440))*1440 + 18.5*60 // home in the evening
	down := false
	for i := 0; i < 60*20 && !down; i++ {
		w.Step(tick)
		c.Hunger, c.Energy, c.Clean, c.Comfort = 90, 90, 90, 90
		p.Sleeping = false
		down = p.CarriedBy == nil
	}
	if !down {
		t.Fatalf("held all afternoon (carrier doing: %v)", m.NPC.Act)
	}
	if c.Cradle {
		t.Fatal("a baby of four months put in the cradle to play")
	}
	if !w.safeForBaby(p) {
		t.Fatal("put down somewhere unsafe")
	}
	// now on the floor, they can roll and scoot a little
	x0 := p.X
	k := &keyboard{g: g}
	for i := 0; i < 60; i++ {
		k.hold(VKRight, 1)
	}
	if p.CarriedBy == nil && p.X <= x0 {
		t.Fatal("pressing on, the baby on the floor didn't budge")
	}
	if next, pct := w.nextMilestone(p); next == "" || pct <= 0 {
		t.Fatal("no milestone in sight")
	}
}
