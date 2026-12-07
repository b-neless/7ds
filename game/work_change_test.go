package game

import (
	"strings"
	"testing"
)

// Changing trades (NO PREDETERMINED LIFE §11, §12, §52): the baker dies and
// her bakery stands vacant until a real person takes it up: the grown heir
// first; with only a child heir and nobody of the household, it waits; then
// someone struggling for a living takes it. Nothing is invented.
func TestTradesChangeHands(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	alive := func() []*Actor {
		var out []*Actor
		for _, a := range w.Actors {
			if a.NPC != nil && !a.NPC.Dead && !a.Removed {
				out = append(out, a)
			}
		}
		return out
	}
	bakery := w.BuildingByKind(BBakery)
	hettie := w.ByName["Hettie Crumb"]
	if bakery == nil || hettie == nil {
		t.Fatal("no bakery or baker")
	}
	if w.workDay(alive()); hettie.NPC.Role != RoleBaker || bakery.Vacant != 0 {
		t.Fatal("a kept bakery changed hands")
	}
	people := len(w.Actors)
	w.KillActor(hettie, "old age", nil)
	if bakery.Vacant == 0 {
		t.Fatal("her bakery isn't vacant")
	}
	heir := bakery.Owner
	if heir == nil || heir.NPC == nil || isChild(heir) || heir.NPC.Work != nil && keeperRole[heir.NPC.Work.Kind] != 0 {
		// no grown heir free to take it on: give her one, a farmer cousin
		for _, a := range alive() {
			if !isChild(a) && a.NPC.Role == RoleFarmer {
				heir = a
				break
			}
		}
		bakery.Owner = heir
	}
	w.workDay(alive())
	k := w.keeperOf(bakery, RoleBaker, alive())
	if k == nil || k != heir {
		t.Fatalf("the bakery wasn't taken up by its heir %s", heir.Name)
	}
	found := false
	for _, h := range w.History {
		if strings.Contains(h.Text, k.Name) && strings.Contains(h.Text, "took up "+bakery.Name) {
			found = true
		}
	}
	if !found {
		t.Fatal("not in the chronicle")
	}
	// the new baker dies too; a child heir, nobody of the house, nobody poor: it waits
	w.KillActor(k, "a fever", nil)
	var kid *Actor
	for _, a := range alive() {
		if isChild(a) {
			kid = a
			break
		}
	}
	bakery.Owner = kid
	for _, a := range alive() {
		if a.NPC.Home == bakery || a.NPC.Work == bakery {
			a.NPC.Home, a.NPC.Work = nil, nil
		}
		a.NPC.PoorDays = 0
		if a.Coins < 5 {
			a.Coins = 20
		}
	}
	w.workDay(alive())
	if w.keeperOf(bakery, RoleBaker, alive()) != nil || bakery.Vacant == 0 {
		t.Fatal("a child heir and nobody else, yet someone took it up")
	}
	// someone struggling for a living a year: takes up the empty bakery
	var poor *Actor
	for _, a := range alive() {
		if !isChild(a) && a != k && a.NPC.Role != RoleElder && (a.NPC.Work == nil || keeperRole[a.NPC.Work.Kind] == 0) {
			poor = a
			break
		}
	}
	if poor == nil {
		t.Fatal("nobody without a workplace of their own")
	}
	poor.Coins = 0
	for i := 0; i < 400 && poor.NPC.Role != RoleBaker; i++ {
		w.DayOffset++
		w.workDay(alive())
		poor.Coins = 0
	}
	if poor.NPC.Role != RoleBaker || poor.NPC.Work != bakery {
		t.Fatal("the struggling villager never took up the vacant bakery")
	}
	if len(w.Actors) != people {
		t.Fatal("someone was made up to keep the bakery")
	}
}
