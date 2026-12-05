package game

import (
	"strings"
	"testing"
)

// ownCottage gives the player the vacant cottage and stands them inside
// by its stove.
func ownCottage(t *testing.T, w *World) (*Building, *Object) {
	t.Helper()
	p := w.Player
	var house *Building
	for _, b := range w.Buildings {
		if b.Name == "Vacant Cottage" {
			house = b
		}
	}
	house.Owner = p
	st := w.objIn(house, OStove)
	if st == nil {
		t.Fatal("no stove in the cottage")
	}
	x, y := st.SpotPos(0)
	w.Teleport(p, st.Map, x, y)
	p.Dir = DirUp
	w.syncHomeFire()
	return house, st
}

// In a house of your own the stove warms only with a fire in it; logs of
// firewood keep it, it burns down, and a villager's stove is always warm.
func TestHomeFire(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	_, st := ownCottage(t, w)
	if st.Lit || w.heatOn(st) || st.Art != stoveArt(false) {
		t.Fatal("a bought house's stove starts lit")
	}
	cold := w.shelterWarmth(p)
	p.Inv.Add(IFirewood, 6)
	g.UseItem(IFirewood)
	if p.P.HomeFire != logBurn || !st.Lit || !w.heatOn(st) || st.Art != stoveArt(true) || p.Inv.Count(IFirewood) != 5 {
		t.Fatalf("laying a fire: %.0f minutes, lit %v", p.P.HomeFire, st.Lit)
	}
	if w.objAt(p.Map, int(p.X)/TS, int(p.Y)/TS+1) && len(w.Fires) > 0 {
		t.Fatal("made a campfire indoors")
	}
	if warm := w.shelterWarmth(p); warm <= cold {
		t.Fatalf("the fire didn't warm the house: %.0f vs %.0f cold", warm, cold)
	}
	for i := 0; i < 3; i++ {
		g.UseItem(IFirewood)
	}
	if p.P.HomeFire != homeFireMax {
		t.Fatalf("four logs: %.0f minutes", p.P.HomeFire)
	}
	if msg := w.StokeHomeFire(p); !strings.Contains(msg, "full") || p.Inv.Count(IFirewood) != 2 {
		t.Fatalf("overfilled: %q", msg)
	}
	// it burns down and goes out
	p.P.HomeFire = 3
	w.Messages = nil
	runMinutes(w, 5)
	if p.P.HomeFire != 0 || st.Lit || w.heatOn(st) {
		t.Fatal("the fire never went out")
	}
	found := false
	for _, m := range w.Messages {
		found = found || strings.Contains(m.Text, "burned out")
	}
	if !found {
		t.Fatal("no word that the fire went out")
	}
	// villagers' stoves are another matter
	for _, b := range w.Buildings {
		if b.Owner != p && b.Kind == BHouse {
			if o := w.objIn(b, OStove); o != nil && !w.heatOn(o) {
				t.Fatalf("%s's stove went cold with yours", b.Name)
			}
		}
	}
}

// A cold house in winter says so once a day; a lit fire survives a save.
func TestHomeFireWinterAndSave(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	atSeason(w, 3)
	ownCottage(t, w)
	w.Messages = nil
	runMinutes(w, 3)
	n := 0
	for _, m := range w.Messages {
		if strings.Contains(m.Text, "stove's cold") {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d cold-house notes", n)
	}
	p.Inv.Add(IFirewood, 1)
	g.UseItem(IFirewood)
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	if w.Player.P.HomeFire < logBurn-5 {
		t.Fatalf("the fire after loading: %.0f", w.Player.P.HomeFire)
	}
	for _, b := range w.Buildings {
		if b.Name == "Vacant Cottage" {
			if st := w.objIn(b, OStove); st == nil || !st.Lit {
				t.Fatal("the stove came back cold")
			}
		}
	}
}
