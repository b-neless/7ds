package game

import "testing"

// LIFE §196: days passed through the ordinary time control (waiting) are
// lived: the fields grow, the villagers keep working and getting older,
// the animals live on; and what happened is kept through a save and load.
func TestTimeSkipDevelopsAndPersists(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	day0 := w.dayIndex()
	var crop *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OCrop && !o.Hidden && o.Growth < 2 && w.Season() != 3 {
			crop = o
			break
		}
	}
	eco0 := 0
	if w.Eco != nil {
		eco0 = w.Eco.Day
	}
	chron0 := len(w.History)
	g0 := 0.0
	if crop != nil {
		g0 = crop.Growth
	}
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
	if crop == nil {
		t.Fatal("no field crop to watch")
	}
	if crop.Growth <= g0 {
		t.Fatal("the fields didn't grow while you waited")
	}
	t.Logf("five days: the crop from %.2f to %.2f, %d chronicle entries", g0, crop.Growth, len(w.History)-chron0)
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
	growth := 0.0
	if crop != nil {
		growth = crop.Growth
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w2 := g.W
	if w2.Clock != clock {
		t.Fatalf("the clock came back at %v, not %v", w2.Clock, clock)
	}
	if crop != nil {
		found := false
		for _, o := range w2.Over.Objects {
			if o.Kind == OCrop && o.X == crop.X && o.Y == crop.Y && o.Growth == growth {
				found = true
			}
		}
		if !found {
			t.Fatal("the crop's growth wasn't kept")
		}
	}
	if len(w2.History) < len(w.History) {
		t.Fatal("the five days' chronicle was lost")
	}
}
