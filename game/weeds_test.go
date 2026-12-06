package game

import "testing"

// Weeds come up round what you sow and choke it if left; a hoe clears
// them in a few strokes, pulling them by hand gets most and tires you;
// kept through a save.
func TestWeedsAndTheHoe(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	for w.Season() != 0 {
		w.Clock += 1440
	}
	a := w.Allotment
	x, y := tileCenter(a[0], a[1]+a[3])
	w.Teleport(p, w.Over, x, y)
	p.Dir = DirUp
	p.Inv.Add(ISeeds, 2)
	w.Sow(p, ISeeds)
	tx, ty := facingSquare(p)
	c := w.cropAt(w.Over, tx, ty)
	if c == nil {
		t.Fatal("nothing sown")
	}
	for d := 0; d < 3; d++ {
		w.Clock += 1440
		w.newDay()
	}
	if c.Weeds < 0.4 || weedWord(c) == "" {
		t.Fatalf("three days and no weeds (%.2f)", c.Weeds)
	}
	if weedChoke(1) >= 1 || weedChoke(0.2) != 1 {
		t.Fatal("the weeds don't choke it (or a few seedlings do)")
	}
	if l := w.cropAction(p, c); l[:4] != "Pull" {
		t.Fatalf("no weeding offered: %q", l)
	}
	st := p.St
	w.UseObject(p, c)
	if c.Weeds >= 0.4 || p.St >= st {
		t.Fatal("pulling by hand did nothing, or cost nothing")
	}
	c.Weeds = 1.2
	p.Inv.Add(IHoe, 1)
	if l := w.cropAction(p, c); l[:3] != "Hoe" {
		t.Fatalf("no hoeing offered: %q", l)
	}
	w.UseObject(p, c)
	if c.Weeds != 0 {
		t.Fatal("the hoe left weeds")
	}
	c.Weeds = 0.9
	ps := w.savePlots()
	w.RemoveObject(c)
	w.loadPlots(ps, p)
	if c2 := w.cropAt(w.Over, tx, ty); c2 == nil || c2.Weeds != 0.9 {
		t.Fatal("the weeds didn't keep")
	}
}
