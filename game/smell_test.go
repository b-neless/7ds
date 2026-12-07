package game

import (
	"math"
	"strings"
	"testing"
)

func bakeryDoor(w *World) (float64, float64) {
	b := w.BuildingByKind(BBakery)
	return tileCenter(b.X+b.Doors[0], b.Y+b.H)
}

func has(ss []sensed, k scentKind) float64 {
	for _, s := range ss {
		if s.K == k {
			return s.V
		}
	}
	return 0
}

// The bakery smells of bread of a morning while there's bread, not at
// night; the smell carries downwind and not upwind; walls keep it in.
func TestSmellOfBread(t *testing.T) {
	w := newTestWorld(t)
	b := w.BuildingByKind(BBakery)
	b.Stock[IBread] = 8
	w.Clock = float64(int(w.Clock/1440))*1440 + 7*60
	w.scents = nil
	x, y := bakeryDoor(w)
	if has(w.smellsAt(w.Over, x, y+TS, -1, nil), scBread) == 0 {
		t.Fatal("no smell of bread at the bakery door in the morning")
	}
	w.Weather.Wind, w.Weather.WindDir = 0.8, 0 // blowing east
	w.scents = nil
	down := has(w.smellsAt(w.Over, x+14*TS, y, -1, nil), scBread)
	up := has(w.smellsAt(w.Over, x-14*TS, y, -1, nil), scBread)
	if down == 0 || up > 0 {
		t.Fatalf("downwind %.2f, upwind %.2f", down, up)
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 23*60
	w.scents = nil
	if has(w.smellsAt(w.Over, x, y+TS, -1, nil), scBread) > 0 {
		t.Fatal("bread smell at midnight")
	}
}

// You notice a smell you walk into, once, and roughly which way, not where.
func TestNoticingSmells(t *testing.T) {
	w := newTestWorld(t)
	b := w.BuildingByKind(BBakery)
	b.Stock[IBread] = 8
	w.Clock = float64(int(w.Clock/1440))*1440 + 7*60
	w.SetWeather(WClear)
	w.Weather.Forced = true
	w.Weather.Wind = 0
	x, y := bakeryDoor(w)
	p := w.Player
	w.Teleport(p, w.Over, x, y+2*TS)
	w.Messages = nil
	got := ""
	toast := func() string {
		for _, m := range w.Messages {
			if strings.Contains(m.Text, "bread") {
				return m.Text
			}
		}
		return ""
	}
	w.smellTick()
	got = toast()
	if got == "" {
		t.Fatal("walked past the bakery and smelt nothing")
	}
	w.Messages = nil
	for i := 0; i < 10; i++ {
		w.Clock++
		w.smellTick()
	}
	if toast() != "" {
		t.Fatal("told about the bread again and again")
	}
	// your own smell: unwashed, you don't notice yourself; others do
	p.P.Needs.Hygiene = 5
	w.scents = nil
	if has(w.smellsAt(p.Map, p.X, p.Y, -1, p), scUnwashed) > 0 {
		t.Fatal("you smell yourself")
	}
	if has(w.smellsAt(p.Map, p.X+TS, p.Y, -1, nil), scUnwashed) == 0 {
		t.Fatal("nobody can smell you")
	}
}

// A deer downwind of you smells you from further off than it would see
// you; with the wind in your face you can get close.
func TestDeerSmellYou(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	x, y := w.openMeadow(60, 40, 12, 4)
	cx, cy := tileCenter(x+1, y+2)
	w.Teleport(p, w.Over, cx, cy)
	deer := w.SpawnWild(w.Over, cx+7*TS, cy, WildDeer)
	flee := wildSpeciesList[WildDeer].Flee
	if dist(p.X, p.Y, deer.X, deer.Y) < flee {
		t.Skip("too close to begin with")
	}
	w.Weather.Wind, w.Weather.WindDir = 0.8, 0 // from you to the deer
	if w.threatTo(deer, flee) != p {
		t.Fatal("a deer downwind didn't smell you")
	}
	w.Weather.WindDir = math.Pi // the wind in your face
	if w.threatTo(deer, flee) == p {
		t.Fatal("a deer upwind smelt you")
	}
}

// A carcass smells of death to anyone near, worse with the days, and the
// carrion birds that live there come down to it.
func TestCarcassSmellAndCrows(t *testing.T) {
	w := newTestWorld(t)
	outdoorsAt(t, w, nearTrees(w, 2))
	p := w.Player
	o := w.placeCarcass(w.Over, p.X+4*TS, p.Y, WildDeer)
	w.scents = nil
	if has(w.smellsAt(w.Over, p.X+TS, p.Y, -1, nil), scDecay) == 0 {
		t.Fatal("no smell from a carcass")
	}
	rg := w.Eco.Regions[w.ecoRegionAt(p.Map, p.X, p.Y)]
	rg.Birds[birdIdx("crow")].Adult = 12 // crows about this part of the valley
	w.birdSyncDay = -1
	at := false
	for i := 0; i < 120 && !at; i++ {
		runMinutes(w, 1)
		for _, b := range w.LiveBirds {
			if b.Food != nil && b.Food.Obj == o {
				at = true
				if Birds[b.Sp].Food[BFCarrion] < 0.1 {
					t.Fatalf("a %s at the carcass", Birds[b.Sp].Name)
				}
			}
		}
	}
	if !at {
		t.Fatal("no carrion bird came to the carcass")
	}
}
