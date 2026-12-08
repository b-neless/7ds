package game

import (
	"strings"
	"testing"
)

// The lands counted from the map (WORLD BIRTH §21): every square of land
// in one of the landmasses, every settlement on one, the census saying so.
func TestTheLandsCounted(t *testing.T) {
	w := newTestWorld(t)
	sizes, towns := w.landmasses()
	land := 0
	r := w.Realm
	for y := 0; y < r.H; y++ {
		for x := 0; x < r.W; x++ {
			if r.at(x, y) != RBSea {
				land++
			}
		}
	}
	sum, nt := 0, 0
	for i := range sizes {
		sum += sizes[i]
		nt += towns[i]
		if i > 0 && sizes[i] > sizes[i-1] {
			t.Fatal("not biggest first")
		}
	}
	live := 0
	for _, s := range r.Settlements {
		if !s.Abandoned {
			live++
		}
	}
	if sum != land || nt != live || len(sizes) == 0 {
		t.Fatalf("%d squares in the lands of %d; %d settlements of %d", sum, land, nt, live)
	}
	if c := w.landsCensus(); !strings.Contains(c, "one continent") {
		t.Fatalf("the census: %q", c)
	}
}
