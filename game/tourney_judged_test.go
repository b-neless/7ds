package game

import (
	"strings"
	"testing"
)

// contestDay: a contest announced for tomorrow, the player entered, run
// to the player's turn (dry weather).
func contestDay(t *testing.T, key string) (*World, *Tourney) {
	t.Helper()
	w := newTestWorld(t)
	d := tourneyDefOf(key)
	w.announceTourney(d, w.dayIndex()+1)
	tt := w.tourneyFor(key, w.dayIndex()+1)
	p := w.Player
	p.Coins = 50
	w.dancesOf(p)["reel"] = 0.6
	p.Inv.Add(ILute, 1)
	if msg := w.Register(tt); !tt.entered(p.ID) {
		t.Fatalf("couldn't enter %s: %s", key, msg)
	}
	pm, px, py := w.presentSpot(tt)
	for i := 0; i < 3*24*60 && w.judgedTurn(p, d.Judged) == nil && tt.State < 2; i++ {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		runMinutes(w, 1)
		if tt.State == 1 {
			w.Teleport(p, pm, px, py+TS)
		}
	}
	if w.judgedTurn(p, d.Judged) == nil {
		t.Fatalf("your turn never came at %s: %s", key, strings.Join(w.bracketLines(tt), "; "))
	}
	return w, tt
}

func finishContest(w *World, tt *Tourney) {
	for i := 0; i < 8*60 && tt.State < 2; i++ {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		runMinutes(w, 1)
	}
}

// The Craft Fair: villagers show real work from their trades and are
// marked; you show the judge something you made; the best marks win the
// purse.
func TestCraftFair(t *testing.T) {
	w, tt := contestDay(t, "craftfair")
	p := w.Player
	p.Inv.Add(IPracticeSword, 1)
	if msg := w.ShowCraft(IPracticeSword); !strings.Contains(msg, "marks it") {
		t.Fatalf("the judge didn't mark it: %q", msg)
	}
	if p.Inv.Count(IPracticeSword) != 1 {
		t.Fatal("you should keep what you showed")
	}
	finishContest(w, tt)
	if tt.State != 2 || tt.ChampName == "" {
		t.Fatalf("no winner: %s", strings.Join(w.bracketLines(tt), "; "))
	}
	marked := 0
	for _, m := range tt.Matches {
		if m.How == "marked" && m.Score > 0 && m.What != "" {
			marked++
		}
	}
	if marked < 2 {
		t.Fatal("fewer than two entries were judged")
	}
	if tt.Gold+tt.Fees != 0 {
		t.Fatal("the purse wasn't paid")
	}
}

// The Dancing Contest: on your turn, the dance you dance is what's marked.
func TestDancingContest(t *testing.T) {
	w, tt := contestDay(t, "dancing")
	p := w.Player
	msg := w.Dance(p, "reel")
	if !strings.Contains(msg, "judge marks") {
		t.Fatalf("the dance wasn't judged: %q", msg)
	}
	finishContest(w, tt)
	if tt.State != 2 {
		t.Fatal("the contest didn't finish")
	}
}

// The Minstrels' Contest: the stage tune is your entry.
func TestMinstrelsContest(t *testing.T) {
	w, tt := contestDay(t, "minstrels")
	p := w.Player
	p.Inv.Add(ILute, 1)
	var stage *Object
	if b := w.BuildingByKind(BTavern); b != nil {
		stage = w.objIn(b, OStage)
	}
	if stage == nil {
		t.Fatal("no stage")
	}
	if a := w.stageAction(p, stage); a != "Play for the judge" {
		t.Fatalf("the stage doesn't offer your turn: %q", a)
	}
	m := &PerformMenu{Stage: stage}
	for i := 0; i < performNotes; i++ {
		m.strike(w, 0.5)
	}
	if !strings.Contains(m.msg, "marks it") {
		t.Fatalf("the tune wasn't judged: %q", m.msg)
	}
	finishContest(w, tt)
	if tt.State != 2 {
		t.Fatal("the contest didn't finish")
	}
}

// Organising your own: your coins go in the purse, the notice goes up in
// your name and villagers register; you can't enter it; if you don't come
// to open it, it's called off and your money comes back.
func TestOrganiseYourOwn(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	p.Coins = 100
	d := tourneyDefOf("wrestling")
	msg := w.OrganiseTourney(d, 3, 40, 2)
	if !strings.HasPrefix(msg, "Your ") || p.Coins != 60 {
		t.Fatalf("not organised: %q, coins %d", msg, p.Coins)
	}
	var tt *Tourney
	for _, x := range w.Tourneys {
		if x.OrgID == p.ID {
			tt = x
		}
	}
	if tt == nil || tt.fee() != 2 || tt.Gold != 40 {
		t.Fatal("the competition isn't as you set it")
	}
	posted := false
	for _, n := range w.Notices {
		if strings.Contains(n, p.Name+"'s wrestling") {
			posted = true
		}
	}
	if !posted {
		t.Fatal("no notice in your name")
	}
	if m := w.Register(tt); !strings.Contains(m, "running it") {
		t.Fatal("you could enter your own")
	}
	if w.OrganiseTourney(d, 5, 10, 2) == "" || len(w.Tourneys) > 0 && p.Coins != 60 {
		t.Fatal("a second one shouldn't be allowed while the first is pending")
	}
	// stay away: called off, money back
	w.Teleport(p, w.Over, 20*TS, 20*TS)
	for w.dayIndex() < tt.Day || w.Hour() < d.Hour+1.2 {
		runMinutes(w, 10)
	}
	if tt.State != 3 {
		t.Fatal("not called off when you didn't come")
	}
	if p.Coins != 100 {
		t.Fatalf("your purse didn't come back: %d", p.Coins)
	}

	// this time, be there
	w2 := newTestWorld(t)
	p2 := w2.Player
	p2.Coins = 100
	w2.OrganiseTourney(d, 2, 30, 1)
	var t2 *Tourney
	for _, x := range w2.Tourneys {
		if x.OrgID == p2.ID {
			t2 = x
		}
	}
	_, vx, vy, _ := w2.venue(t2)
	for w2.dayIndex() < t2.Day || w2.Hour() < d.Hour+7 {
		w2.Weather.Kind, w2.Weather.Rain = WClear, 0
		if w2.dayIndex() == t2.Day && w2.Hour() > d.Hour-1 {
			w2.Teleport(p2, w2.Over, vx, vy+3*TS)
		}
		runMinutes(w2, 5)
		if t2.State >= 2 {
			break
		}
	}
	if t2.State != 2 || t2.ChampName == "" {
		t.Fatalf("your competition didn't run (state %d): %s", t2.State, strings.Join(w2.bracketLines(t2), "; "))
	}
}
