package game

import (
	"strings"
	"testing"
)

// Losing a parent (NO PREDETERMINED LIFE §7, §90): a father dies leaving a
// mother with a little one. His mother-in-law sends coin and, widowed and
// alone, comes to live with them; a neighbour who knew him brings bread
// from her own pantry. Help is only what real people have to give.
func TestHelpAfterADeath(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	var mother, father *Actor
	for _, x := range w.Actors {
		if x.NPC != nil && x.NPC.Spouse != 0 && x.NPC.Pron == "she" && !x.NPC.Dead {
			mother, father = x, w.actorByID(x.NPC.Spouse)
			break
		}
	}
	if mother == nil || father == nil {
		t.Skip("no couple")
	}
	kid := w.Birth(mother, father)
	kid.NPC.Born -= 2 * DaysPerYear
	home := mother.NPC.Home
	for _, r := range append([]*Actor(nil), home.Residents...) {
		if r != mother && r != father && r != kid {
			w.MoveHouse(r, w.BuildingByKind(BTavern))
		}
	}
	// a widowed grandmother living alone, with coin
	var gran, nb *Actor
	for _, x := range w.Actors {
		if x.NPC == nil || x == mother || x == father || isChild(x) || x.NPC.Home == nil || x.NPC.Home == home || x.NPC.Home.Kind == BTavern {
			continue
		}
		if gran == nil {
			gran = x
		} else if nb == nil && x.NPC.Home != gran.NPC.Home {
			nb = x
		}
	}
	if gran == nil || nb == nil {
		t.Fatal("not enough households")
	}
	mother.NPC.Parents[0] = gran.ID
	gran.NPC.Born = w.dayIndex() - 58*DaysPerYear
	if sp := w.actorByID(gran.NPC.Spouse); sp != nil {
		sp.NPC.Spouse = 0
	}
	gran.NPC.Spouse = 0
	for _, r := range append([]*Actor(nil), gran.NPC.Home.Residents...) {
		if r != gran {
			w.MoveHouse(r, w.BuildingByKind(BTavern))
		}
	}
	gran.Coins = 100
	// a neighbour who knew him, with bread in her pantry
	nb.NPC.R(father.ID).Aff = 50
	np := w.pantryOf(nb.NPC.Home)
	mp := w.pantryOf(home)
	if np == nil || mp == nil {
		t.Skip("a house without a pantry")
	}
	if np.Items == nil {
		np.Items = map[ItemID]int{}
	}
	np.Items[IBread] += 3
	before, coins := mp.Items[IBread], mother.Coins
	w.KillActor(father, "a fever", nil)
	if mother.Coins < coins+10 || gran.Coins > 90 {
		t.Fatalf("no coin from his wife's mother: %d → %d", coins, mother.Coins)
	}
	if mp.Items[IBread] <= before {
		t.Fatal("the neighbour brought nothing")
	}
	if gran.NPC.Home != home {
		t.Fatal("the widowed grandmother alone didn't come to help with the little one")
	}
	found := false
	for _, h := range w.History {
		if strings.Contains(h.Text, "family and neighbours helped "+mother.Name) {
			found = true
		}
	}
	if !found {
		t.Fatal("not in the chronicle")
	}
}
