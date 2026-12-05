package game

import "testing"

func aChild(w *World) *Actor {
	for _, a := range w.Actors {
		if a.NPC != nil && isChild(a) && !a.Removed && a.Map == w.Over {
			return a
		}
	}
	return nil
}

// On a breezy day a child takes a kite out on the open grass and flies it;
// the kite goes when the game ends.
func TestKiteFlying(t *testing.T) {
	w := newTestWorld(t)
	kid := aChild(w)
	if kid == nil {
		t.Skip("no children")
	}
	w.Clock = float64(int(w.Clock/1440)+1)*1440 + 13*60
	w.SetWeather(WClear)
	w.Weather.Forced = true
	w.Weather.Wind = 0.7
	act := w.planKite(kid)
	if act == nil || act.Label != "flying a kite" {
		t.Fatal("no kite on a windy day")
	}
	act.Interruptible = false
	w.SetActivity(kid, act)
	flew := false
	for i := 0; i < 60 && kid.NPC.Act == act; i++ {
		runMinutes(w, 1)
		if kid.Toy == toyKite && kid.NPC.Act == act && act.I == 3 {
			flew = true
		}
	}
	if !flew {
		t.Fatal("the kite never went up")
	}
	for i := 0; i < 60 && kid.NPC.Act == act; i++ {
		runMinutes(w, 1)
	}
	if kid.Toy == toyKite && (kid.NPC.Act == nil || kid.NPC.Act.Label != "flying a kite") {
		t.Fatalf("still holding the kite after the game: act %q I=%d done=%v cur=%q", act.Label, act.I, act.Done, kid.NPC.Act.Label)
	}
	// the kite flies up and away from the child, on its line
	hx, hy, kx, ky := toyKitePos(kid, 1, 100, 200)
	line, tail := toyPoints(kid, 1, hx, hy, kx, ky)
	if ky >= hy-15 || len(line) == 0 || len(tail) == 0 {
		t.Fatalf("kite at %d,%d from a hand at %d,%d", kx, ky, hx, hy)
	}
}

// In summer a child skims stones: splashes skip out across the water.
func TestSkimmingStones(t *testing.T) {
	w := newTestWorld(t)
	kid := aChild(w)
	if kid == nil {
		t.Skip("no children")
	}
	atSeason(w, 1)
	w.Clock = float64(int(w.Clock/1440))*1440 + 14*60
	// stand them by the river
	s := w.ObjectsOf(w.Over, OFishSpot)[0]
	x, y := s.SpotPos(0)
	w.Teleport(kid, w.Over, x, y)
	act := w.planSkimStones(kid)
	if act == nil {
		t.Fatal("nowhere to skim stones")
	}
	act.Interruptible = false
	w.SetActivity(kid, act)
	wet := 0
	for i := 0; i < 45*60 && kid.NPC.Act == act; i++ {
		w.Step(tick)
		for _, p := range w.Parts {
			if p.Kind == PSplash && w.Over.At(int(p.X)/TS, int(p.Y)/TS).IsWater() {
				wet++
			}
		}
	}
	if wet == 0 {
		t.Fatal("no splashes on the water")
	}
}

// Hoops roll with their child; daisy chains are made sitting down.
func TestHoopsAndDaisies(t *testing.T) {
	w := newTestWorld(t)
	kid := aChild(w)
	if kid == nil {
		t.Skip("no children")
	}
	atSeason(w, 0)
	w.Clock = float64(int(w.Clock/1440))*1440 + 14*60
	act := w.planHoop(kid)
	act.Interruptible = false
	w.SetActivity(kid, act)
	rolled := false
	for i := 0; i < 30 && kid.NPC.Act == act; i++ {
		runMinutes(w, 1)
		rolled = rolled || kid.Toy == toyHoop && kid.Moving
	}
	if !rolled {
		t.Fatal("the hoop never rolled")
	}
	d := w.planDaisies(kid)
	if d == nil || d.Label != "making daisy chains" {
		t.Fatal("no daisy chains in the spring meadow")
	}
	// a wet or wintry day has none of it
	w.SetWeather(WRain)
	w.Weather.Rain = 1
	if w.childGame(kid) != nil {
		t.Fatal("games out in the rain")
	}
}
