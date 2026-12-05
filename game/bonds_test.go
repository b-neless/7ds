package game

import (
	"strings"
	"testing"
)

func TestSharedMoments(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	for name, sc := range bondScenes {
		if a := w.ByName[name]; a == nil && name != "Corin Vale" {
			t.Errorf("moments written for %q, who isn't in the village", name)
		}
		for _, s := range sc {
			if s.Gift != INone && Items[s.Gift] == nil {
				t.Errorf("%s gives an undefined item", name)
			}
		}
	}
	bram := w.ByName["Bram Ironvale"]
	r := bram.NPC.R(p.ID)
	r.Aff, r.Fam = 10, 30
	if w.nextBond(bram) != nil {
		t.Fatal("not fond enough yet")
	}
	r.Aff = 30
	var share func() string
	for _, o := range g.talkOptions(bram) {
		if strings.HasPrefix(o.label, "Spend a while") {
			share = o.fn
		}
	}
	if share == nil {
		t.Fatal("no shared moment on offer")
	}
	n := p.Inv.Count(IIronIngot)
	text := share()
	if !strings.Contains(text, "Greyford") || p.Inv.Count(IIronIngot) != n+1 || bram.NPC.Bond != 1 {
		t.Fatalf("first moment: %q", text)
	}
	if w.nextBond(bram) != nil {
		t.Fatal("one moment a day")
	}
	w.Clock += 1440
	r.Aff = 60
	if s := w.ShareMoment(bram); !strings.Contains(s, "charm") || bram.NPC.Bond != 2 {
		t.Fatalf("second moment: %q", s)
	}
	w.Clock += 1440
	if w.nextBond(bram) != nil {
		t.Fatal("only two moments")
	}
	if got, of := bondProgress(bram); got != 2 || of != 2 {
		t.Fatal("progress wrong")
	}
}
