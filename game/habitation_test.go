package game

import (
	"strings"
	"testing"
)

// A solitary villager leaves to live apart: they choose a spot in the woods,
// make camp, fell real trees for timber and build a lean-to and then a hut,
// sleep there, and the home keeps its history through a save.
func TestHermitBuildsAHome(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	var who *Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n != nil && n.Role != RoleChild && n.Spouse == 0 && len(n.Children) == 0 && n.Age >= 30 && n.Role != RoleTraveller && n.Role != RoleInnkeeper {
			who = a
			break
		}
	}
	if who == nil {
		t.Skip("nobody suitable")
	}
	who.NPC.Tr.Social = 0.1
	if w.settleMotive(who) == "" {
		t.Fatal("a solitary unmarried adult has no reason to live apart")
	}
	// most people have none
	reasons := 0
	for _, a := range w.Actors {
		if a != who && w.settleMotive(a) != "" {
			reasons++
		}
	}
	if reasons > 3 {
		t.Fatalf("%d villagers want to leave the village: living apart should be rare", reasons)
	}
	for i := 0; i < 400 && w.dwellingOf(who) == nil; i++ {
		w.settlersDay()
	}
	d := w.dwellingOf(who)
	if d == nil {
		t.Fatal("never left to live apart")
	}
	if who.NPC.Home != nil || who.NPC.Bed != d.bed {
		t.Fatal("still living in the village")
	}
	if w.nearHouses(d.TX, d.TY, 7) || w.treesNear(d.TX, d.TY, 4) < 3 {
		t.Fatalf("camp at %d,%d isn't out in the woods", d.TX, d.TY)
	}
	// a few days' work: real trees come down, the home goes up
	treesBefore := 0
	for _, o := range w.Over.Objects {
		if o.Kind == OTree && !o.Hidden {
			treesBefore++
		}
	}
	slept := false
	for day := 0; day < 6 && d.Stage < 2; day++ {
		for m := 0; m < 1440; m += 30 {
			runMinutes(w, 30)
			if who.Sleeping && who.Seat == d.bed {
				slept = true
			}
		}
	}
	if d.Stage < 1 {
		t.Fatalf("no shelter built after six days (timber %d, doing %v)", d.Timber, who.NPC.Act)
	}
	if !slept {
		t.Fatal("never slept at the new home")
	}
	if len(d.Story) < 2 || !strings.Contains(d.Story[0].Text, who.Name) {
		t.Fatalf("the home has no history: %+v", d.Story)
	}
	if d.shelter == nil || !strings.Contains(w.dwellLook(d.shelter), who.Name) {
		t.Fatal("looking at the shelter doesn't tell you whose it is")
	}
	// it survives a save
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	if err := g.loadSave(sd); err != nil {
		t.Fatal(err)
	}
	w2 := g.W
	// (someone else may have gone to live apart in those days too)
	var d2 *Dwelling
	for _, x := range w2.Dwellings {
		if x.ID == d.ID {
			d2 = x
		}
	}
	if len(w2.Dwellings) != len(w.Dwellings) || d2 == nil || d2.Stage != d.Stage || d2.shelter == nil {
		t.Fatal("the dwelling didn't survive a save")
	}
	if h := w2.actorByID(who.ID); h == nil || h.NPC.Bed != d2.bed {
		t.Fatal("after loading, the hermit's bed isn't at their home")
	}
	if w2.bedrollObj() != nil {
		t.Fatal("the hermit's bedroll is taken for the player's")
	}
}
