package game

import (
	"strings"
	"testing"
)

// A child at the family's stall (BIRTH §240, §110): out in the realm a
// working morning can find a child of six or more helping a parent at
// their trade, as the place has it; a merchant or travelling trader has
// them mind the stall and names the goods to them, in the trade's Common as
// much as their own tongue. The child takes to trading (it may be what
// they want when they're grown), remembers it, and knows what things are
// worth: a fairer price at any counter.
func TestAChildAtTheStall(t *testing.T) {
	g := bornGameWhere(t, 777, func(w *World, p Pregnancy) bool {
		f := w.folkIdx().byID[p.Mother]
		if f == nil || placeOf(w, p) == nil {
			return false
		}
		sp := w.folkIdx().byID[f.Spouse]
		return f.Work == "merchant" || f.Work == "trader" || sp != nil && (sp.Work == "merchant" || sp.Work == "trader")
	})
	w := g.W
	p := w.Player
	_, lp := checkBornAbroad(t, w, "")
	var par *Actor
	for _, x := range w.playerParents() {
		if x.NPC.Occupation == "merchant" || x.NPC.Occupation == "trader" {
			par = x
		}
	}
	if par == nil {
		t.Fatal("no merchant parent")
	}
	if len(lp.Facts.Goods) == 0 {
		t.Skip("the place keeps no market")
	}
	store, oswin := w.BuildingByKind(BStore), w.ByName["Oswin Pell"]
	dear := IApple
	for id := ItemID(1); id < NumItems; id++ {
		if w.Price(store, id, true) >= 40 {
			dear = id
			break
		}
	}
	before := w.PlayerPrice(store, oswin, dear, true)
	p.P.BornAt -= 8 * DaysPerYear * 1440 * growScale(p) // (controlled: eight)
	p.P.Age = w.ageYears(p)
	p.Sleeping = false
	// a working morning: asked to come and help, by the place's ways
	pd := p.P
	pd.Chore, pd.ChoreDay, pd.ChoreDone, pd.ChoreBy, pd.HelpMins = "help", w.dayIndex()+1, false, par.ID, 0
	par.Sleeping = false
	par.NPC.Act = &Activity{Kind: ActWork, Label: "minding a stall in the market"}
	m := w.liveMap(lp)
	w.Teleport(par, m, par.X, par.Y)
	w.Teleport(p, m, par.X+TS, par.Y)
	w.helpTick()
	if pd.HelpMins != 1 || !strings.Contains(par.Bubble, "goods") {
		t.Fatalf("not taken on at the stall: %.0f minutes, %q", pd.HelpMins, par.Bubble)
	}
	// somewhere else, it doesn't count
	w.Teleport(p, m, par.X+8*TS, par.Y)
	w.helpTick()
	if pd.HelpMins != 1 {
		t.Fatal("helping from across the square")
	}
	w.Teleport(p, m, par.X+TS, par.Y)
	named := false
	for i := 0; i < 30; i++ {
		w.helpTick()
		for _, g := range lp.Facts.Goods {
			named = named || strings.Contains(par.Bubble, g)
		}
	}
	if !pd.ChoreDone || pd.Hobbies["trading"] <= 0 || !named {
		t.Fatalf("half an hour at the stall didn't count (done %v, trading %.1f, goods named %v)", pd.ChoreDone, pd.Hobbies["trading"], named)
	}
	if last := w.devOf(p).Memories[len(w.devOf(p).Memories)-1].Text; !strings.Contains(last, "helped at the stall") {
		t.Fatalf("not remembered: %q", last)
	}
	if w.profOf(par, common) >= 0.5 && w.tongueOf(lp.Facts.S.Kingdom) != common && pd.Langs[common] <= 0 {
		t.Fatal("no Common picked up at the stall")
	}
	pd.Hobbies["trading"] = 6 // (controlled: years of mornings at the stall)
	if after := w.PlayerPrice(store, oswin, dear, true); after >= before {
		t.Fatalf("a child of the stalls pays no less (%d, then %d)", before, after)
	}
}
