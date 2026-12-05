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

// Leave your betrothed at the altar once and they'll give you another
// chance; twice and it's over.
func TestLeftAtTheAltar(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	love := w.ByName["Lark"]
	love.NPC.Spouse, love.NPC.Courting = 0, p.ID
	p.P.Courting = love.ID
	r := love.NPC.R(p.ID)
	r.Romance, r.Aff, r.Attract = RomEngaged, 90, 80
	w.schedulePlayerWedding(love, 0)
	var wed *Ceremony
	for _, c := range w.Ceremonies {
		if c.Player {
			wed = c
		}
	}
	if wed == nil {
		t.Fatal("no wedding set")
	}
	got := false
	for _, m := range p.P.Post {
		got = got || m.Subject == "Our wedding"
	}
	if !got {
		t.Fatal("no letter about the wedding")
	}
	// you stay away
	w.Clock = float64(wed.Day-w.DayOffset)*1440 + 12.5*60
	aff := r.Aff
	w.ceremoniesTick()
	if r.Aff >= aff || r.Romance != RomEngaged || p.P.Spouse != 0 {
		t.Fatal("missing your wedding should hurt but not end it the first time")
	}
	var again *Ceremony
	for _, c := range w.Ceremonies {
		if c.Player && !c.Told {
			again = c
		}
	}
	if again == nil || again.Tries != 1 || again.Day <= wed.Day {
		t.Fatal("no second chance")
	}
	w.Clock = float64(again.Day-w.DayOffset)*1440 + 12.5*60
	w.ceremoniesTick()
	if r.Romance == RomEngaged || p.P.Courting != 0 {
		t.Fatal("left at the altar twice and still engaged")
	}
	if !strings.Contains(w.History[len(w.History)-1].Text, "left at the altar") {
		t.Fatal("the chronicle didn't record it")
	}
}
