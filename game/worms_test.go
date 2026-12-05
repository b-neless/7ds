package game

import (
	"strings"
	"testing"
)

// Rain brings the worms up around you; you can pick them; they go back
// down a while after it stops. A worm baits the next cast.
func TestWormsAfterRain(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	atSeason(w, 1)
	w.Clock = float64(int(w.Clock/1440))*1440 + 10*60
	x, y := tileCenter(60, 47)
	w.Teleport(p, w.Over, x, y)
	w.SetWeather(WRain)
	w.Weather.Forced = true
	w.Weather.Rain = 1
	runMinutes(w, 90)
	worms := w.ObjectsOf(w.Over, OWorm)
	if len(worms) == 0 || len(worms) > wormMax {
		t.Fatalf("%d worms after an hour and a half of rain", len(worms))
	}
	o := worms[0]
	if dist(o.X, o.Y, p.X, p.Y) > 10*TS || w.objectAction(p, o) != "Pick up the worm" {
		t.Fatal("worm far off or not pickable")
	}
	if msg := w.UseObject(p, o); !strings.Contains(msg, "worm") || p.Inv.Count(IWorm) != 1 || len(w.ObjectsOf(w.Over, OWorm)) != len(worms)-1 {
		t.Fatalf("picking: %q", msg)
	}
	// the rain stops: a couple of hours later they've gone down
	w.SetWeather(WClear)
	w.Weather.Rain = 0
	runMinutes(w, 60)
	if len(w.ObjectsOf(w.Over, OWorm)) == 0 {
		t.Fatal("the worms went at once")
	}
	runMinutes(w, 120)
	if n := len(w.ObjectsOf(w.Over, OWorm)); n != 0 {
		t.Fatalf("%d worms still out on a dry afternoon", n)
	}
	// a worm on the hook: better odds, and it's used up
	s := w.ObjectsOf(w.Over, OFishSpot)[0]
	sx, sy := s.SpotPos(0)
	w.Teleport(p, w.Over, sx, sy)
	p.Dir = DirLeft
	if dirOfSpot(s) > 0 {
		p.Dir = DirRight
	}
	if c, ok := w.castFor(p, IWorm); !ok || w.eco().BiteChance(c) <= w.eco().BiteChance(FishCast{Region: c.Region, Hour: c.Hour, Season: c.Season, Bait: INone}) {
		t.Fatal("bait makes no difference")
	}
	g.fishT = 0.0001
	g.updatePlayer(1.0/60, false)
	if p.Inv.Count(IWorm) != 0 {
		t.Fatal("the worm wasn't used on the cast")
	}
	// hens like worms after grain
	inv := NewInv()
	inv.Add(IWorm, 1)
	inv.Add(ISpoiled, 1)
	if petFood(inv, &Pet{Kind: PetHen}) != IWorm {
		t.Fatal("hens should take a worm before scraps")
	}
}

// No worms in winter or on dry days.
func TestNoWormsDry(t *testing.T) {
	w := newTestWorld(t)
	atSeason(w, 3)
	x, y := tileCenter(60, 47)
	w.Teleport(w.Player, w.Over, x, y)
	w.SetWeather(WRain)
	w.Weather.Forced = true
	w.Weather.Rain = 1
	runMinutes(w, 90)
	if n := len(w.ObjectsOf(w.Over, OWorm)); n != 0 {
		t.Fatalf("%d worms in winter", n)
	}
}
