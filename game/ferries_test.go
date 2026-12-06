package game

import (
	"strings"
	"testing"
)

// Ferries: places facing each other across a lake or a narrow sea are
// joined by a daily ferry, cheap and quick, with a landing on the route;
// book a seat, cross in an hour or two, and you're there the same day.
func TestFerryCrossing(t *testing.T) {
	g := newTestGame(t)
	w := GenerateWorld(7) // a realm with lakes and inlets to cross
	w.SpawnRoster()
	w.Clock = 6.5 * 60
	pd := NewPlayerData()
	pd.Look = Look{Race: Human, Skin: 0xe2ad80, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36}
	w.NewPlayer("Tester", pd)
	g.W = w
	var fy *Passage
	for _, s := range w.services() {
		if s.Kind == "ferry" {
			fy = s
			break
		}
	}
	if fy == nil {
		t.Fatal("no ferry anywhere in a realm of lakes")
	}
	r := w.Realm
	a, b := r.S(fy.From), r.S(fy.To)
	if r.waterBetween(a, b) == 0 || fy.Every != 1 || fy.Days != 1 || fy.Price > 10 {
		t.Fatalf("not a ferry crossing: %+v", fy)
	}
	back := false
	for _, s := range w.servicesFrom(fy.To) {
		back = back || s.Kind == "ferry" && s.To == fy.From
	}
	if !back {
		t.Fatal("no ferry back the other way")
	}
	if !hasStr(w.route(a.Name, b.Name).Built, ferryLanding) {
		t.Fatal("no landing on the route")
	}
	// over you go
	p := w.Player
	p.Coins = 50
	p.P.Away = fy.From
	if msg := w.BookPassage(fy); !strings.Contains(msg, "ferry") || p.Coins != 50-fy.Price {
		t.Fatalf("couldn't book the ferry: %s", msg)
	}
	w.Weather.Kind = WClear
	w.beginJourney(fy)
	j := p.P.Journey
	start := w.Clock
	var said string
	for i := 0; i < 5 && p.P.Journey != nil; i++ {
		said = g.travelDay(j)
		for k := 0; k < 100000 && g.skipTo != 0; k++ {
			g.Update()
		}
	}
	if p.P.Journey != nil || p.P.Away != fy.To {
		t.Fatalf("never got across (away %q)", p.P.Away)
	}
	if j.Delay == 0 && (w.Clock-start > 4*60 || !strings.Contains(said, "landing")) {
		t.Fatalf("a crossing that took %.0f minutes: %q", w.Clock-start, said)
	}
	// an older save without ferries gets them on load
	r.FerriesSet = false
	var keep []*Passage
	for _, s := range r.Passages {
		if s.Kind != "ferry" {
			keep = append(keep, s)
		}
	}
	r.Passages = keep
	n := 0
	for _, s := range w.services() {
		if s.Kind == "ferry" {
			n++
		}
	}
	if n == 0 {
		t.Fatal("an older save never got its ferries")
	}
}

// A sending: the rarest passage, between the greatest capitals, dear and
// seldom, one traveller at a time; you arrive within the hour, drained.
func TestMagesSending(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	var sd *Passage
	for _, s := range w.services() {
		if s.Kind == "sending" {
			sd = s
			break
		}
	}
	if sd == nil {
		t.Fatal("no magister keeps a sending anywhere")
	}
	if sd.Seats != 1 || sd.Price < 50 || sd.Every < 7 {
		t.Fatalf("a sending that isn't rare or dear: %+v", sd)
	}
	capital := false
	for _, k := range w.Realm.Kingdoms {
		capital = capital || k.Capital == sd.From
	}
	if !capital {
		t.Fatal("a sending from somewhere that isn't a capital")
	}
	p := w.Player
	p.Coins = 200
	p.P.Away = sd.From
	if msg := w.BookPassage(sd); !strings.Contains(msg, "send you") || p.Coins != 200-sd.Price {
		t.Fatalf("couldn't book the sending: %s", msg)
	}
	w.beginJourney(sd)
	start := w.Clock
	p.P.Needs.Energy = 90
	g.travelDay(p.P.Journey)
	for k := 0; k < 100000 && g.skipTo != 0; k++ {
		g.Update()
	}
	if p.P.Journey != nil || p.P.Away != sd.To || w.Clock-start > 120 {
		t.Fatalf("not sent (away %q, %.0f minutes)", p.P.Away, w.Clock-start)
	}
	if p.P.Needs.Energy > 50 {
		t.Fatalf("a sending that doesn't take it out of you (energy %.0f)", p.P.Needs.Energy)
	}
}
