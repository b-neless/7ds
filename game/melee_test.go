package game

import (
	"strings"
	"testing"
)

// The Bloomtide Mêlée (LIFE §45) is a real team battle: the entrants are
// drawn into two sides (the odd one over sits it out, fee back), they line
// up on their sides of the ring with wooden swords, and everyone fights at
// once; villagers take foes from the other side and turn on whoever hits
// them; whoever yields or goes down is out; the side left standing wins,
// the purse goes to the one of them who put the most out, and the whole
// winning side is honoured.
func TestBloomtideMelee(t *testing.T) {
	w := newTestWorld(t)
	d := tourneyDefOf("melee")
	if d == nil || d.Season != 0 {
		t.Fatal("no spring mêlée")
	}
	w.announceTourney(d, w.dayIndex()+1)
	tt := w.tourneyFor("melee", w.dayIndex()+1)
	if org := w.tOrg(tt); org == nil || org.NPC.Role != RoleWarden {
		t.Fatal("the Wardens don't hold it")
	}
	p := w.Player
	p.Coins = 20
	if msg := w.Register(tt); !tt.entered(p.ID) {
		t.Fatalf("couldn't enter: %s", msg)
	}
	for _, a := range w.Actors {
		if len(tt.Entrants) >= 7 {
			break
		}
		if a.NPC != nil && a.Kind == KNPC && !tt.entered(a.ID) && w.eligible(tt, a) == "" && a != w.tOrg(tt) && a.NPC.Age < 50 {
			tt.Entrants = append(tt.Entrants, a.ID)
			a.Coins -= tt.fee()
			tt.Fees += tt.fee()
		}
	}
	if len(tt.Entrants) != 7 {
		t.Skipf("only %d could enter", len(tt.Entrants))
	}
	for w.dayIndex() < tt.Day || w.Hour() < d.Hour-0.3 {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		runMinutes(w, 10)
	}
	for i := 0; i < 40 && w.melee == nil && tt.State <= 1; i++ {
		runMinutes(w, 1)
	}
	ms := w.melee
	if ms == nil {
		t.Fatalf("the sides were never called (state %d)", tt.State)
	}
	n := len(tt.Matches)
	if len(ms.side) != n-n%2 {
		t.Fatalf("%d fighting of %d drawn", len(ms.side), n)
	}
	sat := 0
	for _, m := range tt.Matches {
		if strings.Contains(m.How, "odd one over") {
			sat++
		}
	}
	if sat != n%2 {
		t.Fatal("the odd one over didn't sit it out")
	}
	if _, in := ms.side[p.ID]; in && p.P.Weapon != IPracticeSword {
		t.Fatal("not handed a wooden sword")
	}
	// into the ring
	mySide, inIt := ms.side[p.ID]
	if inIt {
		x, y := meleeSpot(mySide, 0)
		w.Teleport(p, w.Over, x, y)
	}
	for i := 0; i < 60 && !ms.started; i++ {
		runMinutes(w, 1)
	}
	if !ms.started {
		t.Fatal("the mêlée never began")
	}
	// villagers set on the other side
	engaged := 0
	for id, s := range ms.side {
		a := w.actorByID(id)
		if a.NPC != nil && a.Cb.Spar != nil {
			if os, ok := ms.side[a.Cb.Spar.ID]; !ok || os == s {
				t.Fatalf("%s is set on their own side", a.Name)
			}
			engaged++
		}
	}
	if engaged == 0 {
		t.Fatal("no villager took a foe")
	}
	// fight: you strike your foe as the fight moves
	hurt := false
	for i := 0; i < 2400 && w.melee == ms; i++ {
		if f := p.Cb.Spar; inIt && f != nil && ms.out[p.ID] == "" {
			if dist(p.X, p.Y, f.X, f.Y) > 24 {
				p.X, p.Y = f.X-20, f.Y
			}
			if i%20 == 0 {
				p.AimX, p.AimY = 1, 0
				p.Dir = DirRight
				p.Cb.Hit = map[*Actor]bool{}
				w.meleeSweep(p, w.weaponOf(p), false)
			}
		}
		for id := range ms.side {
			if a := w.actorByID(id); a != nil && a.HP < a.MaxHP*0.8 {
				hurt = true
			}
		}
		w.Step(tick * 10)
	}
	for i := 0; i < 60 && tt.State == 1; i++ {
		runMinutes(w, 1)
	}
	if !hurt {
		t.Fatal("nobody landed a blow")
	}
	if tt.State != 2 || tt.ChampName == "" {
		t.Fatalf("no winner: %s", strings.Join(w.bracketLines(tt), "; "))
	}
	t.Log(strings.Join(w.bracketLines(tt), "; "))
	won, lost := 0, 0
	var champSide = -1
	for _, m := range tt.Matches {
		switch m.How {
		case "marked":
			won++
			if m.A == tt.Champion {
				champSide = ms.side[m.A]
			}
		case "on the losing side":
			lost++
			if !tt.isOut(m.A) {
				t.Fatal("a loser isn't out")
			}
		}
	}
	if won == 0 || lost == 0 || won+lost != len(ms.side) || champSide < 0 {
		t.Fatalf("sides not decided: %d won, %d lost, champion's side %d", won, lost, champSide)
	}
	outs := 0
	for _, why := range ms.out {
		if why == "yielded" || why == "went down" {
			outs++
		}
	}
	if outs < 3 {
		t.Fatalf("only %d put out by a blow", outs)
	}
	if inIt && ms.side[p.ID] == champSide {
		found := false
		for _, h := range p.P.Honours {
			found = found || strings.Contains(h, "Bloomtide Mêlée")
		}
		if !found {
			t.Fatal("you fought on the winning side and weren't honoured")
		}
	}
	if p.Inv.Count(IPracticeSword) > 0 && tt.Lent {
		t.Fatal("the wooden sword wasn't taken back")
	}
	for id := range ms.side {
		if a := w.actorByID(id); a != nil && a.Cb.Spar != nil {
			t.Fatalf("%s is still fighting", a.Name)
		}
	}
}

