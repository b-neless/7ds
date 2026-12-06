package game

import (
	"strings"
	"testing"
)

// The far countries' small life: populations by kind of country, primates
// among them where there's jungle or savanna; they grow towards what the
// land holds, are thinned by war on their ground and hard winters, the
// realm hears when one's scarce, and they survive a save.
func TestFarCountrySmallLife(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	if w.Realm == nil {
		t.Skip("no realm")
	}
	pops := w.farPops()
	if len(pops) == 0 {
		t.Fatal("no small life in the far countries")
	}
	hasJungle := false
	for _, b := range w.Realm.Biome {
		hasJungle = hasJungle || b == RBJungle || b == RBSavanna
	}
	primate := false
	for _, p := range pops {
		if k := farKindOf(p.Kind); k != nil && k.Primate {
			primate = true
		}
		if p.Count <= 0 {
			t.Fatalf("%s at nothing from the start", p.Kind)
		}
	}
	if hasJungle && !primate {
		t.Fatal("jungle or savanna, and no primates")
	}
	// knocked down, a population grows back towards what the land holds
	p := pops[0]
	k := farKindOf(p.Kind)
	K := w.farCap(k)
	p.Count = K * 0.2
	day := w.Day()
	w.farLifeDay(day)
	if !p.Low {
		t.Fatal("scarce, and the realm wasn't told")
	}
	heard := false
	for _, nw := range w.Realm.News {
		heard = heard || strings.Contains(nw.Text, p.Kind)
	}
	if !heard {
		t.Fatal("no news of it")
	}
	before := p.Count
	for d := 1; d < 3*DaysPerYear; d++ {
		w.farLifeDay(day + d)
	}
	if p.Count <= before || p.Count > K*1.01 {
		t.Fatalf("didn't grow back towards the land's hold: %.0f to %.0f of %.0f", before, p.Count, K)
	}
	// it survives a save
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	if err := g.loadSave(sd); err != nil {
		t.Fatal(err)
	}
	if len(g.W.Realm.FarLife) != len(pops) {
		t.Fatal("lost in the save")
	}
}
