package game

import "testing"

// LIFE §196: days passed through the ordinary time control (waiting) are
// lived: the fields grow, the villagers keep working and getting older,
// the animals live on; and what happened is kept through a save and load.
func TestTimeSkipDevelopsAndPersists(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	day0 := w.dayIndex()
	for w.Season() == 3 {
		w.Clock += 1440 // nothing grows under the snow
	}
	before := map[*Object]float64{}
	for _, o := range w.Over.Objects {
		if o.Kind == OCrop && !o.Hidden {
			before[o] = o.Growth
		}
	}
	// (some may be harvested meanwhile: count those that grew)
	growth := func() (float64, *Object) {
		grew := 0.0
		var any *Object
		for o, g := range before {
			if !o.Hidden && o.Growth > g {
				grew++
				if any == nil {
					any = o
				}
			}
		}
		return grew, any
	}
	eco0 := 0
	if w.Eco != nil {
		eco0 = w.Eco.Day
	}
	chron0 := len(w.History)
	// wait, and keep waiting when something interrupts, for five days
	target := w.Clock + 5*1440
	for i := 0; i < 400000 && w.Clock < target; i++ {
		if g.skipTo == 0 && g.UI.top() == nil {
			g.PassTime(target, "waiting", nil)
		}
		g.Update()
		if g.UI.top() != nil {
			g.UI.reset() // a note or a stop: read it and carry on waiting
		}
	}
	if w.dayIndex() < day0+5 {
		t.Fatalf("five days' waiting reached day %d from %d", w.dayIndex(), day0)
	}
	grew, crop := growth()
	if crop == nil {
		t.Fatal("the fields didn't grow while you waited")
	}
	t.Logf("five days: %.0f of %d crops grew, %d chronicle entries", grew, len(before), len(w.History)-chron0)
	if w.Eco != nil && w.Eco.Day <= eco0 {
		t.Fatal("the animals' days didn't pass")
	}
	if len(w.History) <= chron0 {
		t.Fatal("nothing happened in five days")
	}
	// kept through a save and a load
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	clock := w.Clock
	cg := crop.Growth
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w2 := g.W
	if w2.Clock != clock {
		t.Fatalf("the clock came back at %v, not %v", w2.Clock, clock)
	}
	found := false
	for _, o := range w2.Over.Objects {
		if o.Kind == OCrop && o.X == crop.X && o.Y == crop.Y && o.Growth == cg {
			found = true
		}
	}
	if !found {
		t.Fatal("the crop's growth wasn't kept")
	}
	if len(w2.History) < len(w.History) {
		t.Fatal("the five days' chronicle was lost")
	}
}
