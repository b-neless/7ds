package game

import (
	"strings"
	"testing"
)

// Mud after rain gets on your boots and comes off on the floor you walk
// in on; the householder tells you to wipe your feet; the floor stays
// muddy until it's swept (by you with a broom, or by them), across a save.
func TestMudAndBrooms(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	w.groundWet = 1
	// muddy ground
	var mx, my int
	found := false
	for y := 2; y < w.Over.H-2 && !found; y++ {
		for x := 2; x < w.Over.W-2 && !found; x++ {
			if w.Over.At(x, y) == TDirt && w.Over.BldAt(x, y) < 0 && w.Over.Walkable(x, y) {
				mx, my, found = x, y, true
			}
		}
	}
	if !found {
		t.Skip("no dirt path")
	}
	px, py := tileCenter(mx, my)
	w.Teleport(p, w.Over, px, py+2)
	hyg := p.P.Needs.Hygiene
	for i := 0; i < 12; i++ {
		g, ok := w.groundFor(p)
		w.muddyStep(p, g, ok)
	}
	if p.mudBoots < 0.5 || p.P.Needs.Hygiene >= hyg {
		t.Fatalf("walking in mud left boots at %.2f and hygiene %.0f -> %.0f", p.mudBoots, hyg, p.P.Needs.Hygiene)
	}
	// into someone's home, with them in
	var home *Building
	var host *Actor
	for _, b := range w.Buildings {
		if b.Kind == BHouse && len(b.Residents) > 0 && b.Owner != p && b.Map == w.Over {
			home, host = b, b.Residents[0]
			break
		}
	}
	if home == nil {
		t.Skip("no house")
	}
	cx, cy := home.Center()
	w.Teleport(host, home.Map, cx+TS, cy)
	host.Sleeping = false
	host.NPC.R(p.ID).Aff = 20
	w.Teleport(p, home.Map, cx, cy)
	if gr, ok := w.groundFor(p); !ok || gr != inMud {
		t.Fatal("muddy boots leave no prints on the floor")
	}
	for i := 0; i < 6; i++ {
		gr, ok := w.groundFor(p)
		w.muddyStep(p, gr, ok)
	}
	if home.Dirt <= 0 {
		t.Fatal("the floor stayed clean under muddy boots")
	}
	if host.NPC.R(p.ID).Aff >= 20 || !(strings.Contains(host.Bubble, "feet") || strings.Contains(host.Bubble, "Mud") || strings.Contains(host.Bubble, "Boots")) {
		t.Fatal("the householder didn't mind the mud")
	}
	// it keeps across a save
	home.Dirt = 0.6
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	p = w.Player
	home = w.buildingNamed(home.Name)
	if home.Dirt < 0.59 {
		t.Fatal("the mud on the floor didn't keep")
	}
	// they'd sweep it themselves
	host = home.Residents[0]
	if act := w.planSweep(host, home); act == nil || !strings.Contains(act.Label, "sweep") {
		t.Fatal("no sweeping plan")
	}
	// or you can, with a broom
	cx, cy = home.Center()
	w.Teleport(p, home.Map, cx, cy)
	p.Inv.Add(IBroom, 1)
	g.UseItem(IBroom)
	if home.Dirt != 0 {
		t.Fatal("the broom didn't sweep the floor")
	}
	if msg := w.Sweep(p); !strings.Contains(msg, "clean already") {
		t.Fatalf("swept a clean floor: %q", msg)
	}
}
