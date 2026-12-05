package game

import (
	"strings"
	"testing"
)

// toMowing: the first fine summer day the meadow can be mown.
func toMowing(w *World, hour float64) {
	atSeason(w, 1)
	for w.SeasonDay() != hayFromDay {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + hour*60
	w.SetWeather(WClear)
	w.Weather.Forced = true
	w.Weather.Outlook = OutFair
	w.applyHay()
}

func standingTufts(w *World) int {
	n := 0
	for _, o := range w.hayTufts {
		if !o.Hidden {
			n++
		}
	}
	return n
}

// The meadow is long in late spring and early summer, mown on the first
// fine day after the Games, stands in haycocks through the summer, and is
// stubble through autumn and winter until it grows back.
func TestHayMeadowYear(t *testing.T) {
	w := newTestWorld(t)
	f := w.HayField
	if f[2] == 0 || len(w.hayTufts) != hayW*hayH {
		t.Fatalf("no hay meadow: field %v, %d tufts", f, len(w.hayTufts))
	}
	for _, o := range w.hayTufts {
		if dx, dy := o.TX-f[0], o.TY-f[1]; dx < 0 || dy < 0 || dx >= f[2] || dy >= f[3] {
			t.Fatal("a tuft outside the field")
		}
	}
	w.applyHay()
	if standingTufts(w) != 0 {
		t.Fatal("long grass on the first day of spring")
	}
	for w.SeasonDay() < hayRegrowDay {
		w.Clock += 1440
	}
	w.applyHay()
	if standingTufts(w) != len(w.hayTufts) {
		t.Fatal("the grass hasn't grown back in spring")
	}
	toMowing(w, 7)
	if !w.mowingDay() || w.mowingOn() || standingTufts(w) == 0 {
		t.Fatal("mowing day isn't")
	}
	w.Clock += 9 * 60
	w.Weather.Rain = 1
	if w.mowingOn() {
		t.Fatal("mowing in the rain")
	}
	w.Weather.Rain = 0
	w.finishMowing(nil)
	if w.haycocksOut() || len(w.haycocks) != 0 {
		t.Fatal("haycocks before supper on mowing day")
	}
	w.Clock += 0.6 * 60
	w.hayTick()
	if !w.haycocksOut() || len(w.haycocks) == 0 || standingTufts(w) != 0 {
		t.Fatalf("mown: haycocks %d, standing %d", len(w.haycocks), standingTufts(w))
	}
	w.Clock += 1440
	w.applyHay()
	if len(w.haycocks) == 0 || w.mowingDay() {
		t.Fatal("the next summer day the haycocks are gone or it's mown again")
	}
	atSeason(w, 2)
	w.applyHay()
	if len(w.haycocks) != 0 || standingTufts(w) != 0 {
		t.Fatal("haycocks or long grass in autumn")
	}
	atSeason(w, 0)
	for w.SeasonDay() < hayRegrowDay {
		w.Clock += 1440
	}
	w.applyHay()
	if standingTufts(w) == 0 || w.hayMownThisYear() {
		t.Fatal("a new year and the meadow's not grown back")
	}
}

// On mowing day the crew works across the meadow with scythes and gets it
// all down by evening, without getting stuck; the haycocks go up and the
// children take to them.
func TestMowingDay(t *testing.T) {
	w := newTestWorld(t)
	toMowing(w, 7.5)
	crew := w.mowCrew()
	if len(crew) < 2 || crew[0].Name != "Gil Barrow" {
		names := []string{}
		for _, c := range crew {
			names = append(names, c.Name)
		}
		t.Fatalf("mowing crew %v", names)
	}
	mowing := map[string]bool{}
	stuck, scythes := 0, false
	start := standingTufts(w)
	for w.Hour() < mowTo+0.2 && !w.hayMownThisYear() {
		runMinutes(w, 1)
		for _, a := range crew {
			n := a.NPC
			if n.Act != nil && n.Act.Label == "mowing the hay" {
				mowing[a.Name] = true
				scythes = scythes || a.Held == HScythe
			}
			if n.failLabel == "mowing the hay" && w.Clock-n.failSince >= 5 {
				stuck++
			}
		}
	}
	if len(mowing) < 2 || !scythes {
		t.Fatalf("mowers %v, scythes seen %v", mowing, scythes)
	}
	if stuck > 10 {
		t.Fatalf("%d mower-minutes stuck", stuck)
	}
	if !w.hayMownThisYear() {
		t.Fatalf("not mown by evening (%d of %d standing)", standingTufts(w), start)
	}
	t.Logf("mown by %s", w.TimeString())
	turned := false
	for w.Hour() < hayCocked+0.1 {
		runMinutes(w, 1)
		for _, a := range crew {
			if l := a.NPC.Act; l != nil && (l.Label == "turning the hay" || l.Label == "raking the hay") {
				turned = true
			}
			if a.NPC.failLabel != "" && strings.HasSuffix(a.NPC.failLabel, "the hay") && w.Clock-a.NPC.failSince >= 5 {
				stuck++
			}
		}
	}
	if !turned || len(w.haycocks) == 0 || stuck > 10 {
		t.Fatalf("turned %v, %d haycocks by supper, %d stuck", turned, len(w.haycocks), stuck)
	}
	// the children in the haycocks
	kid := w.ByName["Tam Fairweather"]
	if kid == nil {
		t.Skip("no Tam")
	}
	w.Teleport(kid, w.Over, w.haycocks[0].X, w.haycocks[0].Y+2*TS)
	act := w.planHayPlay(kid)
	if act == nil || act.Label != "jumping in the hay" {
		t.Fatal("no jumping in the hay")
	}
}

// The meadow's tufts aren't saved; the mowing day is, and a reloaded world
// has its meadow as it was.
func TestHayIsSaved(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	toMowing(w, 12)
	w.finishMowing(nil)
	w.Clock += 5 * 60
	w.hayTick()
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range sd.Objects {
		if o.Kind == OGrass && w.inHayField(o.TX, o.TY) {
			t.Fatal("a hay tuft went into the save")
		}
	}
	if sd.HayDay != w.HayDay || sd.HayDay == 0 {
		t.Fatalf("hay day %d saved as %d", w.HayDay, sd.HayDay)
	}
	if err := g.loadSave(sd); err != nil {
		t.Fatal(err)
	}
	if !g.W.haycocksOut() || len(g.W.haycocks) == 0 || standingTufts(g.W) != 0 {
		t.Fatalf("after loading: haycocks %d, standing %d", len(g.W.haycocks), standingTufts(g.W))
	}
}

// Gil takes on a hand for the haymaking, and the shift gets it done.
func TestHaymakingShift(t *testing.T) {
	w := newTestWorld(t)
	toMowing(w, 8.2)
	gil := w.ByName["Gil Barrow"]
	for i := 0; i < 40 && (gil.NPC.Act == nil || gil.NPC.Act.Label != "mowing the hay"); i++ {
		runMinutes(w, 1)
	}
	j, why := w.jobFor(gil)
	if j == nil || j.Label != haymakingJob.Label || why != "" {
		t.Fatalf("job %v why %q (Gil: %v)", j, why, gil.NPC.Act.Label)
	}
}
