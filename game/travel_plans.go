package game

import (
	"fmt"
	"math"
)

// Travelling on together (LIFE §59). A travelling fighter you've got on
// with at the tourney, lodging at the Kettle, may plan the road out with
// you: Corin's caravan to Kingsbridge on its next day. They stay on at the
// Kettle until then; book your own seat and you'll find them aboard, and
// the road's better for the company. Don't come and they go without you,
// a little put out.

// TravelPlan: a departure you've agreed to take together.
type TravelPlan struct {
	Who     int
	Passage int
	Day     int
}

// caravanOut: the passage from the valley to Kingsbridge.
func (w *World) caravanOut() *Passage {
	home := w.Realm.Home()
	if home == nil {
		return nil
	}
	for _, s := range w.servicesFrom(home.Name) {
		if s.To == "Kingsbridge" {
			return s
		}
	}
	return nil
}

func isFighter(w *World, a *Actor) bool {
	for _, id := range w.Fighters {
		if id == a.ID {
			return true
		}
	}
	return false
}

// canPlanJourney: someone you could plan the road with.
func (w *World) canPlanJourney(a *Actor) bool {
	p := w.Player
	n := a.NPC
	if w.Realm == nil || p.P.TravelPlan != nil || !isFighter(w, a) || n.Dead || n.Away != "" || n.Retired != "" || n.R(p.ID).Aff < 30 || w.Player.P.Away != "" {
		return false
	}
	sv := w.caravanOut()
	return sv != nil && w.nextDeparture(sv)-w.dayIndex() <= 6
}

// PlanJourney: agreed: the next caravan, together.
func (w *World) PlanJourney(a *Actor) string {
	if !w.canPlanJourney(a) {
		return "\"I'm not sure where I'm bound yet.\""
	}
	sv := w.caravanOut()
	day := w.nextDeparture(sv)
	w.Player.P.TravelPlan = &TravelPlan{Who: a.ID, Passage: sv.ID, Day: day}
	return fmt.Sprintf("\"Kingsbridge, then: Corin's caravan, %s at %s. I'll stop on at the Kettle till then. Book yourself a seat, and I'll see you at the east road.\"", w.whenDay(day), clockWord(sv.Hour))
}

// planned: the fighter is waiting on a plan with you (they don't leave).
func (w *World) planned(a *Actor) bool {
	if w.Player == nil || w.Player.P == nil {
		return false
	}
	tp := w.Player.P.TravelPlan
	return tp != nil && tp.Who == a.ID && w.dayIndex() <= tp.Day
}

// joinPlanned: as a journey begins, whoever planned it with you is aboard.
func (w *World) joinPlanned(j *Journey) {
	p := w.Player
	tp := p.P.TravelPlan
	if tp == nil || tp.Passage != j.Passage || tp.Day != w.dayIndex() {
		return
	}
	a := w.actorByID(tp.Who)
	p.P.TravelPlan = nil
	if a == nil || a.NPC == nil || a.NPC.Dead {
		return
	}
	j.Passengers = append(j.Passengers, a.ID)
	a.NPC.Away, a.Removed = "the road to "+j.To, true
	a.NPC.R(p.ID).Aff = math.Min(100, a.NPC.R(p.ID).Aff+8)
	j.Log = append(j.Log, firstName(a.Name)+" is aboard, as you planned, and makes room for you.")
}

// travelPlansDay: a plan you didn't keep lapses, and they go on alone.
func (w *World) travelPlansDay() {
	p := w.Player
	if p == nil || p.P == nil || p.P.TravelPlan == nil {
		return
	}
	tp := p.P.TravelPlan
	if w.dayIndex() <= tp.Day {
		return
	}
	p.P.TravelPlan = nil
	a := w.actorByID(tp.Who)
	if a == nil || a.NPC == nil || a.NPC.Dead {
		return
	}
	a.NPC.R(p.ID).Aff = math.Max(-100, a.NPC.R(p.ID).Aff-3)
	if a.NPC.Away == "" && !a.Removed {
		w.fighterLeaves(a)
	}
}
