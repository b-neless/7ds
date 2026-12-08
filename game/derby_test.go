package game

import (
	"strings"
	"testing"
)

func toDerby(w *World, hour float64) {
	atSeason(w, derbySeason)
	for w.SeasonDay() != derbyDay {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + hour*60
}

func TestFishWeights(t *testing.T) {
	for oz, want := range map[int]string{3: "3 oz", 16: "1 lb", 52: "3 lb 4 oz"} {
		if got := weightStr(oz); got != want {
			t.Errorf("weightStr(%d) = %q, want %q", oz, got, want)
		}
	}
	if got := fishDesc(IEel, 20); got != "an eel of 1 lb 4 oz" {
		t.Errorf("fishDesc: %q", got)
	}
	w := newTestWorld(t)
	for i := 0; i < 200; i++ {
		s, f := w.fishWeight(ISalmon), w.fishWeight(IFish)
		if s < 35 || s > 560 || f < 2 || f > 150 {
			t.Fatalf("salmon %d oz, trout %d oz", s, f)
		}
	}
}

// Derby day: Wen's table goes up by the water, villagers fish from their
// pegs, the player enters and lands a monster, and at two bells it is
// weighed and wins the purse. Next day it's all gone.
func TestWendDerby(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	toDerby(w, 6.4)
	if !strings.Contains(strings.Join(w.crierNews(), " "), "Wend Derby") {
		t.Fatal("the crier doesn't cry the derby")
	}
	host := w.derbyHost()
	if host == nil || host.Name != "Wen Lo" {
		t.Fatalf("derby host %v", host)
	}
	fishing, running := map[string]bool{}, false
	for w.Hour() < 13.5 {
		w.Weather.Rain, w.Weather.Snow = 0, 0 // (a fair day for it: the test's of the derby, not the weather)
		runMinutes(w, 1)
		for _, a := range w.Actors {
			if a.NPC == nil || a.NPC.Act == nil {
				continue
			}
			switch a.NPC.Act.Label {
			case "fishing in the derby":
				fishing[a.Name] = true
			case "running the derby":
				running = running || a == host
			}
		}
	}
	d := w.derby
	if d == nil || d.table == nil {
		t.Fatal("no weighing table")
	}
	if !running || len(fishing) < 2 {
		for _, a := range d.entrants {
			if a != nil && a.NPC != nil {
				lbl := ""
				if a.NPC.Act != nil {
					lbl = a.NPC.Act.Label
				}
				t.Logf("entrant %s: %q map %s sleeping %v", a.Name, lbl, a.Map.ID, a.Sleeping)
			}
		}
		t.Fatalf("host running it %v, fishing %v (entrants %d, pegs %d)", running, fishing, len(d.entrants), len(d.spots))
	}
	if who, _, oz := w.derbyLeader(); who == nil || oz == 0 {
		t.Fatal("nobody caught anything all morning")
	}
	p.Coins = 100
	if msg := w.EnterDerby(host); !strings.Contains(msg, "slate") || p.Coins != 100-derbyFee {
		t.Fatalf("entering: %q, coins %d", msg, p.Coins)
	}
	w.Teleport(p, w.Over, d.table.X+TS, d.table.Y+TS)
	w.derbyCatch(p, ILegendPike, w.fishWeight(ILegendPike))
	p.Inv.Add(ILegendPike, 1)
	if p.P.DerbyBest < 560 {
		t.Fatalf("the Old King weighed %d oz", p.P.DerbyBest)
	}
	coins := p.Coins
	for w.Hour() < derbyTo+0.1 {
		runMinutes(w, 1)
	}
	if !d.judged || p.P.DerbyWins != 1 || p.Coins <= coins {
		t.Fatalf("weigh-in: judged %v wins %d coins %d->%d", d.judged, p.P.DerbyWins, coins, p.Coins)
	}
	found := false
	for _, m := range w.pendingMsgs {
		found = found || m[0] == "The Wend Derby" && strings.Contains(m[1], "The purse is yours")
	}
	if !found {
		t.Fatalf("no weigh-in result: %v", w.pendingMsgs)
	}
	runMinutes(w, 70)
	if d.table != nil {
		t.Fatal("the table's still up")
	}
	runMinutes(w, 24*60)
	if w.derby != nil {
		t.Fatal("derby state left over")
	}
}

// Your fish only counts if you're at the table with it.
func TestDerbyWeighInRules(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	toDerby(w, 13.8)
	p.Coins = 50
	w.EnterDerby(w.derbyHost())
	p.P.DerbyBest, p.P.DerbyFish = 200, ISalmon // landed, then eaten
	w.Teleport(p, w.Over, w.derby.table.X, w.derby.table.Y+TS)
	for w.Hour() < derbyTo+0.1 {
		runMinutes(w, 1)
	}
	if p.P.DerbyWins != 0 {
		t.Fatal("won without the fish to show")
	}
	got := ""
	for _, m := range w.pendingMsgs {
		got += m[1]
	}
	if !strings.Contains(got, "no salmon left") && !strings.Contains(got, "nothing worth") {
		t.Fatalf("weigh-in note: %q", got)
	}
}

func TestDerbyOnTheCalendar(t *testing.T) {
	w := newTestWorld(t)
	atSeason(w, derbySeason)
	if rows := w.calendarRows(); !strings.Contains(strings.Join(rows[derbyDay-1].notes, ","), "Wend Derby") {
		t.Fatalf("calendar day %d: %v", derbyDay, rows[derbyDay-1].notes)
	}
}
