package game

import (
	"strings"
	"testing"
)

// Mira takes one of each specimen her cabinet lacks, pays for them and for
// finished shelves; the insects sold to her count; the whole cabinet is a
// deed; it's all saved.
func TestArchiveCabinet(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	mira := w.ByName["Mira Venn"]
	if mira == nil {
		t.Fatal("no Mira")
	}
	p.Inv.Add(IFish, 1)
	p.Inv.Add(IPerch, 2)
	p.Inv.Add(IRamsons, 1)
	coins := p.Coins
	msg := w.Donate(mira)
	if p.Inv.Count(IPerch) != 1 || p.Inv.Count(IFish) != 0 || p.Coins-coins != 24 || !strings.Contains(msg, "3 of 19") {
		t.Fatalf("donating: %q (%d gold)", msg, p.Coins-coins)
	}
	if len(w.donatable()) != 0 {
		t.Fatal("offered the same perch twice")
	}
	p.P.Caught = map[ItemID]int{IFish: 1}
	if rows := strings.Join(logRows(p), "\n"); !strings.Contains(rows, "River trout: 1  (in the Archive)") {
		t.Fatalf("codex:\n%s", rows)
	}
	// the rest of the fish: the shelf is done
	for _, id := range []ItemID{IEel, ISalmon, IPike, IBurbot} {
		p.Inv.Add(id, 1)
	}
	coins = p.Coins
	if msg := w.Donate(mira); !strings.Contains(msg, "fish of the Wend") || p.Coins-coins != 4*8+60 {
		t.Fatalf("finishing the fish: %q (%d gold)", msg, p.Coins-coins)
	}
	// insects sold count
	for k := range bugSpeciesList {
		p.Inv.Add(bugSpeciesList[k].Item, 1)
	}
	w.SellInsects(mira)
	for _, id := range forageKinds {
		p.Inv.Add(id, 1)
	}
	w.Donate(mira)
	if !p.P.collectionDone() {
		n, of := p.P.cabinetCount()
		t.Fatalf("cabinet %d of %d", n, of)
	}
	w.checkDeeds()
	if _, ok := p.P.Deeds["naturalist"]; !ok {
		t.Fatal("no naturalist deed")
	}
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	if !g.W.Player.P.collectionDone() {
		t.Fatal("the cabinet emptied on loading")
	}
}
