package game

import (
	"strings"
	"testing"
)

// Gil's flock grazes the meadow by the farm, in fleece in spring.
func TestSheepFlock(t *testing.T) {
	w := newTestWorld(t)
	fl := w.flock()
	if len(fl) != flockSize {
		t.Fatalf("%d sheep", len(fl))
	}
	var farm *Building
	for _, b := range w.Buildings {
		if b.Kind == BFarmhouse {
			farm = b
		}
	}
	fx, fy := farm.Center()
	black := 0
	for _, s := range fl {
		if s.Pet.Owner != 0 || s.Pet.Shorn || dist(s.X, s.Y, fx, fy) > 20*TS {
			t.Fatalf("%s: owner %d, shorn %v, %.0f tiles from the farm", s.Pet.PetName, s.Pet.Owner, s.Pet.Shorn, dist(s.X, s.Y, fx, fy)/TS)
		}
		if s.Pet.Coat == 2 {
			black++
		}
	}
	if black != 1 {
		t.Fatalf("%d black sheep", black)
	}
	hx, hy := fl[0].Pet.HomeX, fl[0].Pet.HomeY
	runMinutes(w, 120)
	for _, s := range fl {
		if s.Pet.HomeX != hx || dist(s.X, s.Y, hx, hy) > 6*TS || s.Map.BldAt(int(s.X)/TS, int(s.Y)/TS) >= 0 {
			t.Fatalf("%s strayed %.1f tiles from the flock", s.Pet.PetName, dist(s.X, s.Y, hx, hy)/TS)
		}
	}
	// fleece and shorn look different
	s := fl[0]
	a := petFrame(s)
	s.Pet.Shorn = true
	b := petFrame(s)
	if a == nil || b == nil || a == b {
		t.Fatal("no shorn sprite")
	}
	if !strings.Contains(w.petInteractLabel(s), "sheep") {
		t.Fatalf("label %q", w.petInteractLabel(s))
	}
}

// From the seventh of spring Gil shears the flock of a morning; the wool
// goes to Oswin's; summer finds them all shorn and autumn in fleece again.
func TestShearing(t *testing.T) {
	w := newTestWorld(t)
	for w.Season() != 0 || w.SeasonDay() != shearFrom {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 7*60
	w.SetWeather(WClear)
	w.Weather.Forced = true
	if w.IsRestDay() {
		w.Clock += 1440
	}
	if !strings.Contains(strings.Join(w.crierNews(), " "), "Shearing") {
		t.Fatal("the crier doesn't mention the shearing")
	}
	gil := w.ByName["Gil Barrow"]
	sheared := false
	for i := 0; i < 6*60 && w.flockToShear() > 0; i++ {
		runMinutes(w, 1)
		if gil.NPC.Act != nil && gil.Inv.Count(IFleece) > 0 {
			sheared = true
		}
	}
	if !sheared || w.flockToShear() > 2 {
		t.Fatalf("by %.1f Gil had sheared %d; %d left", w.Hour(), gil.Inv.Count(IFleece), w.flockToShear())
	}
	store := w.BuildingByKind(BStore)
	before := store.Stock[IFleece]
	w.newDay()
	if store.Stock[IFleece] <= before || gil.Inv.Count(IFleece) != 0 {
		t.Fatal("the wool didn't go to Oswin's")
	}
	// summer: every one shorn; autumn: fleece again
	for w.Season() != 1 {
		w.Clock += 1440
	}
	w.newDay()
	for _, s := range w.flock() {
		if !s.Pet.Shorn {
			t.Fatal("a sheep in full fleece in summer")
		}
	}
	for w.Season() != 2 {
		w.Clock += 1440
	}
	w.newDay()
	for _, s := range w.flock() {
		if s.Pet.Shorn {
			t.Fatal("still shorn in autumn")
		}
	}
	// a cloak from fleece
	found := false
	for _, r := range Recipes {
		if r.Out == ITravelCloak && r.In[IFleece] == 3 {
			found = true
		}
	}
	if !found {
		t.Fatal("no cloak from fleece")
	}
}

// In shearing time Gil's shift is the shearing: the flock done, pay and a
// fleece; the sheep keep their state through a save, and an old save gets
// its flock.
func TestShearingShiftAndSave(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	for w.Season() != 0 || w.SeasonDay() != shearFrom || w.IsRestDay() {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 8.5*60
	gil := w.ByName["Gil Barrow"]
	gil.Coins = 100
	w.SetActivity(gil, w.planWork(gil))
	j, why := w.jobFor(gil)
	if j == nil || why != "" || !j.Shear {
		t.Fatalf("no shearing shift: %v %q", j, why)
	}
	p.P.Needs.Energy, p.P.Needs.Hunger = 80, 80
	g.WorkShift(gil)
	w.Clock = g.skipTo
	g.skipTo = 0
	g.skipDone()
	if w.flockToShear() != 0 || p.Inv.Count(IFleece) != 1 {
		t.Fatalf("after the shift: %d to shear, %d fleece for you", w.flockToShear(), p.Inv.Count(IFleece))
	}
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	fl := g.W.flock()
	if len(fl) != flockSize || !fl[0].Pet.Shorn {
		t.Fatalf("%d sheep after loading, shorn %v", len(fl), len(fl) > 0 && fl[0].Pet.Shorn)
	}
	// a save from before the sheep
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	var keep []PetSave
	for _, ps := range sd.Pets {
		if ps.Kind != PetSheep {
			keep = append(keep, ps)
		}
	}
	sd.Pets, sd.Flock = keep, false
	if err := g.loadSave(sd); err != nil {
		t.Fatal(err)
	}
	if n := len(g.W.flock()); n != flockSize {
		t.Fatalf("an old save came back with %d sheep", n)
	}
}
