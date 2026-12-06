package game

import (
	"strings"
	"testing"
)

// A Warden's spear and mail are the Wardens', not theirs to leave: laid
// to rest, the kit goes back to the Post's armoury and only their own
// things go to their kin; taking it off the body draws a Warden's word;
// handing it back to a Warden puts it back on the rack.
func TestWardensKit(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	var dead, other *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && a.NPC.Role == RoleWarden && !a.Removed {
			if dead == nil {
				dead = a
			} else if other == nil {
				other = a
			}
		}
	}
	if dead == nil || other == nil {
		t.Skip("fewer than two Wardens")
	}
	post := w.BuildingByKind(BWarden)
	tx, ty := w.openMeadow(60, 40, 6, 4)
	x, y := tileCenter(tx+2, ty+1)
	w.Teleport(dead, w.Over, x, y)
	dead.Inv.Items = map[ItemID]int{IBread: 1}
	dead.NPC.Worn = map[EquipSlot]ItemID{SlotBody: IChainShirt}
	dead.NPC.Weapon = ISpear
	w.KillActor(dead, "struck down", nil)
	var body *Object
	for _, o := range w.Over.Objects {
		if o.Kind == ORemains && o.Var == dead.ID {
			body = o
		}
	}
	if body == nil || body.Items[ISpear] != 1 || body.Items[IChainShirt] != 1 {
		t.Fatalf("the body: %v", body)
	}
	// taking the spear, watched by a Warden
	other.Sleeping, other.Seat = false, nil
	w.Teleport(other, w.Over, x+2*TS, y)
	w.Teleport(p, w.Over, x-TS, y)
	tr := other.NPC.R(p.ID).Aff
	w.TakeFrom(p, body, ISpear)
	if p.Inv.Count(ISpear) == 0 || other.NPC.R(p.ID).Aff >= tr || other.NPC.RecallAbout(p.ID, MemTheft) == nil {
		t.Fatal("taking the Wardens' spear went unremarked")
	}
	// handing it back
	n := post.Stock[ISpear]
	if msg := w.GiveGift(other, ISpear); !strings.Contains(msg, "Back on the rack") || post.Stock[ISpear] != n+1 {
		t.Fatalf("handing it back: %q", msg)
	}
	// laid to rest: the mail to the armoury, the bread to the kin
	mail := post.Stock[IChainShirt]
	heir := body.Owner
	w.layToRest(body, dead)
	if post.Stock[IChainShirt] != mail+1 {
		t.Fatal("the mail didn't go back to the armoury")
	}
	if heir != nil && heir.NPC != nil && heir.Inv.Count(IChainShirt) > 0 {
		t.Fatal("the Wardens' mail went to the family")
	}
}
