package game

import (
	"strings"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

func campGame(t *testing.T) (*Game, *World, *Actor) {
	t.Helper()
	g := newTestGame(t)
	w := g.W
	for _, a := range w.Actors {
		if a.Mon != nil {
			a.Removed = true
		}
	}
	tx, ty := w.openMeadow(0, 0, 6, 4)
	if tx < 0 {
		t.Skip("no meadow")
	}
	p := w.Player
	x, y := tileCenter(tx+3, ty+2)
	w.Teleport(p, w.Over, x, y)
	return g, w, p
}

// Unroll it outdoors (not indoors), sleep on it, wake a little stiff,
// roll it up again.
func TestBedroll(t *testing.T) {
	g, w, p := campGame(t)
	p.Inv.Add(IBedroll, 1)
	kettle := w.ByName["Marta Hollis"]
	hx, hy, hm := p.X, p.Y, p.Map
	w.Teleport(p, kettle.Map, kettle.X, kettle.Y)
	if w.BuildingAt(p.Map, p.X, p.Y) != nil || p.Map.Indoor {
		if msg := w.UnrollBedroll(p); !strings.Contains(msg, "outdoors") {
			t.Fatalf("unrolled indoors: %q", msg)
		}
	}
	w.Teleport(p, hm, hx, hy)
	w.UnrollBedroll(p)
	o := w.bedrollObj()
	if o == nil || p.Inv.Count(IBedroll) != 0 || p.P.Bedroll == nil {
		t.Fatal("the bedroll didn't unroll")
	}
	if w.UseObject(p, o) != "sleep" {
		t.Fatal("can't sleep on your own bedroll")
	}
	w.Clock = float64(w.Day()-1)*1440 + 21*60
	m := &SleepMenu{Bed: o}
	g.UI.open(m)
	m.l.sel = 0
	p.P.Needs.Energy = 20
	// choose "Sleep until morning"
	g.In = &e.Input{}
	g.In.SetAction(e.AConfirm, true)
	if !m.Update(g) || g.skipTo == 0 {
		t.Fatal("couldn't bed down")
	}
	if !p.Sleeping || p.Seat != o {
		t.Fatal("not lying on the bedroll")
	}
	w.Clock = g.skipTo
	g.skipTo = 0
	g.skipDone()
	if p.P.Needs.Energy > 82 || p.P.Needs.Energy < 80 {
		t.Fatalf("energy %.0f after a night on the ground", p.P.Needs.Energy)
	}
	if p.P.SleptOut != 1 {
		t.Fatal("the night out wasn't counted")
	}
	w.RollUp(p, o)
	if w.bedrollObj() != nil || p.Inv.Count(IBedroll) != 1 || p.P.Bedroll != nil {
		t.Fatal("rolling up didn't work")
	}
}

// Not with wolves about; a cold night without a fire chills you.
func TestCampingDangerAndCold(t *testing.T) {
	_, w, p := campGame(t)
	w.SpawnWolf(w.Over, p.X+5*TS, p.Y, false, false, false)
	if w.campDanger(p) == "" {
		t.Fatal("happy to sleep next to a wolf")
	}
	for _, a := range w.Actors {
		if a.Mon != nil {
			a.Removed = true
		}
	}
	if w.campDanger(p) != "" {
		t.Fatal("refused to sleep with no danger about")
	}
	w.Clock += float64(3*DaysPerSeason) * 1440 // winter
	o := w.placeBedroll(p.Map, p.X, p.Y)
	p.P.Needs.Warmth = 100
	msg := w.wakeOnBedroll(p, o, true)
	if p.P.Needs.Warmth > 60 || !strings.Contains(msg, "chilled") {
		t.Fatalf("a winter night in the open: warmth %.0f, %q", p.P.Needs.Warmth, msg)
	}
	w.put(p.Map, OCampfire, int(p.X)/TS+1, int(p.Y)/TS, 0, 0, nil)
	p.P.Needs.Warmth = 100
	msg = w.wakeOnBedroll(p, o, true)
	if p.P.Needs.Warmth < 60 {
		t.Fatalf("a fire beside you and still frozen: %.0f, %q", p.P.Needs.Warmth, msg)
	}
}

// A bedroll left out is still there after a save, and only once.
func TestBedrollSaved(t *testing.T) {
	g, w, p := campGame(t)
	p.Inv.Add(IBedroll, 1)
	w.UnrollBedroll(p)
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	n := 0
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind == OBedroll {
				n++
				if o.Owner != w.Player {
					t.Fatal("the bedroll isn't yours after loading")
				}
			}
		}
	}
	if n != 1 || w.Player.P.Bedroll == nil {
		t.Fatalf("%d bedrolls after loading", n)
	}
}
