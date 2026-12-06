package game

import (
	"strings"
	"testing"
)

// Hold to one of the other faiths and raise its house in the valley (with
// leave, from the right things); its faithful gather there on Restday at
// dusk, you with them; it survives a save.
func TestFaithHouseInTheValley(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	w.TakeUpFaith("quiet")
	p.Map = w.Over
	p.X, p.Y = openSpot(t, w)
	// not without leave to build
	if s := w.RaiseFaithHouse(); !strings.Contains(s, "Not here") {
		t.Fatalf("raised without leave: %s", s)
	}
	w.pol().Leave[p.ID] = true
	if s := w.RaiseFaithHouse(); !strings.Contains(s, "need") {
		t.Fatalf("raised from nothing: %s", s)
	}
	p.Inv.Add(IStone, 10)
	if s := w.RaiseFaithHouse(); w.faithSite("quiet") == nil {
		t.Fatalf("not raised: %s", s)
	}
	if p.Inv.Count(IStone) != 0 {
		t.Fatal("the stone wasn't used")
	}
	// a villager comes to the Quiet Way
	a := villager(w)
	w.convert(a, "quiet", "listening to the trees")
	if a.NPC.Faith != "quiet" {
		t.Fatal("didn't convert")
	}
	// Restday at dusk
	for !w.IsRestDay() {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 18.2*60
	act := w.planGathering(a)
	if act == nil || !strings.Contains(act.Label, "silence") {
		t.Fatalf("no gathering for the faithful: %v", act)
	}
	s := w.faithSite("quiet")
	x, y := tileCenter(s.TX, s.TY)
	a.Map, a.X, a.Y = w.Over, x+TS, y+TS
	p.X, p.Y = x, y+TS
	dev, fam := p.P.Devotion, a.NPC.R(p.ID).Fam
	w.joinGathering()
	if p.P.Devotion <= dev || a.NPC.R(p.ID).Fam <= fam {
		t.Fatal("keeping the rite together meant nothing")
	}
	// it survives a save
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	if err := g.loadSave(sd); err != nil {
		t.Fatal(err)
	}
	w = g.W
	if w.faithSite("quiet") == nil {
		t.Fatal("the house was lost in the save")
	}
	found := false
	for _, o := range w.Over.Objects {
		found = found || o.Kind == OShrine && strings.Contains(o.Name, "stone circle")
	}
	if !found {
		t.Fatal("the house isn't standing after a load")
	}
}
