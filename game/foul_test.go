package game

import (
	"strings"
	"testing"
)

// Fouling a person, an animal or a thing is never without consequence;
// fouled things are scrubbed clean with water; animals leave muck that
// piles up, is mucked out into manure, feeds crops, and keeps in a save.
func TestFoulingAndMuck(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	w.Survival = 1
	tx, ty := w.openMeadow(60, 40, 6, 4)
	px, py := tileCenter(tx+1, ty+1)
	w.Teleport(p, w.Over, px, py)
	p.Dir = DirRight
	for _, a := range w.Actors {
		if a.NPC != nil && a.Map == w.Over {
			w.Teleport(a, w.Over, px+40*TS, py+40*TS)
		}
	}
	// a person
	v := w.ByName["Oswin Pell"]
	v.Sleeping, v.Seat, v.NPC.Act = false, nil, nil
	w.Teleport(v, w.Over, px+TS, py)
	r := v.NPC.R(p.ID)
	r.Aff, r.Trust = 30, 30
	p.P.Relief = 60
	offences := w.Crime.Offences
	msg := w.FoulTarget(p)
	if !strings.Contains(msg, "vile") || r.Aff > 0 || r.Trust > 5 || v.NPC.RecallAbout(p.ID, MemAssault) == nil || w.Crime.Offences <= offences {
		t.Fatalf("fouling a person cost nothing: %q aff %.0f trust %.0f", msg, r.Aff, r.Trust)
	}
	if v.NPC.Act == nil || !strings.Contains(v.NPC.Act.Label, "wash") {
		t.Fatal("they didn't go to wash")
	}
	w.Teleport(v, w.Over, px+40*TS, py+40*TS)
	// a thing: a crate of food is spoilt, and must be scrubbed
	p.Inv.Add(ICrateKit, 1)
	crate := w.makeFurniture(w.Over, ICrateKit, tx+2, ty+1, DirDown)
	crate.Owner = p
	crate.Items[IApple] = 4
	p.P.Bowel = 60
	if msg := w.FoulTarget(p); !strings.Contains(msg, "scrubbing") || !crate.Foul || crate.Items[IApple] != 0 || crate.Items[ISpoiled] != 4 {
		t.Fatalf("fouling the crate: %q", msg)
	}
	if l, ok := w.campAction(p, crate); !ok || !strings.Contains(l, "Scrub") {
		t.Fatal("no way to scrub it")
	}
	p.Inv.Take(IWater, p.Inv.Count(IWater))
	if msg := w.ScrubClean(p, crate); !crate.Foul || !strings.Contains(msg, "flask") {
		t.Fatalf("scrubbed without water: %q", msg)
	}
	p.Inv.Add(IWater, 1)
	w.ScrubClean(p, crate)
	if crate.Foul {
		t.Fatal("water didn't scrub it clean")
	}
	// muck: horses and goats leave it, it piles up, it's mucked out
	var beast *Actor
	for _, a := range w.Actors {
		if a.Horse != nil || a.Pet != nil && (a.Pet.Kind == PetGoat || a.Pet.Kind == PetSheep) {
			beast = a
			break
		}
	}
	if beast == nil {
		t.Skip("no animals")
	}
	w.Teleport(beast, w.Over, px+4*TS, py+3*TS)
	gil := w.ByName["Gil Barrow"]
	gil.Removed = true // away: nobody mucks out
	for d := 0; d < 6; d++ {
		w.muckDay()
	}
	var heap *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OMuck && !o.Hidden {
			heap = o
		}
	}
	if heap == nil {
		t.Fatal("six days of an animal and no muck")
	}
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w, p = g.W, g.W.Player
	heap = nil
	for _, o := range w.Over.Objects {
		if o.Kind == OMuck && !o.Hidden {
			heap = o
		}
	}
	if heap == nil {
		t.Fatal("the muck didn't keep across a save")
	}
	if msg := w.MuckOut(p, heap); !strings.Contains(msg, "spade") {
		t.Fatalf("mucked out with bare hands: %q", msg)
	}
	p.Inv.Add(IWoodShovel, 1)
	w.MuckOut(p, heap)
	if p.Inv.Count(IManure) == 0 || !heap.Hidden && heap.Map != nil && containsObj(w.Over.Objects, heap) {
		t.Fatal("mucking out gave no manure")
	}
}

func containsObj(xs []*Object, o *Object) bool {
	for _, x := range xs {
		if x == o {
			return true
		}
	}
	return false
}
