package game

import (
	"math"
	"strings"
	"testing"
)

// The village has privies beside its houses and the Kettle, well back
// from the well and the river and off the paths; drink and time make you
// need one; held too long it slows you; the privy sees to it; out in the
// wilds you can step behind the trees, but not among the houses, not by
// the water and not with someone watching.
func TestPriviesAndTheWilds(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	m := w.Over
	p := w.Player
	privies := w.ObjectsOf(m, OPrivy)
	if len(privies) < 4 {
		t.Fatalf("only %d privies in the village", len(privies))
	}
	well := w.ObjectsOf(m, OWell)[0]
	for _, o := range privies {
		if waterNear(m, o.TX, o.TY, 4) > 0 || math.Hypot(float64(o.TX-well.TX), float64(o.TY-well.TY)) < 7 || m.At(o.TX, o.TY) != TGrass {
			t.Fatalf("a privy at %d,%d too near the water or the well, or on a path", o.TX, o.TY)
		}
	}
	// drink and time
	w.Survival = 2
	p.P.relieved()
	p.Inv.Add(IAle, 2)
	g.UseItem(IAle)
	g.UseItem(IAle)
	if p.P.Relief < 15 {
		t.Fatalf("two ales and no need: %.0f", p.P.Relief)
	}
	w.updatePlayerNeeds(p, 60*10)
	if p.P.Relief < reliefSoon || p.P.reliefStatus() == "" {
		t.Fatalf("ten hours on and %.0f", p.P.Relief)
	}
	p.P.Relief = 95
	if p.P.ReliefSpeed() >= 1 {
		t.Fatal("holding on doesn't slow you")
	}
	if msg := w.UsePrivy(p, privies[0]); !strings.Contains(msg, "privy") || p.P.Relief != 0 {
		t.Fatalf("the privy: %q, %.0f", msg, p.P.Relief)
	}
	if msg := w.UsePrivy(p, privies[0]); !strings.Contains(msg, "don't need") {
		t.Fatalf("used the privy with no need: %q", msg)
	}
	// among the houses: no
	p.P.Relief = 70
	ox, oy := privies[0].X, privies[0].Y+TS
	w.Teleport(p, m, ox, oy)
	if ok, why := w.wildReliefOK(p); ok || !strings.Contains(why, "houses") {
		t.Fatalf("among the houses: %v %q", ok, why)
	}
	// out in the woods, away from the water and people
	found := false
	for ty := 4; ty < m.H-4 && !found; ty++ {
		for tx := 4; tx < m.W-4 && !found; tx++ {
			if !m.Walkable(tx, ty) || m.At(tx, ty).IsWater() || treesNear(w, m, tx, ty, 2) == 0 || waterNear(m, tx, ty, 3) > 0 {
				continue
			}
			near := false
			for dy := -9; dy <= 9 && !near; dy++ {
				for dx := -9; dx <= 9; dx++ {
					if m.BldAt(tx+dx, ty+dy) >= 0 {
						near = true
						break
					}
				}
			}
			if near {
				continue
			}
			x, y := tileCenter(tx, ty)
			w.Teleport(p, m, x, y)
			found = true
		}
	}
	if !found {
		t.Skip("no woods away from the village and the water")
	}
	var watcher *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.Removed && a.Map == m {
			watcher = a
			break
		}
	}
	for _, a := range w.Actors {
		if a.NPC != nil && a != watcher && a.Map == m && dist(a.X, a.Y, p.X, p.Y) < 12*TS {
			a.Removed = true
		}
	}
	wx, wy := watcher.X, watcher.Y
	watcher.X, watcher.Y = p.X+2*TS, p.Y
	if ok, why := w.wildReliefOK(p); ok || !strings.Contains(why, "sight") {
		t.Fatalf("someone two steps off: %v %q", ok, why)
	}
	watcher.X, watcher.Y = wx, wy
	for _, o := range append([]*Object(nil), m.Objects...) {
		if o.Kind == OForage && dist(o.X, o.Y, p.X, p.Y) < 3*TS {
			w.RemoveObject(o) // nothing else to do here
		}
	}
	it := w.FindInteract(p)
	if it == nil || !it.Aside {
		t.Fatalf("no stepping aside offered: %+v", it)
	}
	g.doInteract(it)
	if p.P.Relief != 0 {
		t.Fatal("stepping behind the trees didn't help")
	}
}

// Across the realm: hamlets have pits, villages privies, prosperous towns
// drains and bathhouses, capitals garderobes; a prosperous town builds up
// in time; the fevers like the poorly kept places best; the map shows it.
func TestRealmSanitation(t *testing.T) {
	w := newTestWorld(t)
	r := w.Realm
	if r == nil || !r.WorksSet {
		t.Fatal("the realm's works were never set")
	}
	seen := map[int]bool{}
	for _, s := range r.Settlements {
		seen[s.Works] = true
		if s.Kind == "hamlet" && s.Works > 1 {
			t.Fatalf("%s, a hamlet, has %s", s.Name, worksNames[s.Works])
		}
	}
	if !seen[0] && !seen[1] || !seen[2] && !seen[3] {
		t.Fatalf("every place alike: %v", seen)
	}
	if worksRisk(&Settlement{Works: 0}) <= worksRisk(&Settlement{Works: 3}) {
		t.Fatal("pits no worse for the fevers than conduits")
	}
	s := &Settlement{Name: "Testford", Kind: "town", Prosper: 80, Works: 1}
	for d := 0; d < 5000 && s.Works < 2; d++ {
		s.worksDay(d, 7)
	}
	if s.Works != 2 {
		t.Fatal("a rich town never built its drains")
	}
	s.Prosper = 10
	s.Kind = "village"
	for d := 0; d < 5000 && s.Works > 1; d++ {
		s.worksDay(d, 7)
	}
	if s.Works != 1 {
		t.Fatal("a poor village kept a town's drains")
	}
	if !strings.Contains(worksLine(s), "privies") {
		t.Fatalf("map line: %q", worksLine(s))
	}
}
