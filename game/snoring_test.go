package game

import "testing"

// Snoring (FIXES §9): some sleepers snore, by their own habit, a breath
// every few seconds, heard near them and captioned; others never do;
// children hardly ever; nobody snores awake.
func TestSnoring(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	var snorer, quiet, child *Actor
	for _, a := range w.Actors {
		if a.NPC == nil || a.Removed || a.Map != w.Over {
			continue
		}
		was := a.Sleeping
		a.Sleeping = true
		switch {
		case isChild(a):
			if child == nil {
				child = a
			}
		case w.snores(a) && snorer == nil:
			snorer = a
		case !w.snores(a) && quiet == nil && a.NPC.Tipsy == 0 && a.NPC.Sick == nil && !a.Big && w.AgeOf(a) <= 50:
			quiet = a
		}
		a.Sleeping = was
	}
	if snorer == nil || quiet == nil {
		t.Skip("no snorer and no quiet sleeper in the village")
	}
	heard := map[*Actor]int{}
	w.Sfx = func(name string, x, y float64, m *Map, vol float32) {
		if name != "snore" {
			return
		}
		for _, a := range []*Actor{snorer, quiet, child} {
			if a != nil && a.X == x && a.Y == y {
				heard[a]++
			}
		}
	}
	w.CaptionsOn = true
	w.Captions = nil
	for i, a := range []*Actor{snorer, quiet, child} {
		if a == nil {
			continue
		}
		w.Teleport(a, p.Map, p.X+float64(i*3-3)*TS, p.Y+2*TS)
		a.Sleeping = true
	}
	for i := 0; i < 60*20; i++ {
		w.Tick++
		w.snoringTick()
	}
	if heard[snorer] < 3 || heard[quiet] != 0 || child != nil && heard[child] != 0 {
		t.Fatalf("twenty seconds asleep: the snorer %d times, the quiet one %d, the child %d", heard[snorer], heard[quiet], heard[child])
	}
	capt := false
	for _, c := range w.Captions {
		capt = capt || c.Text == "someone snores"
	}
	if !capt {
		t.Fatal("no caption for the snoring")
	}
	// awake, no snoring; far off, not heard
	snorer.Sleeping = false
	n := heard[snorer]
	for i := 0; i < 60*20; i++ {
		w.Tick++
		w.snoringTick()
	}
	if heard[snorer] != n {
		t.Fatal("snoring awake")
	}
	snorer.Sleeping = true
	w.Teleport(snorer, p.Map, p.X+30*TS, p.Y)
	for i := 0; i < 60*20; i++ {
		w.Tick++
		w.snoringTick()
	}
	if heard[snorer] != n {
		t.Fatal("heard snoring from thirty yards off")
	}
}
