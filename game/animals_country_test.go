package game

import "testing"

// Animals differ by country (BIRTH §243): over the same two hundred village
// households, the hot south keeps goats and no sheep, the cold north sheep
// and fewer hens, the hills both.
func TestAnimalsByCountry(t *testing.T) {
	count := func(fam string) (hens, goats, sheep int) {
		for h := 1; h <= 200; h++ {
			n, g, s, _ := animalsFor(fam, "village", h*7919, 1)
			if n > 0 {
				hens++
			}
			if g {
				goats++
			}
			if s {
				sheep++
			}
		}
		return
	}
	sh, sg, ss := count("south")
	nh, ng, ns := count("north")
	_, hg, hs := count("hills")
	if ss != 0 || sg < 70 || ns < 50 || ng >= sg || hg < 40 || hs < 40 {
		t.Fatalf("south %d goats %d sheep; north %d goats %d sheep; hills %d goats %d sheep", sg, ss, ng, ns, hg, hs)
	}
	if sh != 200 || nh != 200 {
		// (a household getting by keeps hens wherever it is)
		t.Fatalf("hens: south %d, north %d", sh, nh)
	}
	_, _, _, _ = animalsFor("north", "town", 5, 0)
	poorN, poorS := 0, 0
	for h := 1; h <= 200; h++ {
		if n, _, _, _ := animalsFor("north", "village", h*7919, 0); n > 0 {
			poorN++
		}
		if n, _, _, _ := animalsFor("south", "village", h*7919, 0); n > 0 {
			poorS++
		}
	}
	if poorN >= poorS {
		t.Fatalf("the north's poor keep as many hens (%d) as the south's (%d)", poorN, poorS)
	}
}
