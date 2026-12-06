package game

import (
	"strings"
	"testing"
)

// Rain soaks, a fire dries; sneezes are blessed; drink can bring the
// hiccups; a growling stomach gets a kind offer; you can sit on the grass
// and get up again, lie down and get up again; the sky is as it is; and
// villagers hum.
func TestSmallThings(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	tx, ty := w.openMeadow(60, 40, 6, 4)
	x, y := tileCenter(tx+2, ty+1)
	w.Teleport(p, w.Over, x, y)
	for _, a := range w.Actors {
		if a.NPC != nil && a.Map == w.Over {
			w.Teleport(a, w.Over, x+40*TS, y+40*TS)
		}
	}
	// rain soaks you; it makes the cold worse; a fire dries you
	w.SetWeather(WRain)
	w.Weather.Rain = 1
	cold := w.ambientCold(p)
	for i := 0; i < 60; i++ {
		w.wetTick(p, 1.0/60)
	}
	if p.P.Wet < 0.7 || w.ambientCold(p) <= cold {
		t.Fatalf("an hour in the rain: wet %.2f", p.P.Wet)
	}
	w.SetWeather(WClear)
	w.Weather.Rain = 0
	f := w.placeCampfire(w.Over, tx+3, ty+1, 300)
	f.Owner = p
	wet := p.P.Wet
	w.wetTick(p, 0.25)
	byFire := wet - p.P.Wet
	p.P.Wet = wet
	w.RemoveObject(f)
	w.wetTick(p, 0.25)
	if away := wet - p.P.Wet; byFire <= away*2 {
		t.Fatalf("a fire dries no faster (%.2f vs %.2f)", byFire, away)
	}
	// a sneeze is blessed
	h := w.ByName["Hettie Crumb"]
	h.Sleeping, h.BubbleT = false, 0
	w.Teleport(h, w.Over, x+TS, y)
	h.NPC.R(p.ID).Aff = 10
	blessed := false
	for i := 0; i < 20 && !blessed; i++ {
		h.BubbleT = 0
		w.blessYou(p)
		blessed = strings.Contains(h.Bubble, "Bless")
	}
	if !blessed {
		t.Fatal("nobody said bless you")
	}
	// hiccups, and someone remarks
	p.P.hicT, p.P.bodyT = 12, 0
	h.BubbleT = 0
	w.playerBody(p, 1.0/60)
	if !strings.Contains(p.Bubble, "hic") || h.Bubble == "" {
		t.Fatal("hiccups went unheard")
	}
	// a growling stomach, and a kind offer
	p.P.hicT = 0
	h.NPC.Tr.Generous = 0.9
	h.Inv.Add(IBread, 1)
	before := p.Inv.Count(IBread)
	w.offerFood(p)
	if p.Inv.Count(IBread) <= before {
		t.Fatal("nobody shared food with the hungry")
	}
	// sit on the grass, and up again
	w.Teleport(h, w.Over, x+40*TS, y)
	p.Moving = false
	if msg := w.SitHere(p); p.Seat == nil || !strings.Contains(msg, "sit down") {
		t.Fatalf("couldn't sit: %q", msg)
	}
	seat := p.Seat
	w.StandUp(p)
	if containsObj(w.Over.Objects, seat) {
		t.Fatal("the seat on the ground stayed after you stood")
	}
	// lie down and get up
	o, msg := w.LieHere(p)
	if o == nil || o.Var != groundBedVar {
		t.Fatalf("couldn't lie down: %q", msg)
	}
	w.RollUp(p, o)
	if containsObj(w.Over.Objects, o) {
		t.Fatal("the place you lay stayed after you got up")
	}
	// the sky at night
	w.Clock = float64(int(w.Clock/1440))*1440 + 23*60
	w.Weather.Cloud = 0
	if sky := w.SkyView(p); !strings.Contains(sky, "Night") || !(strings.Contains(sky, "moon") || strings.Contains(sky, "stars")) {
		t.Fatalf("the night sky: %q", sky)
	}
	// villagers hum
	h.NPC.Emo.Happy, h.NPC.Tr.Cheer, h.Moving, h.NPC.humT = 0.9, 0.9, true, -1000
	hummed := false
	for i := 0; i < 200 && !hummed; i++ {
		h.BubbleT, h.NPC.humT = 0, -1000
		w.ambientHum(h)
		hummed = strings.Contains(h.Bubble, "♪")
	}
	if !hummed {
		t.Fatal("a cheerful villager never hummed")
	}
}
