package game

import (
	"strings"
	"testing"
)

// LIFE §62: a young child can't travel alone, but a parent will take them:
// the parent pays two fares, comes along (out of the valley), and comes
// home with them.
func TestChildTravelsWithAParent(t *testing.T) {
	g := childGame(t, StartChild)
	w := g.W
	p := w.Player
	if w.Realm == nil || p.P.Age >= 14 {
		t.Skip("no realm, or not a young child")
	}
	var sv *Passage
	for _, s := range w.servicesFrom(w.Realm.Home().Name) {
		if s.To == "Kingsbridge" {
			sv = s
		}
	}
	if sv == nil {
		t.Skip("no passage to Kingsbridge")
	}
	par, _ := w.willingGuardian(p, 0)
	if par == nil {
		t.Fatal("a child with no parent")
	}
	par.Coins = 200
	before := par.Coins
	msg := w.BookPassage(sv)
	if !strings.Contains(msg, "will take you") || par.Coins != before-2*sv.Price || p.P.Booking == nil || p.P.Booking.Guardian != par.ID {
		t.Fatalf("booking with a parent: %q (parent's coins %d -> %d)", msg, before, par.Coins)
	}
	// departure, at the east road
	day := p.P.Booking.Day
	ex, ey := tileCenter(OverW-6, 45)
	w.Clock = float64(day-w.DayOffset)*1440 + (sv.Hour-0.3)*60
	for i := 0; i < 400000 && p.P.Journey == nil; i++ {
		if w.dayIndex() == day && w.Hour() > sv.Hour-1 {
			w.Teleport(p, w.Over, ex, ey)
		}
		g.Update()
		if g.UI.top() != nil && !g.UI.TopIs("journey") {
			g.UI.reset()
		}
	}
	if p.P.Journey == nil {
		t.Fatal("never set out")
	}
	if !par.Removed || !par.NPC.Escorting || p.P.Escort != par.ID || p.P.Journey.Passengers[0] != par.ID {
		t.Fatal("the parent didn't come along")
	}
	// home again together
	p.P.Journey = nil
	w.homeAgain()
	if par.Removed || par.NPC.Escorting || p.P.Escort != 0 || par.Map != w.Over {
		t.Fatal("the parent didn't come home with you")
	}
}
