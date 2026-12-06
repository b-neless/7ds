package game

import (
	"strings"
	"testing"
)

// Born into the kind of household you choose, when one like it lives in
// the valley; taken in as a foundling by a childless couple; and told so
// when there's none of the kind asked for.
func TestBirthFamilies(t *testing.T) {
	for kind := 1; kind < len(BirthKinds); kind++ {
		g := newTestGame(t)
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Skin: 0xe2ad80, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36}
		pd.Start = StartChild
		pd.Birth = kind
		g.StartNew("Pip", pd, 777)
		w := g.W
		p := w.Player
		pars := w.playerParents()
		if len(pars) != 2 {
			t.Fatalf("%s: no parents", BirthKinds[kind])
		}
		h := household{pars[0], pars[1], pars[0].NPC.Home}
		any := false
		for _, x := range w.households() {
			any = any || householdKind(x, kind)
		}
		// (the households are counted after you've joined one)
		if kind == 7 {
			if !p.P.Adopted {
				t.Fatal("a foundling not taken in")
			}
			found := false
			for _, hi := range w.History {
				found = found || strings.Contains(hi.Text, "foundling") && strings.Contains(hi.Text, p.Name)
			}
			if !found {
				t.Fatal("the chronicle doesn't record the foundling")
			}
			continue
		}
		if !householdKind(h, kind) && any {
			t.Fatalf("asked for %s and born to %s and %s", BirthKinds[kind], pars[0].Name, pars[1].Name)
		}
	}
}
