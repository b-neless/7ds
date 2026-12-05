package game

import (
	"strings"
	"testing"
)

func TestToolWearAndMending(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	p.Inv.Add(IAxe, 1)
	p.P.Weapon = IAxe
	if wearFactor(p) != 1 {
		t.Fatal("a new axe should bite fully")
	}
	for i := 0; i < 400; i++ {
		w.wearHit(p, false)
	}
	if p.P.wearOf(IAxe) < 1 || wearFactor(p) > 0.6 {
		t.Fatalf("after 400 hits the axe should be worn out (wear %.2f, factor %.2f)", p.P.wearOf(IAxe), wearFactor(p))
	}
	// felling a tree takes more strokes with a blunt axe
	var tree *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OTree && !o.Hidden && o.Var != 3 {
			tree = o
			break
		}
	}
	hp := tree.HP
	w.hitObject(p, tree, Items[IAxe].Weapon, false)
	blunt := hp - tree.HP
	tree.HP = hp
	p.P.Wear[IAxe] = 0
	w.hitObject(p, tree, Items[IAxe].Weapon, false)
	sharp := hp - tree.HP
	tree.HP = hp
	if blunt >= sharp {
		t.Fatalf("a blunt stroke (%.1f) should do less than a sharp one (%.1f)", blunt, sharp)
	}
	// the smith mends it, for a price that goes through the forge's books
	p.P.Wear[IAxe] = 0.9
	bram := w.ByName["Bram Ironvale"]
	var mend func() string
	for _, o := range g.talkOptions(bram) {
		if strings.HasPrefix(o.label, "Mend my gear") {
			mend = o.fn
		}
	}
	if mend == nil {
		t.Fatal("the smith should offer to mend worn gear")
	}
	p.Coins = 200
	sales := 0
	if l := bram.NPC.Work.Ledger; l != nil {
		sales = l.Sales
	}
	price, _ := w.mendPrice(p)
	reply := mend()
	if p.P.wearOf(IAxe) != 0 || p.Coins != 200-price || price <= 0 {
		t.Fatalf("mending: %q (wear %.2f, coins %d, price %d)", reply, p.P.wearOf(IAxe), p.Coins, price)
	}
	if l := bram.NPC.Work.Ledger; l != nil && l.Sales <= sales {
		t.Fatal("the mending fee should be a forge sale")
	}
	// saved
	p.P.Wear[IAxe] = 0.42
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	if g.W.Player.P.wearOf(IAxe) != 0.42 {
		t.Fatal("wear wasn't saved")
	}
}
