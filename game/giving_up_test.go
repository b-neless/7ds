package game

import (
	"strings"
	"testing"
)

// A child given up (NO PREDETERMINED LIFE §8, §28): a mother alone, a
// season at the end of her means. With food in the house she keeps her
// baby; with nobody to take the baby she keeps them; with nothing and the
// chapel's priest one who'd take a foundling, she leaves the baby there.
// She stays the mother; the priest raises them.
func TestAChildGivenUp(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	var mother, father *Actor
	for _, x := range w.Actors {
		if x.NPC != nil && x.NPC.Spouse != 0 && x.NPC.Pron == "she" && !x.NPC.Dead {
			mother, father = x, w.actorByID(x.NPC.Spouse)
			break
		}
	}
	if mother == nil {
		t.Skip("no couple")
	}
	baby := w.Birth(mother, father)
	alive := func() []*Actor {
		var out []*Actor
		for _, a := range w.Actors {
			if a.NPC != nil && !a.NPC.Dead && !a.Removed {
				out = append(out, a)
			}
		}
		return out
	}
	// alone: her husband gone, her family gone, nobody generous, nobody who knows the baby
	for _, k := range w.grownKin(mother) {
		k.NPC.Away = "Kingsbridge"
	}
	w.KillActor(father, "a fall", nil)
	for _, a := range alive() {
		a.NPC.Tr.Generous = 0
		delete(a.NPC.Rel, baby.ID)
	}
	mother.Coins, mother.NPC.PoorDays = 0, DaysPerYear/4
	pan := w.pantryOf(mother.NPC.Home)
	if pan == nil {
		t.Skip("no pantry")
	}
	pan.Items = map[ItemID]int{IBread: 2}
	aldo := w.ByName["Brother Aldo"]
	aldo.NPC.Tr.Generous = 0.8
	// food in the house: she keeps her baby
	w.givingUpDay(alive())
	if baby.NPC.Guardian != 0 {
		t.Fatal("given up with bread still in the house")
	}
	// nothing left, and nobody to take the baby: she keeps them
	pan.Items = map[ItemID]int{}
	aldo.NPC.Tr.Generous = 0
	w.givingUpDay(alive())
	if baby.NPC.Guardian != 0 {
		t.Fatal("given up to nobody")
	}
	// the chapel takes foundlings
	aldo.NPC.Tr.Generous = 0.8
	w.givingUpDay(alive())
	if baby.NPC.Guardian != aldo.ID || baby.NPC.Home != aldo.NPC.Home {
		t.Fatal("not left with the chapel")
	}
	if baby.NPC.Parents[0] != mother.ID {
		t.Fatal("she's no longer the baby's mother on record")
	}
	found := false
	for _, h := range w.History {
		if strings.Contains(h.Text, "left her baby") && strings.Contains(h.Text, "chapel door") {
			found = true
		}
	}
	if !found {
		t.Fatal("not in the chronicle")
	}
}
