package game

import (
	"strings"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

func TestDayBehindYou(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	w.snapDay()
	if got := w.daySummary(); len(got) != 1 || !strings.Contains(got[0], "quiet") {
		t.Fatalf("nothing happened, yet: %v", got)
	}
	p.Coins += 30
	logCatch(p, IFish, 2)
	logCatch(p, IBugMoth, 1)
	p.P.GrowSkill("cooking", 2)
	hettie := w.ByName["Hettie Crumb"]
	hettie.NPC.R(p.ID).Aff += 6
	all := strings.Join(w.daySummary(), "|")
	for _, want := range []string{"30 gold better", "Fish caught: 2", "Insects netted: 1", "cooking +", "1 person is warmer"} {
		if !strings.Contains(all, want) {
			t.Fatalf("summary missing %q: %s", want, all)
		}
	}
	// sleeping through to morning shows it, then starts a fresh day
	var bed *Object
	for _, o := range w.Maps["kettle_up"].Objects {
		if o.Kind == OBed && w.mayUseBed(p, o) {
			bed = o
		}
	}
	if bed == nil {
		for _, m := range w.Maps {
			for _, o := range m.Objects {
				if o.Kind == OBed && bed == nil {
					bed = o
				}
			}
		}
	}
	sm := &SleepMenu{Bed: bed}
	g.UI.open(sm)
	g.In = &e.Input{}
	g.In.SetAction(e.AConfirm, true)
	if !sm.Update(g) || g.skipTo == 0 {
		t.Fatal("couldn't go to sleep")
	}
	w.Clock = g.skipTo
	g.skipDone()
	ds, ok := g.UI.top().(*DaySummaryMenu)
	if !ok || !strings.Contains(strings.Join(ds.Lines, "|"), "Fish caught: 2") {
		t.Fatal("no summary on waking")
	}
	if got := w.daySummary(); len(got) != 1 {
		t.Fatalf("the new day already has a summary: %v", got)
	}
}
