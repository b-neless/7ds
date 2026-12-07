package game

import (
	"fmt"
	"math"
	"testing"
)

// watchBaby: a day of a baby's life, watched tick by tick. Every step the
// baby takes through the world is one their carrier took, or none at all:
// no jump to a cradle, home, or anywhere (FIXES §10-16, §93).
type babyWatch struct {
	t                  *testing.T
	w                  *World
	p                  *Actor
	lastX, lastY       float64
	lastMap            *Map
	lastCarrier        *Actor
	laidDown, pickedUp int
	asleepInArms       int
}

func (bw *babyWatch) step() {
	t, w, p := bw.t, bw.w, bw.p
	c := w.ensureCare(p)
	wasCradle := c.Cradle
	w.Step(tick)
	moved := math.Hypot(p.X-bw.lastX, p.Y-bw.lastY)
	switch {
	case p.Map != bw.lastMap:
		// a doorway or a stair: only in someone's arms, and with them
		if p.CarriedBy == nil || p.CarriedBy.Map != p.Map {
			t.Fatalf("the baby changed map from %s to %s on their own", bw.lastMap.ID, p.Map.ID)
		}
	case moved > 12 && p.CarriedBy == nil && bw.lastCarrier == nil:
		t.Fatalf("the baby, in nobody's arms, moved %.0f px in one tick (at %.0f,%.0f; cradle %v)", moved, p.X, p.Y, c.Cradle)
	case p.CarriedBy != nil && bw.lastCarrier == nil && moved <= 2.2*TS:
		// lifted from a cradle or the floor into arms reaching for them
	case p.CarriedBy == nil && bw.lastCarrier != nil && moved <= layDownReach+TS:
		// laid down from arms at the cradle's side
	case moved > 40:
		who := func(a *Actor) string {
			if a == nil {
				return "nobody"
			}
			return fmt.Sprintf("%s (%s, at %.0f,%.0f)", a.Name, a.NPC.Act.Label, a.X, a.Y)
		}
		t.Fatalf("the baby jumped %.0f px in one tick, from %s's arms to %s's (%.0f,%.0f -> %.0f,%.0f)", moved, who(bw.lastCarrier), who(p.CarriedBy), bw.lastX, bw.lastY, p.X, p.Y)
	}
	if c.Cradle && !wasCradle {
		bw.laidDown++
		x := bw.lastCarrier
		cr := w.cradleOf(p)
		if x == nil || cr == nil || dist(x.X, x.Y, cr.X, cr.Y) > layDownReach+1 {
			t.Fatalf("laid in the cradle by nobody at its side")
		}
		if bw.lastX != 0 && math.Hypot(p.X-bw.lastX, p.Y-bw.lastY) > layDownReach+TS {
			t.Fatalf("laid down %.0f px from where they were held", math.Hypot(p.X-bw.lastX, p.Y-bw.lastY))
		}
	}
	if p.CarriedBy != nil && bw.lastCarrier == nil {
		bw.pickedUp++
	}
	if p.CarriedBy != nil && p.Sleeping {
		bw.asleepInArms++
	}
	bw.lastX, bw.lastY, bw.lastMap, bw.lastCarrier = p.X, p.Y, p.Map, p.CarriedBy
}

// A baby's day and night at home: picked up when they cry, falls asleep
// in someone's arms, carried to the cradle and laid in it by someone who
// walked there. Never moved without being carried.
func TestBabyCarriedToBed(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	bw := &babyWatch{t: t, w: w, p: p, lastX: p.X, lastY: p.Y, lastMap: p.Map, lastCarrier: p.CarriedBy}
	end := w.Clock + 2*1440
	for w.Clock < end {
		bw.step()
	}
	if bw.laidDown == 0 {
		t.Fatal("in two days nobody laid the baby down to sleep")
	}
	if bw.pickedUp == 0 {
		t.Fatal("in two days nobody picked the baby up")
	}
	t.Logf("two days: laid in the cradle %d times, picked up %d times, asleep in arms %d ticks", bw.laidDown, bw.pickedUp, bw.asleepInArms)
}

// With nobody there (FIXES §14, §94): a tired baby on their own stays where
// they are. Nobody appears, they aren't moved to a bed, and they sleep
// where they lie when they're tired enough.
func TestBabyWithNobody(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	if c := p.CarriedBy; c != nil {
		w.DropActor(c)
	}
	home := w.homeOfChild(p)
	for _, a := range w.Actors {
		if a.NPC != nil && a != p && (home == nil || a.Map == p.Map) {
			a.NPC.Away = "Kingsbridge"
			a.Removed = true
		}
	}
	c := w.ensureCare(p)
	c.Energy = 20
	people := func() int {
		n := 0
		for _, a := range w.Actors {
			if a.NPC != nil {
				n++
			}
		}
		return n
	}
	actors := people()
	x0, y0 := p.X, p.Y
	slept := false
	for end := w.Clock + 6*60; w.Clock < end; {
		w.Step(tick)
		if p.X != x0 || p.Y != y0 || p.CarriedBy != nil || c.Cradle {
			t.Fatalf("a baby alone was moved: %.0f,%.0f -> %.0f,%.0f, carried %v, cradle %v", x0, y0, p.X, p.Y, p.CarriedBy != nil, c.Cradle)
		}
		slept = slept || p.Sleeping
	}
	if people() != actors {
		t.Fatalf("someone was made up: %d people from %d", people(), actors)
	}
	if !slept {
		t.Fatal("worn out and alone, the baby never fell asleep where they lay")
	}
}
