package game

import (
	"strings"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// LIFE §180, §183–185: SIN's directory of the gifted, overlays, bodies,
// the crafting catalogue and the history search.
func TestSinInspection(t *testing.T) {
	g := newTestGame(t)
	g.Sin = &SinUI{}
	w := g.W
	p := w.Player
	// bodies: read and set, yours and a villager's
	sin(t, g, "/body bladder 70")
	if p.P.Relief != 70 {
		t.Fatal("couldn't set your bladder")
	}
	a := villager(w)
	out := sin(t, g, "/body \""+a.Name+"\" fun 12")
	if a.NPC.Needs[NFun] != 12 || !strings.Contains(out, "fun 12") {
		t.Fatalf("villager's body: %q", out)
	}
	// the catalogue: every recipe, with sources and what it does
	out = sin(t, g, "/recipes")
	if !strings.Contains(out, "Arming sword at the anvil") || !strings.Contains(out, "mining iron seams") || !strings.Contains(out, "damage") {
		t.Fatalf("the catalogue: %.300s", out)
	}
	cat := w.catalogue()
	if len(cat) < len(Recipes)/2 {
		t.Fatalf("the catalogue has %d of %d recipes", len(cat), len(Recipes))
	}
	issues := 0
	for _, ce := range cat {
		issues += len(ce.Issues)
	}
	t.Logf("%d recipes, %d known issues", len(cat), issues)
	if issues > 0 {
		t.Fatal("a recipe needs something with no way to get it: /recipes issues")
	}
	// history
	out = sin(t, g, "/history search Kingsbridge")
	if !strings.Contains(out, "government") && !strings.Contains(out, "chronicle") {
		t.Fatalf("history search: %.300s", out)
	}
	if out := sin(t, g, "/history search building"); !strings.Contains(out, "The Gilded Kettle") {
		t.Fatal("buildings aren't in the history")
	}
	kid := w.Birth(a, w.actorByID(a.NPC.Spouse))
	if kid != nil {
		if out := sin(t, g, "/family \""+kid.Name+"\""); !strings.Contains(out, a.Name) {
			t.Fatalf("family line: %q", out)
		}
	}
	// magic users and overlays
	sin(t, g, "/magic users")
	sin(t, g, "/overlay people")
	if g.overlay != OverlayPeople || len(w.overlayLabels(OverlayPeople)) == 0 {
		t.Fatal("the overlay shows no one")
	}
	fb := e.NewImage(ScreenW, ScreenH)
	g.drawOverlay(fb)
	sin(t, g, "/overlay off")
}
