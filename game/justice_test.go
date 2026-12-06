package game

import (
	"strings"
	"testing"
)

// someone ordinary to put before the court
func villager(w *World, skip ...*Actor) *Actor {
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Kind != KNPC || isChild(a) || n.Dead || n.Role == RoleWarden || n.Role == RolePriest || n.Role == RoleElder || a.Removed {
			continue
		}
		ok := true
		for _, s := range skip {
			ok = ok && s != a
		}
		if ok && a.ID != w.pol().Elder {
			return a
		}
	}
	return nil
}

func act0(w *World, a *Actor) []*Step {
	act := w.planLabour(a)
	return act.Loop(w, a)
}

// LIFE §120–122: the Wardens bring a case to court only when their
// evidence points to one person; the elder judges; outcomes follow custom.
func TestWardensBringCaseToHearing(t *testing.T) {
	w := newTestWorld(t)
	thief := villager(w)
	shop := w.BuildingByKind(BBakery)
	thief.Coins = 0
	cs := w.PettyTheft(thief, shop)
	if cs == nil {
		t.Fatal("no theft")
	}
	// a thin case: clues that fit several people
	for _, cl := range cs.Clues {
		cl.Wardens = true
		cl.Matches = []int{thief.ID, villager(w, thief).ID}
	}
	w.casesDay()
	if len(w.Hearings) != 0 {
		t.Fatal("the Wardens brought a case that fits two people")
	}
	// the evidence narrows
	for _, cl := range cs.Clues {
		cl.Matches = []int{thief.ID}
	}
	w.casesDay()
	if len(w.Hearings) != 1 || w.Hearings[0].Accused != thief.ID {
		t.Fatal("the Wardens didn't bring the thief in")
	}
	h := w.Hearings[0]
	w.DayOffset = h.Day - int(w.Clock/1440)
	w.Clock = float64(int(w.Clock/1440))*1440 + (hearingHour+0.6)*60
	w.justiceTick()
	if !h.Done || h.Outcome == "" {
		t.Fatal("the hearing wasn't held")
	}
	if h.Verdict != "pardoned" && h.Verdict != "guilty" {
		t.Fatalf("the verdict: %s (%s)", h.Verdict, h.Outcome)
	}
	posted := false
	for _, n := range w.Notices {
		posted = posted || strings.Contains(n, thief.Name) && strings.Contains(n, "heard the charge")
	}
	if !posted {
		t.Fatal("the ruling wasn't posted")
	}
	// a second offence is dealt with harder
	h2 := w.summon(thief, cs.Victim, "theft", 1, true, 4, 0)
	if h.Verdict == "guilty" {
		w.Records[thief.ID] = w.Records[thief.ID][:1]
	} else {
		w.Records = map[int][]*Conviction{thief.ID: {{Day: w.dayIndex(), Crime: "theft"}}}
	}
	w.decide(h2)
	if h2.Verdict != "guilty" || !strings.Contains(h2.Outcome, "cells") || !thief.NPC.Jailed {
		t.Fatalf("a second offence: %s (%s)", h2.Verdict, h2.Outcome)
	}
}

// LIFE §121: weak evidence is dismissed; an advocate can tip it.
func TestEvidenceAndAdvocates(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	a := villager(w)
	h := w.summon(a, 0, "theft", 0.45, false, 3, 0)
	w.decide(h)
	if h.Verdict != "dismissed" {
		t.Fatalf("weak evidence convicted: %s", h.Outcome)
	}
	// you speak for the next one
	b := villager(w, a)
	h2 := w.summon(b, 0, "theft", 0.75, false, 3, 0)
	w.SpeakFor(h2)
	if p.P.Fame == nil {
		p.P.Fame = map[string]float64{}
	}
	p.P.Fame[w.Over.Name] = 60
	post := w.BuildingByKind(BWarden)
	x, y := post.Center()
	w.Teleport(p, post.Map, x, y)
	w.decide(h2)
	if h2.Verdict != "dismissed" {
		t.Fatalf("a well-known advocate in the room didn't sway it: %s", h2.Outcome)
	}
}

