package game

import (
	"strings"
	"testing"
)

// With nobody to keep it, the Archive closes: the door's locked, the
// books wear fast, the valley hears; you can offer to keep it and it
// opens again, and kept by you it stays kept only while you're there now
// and then; it survives a save.
func TestArchiveClosesWithoutAKeeper(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	b := w.BuildingByKind(BLibrary)
	mira := w.ByName["Mira Venn"]
	if b == nil || mira == nil {
		t.Skip("no Archive or keeper")
	}
	if w.archiveKeeper() != mira || !w.archiveKept() {
		t.Fatal("Mira doesn't keep the Archive")
	}
	mira.NPC.Dead = true
	w.archiveKeepDay()
	if !b.Shut || !b.Locked || b.IsOpen(11) {
		t.Fatal("the Archive stays open with nobody to keep it")
	}
	closed := false
	for _, n := range w.Notices {
		closed = closed || strings.Contains(n, "closed")
	}
	if !closed {
		t.Fatal("nobody was told")
	}
	if w.archiveKept() {
		t.Fatal("kept, with no keeper")
	}
	// it survives a save, shut
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	if err := g.loadSave(sd); err != nil {
		t.Fatal(err)
	}
	w = g.W
	p = w.Player
	b = w.BuildingByKind(BLibrary)
	if !b.Shut {
		t.Fatal("open again after a load")
	}
	// you take it on
	if s := w.KeepTheArchive(); w.archiveKeeper() != p || !strings.Contains(s, "yours") {
		t.Fatalf("couldn't take it on: %s", s)
	}
	w.archiveKeepDay()
	if b.Shut || b.Locked || !b.IsOpen(11) {
		t.Fatal("still shut with a keeper")
	}
	// kept only if you're there now and then
	w.Clock += 12 * 1440
	if w.archiveKept() {
		t.Fatal("kept, though you haven't been in twelve days")
	}
	x, y := b.Center()
	w.Teleport(p, b.Map, x, y)
	w.archiveKeepDay()
	if !w.archiveKept() {
		t.Fatal("not kept, though you're there")
	}
}
