package game

import "testing"

func litLamps(w *World) (n, of int) {
	for _, o := range w.lamps() {
		of++
		if o.Lit {
			n++
		}
	}
	return
}

// At dusk someone walks the round lighting the lamps one by one; by night
// they're all lit; at first light they go round putting them out.
func TestLamplighter(t *testing.T) {
	w := newTestWorld(t)
	w.SetWeather(WClear)
	w.Weather.Forced = true
	w.Weather.Fog = 0
	if n, of := litLamps(w); of < 10 || n != 0 {
		t.Fatalf("%d of %d lamps lit in the morning", n, of)
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 18*60
	lighter, partial := "", false
	_, _, lateNight, _ := w.lampHours()
	for w.Hour() < lateNight-0.1 {
		runMinutes(w, 1)
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "lighting the lamps" {
				lighter = a.Name
			}
		}
		if n, of := litLamps(w); n > 0 && n < of {
			partial = true
		}
	}
	n, of := litLamps(w)
	if lighter == "" || !partial {
		t.Fatalf("no round: lighter %q, partial %v", lighter, partial)
	}
	if n < of*3/4 {
		t.Fatalf("only %d of %d lamps lit by the round at %.1f", n, of, w.Hour())
	}
	runMinutes(w, 15)
	if n, of := litLamps(w); n != of {
		t.Fatalf("%d of %d lit after the catch-up", n, of)
	}
	// the morning round
	for w.Hour() >= lateNight-0.5 || w.Hour() < 6 {
		runMinutes(w, 10)
	}
	douser := ""
	_, _, _, lateDay := w.lampHours()
	for w.Hour() < lateDay+0.2 {
		runMinutes(w, 1)
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "putting out the lamps" {
				douser = a.Name
			}
		}
	}
	if n, _ := litLamps(w); n != 0 || douser == "" {
		t.Fatalf("%d lamps still lit at 9; douser %q", n, douser)
	}
}

// A loaded game sets the lamps by the hour.
func TestLampsOnLoad(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	w.Clock = float64(int(w.Clock/1440))*1440 + 23*60
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	if n, of := litLamps(g.W); n != of {
		t.Fatalf("loaded at 23:00 with %d of %d lamps lit", n, of)
	}
}
