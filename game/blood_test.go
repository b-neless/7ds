package game

import (
	"strings"
	"testing"
)

// A fight leaves blood on you; people notice and like you less; a wash
// at the well, a swim or a bath takes it off.
func TestBloodOnYourClothes(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	x, y := tileCenter(40, 40)
	w.Teleport(p, w.Over, x, y)
	wolf := w.SpawnWolf(w.Over, x+20, y, false, false, false)
	charm := w.attire(p).charm
	for i := 0; i < 4; i++ {
		wolf.Iframe = 0
		w.Damage(p, wolf, 3, 1, 0, 0, false)
	}
	if !p.P.bloodied() {
		t.Fatalf("four blows and clean (%.2f)", p.P.Blood)
	}
	if w.attire(p).charm >= charm {
		t.Fatal("blood didn't put anyone off")
	}
	if _, _, _, ok := p.P.dingy(); !ok {
		t.Fatal("the blood doesn't show")
	}
	marta := w.ByName["Marta Hollis"]
	if s := w.bloodRemark(marta); s == "" {
		t.Fatal("Marta didn't notice")
	}
	if s := w.bloodRemark(marta); s != "" {
		t.Fatal("Marta remarked twice in a day")
	}
	var warden *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleWarden {
			warden = a
			break
		}
	}
	if warden != nil {
		if s := w.bloodRemark(warden); !strings.Contains(s, "blood") && !strings.Contains(s, "Wash") {
			t.Fatalf("the Warden: %q", s)
		}
	}
	// the well
	var well *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OWell {
			well = o
		}
	}
	w.UseObject(p, well)
	if p.P.bloodied() {
		t.Fatalf("still bloodied after the well (%.2f)", p.P.Blood)
	}
	// sparring leaves nobody bloody
	p.P.Blood = 0
	sp := w.ByName["Captain Rhea Stonehart"]
	if sp != nil {
		sp.Cb.Spar = p
		sp.Iframe = 0
		w.Damage(p, sp, 2, 1, 0, 0, false)
		if p.P.Blood != 0 {
			t.Fatal("blood from a sparring bout")
		}
	}
}
