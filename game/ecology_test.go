package game

import "testing"

// The persistent ecology: every animal is a record that is born of two
// parents and dies of something, nothing is put back, and a healthy
// country keeps itself going.

func ecoForTest(t *testing.T, seed uint64, burn int) *Eco {
	t.Helper()
	return NewEcosystem(seed, burn)
}

// No animal comes from nowhere: every one alive after the founding was born
// to a mother that existed, on a day after hers.
func TestEcoEveryAnimalHasParents(t *testing.T) {
	ec := ecoForTest(t, 11, 0)
	start := ec.NextID
	for i := 0; i < 3*DaysPerYear; i++ {
		ec.Step()
	}
	born := 0
	for _, a := range ec.Animals {
		if a.ID <= start {
			continue
		}
		born++
		if a.Mother == 0 {
			t.Fatalf("animal %d (%s) appeared with no mother", a.ID, Species[a.Sp].Key)
		}
		if m := ec.Animal(a.Mother); m != nil {
			if m.Sp != a.Sp || m.Sex != 0 || m.Born >= a.Born {
				t.Fatalf("animal %d: mother %d is sp %d sex %d born %d (child born %d)", a.ID, m.ID, m.Sp, m.Sex, m.Born, a.Born)
			}
		}
		if a.Father != 0 {
			if f := ec.Animal(a.Father); f != nil && (f.Sex != 1 || f.Sp != a.Sp) {
				t.Fatalf("animal %d: father %d is no father", a.ID, f.ID)
			}
		}
	}
	if born < 100 {
		t.Fatalf("only %d animals born in three years", born)
	}
}

// Kill every rabbit in one valley region: none appear there until some
// wander in from next door, and those that come were all born elsewhere.
func TestEcoNoRespawn(t *testing.T) {
	ec := ecoForTest(t, 12, 0)
	rab := spIdx("rabbit")
	var region uint8 = 4 // the middle of the valley
	for _, a := range ec.Animals {
		if a.alive() && int(a.Sp) == rab && a.Region == region {
			ec.kill(a, ec.Day, "hunted")
		}
	}
	gone := map[int32]bool{}
	for _, a := range ec.Animals {
		if int(a.Sp) == rab && !a.alive() {
			gone[a.ID] = true
		}
	}
	for i := 0; i < 10; i++ {
		ec.Step()
		for _, a := range ec.Animals {
			if int(a.Sp) == rab && a.alive() && gone[a.ID] {
				t.Fatalf("day %d: dead rabbit %d is alive again", i, a.ID)
			}
		}
	}
}

// Kill every wolf: there are none, ever again, and the bestiary says so.
func TestEcoExtinctionIsFinal(t *testing.T) {
	ec := ecoForTest(t, 13, 0)
	wolf := spIdx("wolf")
	for _, a := range ec.Animals {
		if a.alive() && int(a.Sp) == wolf {
			ec.kill(a, ec.Day, "hunted")
		}
	}
	for i := 0; i < 2*DaysPerYear; i++ {
		ec.Step()
	}
	all, _ := ec.Census()
	if all[wolf] != 0 {
		t.Fatalf("%d wolves came back after the last was killed", all[wolf])
	}
	if _, ok := ec.Extinct["wolf"]; !ok {
		t.Fatalf("the wolf isn't recorded as extinct: %v", ec.Extinct)
	}
}

// Young inherit from their parents: a marked line breeds true more often
// than chance.
func TestEcoInheritance(t *testing.T) {
	ec := ecoForTest(t, 14, 0)
	for i := 0; i < 2*DaysPerYear; i++ {
		ec.Step()
	}
	var diff, pairs float64
	for _, a := range ec.Animals {
		m := ec.Animal(a.Mother)
		if m == nil {
			continue
		}
		d := float64(a.Genes.Size - m.Genes.Size)
		if d < 0 {
			d = -d
		}
		diff += d
		pairs++
	}
	if pairs < 50 {
		t.Fatalf("only %v mother-child pairs", pairs)
	}
	// unrelated animals differ by ~0.15 on average; kin far less
	if diff/pairs > 0.1 {
		t.Fatalf("children differ from their mothers by %.3f in size: nothing is inherited", diff/pairs)
	}
}

