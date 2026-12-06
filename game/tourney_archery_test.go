package game

import (
	"math"
	"strings"
	"testing"
)

// The Summer Archery: a butt in the yard; you take the line on your turn
// with a lent bow, six real arrows scored where they strike; villagers
// shoot theirs the same way; the best score takes it; the lent bow goes
// back.
func TestSummerArchery(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	d := tourneyDefOf("archery")
	if d == nil {
		t.Fatal("no archery contest")
	}
	w.announceTourney(d, w.dayIndex()+1)
	tt := w.tourneyFor("archery", w.dayIndex()+1)
	p := w.Player
	p.Coins = 20
	if msg := w.Register(tt); !tt.entered(p.ID) {
		t.Fatalf("couldn't register: %s", msg)
	}
	for id := range p.Inv.Items {
		if id == IBow || id == ICrossbow || id == IArrow {
			delete(p.Inv.Items, id)
		}
	}
	for w.dayIndex() < tt.Day || w.Hour() < d.Hour-0.2 {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		runMinutes(w, 10)
	}
	// you and a couple of villagers
	var keep []int
	for _, id := range tt.Entrants {
		if id == p.ID || len(keep) < 3 && w.actorByID(id).NPC != nil {
			keep = append(keep, id)
		}
	}
	if len(keep) < 2 {
		t.Skip("no villager entered")
	}
	tt.Entrants = keep
	lx, ly := lineSpot()
	bx, by := buttSpot()
	shot, scoredMine := false, false
	for i := 0; i < 600 && tt.State < 2; i++ {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		if w.judgedTurn(p, "archery") != nil && !shot {
			if p.Inv.Count(IBow) == 0 || p.Inv.Count(IArrow) < archeryShots {
				t.Fatal("no bow and arrows lent at the line")
			}
			w.Teleport(p, w.Over, lx, ly)
			p.Dir = DirRight
			p.AimX, p.AimY = bx-lx, (by-14)-(ly-14)
			l := math.Hypot(p.AimX, p.AimY)
			p.AimX, p.AimY = p.AimX/l, p.AimY/l
			for k := 0; k < archeryShots; k++ {
				w.loose(p, Items[IBow].Weapon, 1)
				for j := 0; j < 120 && len(w.Arrows) > 0; j++ {
					w.Step(tick)
				}
			}
			shot = true
			if tt.Pts == 0 {
				t.Fatal("six true arrows straight at the butt and nothing scored")
			}
		}
		runMinutes(w, 1)
		for _, m := range tt.Matches {
			if m.A == p.ID && m.How == "marked" {
				scoredMine = true
			}
		}
	}
	if !shot || !scoredMine {
		t.Fatal("your turn never came or wasn't marked")
	}
	if p.Inv.Count(IBow) != 0 {
		t.Fatal("the lent bow wasn't given back")
	}
	if tt.State != 2 || tt.ChampName == "" {
		t.Fatalf("no champion (state %d)", tt.State)
	}
	npcScored := false
	for _, m := range tt.Matches {
		a := w.actorByID(m.A)
		if a != nil && a.NPC != nil && m.How == "marked" {
			if !strings.Contains(m.What, "six arrows") {
				t.Fatalf("a villager marked on %q", m.What)
			}
			npcScored = npcScored || m.Score > 0
		}
	}
	for _, m := range tt.Matches {
		t.Logf("%s: %s %.0f %s", w.nameOf(m.A), m.How, m.Score, m.What)
	}
	if !npcScored {
		t.Fatal("no villager's arrow ever reached the butt")
	}
	if w.butt() != nil && tt.State == 2 && w.Hour() > d.Hour+8 {
		t.Fatal("the butt was never taken down")
	}
}
