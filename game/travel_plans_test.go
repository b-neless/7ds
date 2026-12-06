package game

import (
	"strings"
	"testing"
)

// A fighter you've got on with plans the road out with you: they stay on
// for it, they're aboard when you go, and they're in Kingsbridge after;
// a plan you don't keep lapses and puts them out a little.
func TestPlanJourneyTogether(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	d := tourneyDefOf("bouts")
	w.announceTourney(d, w.dayIndex()+1)
	tt := w.tourneyFor("bouts", w.dayIndex()+1)
	f := w.visitingFighter(tt)
	for i := 0; f == nil && i < 10; i++ {
		tt.Day += 977
		f = w.visitingFighter(tt)
	}
	if f == nil {
		t.Fatal("no travelling fighter")
	}
	w.fighterArrives(f)
	tt.Visitors = append(tt.Visitors, f.ID)
	tt.Day = w.dayIndex() - 1 // the tourney's been
	if w.canPlanJourney(f) {
		t.Fatal("planned the road with a stranger")
	}
	f.NPC.R(p.ID).Aff = 40
	sv := w.caravanOut()
	if sv == nil {
		t.Skip("no caravan out of the valley")
	}
	if !w.canPlanJourney(f) {
		t.Skip("no caravan within the week")
	}
	if s := w.PlanJourney(f); p.P.TravelPlan == nil || !strings.Contains(s, "Kingsbridge") {
		t.Fatalf("no plan made: %s", s)
	}
	plan := *p.P.TravelPlan
	// they stay on for it
	w.tourneyDay()
	if f.NPC.Away != "" || f.NPC.Act != nil && f.NPC.Act.Label == "on the road" {
		t.Fatal("they left without you, before the day")
	}
	// the day: aboard together
	w.Clock = float64(plan.Day-w.DayOffset)*1440 + (sv.Hour-0.1)*60
	aff := f.NPC.R(p.ID).Aff
	w.beginJourney(sv)
	j := p.P.Journey
	if j == nil || !containsInt(j.Passengers, f.ID) || p.P.TravelPlan != nil {
		t.Fatal("not aboard as planned")
	}
	if f.NPC.R(p.ID).Aff <= aff {
		t.Fatal("travelling together meant nothing to them")
	}
	for i := 0; i < 5 && p.P.Journey != nil; i++ {
		g.travelDay(p.P.Journey)
		for k := 0; k < 100000 && g.skipTo != 0; k++ {
			g.Update()
		}
	}
	if f.NPC.Away != "Kingsbridge" {
		t.Fatalf("they didn't arrive with you (away %q)", f.NPC.Away)
	}
	// a plan not kept
	p.P.Away = ""
	f.NPC.Away, f.Removed = "", false
	f.Map = w.Over
	p.P.TravelPlan = &TravelPlan{Who: f.ID, Passage: sv.ID, Day: w.dayIndex()}
	aff = f.NPC.R(p.ID).Aff
	w.Clock += 1440
	w.travelPlansDay()
	if p.P.TravelPlan != nil || f.NPC.R(p.ID).Aff >= aff {
		t.Fatal("a plan you didn't keep didn't lapse or didn't matter")
	}
}
