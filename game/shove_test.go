package game

import (
	"strings"
	"testing"
)

// The Shield Shove (LIFE §45) is a real contest of strength and wind:
// the smith holds it; two meet shield to shield in the chalk circle and
// whoever is driven out loses. You push by holding your shield up and
// pressing into them: do that and you drive a villager out; stand there
// with your shield down and you're driven out yourself. The forge's
// shield goes back after.
func TestShieldShove(t *testing.T) {
	w := newTestWorld(t)
	d := tourneyDefOf("shove")
	if d == nil || d.Season != 3 {
		t.Fatal("no winter shove")
	}
	w.announceTourney(d, w.dayIndex()+1)
	tt := w.tourneyFor("shove", w.dayIndex()+1)
	if org := w.tOrg(tt); org == nil || org.NPC.Role != RoleSmith {
		t.Fatal("the smith doesn't hold it")
	}
	p := w.Player
	p.Coins = 20
	p.P.Vigor = 70
	if msg := w.Register(tt); !tt.entered(p.ID) {
		t.Fatalf("couldn't enter: %s", msg)
	}
	for _, a := range w.Actors {
		if len(tt.Entrants) >= 4 {
			break
		}
		if a.NPC != nil && a.Kind == KNPC && !tt.entered(a.ID) && w.eligible(tt, a) == "" && a != w.tOrg(tt) && a.NPC.Age < 50 {
			tt.Entrants = append(tt.Entrants, a.ID)
		}
	}
	for w.dayIndex() < tt.Day || w.Hour() < d.Hour-0.3 {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		runMinutes(w, 10)
	}
	for i := 0; i < 60 && tt.State == 0; i++ {
		runMinutes(w, 1)
	}
	pushed := 0 // your matches: 0 push hard, 1 stand idle
	results := map[int]string{}
	for i := 0; i < 4000 && tt.State == 1; i++ {
		m := tt.match()
		if m == nil || (m.A != p.ID && m.B != p.ID) {
			runMinutes(w, 0.25)
			continue
		}
		side := 0
		if m.B == p.ID {
			side = 1
		}
		if tt.FightAt == 0 {
			x, y := w.ringSpot(side)
			w.Teleport(p, w.Over, x, y)
			runMinutes(w, 0.25)
			continue
		}
		if w.shove == nil {
			runMinutes(w, 0.1)
			continue
		}
		if p.P.Equip[SlotOff] != IWoodShield {
			t.Fatal("not handed a shield")
		}
		// shove: hard the first time, idle the second
		mine := pushed
		for k := 0; k < 30000 && w.shove != nil && !m.Done; k++ {
			foe := w.actorByID(m.A)
			if foe == p {
				foe = w.actorByID(m.B)
			}
			if mine == 0 {
				p.Cb.Block, p.Moving = true, true
				p.FaceToward(foe.X, foe.Y)
				p.St = p.MaxSt
			} else {
				p.Cb.Block, p.Moving = false, false
			}
			w.Step(tick)
		}
		results[mine] = m.How
		if m.Win == p.ID && mine == 1 || m.Win != p.ID && mine == 0 {
			t.Fatalf("shove %d went the wrong way: %s won (%s)", mine, w.actorByID(m.Win).Name, m.How)
		}
		pushed++
		if pushed == 2 {
			break
		}
	}
	if !strings.Contains(results[0], "pushed out") {
		t.Fatalf("you didn't drive them out: %q", results[0])
	}
	if pushed > 1 && !strings.Contains(results[1], "pushed out") {
		t.Fatalf("standing idle didn't see you driven out: %q", results[1])
	}
	for i := 0; i < 300 && tt.State == 1; i++ {
		runMinutes(w, 1)
	}
	if tt.State != 2 || tt.ChampName == "" {
		t.Fatalf("no champion: %s", strings.Join(w.bracketLines(tt), "; "))
	}
	t.Log(strings.Join(w.bracketLines(tt), "; "))
	npcShoves := 0
	for _, m := range tt.Matches {
		if m.A != p.ID && m.B != p.ID && (strings.Contains(m.How, "pushed out") || strings.Contains(m.How, "time was called")) {
			npcShoves++
		}
	}
	if npcShoves == 0 {
		t.Fatal("no villagers shoved each other")
	}
	if p.P.Equip[SlotOff] == IWoodShield || p.Inv.Count(IWoodShield) > 0 {
		t.Fatal("the forge's shield wasn't given back")
	}
	if w.shove != nil {
		t.Fatal("still shoving")
	}
}

// A blow in the shove puts the striker out.
func TestShoveNoStriking(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	var foe *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !isChild(a) {
			foe = a
			break
		}
	}
	tt := &Tourney{Key: "shove", Day: w.dayIndex(), Year: w.Year(), State: 1, Entrants: []int{p.ID, foe.ID},
		Matches: []*TMatch{{Round: 1, A: p.ID, B: foe.ID}}, Cur: 1}
	w.Tourneys = append(w.Tourneys, tt)
	cx, cy := ringCentre()
	w.Teleport(p, w.Over, cx-20, cy)
	w.Teleport(foe, w.Over, cx+20, cy)
	w.startShove(tt, tt.Matches[0], 0)
	if w.shove == nil || p.Cb.Spar != foe {
		t.Fatal("the shove didn't start")
	}
	w.Damage(p, foe, 5, 1, 0, 50, false)
	m := tt.Matches[0]
	if !m.Done || m.Win != foe.ID || !strings.Contains(tt.outWhy(p.ID), "struck in the shove") {
		t.Fatalf("a blow in the shove wasn't a foul: done %v, how %q, out %q", m.Done, m.How, tt.outWhy(p.ID))
	}
	if w.shove != nil {
		t.Fatal("still shoving after the foul")
	}
}
