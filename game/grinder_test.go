package game

import (
	"strings"
	"testing"
)

// The knife-grinder's day: he comes up the road and sets up by the square,
// villagers bring knives, he sharpens your edged tools (not your pick) for
// less than the smith, and he's gone by evening.
func TestKnifeGrinderDay(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	for w.SeasonDay() != grinderDay {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 8*60
	w.SetWeather(WClear)
	w.Weather.Forced = true
	w.Weather.Rain = 0
	if !strings.Contains(strings.Join(w.crierNews(), " "), "knife-grinder") {
		t.Fatal("the crier doesn't mention the grinder")
	}
	customers := map[string]bool{}
	for w.Hour() < 14 {
		runMinutes(w, 1)
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "having a knife ground" {
				customers[a.Name] = true
			}
		}
	}
	g := w.Grinder
	if g == nil || w.grindstone == nil || !w.grinderHere() {
		t.Fatal("the grinder isn't set up in the square")
	}
	if len(customers) == 0 {
		t.Fatal("nobody brought him a knife")
	}
	pd := p.P
	pd.Wear = map[ItemID]float64{ISword: 0.8, IPickaxe: 0.7}
	p.Inv.Add(ISword, 1)
	p.Inv.Add(IPickaxe, 1)
	p.Coins = 100
	gp, ids := w.grindPrice(p)
	mp, _ := w.mendPrice(p)
	if len(ids) != 1 || ids[0] != ISword || gp <= 0 || gp >= mp {
		t.Fatalf("grinder %d for %v, smith %d", gp, ids, mp)
	}
	w.Teleport(p, w.Over, w.grindstone.X+TS, w.grindstone.Y+TS)
	msg := w.Grind(p, g)
	if pd.Wear[ISword] != 0 || pd.Wear[IPickaxe] != 0.7 || p.Coins != 100-gp {
		t.Fatalf("after grinding (%q): sword %.2f pick %.2f coins %d", msg, pd.Wear[ISword], pd.Wear[IPickaxe], p.Coins)
	}
	if !strings.Contains(w.Grind(p, g), "smith") {
		t.Fatal("he should send you to the smith with only a blunt pick")
	}
	for w.Hour() < grinderTo+1 {
		runMinutes(w, 1)
	}
	if w.grindstone != nil || (w.Grinder != nil && !w.Grinder.Removed && w.Grinder.NPC.Act.Label != "on the road") {
		t.Fatal("the grinder's still at it in the evening")
	}
	runMinutes(w, 90)
	if w.Grinder != nil && !w.Grinder.Removed {
		t.Fatalf("the grinder never left (at %d,%d)", int(g.X)/TS, int(g.Y)/TS)
	}
}

// He doesn't come out in the rain, and isn't saved with the village.
func TestNoGrinderInRain(t *testing.T) {
	w := newTestWorld(t)
	for w.SeasonDay() != grinderDay {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 8.6*60
	w.SetWeather(WRain)
	w.Weather.Forced = true
	w.Weather.Rain = 1
	runMinutes(w, 60)
	if w.Grinder != nil {
		t.Fatal("the grinder came out in the rain")
	}
}
