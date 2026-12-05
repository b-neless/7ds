package game

import (
	"strings"
	"testing"
)

func TestTreasureMaps(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	// the caravan master sells one now and then
	p.Coins = 100
	if !w.caravanHasMap() {
		t.Fatal("no map for sale")
	}
	w.BuyTreasureMap(w.ByName["Oswin Pell"])
	if p.Inv.Count(ITreasureMap) != 1 || p.Coins != 100-treasureMapPrice || w.caravanHasMap() {
		t.Fatal("buying the map went wrong")
	}
	marks := len(p.P.Marks)
	msg := w.ReadTreasureMap(p)
	tr := p.P.Treasure
	if tr == nil || !strings.Contains(msg, "of the village") || len(p.P.Marks) != marks+1 || p.Inv.Count(ITreasureMap) != 0 {
		t.Fatalf("reading the map: %q", msg)
	}
	mk := p.P.Marks[len(p.P.Marks)-1]
	if iabs(mk.TX-tr.TX) > 3 || iabs(mk.TY-tr.TY) > 3 {
		t.Fatal("the cross is nowhere near the treasure")
	}
	// it survives a save while you look
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w, p = g.W, g.W.Player
	var spot *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OTreasure && o.TX == tr.TX && o.TY == tr.TY {
			spot = o
		}
	}
	if spot == nil || p.P.Treasure == nil {
		t.Fatal("the hunt wasn't saved")
	}
	if w.objectAction(p, spot) != "Dig here" {
		t.Fatal("no way to dig at the spot")
	}
	p.P.Weapon = INone
	if msg := w.DigTreasure(p, spot); !strings.Contains(msg, "pick") {
		t.Fatalf("dug barehanded: %q", msg)
	}
	p.P.Weapon = IPickaxe
	coins := p.Coins
	msg = w.DigTreasure(p, spot)
	if p.Coins < coins+40 || p.P.Treasure != nil || !strings.Contains(msg, "strongbox") {
		t.Fatalf("digging: %q", msg)
	}
	for _, o := range w.Over.Objects {
		if o.Kind == OTreasure && !o.Hidden {
			t.Fatal("the turned earth is still there")
		}
	}
	if i := p.P.MarkNear(w.Over.ID, tr.TX, tr.TY, 5); i >= 0 {
		t.Fatal("the cross is still on your map")
	}
	// barrows give one up now and then
	found := false
	for i := 0; i < 200 && !found; i++ {
		found = w.treasureFromBarrow(p) != ""
	}
	if !found || p.Inv.Count(ITreasureMap) != 1 {
		t.Fatal("barrows never give up a map")
	}
}
