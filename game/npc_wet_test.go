package game

import (
	"strings"
	"testing"
)

// openSpot: a bit of open grass near the green, under nothing.
func openSpot(t *testing.T, w *World) (float64, float64) {
	m := w.Over
	for r := 4; r < 30; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				tx, ty := 60+dx, 46+dy
				if m.At(tx, ty) != TGrass || !m.Walkable(tx, ty) {
					continue
				}
				x, y := tileCenter(tx, ty)
				if w.BuildingAt(m, x, y) == nil && w.shelterAt(m, x, y) == 0 {
					return x, y
				}
			}
		}
	}
	t.Fatal("no open ground near the green")
	return 0, 0
}

// Rain soaks villagers who are out in it, as it does you; wet clothes make
// the cold bite; they say so; and once it stops they go and dry off by a
// fire.
func TestVillagersGetWetAndDryOff(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	a := villager(w)
	n := a.NPC
	a.Sleeping = false
	n.Thirst, n.Chill, n.Grime, n.Soiled = 0, 0, 0, false
	a.Map = w.Over
	a.X, a.Y = openSpot(t, w)
	w.SetWeather(WRain)
	w.Weather.Rain = 1
	dryCold := w.ambientCold(a)
	for i := 0; i < 6; i++ {
		w.bodyTick(a, 10)
	}
	if n.Wet < 0.5 {
		t.Fatalf("an hour out in a downpour and only %.2f wet", n.Wet)
	}
	if w.ambientCold(a) <= dryCold {
		t.Fatal("wet clothes don't make the cold worse")
	}
	if l := w.moodTalk(a); !strings.Contains(l, "Soaked") {
		t.Fatalf("asked how they are, wet through, they say %q", l)
	}
	// under a rain cover they stop getting wetter
	w.Over.Objects = append(w.Over.Objects, &Object{Kind: ORainCover, Map: w.Over, X: a.X, Y: a.Y})
	cover := w.Over.Objects[len(w.Over.Objects)-1]
	before := n.Wet
	w.bodyTick(a, 10)
	if n.Wet > before {
		t.Fatal("still getting wet under a cover")
	}
	cover.Hidden = true
	// the rain stops: off to dry by a fire
	w.SetWeather(WClear)
	w.Weather.Rain = 0
	n.Wet = 0.9
	act := w.bodyPlan(a, ActRelax)
	if act == nil || !strings.Contains(act.Label, "fire") && !strings.Contains(act.Label, "cold") {
		t.Fatalf("wet through after the rain, they plan %v", act)
	}
	// they dry slowly in the open and quicker indoors
	n.Wet = 0.9
	w.bodyTick(a, 60)
	outside := 0.9 - n.Wet
	if outside <= 0 {
		t.Fatal("not drying at all in the open")
	}
	h := n.Home
	if h == nil {
		t.Skip("no home to dry in")
	}
	a.Map = h.Map
	a.X, a.Y = h.Center()
	n.Wet = 0.9
	w.bodyTick(a, 60)
	if inside := 0.9 - n.Wet; inside <= outside {
		t.Fatalf("drying indoors (%.2f an hour) no quicker than outside (%.2f)", inside, outside)
	}
	// and the drips show where you'd see them
	n.Wet = 1
	w.Player.Map, w.Player.X, w.Player.Y = a.Map, a.X+TS, a.Y
	drips := 0
	for i := 0; i < 200; i++ {
		was := len(w.Parts)
		w.updateDrips(0.05)
		if len(w.Parts) > was {
			drips++
		}
	}
	if drips == 0 {
		t.Fatal("wet through and not a drop falls from them")
	}
}

// Iron you carry rusts if you stay soaked; drying out stops it; the smith
// mends it as he would any wear; wood doesn't rust.
func TestIronRustsWhenSoaked(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	a := w.Player
	a.Inv.Add(ISword, 1)
	a.Inv.Add(IStaff, 1)
	a.Map = w.Over
	a.X, a.Y = openSpot(t, w)
	w.SetWeather(WRain)
	w.Weather.Rain = 1
	for i := 0; i < 12; i++ {
		w.wetTick(a, 0.5) // six hours out in it
	}
	wr := a.P.wearOf(ISword)
	if a.P.Wet < 0.8 || wr < 0.05 {
		t.Fatalf("six hours soaked (wet %.2f) and the sword's wear is only %.2f", a.P.Wet, wr)
	}
	if a.P.wearOf(IStaff) != 0 {
		t.Fatal("the ash staff rusted")
	}
	price, ids := w.mendPrice(a)
	found := false
	for _, id := range ids {
		found = found || id == ISword
	}
	if price == 0 || !found {
		t.Fatal("the smith won't see to the rust")
	}
	// dried out, it stops
	w.Weather.Rain = 0
	a.P.Wet = 0.5
	w.wetTick(a, 3)
	if a.P.wearOf(ISword) != wr {
		t.Fatal("still rusting once dry")
	}
}
