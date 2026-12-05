package game

import (
	"strings"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// Build mode: K opens a panel of everything you can put up, sorted into
// kinds; the cursor says whether a piece can go on a tile and why not
// (water, the road, a doorway, someone else's land, too far, in the way,
// missing materials); a piece goes up from a kit, or on the spot from
// materials and a hammer, which takes time; it can be turned; taken down
// it comes back as its kit and no more; a pen's panel warns before it lets
// the animals out; recent pieces and favourites are kept.
func TestBuildMode(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	m := w.Over
	x, y := openPatch(t, w, 6, 6)
	w.Teleport(p, m, float64((x+2)*TS+TS/2), float64((y+4)*TS+TS/2))
	// the panel's kinds hold the right things
	cats := map[string]bool{}
	for _, id := range buildables() {
		cats[buildCatOf(id)] = true
	}
	for _, c := range []string{"Fences", "Gates", "Animals", "Yard", "Furniture", "Storage", "Lighting"} {
		if !cats[c] {
			t.Fatalf("nothing under %s", c)
		}
	}
	// K opens it, K closes it
	g.In.SetAction(e.ABuild, true)
	g.updatePlayer(1.0/60, false)
	g.In.EndTick()
	g.In.SetAction(e.ABuild, false)
	bm, ok := g.UI.top().(*BuildMenu)
	if !ok {
		t.Fatal("K didn't open build mode")
	}
	bm.Update(g)
	// refusals, each with its reason
	p.Inv.Take(IWood, p.Inv.Count(IWood))
	p.Inv.Take(IHammer, p.Inv.Count(IHammer))
	if ok, why, _ := w.buildCheck(p, IRailFence, m, x+2, y+1); ok || !strings.Contains(why, "Missing") {
		t.Fatalf("built from nothing: %q", why)
	}
	p.Inv.Add(IRailFence, 3)
	if ok, why, _ := w.buildCheck(p, IRailFence, m, x+2, y+1); !ok {
		t.Fatalf("refused on open ground with a kit: %q", why)
	}
	if ok, why, _ := w.buildCheck(p, IRailFence, m, x+2+buildReach+3, y+1); ok || !strings.Contains(why, "far") {
		t.Fatalf("too far: %q", why)
	}
	if ok, why, _ := w.buildCheck(p, IChairKit, m, x+2, y+1); ok || !strings.Contains(why, "home") {
		t.Fatalf("furniture outdoors: %q", why)
	}
	var tav *Building
	for _, b := range w.Buildings {
		if b.Kind == BTavern && b.Map == m {
			tav = b
		}
	}
	if ok, why, _ := w.buildCheck(p, IRailFence, m, tav.X+tav.Doors[0], tav.Y+tav.H); ok || !strings.Contains(why, "door") && !strings.Contains(why, "road") && !strings.Contains(why, "far") {
		t.Fatalf("a fence in front of the tavern door: %q", why)
	}
	w.Teleport(p, m, float64((tav.X+tav.Doors[0])*TS+TS/2), float64((tav.Y+tav.H+2)*TS+TS/2))
	if ok, why, _ := w.buildCheck(p, IRailFence, m, tav.X+tav.Doors[0], tav.Y+tav.H); ok || !(strings.Contains(why, "door") || strings.Contains(why, "road")) {
		t.Fatalf("a fence in front of the tavern door: %q", why)
	}
	if ok, why, _ := w.buildCheck(p, IRailFence, m, tav.X+tav.W, tav.Y+2); ok {
		t.Fatalf("a fence against the tavern wall: %q", why)
	}
	w.Teleport(p, m, float64((x+2)*TS+TS/2), float64((y+4)*TS+TS/2))
	// from a kit
	if msg := g.BuildAt(IRailFence, x+2, y+1, DirLeft); !strings.Contains(msg, "post") || p.Inv.Count(IRailFence) != 2 {
		t.Fatalf("building from a kit: %q", msg)
	}
	f := w.objAtTile(m, x+2, y+1)
	if f == nil || f.Kind != OFence || f.Var != fenceRail || f.PlacedDir != DirLeft {
		t.Fatal("the rail fence isn't there, turned as asked")
	}
	if arms := fenceArms(0, f.PlacedDir); arms[0].dx != 0 {
		t.Fatal("a lone panel turned side-on doesn't run north-south")
	}
	if ok, why, _ := w.buildCheck(p, IRailFence, m, x+2, y+1); ok || !strings.Contains(why, "way") {
		t.Fatalf("building on top of a fence: %q", why)
	}
	// on the spot: materials, a hammer, time
	p.Inv.Take(IRailFence, p.Inv.Count(IRailFence))
	p.Inv.Add(IWood, 1)
	if ok, why, _ := w.buildCheck(p, IRailFence, m, x+3, y+1); ok || !strings.Contains(why, "hammer") {
		t.Fatalf("built without a hammer: %q", why)
	}
	p.Inv.Add(IHammer, 1)
	p.St = p.MaxSt
	if msg := g.BuildAt(IRailFence, x+3, y+1, DirDown); !strings.Contains(msg, "spot") || p.Inv.Count(IWood) != 0 || g.skipTo == 0 {
		t.Fatalf("building on the spot: %q", msg)
	}
	g.skipTo = 0
	// taken down, it comes back as a kit: no more than went in
	if msg, _ := g.Demolish(x+3, y+1, false); !strings.Contains(msg, "bag") || p.Inv.Count(IRailFence) != 1 || p.Inv.Count(IWood) != 0 {
		t.Fatalf("taking down: %q", msg)
	}
	// a chest with things in it stays
	p.Inv.Add(IChestKit, 1)
	if len(p.P.BuildRecent) == 0 || p.P.BuildRecent[0] != IRailFence {
		t.Fatal("recent pieces not kept")
	}
	// a pen's panel warns first
	_, _, gate := buildPen(t, w, IRailFence, 3, 3)
	_ = gate
	var kept *Captive
	ec := w.eco()
	for _, an := range ec.Animals {
		if an.alive() && Species[an.Sp].Key == "rabbit" {
			px, py := gate.TX, gate.TY-1
			ec.Capture(an.ID)
			kept = &Captive{Rec: an.ID, PenX: px, PenY: py, Since: w.Day(), Owner: p.ID}
			w.Captives = append(w.Captives, kept)
			break
		}
	}
	w.Teleport(p, m, float64(gate.TX*TS+TS/2), float64((gate.TY+1)*TS+TS/2))
	if msg, warn := g.Demolish(gate.TX, gate.TY, false); !warn || !strings.Contains(msg, "open a pen") {
		t.Fatalf("no warning before opening a pen: %q", msg)
	}
	if _, warn := g.Demolish(gate.TX, gate.TY, true); warn || w.objAtTile(m, gate.TX, gate.TY) != nil {
		t.Fatal("the warned gate didn't come down on the second go")
	}
	// favourites
	bm.cat = 2
	bm.sel = 0
	g.In.SetAction(e.AInsight, true)
	bm.Update(g)
	g.In.EndTick()
	g.In.SetAction(e.AInsight, false)
	if len(p.P.BuildFav) != 1 {
		t.Fatal("V didn't mark a favourite")
	}
	g.In.SetAction(e.ABuild, true)
	if !bm.Update(g) {
		t.Fatal("K didn't close build mode")
	}
}
