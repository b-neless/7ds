package game

import "testing"

// toScorcher: a hot summer day, fair weather, at the given hour.
func toScorcher(w *World, hour float64, workday bool) {
	atSeason(w, 1)
	for !w.scorcher(w.dayIndex()) || (workday && (w.IsRestDay() || w.SeasonDay() == festivalDay)) {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + hour*60
	w.SetWeather(WClear)
	w.Weather.Forced = true
	w.Weather.Cloud = 0
	w.Weather.Rain = 0
	w.Weather.Outlook = OutFair
}

// Only summer has scorchers, and not every day of it; the heat builds to
// mid-afternoon and is gone by evening, and never comes in the rain.
func TestScorchers(t *testing.T) {
	w := newTestWorld(t)
	var n [4]int
	for d := 0; d < DaysPerYear; d++ {
		if w.scorcher(d) {
			n[(d/DaysPerSeason)%4]++
		}
	}
	if n[0]+n[2]+n[3] != 0 || n[1] < 2 || n[1] >= DaysPerSeason {
		t.Fatalf("scorchers by season %v", n)
	}
	toScorcher(w, 8, false)
	if w.heat() != 0 {
		t.Fatalf("hot at eight in the morning: %.2f", w.heat())
	}
	w.Clock += 6 * 60
	if w.heat() < 0.8 || !w.hot() {
		t.Fatalf("not hot at two in the afternoon: %.2f", w.heat())
	}
	w.Weather.Rain = 1
	if w.heat() != 0 {
		t.Fatal("hot in the rain")
	}
	w.Weather.Rain = 0
	w.Weather.Outlook = OutChangeable
	if w.heat() != 0 {
		t.Fatal("hot on a changeable day")
	}
	w.Weather.Outlook = OutFair
	w.Clock += 6 * 60
	if w.heat() != 0 {
		t.Fatal("still hot at eight in the evening")
	}
}

// Out in the sun in armour you get thirsty much faster than in the shade
// of a tree; you're warned, the HUD says so, and a splash cools you down.
func TestHeatTellsOnYou(t *testing.T) {
	w := newTestWorld(t)
	w.Survival = 2
	p := w.Player
	pd := p.P
	toScorcher(w, 12.8, true)
	pd.Equip[SlotBody] = IPlateArmour
	w.Teleport(p, w.Over, 56*TS, 46*TS)
	x, y, ok := w.openGround(p, 15)
	if !ok {
		t.Fatal("no open ground")
	}
	w.Teleport(p, w.Over, x, y)
	if w.underTree(p) {
		t.Fatal("open ground is under a tree")
	}
	thirst := func(mins float64) float64 {
		pd.Needs = fullNeeds()
		before := pd.Needs.Thirst
		runMinutes(w, mins)
		return before - pd.Needs.Thirst
	}
	sun := thirst(40)
	if pd.heatStatus() == "" || pd.heatWarned != w.today1() {
		t.Fatalf("no word of the heat: load %.2f status %q", pd.heatLoad, pd.heatStatus())
	}
	sx, sy, tree, ok := w.shadeSpot(p, 40*TS)
	if !ok {
		t.Fatal("no shade to be had")
	}
	w.Teleport(p, w.Over, sx, sy)
	if !w.underTree(p) {
		t.Fatalf("the shade spot by the tree at %d,%d isn't shaded", tree.TX, tree.TY)
	}
	shade := thirst(40)
	if sun < shade*1.8 {
		t.Fatalf("sun %.1f thirst vs shade %.1f: the sun should tell", sun, shade)
	}
	if pd.heatStatus() != "" {
		t.Fatal("still hot in the shade")
	}
	w.Teleport(p, w.Over, x, y)
	runMinutes(w, 2)
	if pd.heatLoad == 0 {
		t.Fatal("back in the sun and not hot")
	}
	w.coolOff(p)
	runMinutes(w, 2)
	if pd.heatLoad != 0 {
		t.Fatal("a splash didn't cool you")
	}
	runMinutes(w, coolMins)
	if pd.heatLoad == 0 {
		t.Fatal("cool forever after one splash")
	}
}

// On a hot afternoon the village takes to the shade and the well, the
// children paddle in the river, and nobody gets stuck trying.
func TestHotAfternoonInTheVillage(t *testing.T) {
	w := newTestWorld(t)
	toScorcher(w, 11.5, true)
	seen := map[string]bool{}
	stuck := 0
	for w.Hour() < 16.5 {
		runMinutes(w, 1)
		for _, a := range w.Actors {
			n := a.NPC
			if n == nil {
				continue
			}
			if n.Act != nil {
				seen[n.Act.Label] = true
			}
			switch n.failLabel {
			case "resting in the shade", "cooling off at the well", "paddling in the river":
				if w.Clock-n.failSince >= 5 {
					stuck++
				}
			}
		}
	}
	if !seen["resting in the shade"] || !seen["paddling in the river"] {
		t.Fatalf("a hot afternoon with no shade-seeking (%v) or paddling (%v)", seen["resting in the shade"], seen["paddling in the river"])
	}
	if stuck > 10 {
		t.Fatalf("%d villager-minutes stuck on heat plans", stuck)
	}
	t.Logf("well: %v", seen["cooling off at the well"])
}

// Gil can tell you a scorcher's coming.
func TestScorcherForecast(t *testing.T) {
	w := newTestWorld(t)
	atSeason(w, 1)
	for !w.scorcher(w.dayIndex() + 1) {
		w.Clock += 1440
	}
	w.Weather.Tomorrow = OutFair
	if l := w.forecastLine(); l[:22] != "Tomorrow'll be a scorc" {
		t.Fatalf("forecast: %q", l)
	}
}
