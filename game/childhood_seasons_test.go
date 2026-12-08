package game

import (
	"strings"
	"testing"
)

// The first outing, the farm's seasons, the road remembered (BIRTH §96,
// §146, §154): the first time a little one is carried out of doors is made
// a moment of and kept, once; a farmer wants a child's hand most at
// planting and harvest; days on the road or at sea are remembered.
func TestFirstOutingAndTheFarmsSeasons(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	cr := p.CarriedBy
	if cr == nil {
		t.Fatal("the newborn isn't carried")
	}
	var x, y float64
	for tx := 50; tx < 75 && x == 0; tx++ {
		for ty := 30; ty < 55 && x == 0; ty++ {
			cx, cy := tileCenter(tx, ty)
			if w.Over.Walkable(tx, ty) && w.BuildingAt(w.Over, cx, cy) == nil {
				x, y = cx, cy
			}
		}
	}
	w.Teleport(cr, w.Over, x, y)
	w.Teleport(p, w.Over, x, y)
	p.Sleeping = false
	n := len(w.devOf(p).Memories)
	w.hearingTick()
	w.hearingTick()
	d := w.devOf(p)
	if _, ok := d.Seen["outdoors"]; !ok || len(d.Memories) != n+1 || !strings.Contains(d.Memories[n].Text, "out of doors for the first time") || d.Memories[n].Who != cr.ID {
		t.Fatalf("the first time out of doors wasn't kept once (%d memories after %d)", len(d.Memories), n)
	}
	farmer := &Actor{NPC: &NPC{Role: RoleFarmer}}
	smith := &Actor{NPC: &NPC{Role: RoleSmith}}
	if helpChance(farmer, 2) <= helpChance(farmer, 1) || helpChance(farmer, 0) <= helpChance(smith, 0) {
		t.Fatal("planting and harvest want no more of a farmer's child")
	}
}
