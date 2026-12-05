package game

import (
	"strings"
	"testing"
)

func TestLittleHappenings(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	w.Clock = 9.5 * 60

	// a lost ring
	w.loseRing()
	h := w.Happening
	if h == nil || h.Kind != "ring" {
		t.Fatal("no ring lost")
	}
	if !strings.Contains(w.Notices[len(w.Notices)-1], "LOST") {
		t.Fatal("no notice about the ring")
	}
	owner := w.actorByID(h.Who)
	owner.Sleeping = false
	// a save while it's lost
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w, p = g.W, g.W.Player
	owner = w.actorByID(h.Who)
	owner.Sleeping = false
	var ring *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OLostRing {
			ring = o
		}
	}
	if ring == nil || w.Happening == nil {
		t.Fatal("the lost ring wasn't saved")
	}
	if w.objectAction(p, ring) == "" {
		t.Fatal("can't pick it up")
	}
	if msg := w.UseObject(p, ring); !strings.Contains(msg, firstName(owner.Name)) || p.Inv.Count(ILostRing) != 1 {
		t.Fatalf("picking it up: %q", msg)
	}
	opt := false
	for _, o := range g.talkOptions(owner) {
		opt = opt || o.label == "I found your ring"
	}
	if !opt {
		t.Fatal("no way to give it back")
	}
	coins, aff := p.Coins, owner.NPC.R(p.ID).Aff
	w.ReturnRing(owner)
	if p.Coins != coins+15 || owner.NPC.R(p.ID).Aff <= aff || p.Inv.Count(ILostRing) != 0 || !w.Happening.Done {
		t.Fatal("returning the ring went wrong")
	}

	// a cat up a tree (on a dry day: in the rain the child rightly shelters)
	w.Weather.Kind, w.Weather.Forced, w.Weather.Rain, w.Weather.Snow = WClear, true, 0, 0
	w.clearHappening()
	w.catUpTree()
	h = w.Happening
	if h == nil || h.Kind != "cat" {
		t.Fatal("no cat in a tree")
	}
	kid := w.actorByID(h.Who)
	kid.Sleeping, kid.KO = false, false
	kid.NPC.Act = nil
	for i := 0; i < 12; i++ {
		runMinutes(w, 10)
		if tx, ty := kid.TileXY(); iabs(tx-h.TX) <= 2 && iabs(ty-h.TY) <= 3 {
			break
		}
	}
	tx, ty := kid.TileXY()
	if iabs(tx-h.TX) > 2 || iabs(ty-h.TY) > 3 {
		t.Fatalf("%s isn't waiting under the tree (at %d,%d, tree %d,%d, doing %v)", kid.Name, tx, ty, h.TX, h.TY, kid.NPC.Act)
	}
	var cat *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OCatTree {
			cat = o
		}
	}
	aff = kid.NPC.R(p.ID).Aff
	if msg := w.UseObject(p, cat); !strings.Contains(msg, "cat") || kid.NPC.R(p.ID).Aff <= aff {
		t.Fatalf("rescuing the cat: %q", msg)
	}
	for _, o := range w.Over.Objects {
		if o.Kind == OCatTree && !o.Hidden {
			t.Fatal("the cat is still up the tree")
		}
	}
}