// In the mêlée a blow at your own side, or with a real weapon, puts you
// out; the one you strike turns on you.
func TestMeleeRules(t *testing.T) {
	w := newTestWorld(t)
	d := tourneyDefOf("melee")
	tt := &Tourney{Key: "melee", Day: w.dayIndex(), Year: w.Year(), State: 1}
	w.Tourneys = append(w.Tourneys, tt)
	_ = d
	p := w.Player
	var npcs []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !isChild(a) && len(npcs) < 3 {
			npcs = append(npcs, a)
		}
	}
	mk := func() *meleeState {
		ms := &meleeState{key: "melee", started: true, side: map[int]int{p.ID: 0, npcs[0].ID: 0, npcs[1].ID: 1, npcs[2].ID: 1}, out: map[int]string{}, kills: map[int]int{}}
		w.melee = ms
		return ms
	}
	p.Inv.Add(IPracticeSword, 1)
	p.P.Weapon = IPracticeSword
	ms := mk()
	w.meleeStruck(p, npcs[1])
	if ms.out[p.ID] != "" || npcs[1].Cb.Spar != p || p.Cb.Spar != npcs[1] {
		t.Fatal("the one struck didn't turn on you")
	}
	w.meleeStruck(p, npcs[0])
	if ms.out[p.ID] != "struck their own side" {
		t.Fatalf("a blow at your own side: %q", ms.out[p.ID])
	}
	ms = mk()
	p.Inv.Add(ISword, 1)
	p.P.Weapon = ISword
	w.meleeStruck(p, npcs[2])
	if ms.out[p.ID] != "struck with a real weapon" {
		t.Fatalf("a real weapon: %q", ms.out[p.ID])
	}
	w.melee = nil
	// five drawn: the last lot sits it out, fee back
	var five []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !isChild(a) && w.eligible(tt, a) == "" && len(five) < 5 {
			five = append(five, a)
		}
	}
	tt.Matches = nil
	for _, a := range five {
		tt.Matches = append(tt.Matches, &TMatch{Round: 1, A: a.ID})
	}
	last := five[4]
	coins := last.Coins
	w.callMelee(tt)
	if w.melee == nil || len(w.melee.side) != 4 || !tt.isOut(last.ID) || last.Coins != coins+tt.fee() {
		t.Fatal("the odd one over didn't sit it out with their fee back")
	}
	w.melee = nil
}
