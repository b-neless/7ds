package game

import (
	"strings"
	"testing"
)

func TestWeddingAndFuneral(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	tobin, wen := w.ByName["Tobin Reed"], w.ByName["Hettie Crumb"]
	tobin.NPC.Spouse, wen.NPC.Spouse = 0, 0
	w.Marry(tobin, wen)
	if len(w.Ceremonies) != 1 || w.Ceremonies[0].Kind != "wedding" {
		t.Fatal("marrying should schedule a wedding")
	}
	c := w.Ceremonies[0]
	if !strings.Contains(w.Notices[len(w.Notices)-1], "wed") {
		t.Fatal("the wedding isn't on the notice board")
	}
	if len(c.Guests) < 2 {
		t.Fatalf("only %d guests", len(c.Guests))
	}
	// the morning of the wedding
	w.Clock = float64(c.Day-w.DayOffset)*1440 + 10.9*60
	runMinutes(w, 45)
	ch := w.chapel()
	in := 0
	for _, id := range c.Guests {
		if a := w.actorByID(id); a != nil && w.BuildingAt(a.Map, a.X, a.Y) == ch {
			in++
		}
	}
	for _, a := range []*Actor{tobin, wen} {
		if w.BuildingAt(a.Map, a.X, a.Y) != ch {
			t.Fatalf("%s isn't at their own wedding (doing %v)", a.Name, a.NPC.Act)
		}
	}
	if in*2 < len(c.Guests) {
		t.Fatalf("only %d of %d guests came", in, len(c.Guests))
	}
	// the player comes too
	cx, cy := ch.Center()
	w.Teleport(p, ch.Map, cx, cy+20)
	w.ceremoniesTick()
	if !c.Told {
		t.Fatal("attending wasn't noticed")
	}
	if tobin.NPC.RecallAbout(p.ID, MemHelped) == nil {
		t.Fatal("the couple should remember you came")
	}
	// a funeral the day after a death
	nan := w.ByName["Nanette Fairweather"]
	w.KillActor(nan, "old age", nil)
	w.addGrave(nan)
	var f *Ceremony
	for _, x := range w.Ceremonies {
		if x.Kind == "funeral" {
			f = x
		}
	}
	if f == nil {
		t.Fatal("no funeral scheduled")
	}
	w.Clock = float64(f.Day-w.DayOffset)*1440 + 14.9*60
	runMinutes(w, 50)
	gx, gy := w.graveOf(f)
	near := 0
	for _, id := range f.Guests {
		if a := w.actorByID(id); a != nil && a.Map == w.Over && dist(a.X, a.Y, gx, gy) < 5*TS {
			near++
		}
	}
	if near*2 < len(f.Guests) {
		t.Fatalf("only %d of %d mourners at the grave", near, len(f.Guests))
	}
	// over after
	w.Clock += 3 * 1440
	w.ceremoniesTick()
	if len(w.Ceremonies) != 0 {
		t.Fatal("old ceremonies should be cleared")
	}
}
