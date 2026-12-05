package game

import (
	"strings"
	"testing"
)

// Build a fire from firewood outdoors (not indoors), cook a fish on it,
// warm yourself by it; it burns down by itself (faster in rain), and is
// saved while it burns.
func TestCampfire(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	tx, ty := w.openMeadow(0, 0, 8, 4)
	if tx < 0 {
		t.Skip("no meadow")
	}
	p.Inv.Add(IFirewood, 2)
	m := w.ByName["Marta Hollis"]
	w.Teleport(p, m.Map, m.X, m.Y)
	if p.Map.Indoor || w.BuildingAt(p.Map, p.X, p.Y) != nil {
		if msg := w.BuildCampfire(p); !strings.Contains(msg, "indoors") {
			t.Fatalf("a fire indoors: %q", msg)
		}
	}
	x, y := tileCenter(tx+2, ty+1)
	w.Teleport(p, w.Over, x, y)
	p.Dir = DirDown
	w.SetWeather(WClear)
	w.Weather.Rain = 0
	if msg := w.BuildCampfire(p); !strings.Contains(msg, "catches") {
		t.Fatalf("couldn't build a fire: %q", msg)
	}
	var fire *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OCampfire && o.Owner == p {
			fire = o
		}
	}
	if fire == nil || p.Inv.Count(IFirewood) != 1 {
		t.Fatal("no fire, or the wood wasn't used")
	}
	if w.UseObject(p, fire) != "campfire" {
		t.Fatal("the fire has no menu")
	}
	// it warms
	if w.shelterWarmth(p) <= 0 {
		t.Fatal("standing by your own fire and no warmer")
	}
	// it cooks
	found := false
	for _, r := range Recipes {
		if r.Station == StCampfire && r.Out == IGrilledFish && r.In[IFish] == 1 {
			found = true
		}
	}
	if !found {
		t.Fatal("you can't grill a fish on a campfire")
	}
	// saved while it burns
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	p = w.Player
	fire = nil
	for _, o := range w.Over.Objects {
		if o.Kind == OCampfire && o.Owner == p {
			fire = o
		}
	}
	if fire == nil || fire.Life < campfireHours*60-5 {
		t.Fatal("the fire wasn't saved")
	}
	// it burns down
	life := fire.Life
	w.updateCampfires(60)
	if fire.Life != life-60 {
		t.Fatal("the fire isn't burning down")
	}
	w.SetWeather(WRain)
	w.Weather.Rain = 1
	w.updateCampfires(60)
	if life-60-fire.Life <= 60 {
		t.Fatal("rain didn't hurry it")
	}
	w.updateCampfires(fire.Life + 1)
	for _, o := range w.Over.Objects {
		if o == fire {
			t.Fatal("the fire never went out")
		}
	}
}
