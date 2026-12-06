package game

import (
	"strings"
	"testing"
)

// Someone dies far out in the wilds: nobody buries them, because nobody
// knows; they're mourned as missing; the leaves cover them; you happen on
// the mound, brush the leaves away and know them; the family lay them to
// rest and have their things, and nothing's there that wasn't theirs.
func TestTheLostInTheWilds(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	m := w.Over
	sx, sy, ok := 0.0, 0.0, false
	for ty := 4; ty < m.H-4 && !ok; ty++ {
		for tx := 4; tx < m.W-4 && !ok; tx++ {
			if m.At(tx, ty) != TGrass || !m.Walkable(tx, ty) || w.nearHouses(tx, ty, 18) || w.treesNear(tx, ty, 4) < 4 {
				continue
			}
			sx, sy = tileCenter(tx, ty)
			ok = true
		}
	}
	if !ok {
		t.Skip("no wild woods far from the houses")
	}
	var dead, heir *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !isChild(a) && a.NPC.Spouse != 0 {
			if h := w.actorByID(a.NPC.Spouse); h != nil && h.NPC != nil {
				dead, heir = a, h
				break
			}
		}
	}
	if dead == nil {
		t.Skip("no married villager")
	}
	dead.Inv.Add(IDagger, 1)
	dead.Map, dead.X, dead.Y = m, sx, sy
	o := w.leaveRemains(dead)
	dead.NPC.Dead, dead.Removed = true, true
	before := map[ItemID]int{}
	for id, k := range o.Items {
		before[id] = k
	}
	if !w.remoteSpot(o) {
		t.Fatal("not a remote spot")
	}
	// keep everyone well away
	away := func() {
		for _, a := range w.Actors {
			if a.Map == m && dist(a.X, a.Y, o.X, o.Y) < 6*TS {
				a.X, a.Y = tileCenter(60, 46)
			}
		}
	}
	for d := 0; d < 10; d++ {
		away()
		w.Clock += 1440
		w.lostHour()
		w.remainsDay()
	}
	if o.Hidden || o.Found {
		t.Fatal("laid to rest, though nobody knew where they lay")
	}
	if !o.Missing {
		t.Fatal("not mourned as missing after a week")
	}
	lost := false
	for _, h := range w.History {
		lost = lost || strings.Contains(h.Text, dead.Name) && strings.Contains(h.Text, "never came back")
	}
	if !lost {
		t.Fatal("the chronicle doesn't have them as lost")
	}
	for d := 10; d < lostCoveredDays+2; d++ {
		away()
		w.Clock += 1440
		w.lostHour()
		w.remainsDay()
	}
	if !o.Covered || !strings.Contains(o.Name, "mound") {
		t.Fatal("not covered by the leaves in a season")
	}
	// you happen on it
	p.Map, p.X, p.Y = m, o.X, o.Y+TS
	if l := w.objectAction(p, o); l != "Brush the leaves away" {
		t.Fatalf("the mound offers %q", l)
	}
	if s := w.UseObject(p, o); !strings.Contains(s, "leaves away") || !o.Found {
		t.Fatalf("uncovering: %s", s)
	}
	for id, k := range o.Items {
		if id != ISpoiled && k > before[id] {
			t.Fatalf("something that wasn't theirs: %v", id)
		}
	}
	// the family lay them to rest, and have their things
	for d := 0; d < 4 && !o.Hidden; d++ {
		w.Clock += 1440
		w.remainsDay()
	}
	if heir.Inv.Count(IDagger) == 0 {
		t.Fatal("the family never got their things")
	}
}
