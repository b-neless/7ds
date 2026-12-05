package game

import "testing"

// An autumn evening at the Kettle: the eldest regular by the fire tells a
// tale of the old days, and you, listening, learn it.
func TestFiresideTale(t *testing.T) {
	w := newTestWorld(t)
	atSeason(w, 2)
	w.Clock = float64(int(w.Clock/1440))*1440 + 19*60
	inn := w.BuildingByKind(BTavern)
	hearth := w.objIn(inn, OHearth)
	if hearth == nil {
		t.Fatal("no hearth at the Kettle")
	}
	// a few regulars in by the fire, and you
	n := 0
	for _, a := range w.Actors {
		if a.NPC != nil && !isChild(a) && a.NPC.Role != RoleInnkeeper && a.NPC.Role != RoleCook && n < 4 {
			w.Teleport(a, hearth.Map, hearth.X+float64(n-2)*TS, hearth.Y+2*TS)
			act := newAct(ActTavern, "having a drink", waitS(30))
			w.SetActivity(a, act)
			n++
		}
	}
	p := w.Player
	w.Teleport(p, hearth.Map, hearth.X, hearth.Y+3*TS)
	before := len(p.P.Lore)
	teller := ""
	for i := 0; i < 150 && len(p.P.Lore) == before; i++ {
		runMinutes(w, 1)
		w.Teleport(p, hearth.Map, hearth.X, hearth.Y+3*TS) // stay by the fire
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "telling a tale by the fire" {
				teller = a.Name
			}
		}
	}
	if teller == "" || len(p.P.Lore) != before+1 {
		t.Fatalf("teller %q, lore %d -> %d", teller, before, len(p.P.Lore))
	}
	// once an evening; never in spring or summer
	if w.taleDay != w.today1() {
		t.Fatal("the evening's tale not marked")
	}
	bits := taleBits("Long ago... the old empire fell in a single night, and the Wend ran red for a season, or so the songs say.")
	for _, b := range bits {
		if len(b) > 64 {
			t.Fatalf("a bubble too long: %q", b)
		}
	}
}
