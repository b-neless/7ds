package game

import (
	"strings"
	"testing"
)

// A loss brings a low that lasts days and lifts; while it's heavy the
// person keeps to home, eats less, says so when asked, and their friends
// call on them. People can ask to be left alone; respecting that is
// thanked, pushing is resented.
func TestLowMoodsAndBoundaries(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	var a, friend *Actor
	for _, x := range w.Actors {
		if x.NPC != nil && x.Kind == KNPC && x.NPC.Role != RoleChild && x.NPC.Role != RoleWarden && !x.Removed {
			if a == nil {
				a = x
			} else if x.NPC.Home != a.NPC.Home && friend == nil {
				friend = x
			}
		}
	}
	n := a.NPC
	n.Rel[friend.ID] = &Rel{Aff: 60}
	friend.NPC.Rel[a.ID] = &Rel{Aff: 60}
	// a loss
	n.Remember(w, MemGrief, 0, 1, "lost my brother")
	if n.Low < 0.8 {
		t.Fatalf("no lasting low after a loss: %.2f", n.Low)
	}
	if l := w.lowLine(a); !strings.Contains(l, "since I lost my brother") {
		t.Fatalf("asked how they are: %q", l)
	}
	ox, oy := w.openMeadow(50, 40, 6, 4)
	px, py := tileCenter(ox+1, oy+1)
	w.Teleport(a, w.Over, px, py)
	w.Teleport(friend, w.Over, px+3*TS, py)
	a.Sleeping, friend.Sleeping = false, false
	if w.lowFriend(friend) != a {
		t.Fatal("their friend doesn't think to call")
	}
	// it shows: staying in, less appetite, less from pastimes
	n.Needs[NHunger] = 80
	before := n.Needs[NHunger]
	w.updateNeeds(a, 60)
	lowAte := before - n.Needs[NHunger]
	n.Low = 0
	n.Needs[NHunger] = 80
	w.updateNeeds(a, 60)
	if fine := 80 - n.Needs[NHunger]; lowAte >= fine {
		t.Fatalf("appetite unchanged by grief: %.2f vs %.2f", lowAte, fine)
	}
	homeAt := func(low float64) int {
		n.Low = low
		home := 0
		for i := 0; i < 200; i++ {
			if act := w.planLeisure(a); act != nil && act.Kind == ActGoHome {
				home++
			}
		}
		return home
	}
	if lo, ok := homeAt(0.9), homeAt(0); lo <= ok+20 {
		t.Fatalf("low kept home %d of 200, fine %d", lo, ok)
	}
	// it lifts, faster with company
	n.Low = 0.9
	for d := 0; d < 40; d++ {
		w.moodDay()
	}
	if n.Low > 0.1 {
		t.Fatalf("still low after forty days: %.2f", n.Low)
	}
	// a person asks for space
	n.Low = 0.9
	n.Rel[p.ID] = &Rel{Aff: 20, Fam: 30}
	l, end := w.boundary(a, IFamily)
	if l == "" || end {
		t.Fatalf("low, and someone not close asking about family: %q", l)
	}
	if l, _ := w.boundary(a, ITrade); l != "" {
		t.Fatalf("won't even trade: %q", l)
	}
	// pushing
	aff := n.Rel[p.ID].Aff
	w.boundary(a, IFamily)
	_, end = w.boundary(a, IMood)
	_, end2 := w.boundary(a, IAboutMe)
	if !(end || end2) || n.Rel[p.ID].Aff >= aff {
		t.Fatal("kept pushing without consequence")
	}
	// respecting it
	n.spaceT, n.spacePush = w.Clock-90, 0
	n.Low = 0
	if th := w.spaceThanks(a, IMood); th == "" {
		t.Fatal("no thanks for leaving them be")
	}
	// a hug, declined, and declined again
	n.Rel[p.ID] = &Rel{Aff: 25, Fam: 40}
	if r := w.OfferHug(a); !strings.Contains(r, "rather not") && !strings.Contains(r, "not one for") {
		t.Fatalf("hug from an acquaintance accepted: %q", r)
	}
	aff = n.Rel[p.ID].Aff
	w.OfferHug(a)
	if n.Rel[p.ID].Aff >= aff {
		t.Fatal("asking again after a no cost nothing")
	}
	// a reserved stranger keeps their love life to themselves
	n.Low, n.spaceT, n.spacePush = 0, 0, 0
	n.Tr.Social = 0.2
	n.Rel[p.ID] = &Rel{Fam: 2}
	if l, _ := w.boundary(a, IRomance); l == "" {
		t.Fatal("a reserved stranger talked about their love life")
	}
	n.spaceT = 0
	if l, _ := w.boundary(a, IWherePlace); l != "" {
		t.Fatalf("a stranger wouldn't give directions: %q", l)
	}
	// pride
	n.Remember(w, MemQuestDone, 0, 0.9, "achieved: finished my apprenticeship")
	if n.Bright < 0.6 || !strings.Contains(w.moodTalk(a), "apprenticeship") {
		t.Fatalf("no pride: %.2f %q", n.Bright, w.moodTalk(a))
	}
}
