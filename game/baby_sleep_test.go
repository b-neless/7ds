package game

import "testing"

// A sleeping baby's hours go by faster (BIRTH §36): asleep, with nothing
// open, the world goes on at several times the pace; awake, it's the
// ordinary pace again.
func TestABabysSleepGoesBy(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	g.UI.reset()
	for i := 0; i < 30; i++ {
		g.Update()
		g.UI.reset()
	}
	run := func(asleep bool) float64 {
		c := w.ensureCare(p)
		c.Hunger, c.Comfort = 100, 100
		p.Sleeping = asleep
		t0 := w.Clock
		for i := 0; i < 60; i++ {
			p.Sleeping = asleep
			g.Update()
			g.UI.reset()
		}
		return w.Clock - t0
	}
	awake := run(false)
	asleep := run(true)
	if asleep < 3*awake {
		t.Fatalf("a baby's sleep goes by no faster: %.1f minutes asleep against %.1f awake", asleep, awake)
	}
	g.UI.open(&JournalMenu{})
	t0 := w.Clock
	p.Sleeping = true
	g.Update()
	if w.Clock-t0 > 2*awake/60+1 {
		t.Fatal("sped up with a menu open")
	}
}
