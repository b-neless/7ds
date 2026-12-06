package game

import (
	"strings"
	"testing"
)

// People talk in their own ways: the village holds many manners; a
// formal speaker doesn't drop their letters and a fisher says "aye"; the
// same words come out differently from different mouths; slips and quips
// are occasional; a half answer is completed when you ask again.
func TestMannersOfSpeech(t *testing.T) {
	w := newTestWorld(t)
	seen := map[Manner]int{}
	var formal, plain *Actor
	for _, a := range w.Actors {
		if a.NPC == nil || a.Kind != KNPC {
			continue
		}
		m := w.mannerOf(a)
		seen[m]++
		if formalRole(a) && formal == nil {
			formal = a
		}
		if a.NPC.Role == RoleFisher || a.NPC.Role == RoleFarmer {
			plain = a
		}
	}
	if len(seen) < 6 {
		t.Fatalf("only %d manners of speech in the whole village: %v", len(seen), seen)
	}
	if formal == nil || plain == nil {
		t.Fatal("need a formal speaker and a fisher or farmer")
	}
	plain.NPC.Tr.Curious = 0.3
	line := "Yes, I'm sure it's there. Don't worry."
	f := w.mannered(formal, line, IVillage, false)
	if strings.Contains(f, "I'm") || strings.Contains(f, "it's") || strings.Contains(f, "Don't") {
		t.Fatalf("a formal speaker dropped their letters: %q", f)
	}
	r := w.mannered(plain, line, IVillage, false)
	if !strings.Contains(r, "Aye") {
		t.Fatalf("a fisher or farmer didn't say aye: %q", r)
	}
	if f == r {
		t.Fatal("two people said it the same way")
	}
	// slips and flourishes now and then, not every time
	for _, a := range w.Actors {
		if a.NPC == nil || a.Kind != KNPC || w.mannerOf(a) == MPlain || formalRole(a) || rustic(a) {
			continue
		}
		changed := 0
		for i := 0; i < 300; i++ {
			a.NPC.lastIn = IUnknown
			if w.mannered(a, "It's a fine day.", IWeather, false) != "It's a fine day." {
				changed++
			}
		}
		if changed == 0 || changed > 160 {
			t.Fatalf("%s (%s) changed %d of 300 lines", a.Name, MannerNames[w.mannerOf(a)], changed)
		}
	}
	// the impatient cut a long answer short; asked again, they give it all
	var imp *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && a.NPC.Role != RoleChild && !formalRole(a) && !rustic(a) {
			imp = a
			break
		}
	}
	imp.NPC.Tr = Traits{Temper: 1, Diligent: 1, Social: 0.4, Brave: 0.9, Cheer: 0.5, Curious: 0.3, Generous: 0.5}
	if m := w.mannerOf(imp); m != MImpatient {
		t.Fatalf("a hot-tempered, hard-driving soul isn't impatient: %s", MannerNames[m])
	}
	long := "The valley was settled long ago. The mill came after. Then the chapel."
	cut := false
	for i := 0; i < 40 && !cut; i++ {
		imp.NPC.lastIn = IUnknown
		if s := w.mannered(imp, long, IVillage, false); strings.Contains(s, "Ask again") {
			cut = true
			if again := w.mannered(imp, long, IVillage, false); again != long {
				t.Fatalf("asked again, still cut short: %q", again)
			}
		}
	}
	if !cut {
		t.Fatal("never cut a long answer short")
	}
	// the merry sometimes don't follow, but never twice running
	imp.NPC.Tipsy = 0.9
	missed, twice := 0, false
	for i := 0; i < 400; i++ {
		w.Clock += 20
		if w.misunderstands(imp, IVillage) {
			missed++
			if w.misunderstands(imp, IVillage) {
				twice = true
			}
		}
	}
	if missed == 0 || missed > 80 || twice {
		t.Fatalf("misunderstood %d of 400 (twice running: %v)", missed, twice)
	}
	if correctTime("It's about 3 o'clock.") != "It's about 2— no, 3 o'clock." {
		t.Fatal(correctTime("It's about 3 o'clock."))
	}
}
