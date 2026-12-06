package game

import (
	"encoding/json"
	"os"
	"runtime"
	"testing"
	"time"
)

// TestMeasuredScale measures what the game really handles (§171): run with
// EW_MEASURE=1 to print the numbers SCALE.md reports. It's a measurement,
// not a pass/fail check, so it's skipped in the ordinary run.
func TestMeasuredScale(t *testing.T) {
	if os.Getenv("EW_MEASURE") == "" {
		t.Skip("set EW_MEASURE=1 to measure")
	}
	t.Logf("go %s, %d CPUs, %s/%s", runtime.Version(), runtime.NumCPU(), runtime.GOOS, runtime.GOARCH)
	for s := 0; s < 3; s++ {
		c := DefaultConditions()
		c.Size = s
		t0 := time.Now()
		w := worldWith(t, 7, c)
		t.Logf("%s: realm %dx%d cells, %d kingdoms, %d settlements; world made in %v", condSizeNames[s], w.Realm.W, w.Realm.H, len(w.Realm.Kingdoms), len(w.Realm.Settlements), time.Since(t0))
	}
	gg := NewGame(DefaultSettings(), t.TempDir(), nil)
	pd := NewPlayerData()
	gg.StartNew("Measure", pd, 7)
	w := gg.W
	t.Logf("valley: %dx%d tiles, %d maps, %d villagers at start of a new game", w.Over.W, w.Over.H, len(w.MapList), countPeople(w))
	w.startPop = countPeople(w)
	for _, mode := range []int{2, 0, 1} {
		w.Density = densityFor(mode)
		t.Logf("population %s: tends toward %d people", PopNames[mode], w.popTarget())
	}
	for _, y := range histChoices {
		w := worldWith(t, 9, DefaultConditions())
		t0 := time.Now()
		w.Prehistory(y)
		t.Logf("history %d years: %v", y, time.Since(t0))
	}
	g := newTestGame(t)
	t0 := time.Now()
	runMinutes(g.W, 1440)
	t.Logf("one game day, full simulation, no drawing: %v", time.Since(t0))
	sd, _ := g.buildSave()
	b, _ := json.Marshal(sd)
	t.Logf("save at the start: %d KB", len(b)/1024)
	g.W.PlayerDies("measure")
	t0 = time.Now()
	g.W.ReturnLater(100)
	t.Logf("a hundred years passing: %v; %d people living", time.Since(t0), countPeople(g.W))
	sd, _ = g.buildSave()
	b, _ = json.Marshal(sd)
	t.Logf("save a century on: %d KB", len(b)/1024)
}

func countPeople(w *World) int {
	n := 0
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed {
			n++
		}
	}
	return n
}
