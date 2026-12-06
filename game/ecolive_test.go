package game

import "testing"

// The valley's creatures are the ecology's animals: each one on the map is
// a living record of its part of the valley; killing it kills the record;
// a part of the valley with none shows none, and with fewer shows fewer.
func TestEcoLiveCreaturesAreRecords(t *testing.T) {
	w := newTestWorld(t)
	ec := w.Eco
	if ec == nil {
		t.Fatal("no ecology in a new world")
	}
	seen := 0
	for _, a := range w.Actors {
		rec := actorRec(a)
		if a.Removed || (a.Wild == nil && (a.Mon == nil || a.Mon.Corrupt)) {
			continue
		}
		if rec == 0 {
			t.Fatalf("a %s on the map with no animal behind it", a.Name)
		}
		an := ec.Animal(rec)
		if an == nil || !an.alive() {
			t.Fatalf("a %s on the map whose animal is dead", a.Name)
		}
		if rg := w.ecoRegionAt(a.Map, a.X, a.Y); rg != int(an.Region) {
			t.Fatalf("a %s in region %d whose animal lives in %d", a.Name, rg, an.Region)
		}
		seen++
	}
	if seen < 6 {
		t.Fatalf("only %d creatures in the valley", seen)
	}
	// empty the west of the valley of rabbits, out of sight: none show
	// there, now or after a day, until some move in or are born
	rab := spIdx("rabbit")
	region := 3
	w.Teleport(w.Player, w.Over, 60*TS, 45*TS)
	for _, an := range ec.Animals {
		if an.alive() && int(an.Sp) == rab && int(an.Region) == region {
			ec.kill(an, ec.Day, "hunted")
		}
	}
	w.ecoSync()
	for _, a := range w.Actors {
		if a.Wild != nil && !a.Removed && a.Wild.Kind == WildRabbit && w.ecoRegionAt(a.Map, a.X, a.Y) == region && !w.inSight(a.Map, a.X, a.Y) {
			t.Fatal("a rabbit is still out in a part of the valley with none left")
		}
	}
	// homes are on the map and can be looked at
	homes := 0
	for _, o := range w.Over.Objects {
		if o.Kind == OAnimalHome {
			homes++
			if s := w.homeLook(o); s == "" {
				t.Fatal("a home with nothing to say")
			}
		}
	}
	if homes == 0 {
		t.Fatal("no dens, warrens or nests in the valley")
	}
	if n := w.beastNote(""); n != nil {
		t.Fatal("a note for no species")
	}
}

// Hunting teaches the survivors to fear people, and their young learn it.
func TestEcoCaution(t *testing.T) {
	w := newTestWorld(t)
	ec := w.Eco
	var deer *Actor
	for _, a := range w.Actors {
		if a.Wild != nil && a.Wild.Kind == WildDeer && !a.Removed {
			deer = a
			break
		}
	}
	if deer == nil {
		t.Skip("no deer out in this valley")
	}
	an := ec.Animal(deer.Wild.Rec)
	region := an.Region
	w.Damage(w.Player, deer, 999, 1, 0, 0, false)
	if an.alive() {
		t.Fatal("the deer's animal survived its death")
	}
	wary := 0
	for _, b := range ec.Animals {
		if b.alive() && int(b.Sp) == int(an.Sp) && b.Region == region && b.Caution > 0 {
			wary++
		}
	}
	if wary == 0 {
		t.Fatal("no deer grew warier after one was killed among them")
	}
}

// The bestiary is locked until you meet a creature, and says when a species
// is extinct.
func TestBestiary(t *testing.T) {
	w := newTestWorld(t)
	rows, idx := w.bestiaryRows()
	if len(rows) != len(Species)+len(Fishes)+len(Birds)+len(smallKinds) || len(idx) != len(rows) {
		t.Fatalf("%d rows for %d species, %d fish, %d birds and %d small kinds", len(rows), len(Species), len(Fishes), len(Birds), len(smallKinds))
	}
	for _, r := range rows {
		if r != "???" && r != "~ ???" && r != "^ ???" {
			t.Fatalf("an entry unlocked before you've met anything: %q", r)
		}
	}
	w.beastDiscover("deer", "seen")
	title, lines := w.bestiaryPage(spIdx("deer"))
	if title != "Roe deer" || len(lines) < 3 {
		t.Fatalf("deer page: %q %v", title, lines)
	}
	// hearing a wolf isn't seeing one
	w.beastDiscover("wolf", "heard")
	_, wl := w.bestiaryPage(spIdx("wolf"))
	found := false
	for _, l := range wl {
		if l == "You've never set eyes on one." {
			found = true
		}
	}
	if !found {
		t.Fatalf("a heard-only wolf page tells too much: %v", wl)
	}
	// wipe out the boar: the bestiary knows
	boar := spIdx("boar")
	for _, an := range w.Eco.Animals {
		if an.alive() && int(an.Sp) == boar {
			w.Eco.kill(an, w.Eco.Day, "hunted")
		}
	}
	w.Eco.Step()
	if s := w.Eco.BeastStatus(boar); s != "Extinct" {
		t.Fatalf("boar status %q after the last died", s)
	}
	rows, _ = w.bestiaryRows()
	ok := false
	for _, r := range rows {
		if r == "??? (extinct)" {
			ok = true
		}
	}
	if !ok {
		t.Fatalf("an undiscovered extinct species isn't marked: %v", rows)
	}
}

// Raids come from hungry packs: a fed country sends none.
func TestRaidsFromHungryPacks(t *testing.T) {
	w := newTestWorld(t)
	wolf := spIdx("wolf")
	for _, an := range w.Eco.Animals {
		if an.alive() && int(an.Sp) == wolf {
			an.Fed = 1
		}
	}
	if w.packRaid() {
		t.Fatal("well-fed wolves raided the farm")
	}
	hungry := 0
	for _, an := range w.Eco.Animals {
		if an.alive() && int(an.Sp) == wolf && an.Pack != 0 && (an.Region < 9 || w.Eco.touchesValley(int(an.Region))) {
			an.Fed = 0.2
			hungry++
		}
	}
	if hungry == 0 {
		t.Skip("no pack near the valley in this country")
	}
	if !w.packRaid() {
		t.Fatal("a starving pack next to the valley didn't raid")
	}
	n := 0
	for _, a := range w.Actors {
		if a.Mon != nil && a.Mon.Raid && !a.Removed {
			if a.Mon.Rec == 0 || a.Mon.Corrupt {
				t.Fatal("a raider that isn't a real wolf")
			}
			n++
		}
	}
	if n == 0 || n > 3 {
		t.Fatalf("%d raiders", n)
	}
}