// A tiny isolated population is fragile; a common one is not. Leave three
// boar alone in the country and they're soon gone; take half the rabbits
// and the rabbits recover.
func TestEcoSmallPopulationsAreFragile(t *testing.T) {
	ec := ecoForTest(t, 15, 0)
	boar, rab := spIdx("boar"), spIdx("rabbit")
	left := 0
	for _, a := range ec.Animals {
		if !a.alive() {
			continue
		}
		if int(a.Sp) == boar {
			if left < 3 && a.Region == 12 {
				left++
				continue
			}
			ec.kill(a, ec.Day, "hunted")
		}
	}
	n := 0
	for _, a := range ec.Animals {
		if a.alive() && int(a.Sp) == rab {
			n++
			if n%2 == 0 {
				ec.kill(a, ec.Day, "hunted")
			}
		}
	}
	all0, _ := ec.Census()
	for i := 0; i < 15*DaysPerYear; i++ {
		ec.Step()
	}
	all, _ := ec.Census()
	if all[rab] < all0[rab] {
		t.Fatalf("rabbits didn't recover from a halving: %d → %d", all0[rab], all[rab])
	}
	if all[boar] > 200 {
		t.Fatalf("three boar became %d in fifteen years", all[boar])
	}
}

// A healthy country keeps every species for a century with nobody
// touching it, on several seeds.
func TestEcoCenturyBalance(t *testing.T) {
	if testing.Short() {
		t.Skip("long")
	}
	for _, seed := range []uint64{777, 2} {
		ec := ecoForTest(t, seed, 0)
		for i := 0; i < 100*DaysPerYear; i++ {
			ec.Step()
		}
		all, _ := ec.Census()
		for si, s := range Species {
			if all[si] == 0 {
				t.Errorf("seed %d: %s died out within a century (%v)", seed, s.Key, ec.Extinct)
			}
		}
	}
}

// The world's ecology saves and loads whole.
func TestEcoSaveLoad(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	w.ecoDay()
	ec := w.Eco
	for i := 0; i < 20; i++ {
		ec.Step()
	}
	all0, val0 := ec.Census()
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	b := sd.EcoZ
	t.Logf("ecology in the save: %d KB, %d records", len(b)/1024, len(ec.Animals))
	if len(b) > 600*1024 {
		t.Errorf("the ecology takes %d KB of the save", len(b)/1024)
	}
	if err := g.loadSave(sd); err != nil {
		t.Fatal(err)
	}
	ec2 := g.W.eco()
	all, val := ec2.Census()
	for si := range Species {
		if all[si] != all0[si] || val[si] != val0[si] {
			t.Fatalf("%s: %d/%d before, %d/%d after loading", Species[si].Key, all0[si], val0[si], all[si], val[si])
		}
	}
	if ec2.Day != ec.Day || ec2.Rng.S != ec.Rng.S {
		t.Fatalf("day %d→%d", ec.Day, ec2.Day)
	}
	for i := 0; i < 10; i++ {
		ec2.Step()
	}
	// a damaged record is refused, not loaded as an empty country
	good := sd.EcoZ
	sd.EcoZ, sd.eco = append([]byte(nil), good[:len(good)/2]...), nil
	if _, err := sd.ecoData(); err == nil {
		t.Fatal("a truncated ecology loaded without complaint")
	}
	sd.EcoZ, sd.eco = good, nil
	// an older save has no ecology: it grows anew rather than failing
	sd.EcoZ, sd.eco = nil, nil
	if err := g.loadSave(sd); err != nil {
		t.Fatal(err)
	}
	if a, _ := g.W.eco().Census(); a[spIdx("deer")] == 0 {
		t.Fatal("an old save's country has no deer")
	}
}
