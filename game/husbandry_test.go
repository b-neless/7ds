package game

import "testing"

// nextDay: a day passes for the farm animals.
func nextDay(w *World) {
	w.Clock += 1440
	w.husbandryDay()
}

// Gil's flock breeds from its ram: tupped in autumn, lambs late winter or
// spring, each lamb on the herdbook with its mother and father and traits
// between theirs; Gil takes the surplus to market; the old die.
func TestFlockBreeds(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	ram := 0
	for _, a := range w.flock() {
		if a.Pet.Sex == 1 {
			ram++
		}
	}
	if ram != 1 {
		t.Fatalf("%d rams in Gil's flock", ram)
	}
	w.DayOffset = 2*DaysPerSeason - w.dayIndex() + w.DayOffset // autumn, day 1
	before := len(w.flock())
	for i := 0; i < 2*DaysPerSeason+5; i++ {
		nextDay(w)
	}
	var lambs []*Actor
	for _, a := range w.flock() {
		if h := w.herd(a.Pet.LID); h != nil && h.Mother != 0 {
			lambs = append(lambs, a)
		}
	}
	if len(lambs) == 0 {
		t.Fatalf("no lambs a season after tupping (flock %d → %d)", before, len(w.flock()))
	}
	l := lambs[0]
	h := w.herd(l.Pet.LID)
	dam, sire := w.herd(h.Mother), w.herd(h.Father)
	if dam == nil || sire == nil || dam.Sex != 0 || sire.Sex != 1 {
		t.Fatalf("lamb's parents on record: %+v %+v", dam, sire)
	}
	lo, hi := min(dam.Genes.Coat, sire.Genes.Coat)-0.07, max(dam.Genes.Coat, sire.Genes.Coat)+0.07
	if l.Pet.Genes.Coat < lo || l.Pet.Genes.Coat > hi {
		t.Fatalf("lamb's coat %.2f not between its parents' (%.2f, %.2f)", l.Pet.Genes.Coat, dam.Genes.Coat, sire.Genes.Coat)
	}
	if !l.Pet.young || w.grownStock(l.Pet) {
		t.Fatal("a newborn lamb isn't young")
	}
	if fw, aw := petFrame(l).W, petFrame(w.flock()[0]).W; fw >= aw && w.flock()[0].Pet.young == false {
		t.Fatalf("the lamb is drawn as big as a ewe (%d vs %d)", fw, aw)
	}
	if s := w.stockLine(l); s == "" {
		t.Fatal("nothing to say about a lamb")
	}
	// too many for the meadow: Gil sells in autumn
	for len(w.flock()) <= 10 {
		f := w.flock()[0]
		a := w.SpawnPet(f.Map, f.X, f.Y, PetSheep, 0)
		a.Pet.HomeX, a.Pet.HomeY, a.Pet.HomeMap = f.Pet.HomeX, f.Pet.HomeY, f.Pet.HomeMap
	}
	for w.Season() != 2 || w.SeasonDay() != 9 {
		w.Clock += 1440
	}
	w.Clock -= 1440
	nextDay(w)
	if n := len(w.flock()); n > 10 {
		t.Fatalf("Gil kept %d sheep after market day", n)
	}
	// old age
	old := w.flock()[0]
	old.Pet.Born = w.dayIndex() - 30*DaysPerYear
	for i := 0; i < 40 && !old.Removed; i++ {
		nextDay(w)
	}
	if !old.Removed || w.herd(old.Pet.LID).Fate != "died of old age" {
		t.Fatalf("a thirty-year-old ewe lives on: %v", w.herd(old.Pet.LID))
	}
}

// Your own hens and a cockerel: a hen goes broody in spring and hatches a
// clutch; the herdbook and the chicks survive a save.
func TestHensHatch(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	var home *Building
	for _, b := range w.Buildings {
		if b.Name == "Vacant Cottage" {
			home = b
		}
	}
	home.Owner = p
	p.Coins = 500
	w.BuyHen(p)
	w.BuyHen(p)
	if msg := w.BuyMale(p, PetHen); msg == "" {
		t.Fatal("no cockerel")
	}
	w.DayOffset = -w.dayIndex() + w.DayOffset // spring, day 1
	chicks := 0
	for i := 0; i < 3*DaysPerYear && chicks == 0; i++ {
		for _, a := range w.PlayerPets() {
			a.Pet.FedDay = w.Day()
			w.layEgg(a, 0)
		}
		nextDay(w)
		for _, a := range w.PlayerPets() {
			if a.Pet.young {
				chicks++
			}
		}
	}
	if chicks == 0 {
		t.Fatal("no chicks in three years with a cockerel")
	}
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	if err := g.loadSave(sd); err != nil {
		t.Fatal(err)
	}
	g.W.refreshYoung()
	n := 0
	for _, a := range g.W.PlayerPets() {
		if a.Pet.young {
			n++
			if h := g.W.herd(a.Pet.LID); h == nil || h.Mother == 0 || h.Father == 0 {
				t.Fatalf("a chick lost its line in the save: %+v", h)
			}
		}
	}
	if n != chicks {
		t.Fatalf("%d chicks before saving, %d after", chicks, n)
	}
	// Gil buys your young
	if len(g.W.spareStock()) == 0 {
		t.Fatal("Gil won't buy a chick you bred")
	}
	c := g.W.spareStock()[0]
	coins := g.W.Player.Coins
	g.W.SellStock(g.W.Player, c)
	if c.Pet.Owner == g.W.Player.ID || g.W.Player.Coins <= coins {
		t.Fatal("selling a chick didn't change hands")
	}
}
