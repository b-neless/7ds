package game

import (
	"strings"
	"testing"
)

// Passage to Kingsbridge with Corin: asked about, booked, a seat held; the
// journey takes real time with real fellow travellers; in town you can
// trade at its market and sleep at its inn; and passage home brings you
// back to the east road.
func TestJourneyToKingsbridgeAndBack(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	if w.Realm == nil || w.Realm.S("Kingsbridge") == nil {
		t.Skip("no Kingsbridge")
	}
	p := w.Player
	p.Coins = 200
	home := w.Realm.Home().Name
	var sv *Passage
	for _, s := range w.servicesFrom(home) {
		if s.To == "Kingsbridge" {
			sv = s
		}
	}
	if sv == nil {
		t.Fatal("no passage to Kingsbridge")
	}
	day := w.nextDeparture(sv)
	seats := w.seatsLeft(sv, day)
	if msg := w.BookPassage(sv); !strings.Contains(msg, "held") {
		t.Fatalf("couldn't book: %q", msg)
	}
	if w.seatsLeft(sv, day) != seats-1 || p.Coins != 200-sv.Price {
		t.Fatal("the seat wasn't held, or not paid for")
	}
	// the caravan really is in the village that day
	if (int(float64(day-w.DayOffset))+1)%3 != 0 {
		t.Fatal("the passage doesn't leave on a caravan day")
	}
	// be at the east road when it leaves (the days before, skipped)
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
	j := p.P.Journey
	if j == nil {
		t.Fatal("never set out")
	}
	if !g.UI.TopIs("journey") {
		t.Fatal("no journey screen")
	}
	for _, id := range j.Passengers {
		a := w.actorByID(id)
		if a == nil || a.NPC == nil || a.NPC.Bio == "" {
			t.Fatal("a passenger who isn't a real person")
		}
		if s := w.passengerTalk(a); !strings.Contains(s, a.Name) {
			t.Fatal("a passenger with nothing to say")
		}
	}
	// travel: the days pass, and a body needs feeding on the road (LIFE §197)
	d0 := w.Day()
	p.Inv.Add(IBread, 3)
	p.P.Needs.Hunger = 50
	var eat func(*Game) bool
	w.journeyOptions(g, p.P.Journey, func(s string, f func(*Game) bool) {
		if strings.HasPrefix(s, "Eat something") {
			eat = f
		}
	}, &JourneyMenu{})
	if eat == nil {
		t.Fatal("no eating from your pack on the road")
	}
	h1, bread := p.P.Needs.Hunger, p.Inv.Count(IBread)
	eat(g)
	if p.Inv.Count(IBread) != bread-1 || p.P.Needs.Hunger <= h1 {
		t.Fatal("eating on the road ate nothing")
	}
	fed := p.P.Needs.Hunger
	for i := 0; i < 10 && p.P.Journey != nil; i++ {
		g.travelDay(p.P.Journey)
		for k := 0; k < 100000 && g.skipTo != 0; k++ {
			g.Update()
		}
	}
	if p.P.Needs.Hunger >= fed {
		t.Fatalf("the road and no hungrier (%.0f to %.0f)", fed, p.P.Needs.Hunger)
	}
	if p.P.Away != "Kingsbridge" || w.Day() <= d0 {
		t.Fatalf("didn't arrive in Kingsbridge (away %q)", p.P.Away)
	}
	if p.Invisible <= 0 {
		t.Fatal("still walking about the valley while in Kingsbridge")
	}
	// the market
	ec := w.econ()
	mk := ec.Markets["Kingsbridge"]
	m := &JourneyMenu{page: 1, buy: true}
	var buys []string
	w.townOptions(g, func(s string, f func(*Game) bool) { buys = append(buys, s) }, m)
	if len(buys) < 3 {
		t.Fatal("nothing for sale at the market")
	}
	stock := mk.Stock["timber"]
	coins := p.Coins
	m2 := &JourneyMenu{page: 1, buy: true}
	w.townOptions(g, func(s string, f func(*Game) bool) {
		if strings.HasPrefix(s, "Buy wood") || strings.HasPrefix(s, "Buy timber") {
			f(g)
		}
	}, m2)
	if mk.Stock["timber"] >= stock || p.Coins >= coins || p.Inv.Count(IWood) == 0 {
		t.Fatal("buying timber didn't happen")
	}
	// passage home
	var back *Passage
	for _, s := range w.servicesFrom("Kingsbridge") {
		if s.To == home {
			back = s
		}
	}
	if back == nil {
		t.Fatal("no passage home")
	}
	w.BookPassage(back)
	b := p.P.Booking
	g.PassTimeAway(float64(b.Day-w.DayOffset)*1440 + back.Hour*60)
	for i := 0; i < 400000 && p.P.Away != ""; i++ {
		g.Update()
		if j := p.P.Journey; j != nil && g.skipTo == 0 {
			g.travelDay(j)
		}
		if g.UI.top() != nil && !g.UI.TopIs("journey") {
			g.UI.reset()
		}
	}
	if p.P.Away != "" || p.Invisible > 0 || p.Map != w.Over {
		t.Fatal("never came home")
	}
}

// Busy roads grow what travellers need.
func TestRoadsideGrows(t *testing.T) {
	w := newTestWorld(t)
	if w.Realm == nil {
		t.Skip("no realm")
	}
	w.econ()
	rt := w.route("Kingsbridge", "Thistledown")
	rt.Traffic = 35
	w.roadsideDay(w.Day())
	if !hasStr(rt.Built, "a roadside inn") || !hasStr(rt.Built, "a campsite by a spring") {
		t.Fatalf("a busy road grew nothing: %v", rt.Built)
	}
}
