package game

import (
	"strings"
	"testing"
)

func runFrames(g *Game, n int) {
	for i := 0; i < n; i++ {
		g.Update()
	}
}

// Double and four-times speed run the whole world faster while you play,
// and drop back to normal for danger.
func TestFastForward(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	w.Teleport(p, w.Over, tileCenterX(60), tileCenterY(45))
	c0 := w.Clock
	runFrames(g, 120)
	normal := w.Clock - c0
	g.beginWatch()
	g.FastMult = 4
	c1 := w.Clock
	runFrames(g, 120)
	fast := w.Clock - c1
	if fast < normal*3.5 {
		t.Fatalf("four times speed ran %.1f minutes to normal's %.1f", fast, normal)
	}
	w.SpawnWolf(w.Over, p.X+80, p.Y, false, false, false)
	runFrames(g, 2)
	if g.FastMult != 1 {
		t.Fatal("still sped up with a wolf beside you")
	}
}

// Waiting stops for what needs you: an appointment within the hour, news
// in the family; and it doesn't if you've said not to.
func TestPassTimeInterruptions(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	w.Clock = float64(w.Day()-1)*1440 + 9*60
	h := w.ByName["Hettie Crumb"]
	w.Meetings = append(w.Meetings, &Meeting{Who: h.ID, Place: "the well", Day: w.dayIndex(), Hour: 14, State: meetPending})
	g.PassTime(w.Clock+10*60, "waiting", nil)
	for i := 0; i < 2000 && g.skipTo != 0; i++ {
		g.Update()
	}
	if g.skipTo != 0 {
		t.Fatal("still waiting")
	}
	if hr := w.Hour(); hr < 12.9 || hr > 13.5 {
		t.Fatalf("waiting stopped at %.2f, not an hour before the meeting", hr)
	}
	// turned off: it runs on past
	g.Set.NoInterrupt = map[string]bool{"appointments": true}
	g.PassTime(w.Clock+3*60, "waiting", nil)
	runFrames(g, 2000)
	if w.Hour() < 15.5 {
		t.Fatal("an interruption you'd turned off still stopped you")
	}
	g.Set.NoInterrupt = nil
	// a death in the family
	var sp *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleFarmer && !a.NPC.Dead {
			sp = a
			break
		}
	}
	p.P.Spouse = sp.ID
	g.PassTime(w.Clock+5*60, "waiting", nil)
	runFrames(g, 30)
	w.KillActor(sp, "a fall", nil)
	runFrames(g, 200)
	if g.skipTo != 0 {
		t.Fatal("news in the family didn't stop the waiting")
	}
}

// Keeping at it for days: the world really goes on; you eat your own food
// and sleep in your bed; practice makes a difference; and it stops when
// the food and money run out.
func TestLongTermRoutine(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	p.Inv.Add(IBread, 6)
	p.P.RentDays = 5
	foods := func() int {
		n := 0
		for id, c := range p.Inv.Items {
			if it := Items[id]; it != nil && it.Cat == CatFood {
				n += c
			}
		}
		return n
	}
	food0 := foods()
	vig := p.P.Vigor
	day := w.Day()
	if msg := g.StartRoutine("train", 2); msg != "" {
		t.Fatal(msg)
	}
	reports := ""
	for i := 0; i < 60000 && g.routine != nil; i++ {
		g.Update()
		if g.routine == nil && strings.HasPrefix(g.routineReport, "Stopped: Danger") {
			reports += g.routineReport + " "
			// a wolf or a bandit came by: deal with it (here, by fiat) and go back to it
			for _, b := range w.Actors {
				if !b.Removed && b.Map == p.Map && dist(p.X, p.Y, b.X, b.Y) <= 20*TS && (b.Mon != nil || b.Kind == KBandit || b.Wild != nil) {
					b.Removed = true
				}
			}
			if left := day + 2 - w.Day(); left > 0 {
				if msg := g.StartRoutine("train", left); msg != "" {
					t.Fatal(msg)
				}
			}
		}
	}
	reports += g.routineReport
	if g.routine != nil {
		t.Fatal("the routine never finished")
	}
	if w.Day() < day+2 {
		t.Logf("report %q", g.routineReport)
		t.Fatal("the days didn't pass")
	}
	if p.P.Vigor <= vig {
		t.Fatal("two days at the yard did nothing")
	}
	if foods() >= food0 || !strings.Contains(reports, "meal") {
		t.Fatalf("you never ate: %q (hunger %.0f)", reports, p.P.Needs.Hunger)
	}
	if p.P.Needs.Hunger <= 0 || p.HP <= 1 {
		t.Fatal("you starved at it")
	}
	if !strings.Contains(reports, "kept at it") || !strings.Contains(reports, "sleep") {
		t.Fatalf("no account of the days: %q", reports)
	}
	// no food and no money: it stops
	g2 := newTestGame(t)
	w2 := g2.W
	p2 := w2.Player
	for id := range p2.Inv.Items {
		if it := Items[id]; it != nil && it.Cat == CatFood {
			p2.Inv.Items[id] = 0
		}
	}
	p2.Coins = 0
	day2 := w2.Day()
	g2.StartRoutine("train", 3)
	for i := 0; i < 60000 && g2.routine != nil; i++ {
		g2.Update()
		if g2.routine == nil && strings.HasPrefix(g2.routineReport, "Stopped: Danger") {
			for _, b := range w2.Actors {
				if !b.Removed && b.Map == p2.Map && dist(p2.X, p2.Y, b.X, b.Y) <= 12*TS && (b.Mon != nil || b.Kind == KBandit || b.Wild != nil) {
					b.Removed = true
				}
			}
			g2.StartRoutine("train", max(1, day2+3-w2.Day()))
		}
	}
	if !strings.Contains(g2.routineReport, "nothing to eat") {
		t.Fatalf("ran on with no food and no money: %q", g2.routineReport)
	}
}
