package game

import (
	"strings"
	"testing"
)

func childGame(t *testing.T, start int) *Game {
	t.Helper()
	g := newTestGame(t)
	pd := NewPlayerData()
	pd.Look = Look{Race: Human, Skin: 0xe2ad80, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36}
	pd.Start = start
	g.StartNew("Pip", pd, 777)
	return g
}

// A child of a real household: two parents who know you as their own, a
// bed at home, and a child's place in the world; things come with age.
func TestChildhoodStart(t *testing.T) {
	g := childGame(t, StartChild)
	w := g.W
	p := w.Player
	if p.P.Age < 7 || p.P.Age > 11 || !p.P.Look.Child {
		t.Fatalf("not a child: age %.0f", p.P.Age)
	}
	pars := w.playerParents()
	if len(pars) != 2 {
		t.Fatal("no parents")
	}
	for _, par := range pars {
		r := par.NPC.Rel[p.ID]
		if r == nil || !r.Family || r.Kin != "child" || !hasInt(par.NPC.Children, p.ID) {
			t.Fatalf("%s doesn't know you as their child", par.Name)
		}
	}
	home := w.homeOfParents(p)
	if home == nil || w.BuildingAt(p.Map, p.X, p.Y) != home {
		t.Fatal("not at home")
	}
	bed := false
	for _, o := range home.Map.Objects {
		if o.Kind == OBed && o.Bld == home.ID && o.Owner == p {
			bed = true
		}
	}
	if !bed {
		t.Fatal("no bed of your own at home")
	}
	if !strings.Contains(p.Name, " ") {
		t.Fatal("no family name")
	}
	// things that come with age
	for _, k := range []string{"ale", "room", "property", "wardens", "steel"} {
		if w.ageCan(p, k) == "" {
			t.Fatalf("a nine-year-old may: %s", k)
		}
	}
	p.Inv.Add(ISword, 1)
	g.UseItem(ISword)
	if p.P.Weapon == ISword {
		t.Fatal("a child equipped a steel sword")
	}
	p.P.Age = 12.5
	if w.ageCan(p, "steel") != "" {
		t.Fatal("a twelve-year-old still can't hold a sword")
	}
	if w.ageCan(p, "ale") == "" {
		t.Fatal("a twelve-year-old can drink")
	}
}

// Chores of a morning, done and thanked for; meals from the family pantry;
// lessons; out after dark and a parent comes looking.
func TestChildDays(t *testing.T) {
	g := childGame(t, StartChild)
	w := g.W
	p := w.Player
	home := w.homeOfParents(p)
	pan := w.pantryOf(home)
	if pan != nil {
		pan.Items[IBread] += 4
	}
	for w.Hour() < 7.2 || w.Day() < 2 {
		runMinutes(w, 10)
	}
	pd := p.P
	if pd.Chore == "" || pd.ChoreDay != w.dayIndex()+1 {
		t.Fatal("no chore this morning")
	}
	// do it, whatever it is
	par := w.actorByID(pd.ChoreBy)
	coins := p.Coins
	switch pd.Chore {
	case "water":
		for _, o := range w.Over.Objects {
			if o.Kind == OWell {
				w.UseObject(p, o)
				break
			}
		}
	case "sweep":
		hx, hy := home.Center()
		w.Teleport(p, home.Map, hx, hy)
		home.Dirt = 0.5
		w.Sweep(p)
	case "firewood":
		p.Inv.Add(IWood, 2)
		w.GiveGift(par, IWood)
		w.GiveGift(par, IWood)
	case "bread":
		p.Inv.Add(IBread, 1)
		w.GiveGift(par, IBread)
	}
	if !pd.ChoreDone {
		t.Fatalf("the %s chore wasn't counted", pd.Chore)
	}
	_ = coins
	// supper at home
	hx, hy := home.Center()
	w.Teleport(p, home.Map, hx, hy)
	pd.Needs.Hunger = 30
	for w.Hour() < 18.3 {
		runMinutes(w, 10)
		w.Teleport(p, home.Map, hx, hy)
	}
	runMinutes(w, 5)
	if pan != nil && pd.Needs.Hunger < 50 {
		t.Fatal("no supper at home")
	}
	// out after dark
	w.Teleport(p, w.Over, tileCenterX(60), tileCenterY(45))
	for w.Hour() < 20.8 {
		runMinutes(w, 5)
		w.Teleport(p, w.Over, tileCenterX(60), tileCenterY(45))
	}
	looking := false
	for _, x := range w.playerParents() {
		for _, h := range x.NPC.History {
			if strings.Contains(h, "looking for "+firstName(p.Name)) {
				looking = true
			}
		}
	}
	if !looking {
		t.Fatal("nobody came looking for a child out after dark")
	}
}

// Lessons on a working morning, play with another child, and coming of age
// with your own ambitions, taken by your parents their own ways.
func TestGrowingUp(t *testing.T) {
	g := childGame(t, StartYouth)
	w := g.W
	p := w.Player
	for w.IsRestDay() || w.Hour() < 8.2 || w.Hour() >= 10 {
		runMinutes(w, 20)
	}
	if msg := g.SitLessons(); msg != "#close" {
		t.Fatalf("couldn't sit lessons: %q", msg)
	}
	for i := 0; i < 5000 && g.skipTo != 0; i++ {
		g.Update()
	}
	if p.P.SchoolDay != w.dayIndex()+1 || p.P.Hobbies["books"] <= 0 {
		t.Fatal("the lessons didn't count")
	}
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleChild && !a.NPC.Dead {
			msg := g.PlayWith(a)
			if !strings.Contains(msg, "play") || a.NPC.Rel[p.ID].Fam <= 0 {
				t.Fatal("playing didn't happen")
			}
			break
		}
	}
	for i := 0; i < 5000 && g.skipTo != 0; i++ {
		g.Update()
	}
	// grown: a fisher at heart
	p.P.Hobbies["fishing"] = 50
	p.P.Age = adultAge(p.P.Race) + 0.01
	w.childTick()
	if p.P.Look.Child || p.P.Ambition != "fisher" {
		t.Fatalf("didn't come of age as a fisher at heart: child %v, ambition %q", p.P.Look.Child, p.P.Ambition)
	}
	if w.quest("main") == nil {
		t.Fatal("the grown-up's story didn't begin")
	}
	for _, par := range w.playerParents() {
		if par.NPC.RecallAbout(p.ID, MemQuestDone, MemBrokenPromise) == nil && w.hopesOf(par) != "fisher" {
			t.Fatalf("%s has no feelings about how you turned out", par.Name)
		}
	}
}

// Starting as one of the villagers: their name, home, family and purse.
func TestBecomeAVillager(t *testing.T) {
	g := childGame(t, StartVillager)
	w := g.W
	p := w.Player
	if w.ByName[p.Name] != nil {
		t.Fatal("the villager still exists alongside you")
	}
	home := false
	for _, b := range w.Buildings {
		if b.Owner == p {
			home = true
		}
	}
	if !home {
		t.Fatal("their home isn't yours")
	}
	known := 0
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Rel[p.ID] != nil && a.NPC.Rel[p.ID].Fam > 10 {
			known++
		}
	}
	if known < 3 {
		t.Fatal("the village doesn't know you")
	}
	if p.P.Look.Child || p.P.Age < 16 {
		t.Fatal("a villager start should be grown")
	}
}
