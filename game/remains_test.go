package game

import (
	"strings"
	"testing"
)

// A death leaves a body with what they really had; examining it shows
// only what can be seen; taking from it is robbing the dead unless you're
// kin, and their family react; giving their things back means a great
// deal; the funeral passes what's left to the heir; and a body keeps
// across a save.
func TestRemainsAndBelongings(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	var dead, heir *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !isChild(a) && a.NPC.Spouse != 0 && !a.Removed {
			if h := w.actorByID(a.NPC.Spouse); h != nil && !h.Removed && h.NPC != nil {
				dead, heir = a, h
				break
			}
		}
	}
	if dead == nil {
		t.Skip("no married couple")
	}
	tx, ty := w.openMeadow(60, 40, 6, 4)
	x, y := tileCenter(tx+2, ty+1)
	w.Teleport(dead, w.Over, x, y)
	dead.Inv.Items = map[ItemID]int{IBread: 2, IDagger: 1}
	dead.Coins = 23
	w.KillActor(dead, "struck down", nil)
	var body *Object
	for _, o := range w.Over.Objects {
		if o.Kind == ORemains && o.Var == dead.ID {
			body = o
		}
	}
	if body == nil {
		t.Fatal("no body left behind")
	}
	if body.Items[IDagger] != 1 || body.Items[IGoldCoin] != 23 || body.Items[IKeepsake] != 1 || body.Owner != heir {
		t.Fatalf("the body doesn't carry what they had: %v (heir %v)", body.Items, body.Owner)
	}
	// examining: only what can be seen
	w.Teleport(p, w.Over, x-TS, y)
	dead.NPC.R(p.ID).Fam = 20
	look := w.ExamineRemains(p, body)
	if !strings.Contains(look, dead.Name) || !strings.Contains(look, "dagger") || !strings.Contains(look, "violence") {
		t.Fatalf("examining showed: %q", look)
	}
	// taking, watched by the family
	heir.Sleeping, heir.Seat = false, nil
	w.Teleport(heir, w.Over, x+2*TS, y)
	r := heir.NPC.R(p.ID)
	r.Aff = 30
	offences := w.Crime.Offences
	w.TakeFrom(p, body, IKeepsake)
	w.TakeFrom(p, body, IGoldCoin)
	if p.Inv.Count(IKeepsake) != 1 || body.Items[IGoldCoin] != 0 {
		t.Fatal("couldn't take from the body")
	}
	if r.Aff >= 30 || heir.NPC.RecallAbout(p.ID, MemTheft) == nil || w.Crime.Offences <= offences {
		t.Fatal("robbing the dead in front of the family went unremarked")
	}
	// bringing it back
	r.Aff = 0
	msg := w.GiveGift(heir, IKeepsake)
	if !strings.Contains(msg, w.keepsakeOf(dead.ID)) || r.Aff < 20 {
		t.Fatalf("returning the keepsake: %q (aff %.0f)", msg, r.Aff)
	}
	// it keeps across a save
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	body = nil
	for _, o := range w.Over.Objects {
		if o.Kind == ORemains && o.Var == dead.ID {
			body = o
		}
	}
	if body == nil || body.Items[IDagger] != 1 {
		t.Fatal("the body and their things didn't survive a save")
	}
	// laid to rest: what's left goes to the heir
	heir = w.actorByID(heir.ID)
	w.Ceremonies = nil
	daggers := heir.Inv.Count(IDagger)
	w.Clock += 3 * 1440
	w.remainsDay()
	if heir.Inv.Count(IDagger) <= daggers {
		t.Fatal("the heir didn't get what was left")
	}
	for _, o := range w.Over.Objects {
		if o.Kind == ORemains && o.Var == dead.ID && !o.Hidden {
			t.Fatal("never laid to rest")
		}
	}
}