// LIFE §120, §122: you, as elder, rule; you can be pardoned yourself.
func TestElderRulesAndPardons(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	vp := w.pol()
	elder := w.actorByID(vp.Elder)
	vp.Elder = p.ID
	a := villager(w)
	h := w.summon(a, 0, "theft", 0.9, false, 3, 0)
	w.DayOffset = h.Day - int(w.Clock/1440)
	w.Clock = float64(int(w.Clock/1440))*1440 + (hearingHour+0.6)*60
	w.justiceTick()
	if h.Done {
		t.Fatal("the court ruled without the elder")
	}
	if msg := w.Rule(h, "pardon"); !h.Done || h.Verdict != "pardoned" {
		t.Fatalf("ruling: %q", msg)
	}
	// your own record
	vp.Elder = elder.ID
	wronged := villager(w, a)
	w.Cases = append(w.Cases, &Case{ID: w.NewID(), Day: w.Day(), Place: "the mill", Culprit: p.ID, Victim: wronged.ID, Count: 1})
	w.Jail(w.gaoler())
	owed := 0
	for _, d := range w.Debts {
		if d.From == p.ID && d.To == wronged.ID && !d.Paid {
			owed += d.Left
		}
	}
	if owed == 0 {
		t.Fatal("no compensation ordered on arrest")
	}
	if len(w.recordOf(p.ID)) != 1 {
		t.Fatal("a night in the cells left no record")
	}
	p.P.ArrivedDay -= DaysPerYear
	p.P.RentDays = 5
	if why := w.mayStand(); !strings.Contains(why, "record") {
		t.Fatalf("stood for the moot with a charge unspent: %q", why)
	}
	elder.NPC.R(p.ID).Aff, elder.NPC.R(p.ID).Respect = 40, 20
	if msg := w.PetitionPardon(); !strings.Contains(msg, "owe") {
		t.Fatalf("pardoned while still owing: %q", msg)
	}
	p.Coins = owed + 5
	if msg := w.MakeAmends(wronged); p.Coins != 5 || !strings.Contains(msg, "square") {
		t.Fatalf("amends: %q", msg)
	}
	if msg := w.PetitionPardon(); len(w.recordOf(p.ID)) != 0 || w.Crime.Jailed != 0 {
		t.Fatalf("no pardon: %q", msg)
	}
}

// LIFE §123: afterwards: the debt is paid off and forgiven; work found for
// those who stole from hunger; records spent after two years; someone
// shunned may move away; you can make good what you took.
func TestLifeAfterPunishment(t *testing.T) {
	w := newTestWorld(t)
	victim := villager(w)
	thief := villager(w, victim)
	thief.Coins = 0
	w.Records = map[int][]*Conviction{thief.ID: {{Day: w.dayIndex(), Crime: "theft"}}}
	h := w.summon(thief, victim.ID, "theft", 1, true, 5, 0)
	w.decide(h)
	if h.Verdict != "guilty" {
		t.Fatalf("expected a conviction: %s", h.Outcome)
	}
	if thief.NPC.Wage == 0 {
		t.Fatal("no work found for someone who stole from hunger")
	}
	// they go to the fields in the afternoon
	w.Clock = float64(int(w.Clock/1440))*1440 + 14*60
	for w.IsRestDay() {
		w.Clock += 1440
	}
	thief.NPC.Jailed = false
	if act := w.planLabour(thief); act == nil || !strings.Contains(act.Label, "labouring") {
		t.Fatal("no afternoon's labour")
	}
	if st := act0(w, thief); len(st) == 0 {
		t.Fatal("labour with nothing to do")
	}
	aff := victim.NPC.R(thief.ID).Aff
	vc := victim.Coins
	emp := w.actorByID(thief.NPC.Employer)
	emp.Coins = 500
	for d := 0; d < 60; d++ {
		w.DayOffset++
		thief.NPC.Worked = w.dayIndex() - 1 // the hours put in
		w.justiceDay()
	}
	paid := true
	for _, d := range w.Debts {
		paid = paid && d.Paid
	}
	if !paid || victim.Coins <= vc || victim.NPC.R(thief.ID).Aff <= aff {
		t.Fatal("the debt was never paid off and forgiven")
	}
	for d := 0; d < 2*DaysPerYear+2; d++ {
		w.DayOffset++
		w.justiceDay()
	}
	if len(w.recordOf(thief.ID)) != 0 || !strings.Contains(w.recordWords(thief), "behind them") {
		t.Fatal("the record wasn't spent after two quiet years")
	}
	// shunned, someone may leave
	other := villager(w, victim, thief)
	w.Records[other.ID] = []*Conviction{{Day: w.dayIndex(), Crime: "theft"}}
	for _, o := range w.Actors {
		if o.NPC != nil && o != other {
			o.NPC.R(other.ID).Aff, o.NPC.R(other.ID).Respect = -60, -60
		}
	}
	for d := 0; d < 400 && !other.Removed; d++ {
		w.DayOffset++
		w.Records[other.ID][0].Day = w.dayIndex()
		w.justiceDay()
	}
	if !other.Removed || other.NPC.Away == "" {
		t.Fatal("someone the whole village shuns never left")
	}
	// the thrice-caught are sent over the hills
	third := villager(w, victim, thief, other)
	w.Records[third.ID] = []*Conviction{{Day: w.dayIndex(), Crime: "theft"}, {Day: w.dayIndex(), Crime: "theft"}}
	h3 := w.summon(third, victim.ID, "theft", 1, true, 2, 0)
	w.decide(h3)
	if !third.Removed || !strings.Contains(h3.Outcome, "over the hills") {
		t.Fatalf("a third offence: %s", h3.Outcome)
	}
	// you make good
	p := w.Player
	victim.NPC.Remember(w, MemTheft, p.ID, 0.8, "stole from me")
	m := victim.NPC.RecallAbout(p.ID, MemTheft)
	p.Coins = 20
	a0 := victim.NPC.R(p.ID).Aff
	w.MakeGood(victim, m)
	if m.Str != 0 || victim.NPC.R(p.ID).Aff <= a0 || p.Coins != 10 {
		t.Fatal("making good didn't take")
	}
}
