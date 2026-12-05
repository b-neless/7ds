package game

import (
	"strings"
	"testing"
)

// A hawk from the caravan master needs a glove; she's manned by carrying
// her through the day, trained to the lure over days, flies free once she
// comes back, is entered after coming back on three days, then takes a
// rabbit and gives it up for a scrap; unfed for days she goes; cast off
// untrained she may simply go.
func TestFalconry(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	w.Clock = float64(int(w.Clock/1440))*1440 + 9*60
	x, y := w.openMeadow(60, 40, 12, 8)
	px, py := tileCenter(x+5, y+4)
	w.Teleport(p, w.Over, px, py)
	p.Coins = 200
	if msg := w.BuyHawk(1); !strings.Contains(msg, "glove") {
		t.Fatalf("a hawk without a glove: %q", msg)
	}
	p.Inv.Add(IGauntlet, 1)
	w.BuyHawk(1)
	hd := p.P.Hawk
	if hd == nil || w.hawkActor() == nil || hd.Kind != 1 {
		t.Fatal("no goshawk")
	}
	// manning: a day on the fist
	for i := 0; i < 900 && hd.Stage == 0; i++ {
		w.hawkMinute()
	}
	if hd.Stage != 1 {
		t.Fatalf("not manned after fifteen hours on the fist (%.2f)", hd.Manned)
	}
	// the lure, day by day
	feed := func() {
		p.Inv.Add(IRabbitMeat, 1)
		w.HawkDo("Feed her")
	}
	for d := 0; d < 12 && hd.Stage < 3; d++ {
		w.Clock += 1440
		if msg := w.HawkDo("Swing the lure"); msg == "" {
			t.Fatal("no lure")
		}
		if w.HawkDo("Swing the lure") == "" || hd.LureDays > d+1 {
			t.Fatal("two lure sessions in a day")
		}
		feed()
	}
	if hd.Stage != 3 {
		t.Fatalf("not flying free after the lure (stage %d)", hd.Stage)
	}
	// flying free, called down on three days
	for d := 0; d < 12 && hd.Stage < 4; d++ {
		w.Clock += 1440
		w.HawkDo("Cast her off")
		for k := 0; k < 20 && hd.Where != hawkFist; k++ {
			w.Clock += 1
			w.HawkDo("Call her down")
		}
		if hd.Where != hawkFist || hd.Gone != "" {
			t.Fatalf("she didn't come down: %+v", hd)
		}
		feed()
	}
	if hd.Stage != 4 {
		t.Fatalf("not entered after flying free (%d recalls)", hd.Recalls)
	}
	// a rabbit
	w.Clock += 1440
	w.HawkDo("Cast her off")
	a := w.hawkActor()
	took := false
	for k := 0; k < 30 && !took; k++ {
		rab := w.SpawnWild(w.Over, p.X+4*TS, p.Y+2*TS, WildRabbit)
		a.Hawk.cool = 0
		for i := 0; i < 600 && hd.Where == hawkFlying && !rab.Removed; i++ {
			w.updateHawk(1.0 / 60)
		}
		took = hd.Where == hawkOnKill
		if !took {
			rab.Removed = true
			hd.Where = hawkFlying
		}
		w.Clock++
	}
	if !took {
		t.Fatal("thirty rabbits and she took none")
	}
	meat := p.Inv.Count(IRabbitMeat)
	for k := 0; k < 20 && hd.Where != hawkFist; k++ {
		w.Clock++
		w.HawkDo("Call her down")
	}
	if p.Inv.Count(IRabbitMeat) <= meat || hd.Kills == 0 {
		t.Fatal("she gave up no rabbit")
	}
	// hunger
	hd.FedDay = w.today1() - 5
	w.hawkDay()
	if hd.Gone == "" || w.hawkActor() != nil {
		t.Fatal("days unfed and she's still here")
	}
	// an untrained bird cast off may go
	p.P.Hawk = nil
	gone := 0
	for i := 0; i < 20; i++ {
		p.P.Hawk = nil
		p.Coins = 200
		w.BuyHawk(0)
		w.Clock += 3
		w.HawkDo("Cast her off")
		if p.P.Hawk.Gone != "" {
			gone++
		}
		if a := w.hawkActor(); a != nil {
			a.Removed = true
		}
	}
	if gone == 0 || gone == 20 {
		t.Fatalf("untrained hawks cast off: %d of 20 lost", gone)
	}
}
