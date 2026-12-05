package game

import (
	"strings"
	"testing"
)

// winterIce: a world a few days into winter with the shallows frozen.
func winterIce(t *testing.T, w *World, hour float64) {
	t.Helper()
	w.Clock = float64(3*DaysPerSeason-w.DayOffset+iceFromDay)*1440 + hour*60
	for w.Season() != 3 || w.SeasonDay() < iceFromDay {
		w.Clock += 1440
	}
	w.applySeason(true)
	w.applyIce()
	if !w.iceOn() {
		t.Fatal("no ice in winter")
	}
}

// Cut a hole in the ice with an axe and fish through it: winter fish,
// burbot after dark, and the hole closes overnight.
func TestIceFishing(t *testing.T) {
	w := newTestWorld(t)
	winterIce(t, w, 18)
	m, p := w.Over, w.Player
	// stand on the ice facing more ice
	sx, sy, found := 0, 0, false
	for _, i := range w.shallows {
		tx, ty := int(i)%m.W, int(i)/m.W
		if m.At(tx, ty) == TIce && m.At(tx+1, ty) == TIce && w.objAtTile(m, tx+1, ty) == nil && m.BldAt(tx+1, ty) < 0 && m.Block[ty*m.W+tx] == 0 {
			sx, sy, found = tx, ty, true
			break
		}
	}
	if !found {
		t.Fatal("no stretch of ice two tiles wide")
	}
	p.Map = m
	p.X, p.Y = tileCenter(sx, sy)
	p.Dir = DirRight
	p.P.Weapon = INone
	if it := w.FindInteract(p); it != nil && it.Ice {
		t.Fatal("offered to cut ice with bare hands")
	}
	if msg := w.CutIceHole(p); !strings.Contains(msg, "axe") {
		t.Fatalf("cut ice without a tool: %q", msg)
	}
	p.Inv.Add(IAxe, 1)
	p.P.Weapon = IAxe
	it := w.FindInteract(p)
	if it == nil || !it.Ice || it.Label != "Cut a fishing hole" {
		t.Fatalf("no prompt to cut the ice: %+v", it)
	}
	st := p.St
	if msg := w.CutIceHole(p); !strings.Contains(msg, "hole") {
		t.Fatalf("cutting: %q", msg)
	}
	hole := w.iceHoleAhead(p)
	if hole == nil || hole.TX != sx+1 || hole.TY != sy || p.St >= st || p.P.wearOf(IAxe) <= 0 {
		t.Fatalf("hole %+v, stamina %.0f→%.0f, wear %.3f", hole, st, p.St, p.P.wearOf(IAxe))
	}
	if m.Block[sy*m.W+sx+1] == 0 {
		t.Fatal("you could walk into the hole")
	}
	if it := w.FindInteract(p); it == nil || it.Obj != hole || it.Label != "Fish through the ice" || w.UseObject(p, hole) != "icefish" {
		t.Fatalf("can't fish the hole: %+v", it)
	}
	// what bites: winter fish only, burbot in the dark
	night, day := map[ItemID]int{}, map[ItemID]int{}
	w.Clock += 3 * 60 // full dark
	for i := 0; i < 400; i++ {
		night[w.FishCatch(p)]++
	}
	w.Clock += 15 * 60 // noon tomorrow-ish: a fresh look in daylight
	for w.Hour() != 12 {
		w.Clock += 60
	}
	for i := 0; i < 400; i++ {
		day[w.FishCatch(p)]++
	}
	for _, c := range []map[ItemID]int{night, day} {
		if c[IEel] > 0 || c[ISalmon] > 0 {
			t.Fatalf("summer fish under the ice: %v", c)
		}
	}
	if night[IBurbot] < 80 || day[IBurbot] >= night[IBurbot] || day[IPerch]+day[IPike] == 0 {
		t.Fatalf("night %v, day %v", night, day)
	}
	// overnight a skin of ice closes it
	w.newDay()
	if w.iceHoleAhead(p) != nil || m.Block[sy*m.W+sx+1] != 0 {
		t.Fatal("the hole stayed open overnight")
	}
	// no holes in a spell's thawing ice, nor where there's no ice
	p.Dir = DirLeft
	m.T[sy*m.W+sx-1] = TGrass
	if _, _, ok := w.iceAhead(p); ok {
		t.Fatal("offered to cut a hole in grass")
	}
}

// The bank spots face the ice in winter: no fishing until a hole is cut
// there, then fishing through it.
func TestFishSpotsFreeze(t *testing.T) {
	w := newTestWorld(t)
	winterIce(t, w, 10)
	p := w.Player
	var spot *Object
	for _, o := range w.ObjectsOf(w.Over, OFishSpot) {
		if _, _, _, frozen := w.fishSpotIce(o); frozen {
			spot = o
			break
		}
	}
	if spot == nil {
		t.Fatal("no fishing spot faces the ice")
	}
	if lbl := w.objectAction(p, spot); lbl != "The river's frozen" {
		t.Fatalf("label %q", lbl)
	}
	if msg := w.UseObject(p, spot); !strings.Contains(msg, "frozen") || !strings.Contains(msg, "axe") {
		t.Fatalf("fished into ice: %q", msg)
	}
	tx, ty, _, _ := w.fishSpotIce(spot)
	w.placeIceHole(spot.Map, tx, ty, nil)
	if lbl := w.objectAction(p, spot); lbl != "Fish through the ice" || w.UseObject(p, spot) != "fish" {
		t.Fatalf("label %q with a hole cut", lbl)
	}
	// standing at the spot facing the hole, the catch is a winter one
	sx, sy := spot.SpotPos(0)
	p.Map, p.X, p.Y = spot.Map, sx, sy
	p.Dir = spot.Spots[0].Dir
	if w.iceHoleAhead(p) == nil {
		t.Fatal("the hole isn't in front of the spot")
	}
}

// Wen cuts his own hole in front of a spot and fishes the winter through.
func TestWenFishesTheIce(t *testing.T) {
	w := newTestWorld(t)
	winterIce(t, w, 8)
	var wen *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleFisher {
			wen = a
			break
		}
	}
	if wen == nil {
		t.Skip("no fisher in this valley")
	}
	var spot *Object
	for _, o := range w.ObjectsOf(w.Over, OFishSpot) {
		if _, _, _, frozen := w.fishSpotIce(o); frozen {
			spot = o
			break
		}
	}
	st := w.iceFisherSteps(wen, spot)
	if len(st) != 3 {
		t.Fatalf("%d steps: want walk, cut, fish", len(st))
	}
	before := len(w.ObjectsOf(w.Over, OIceHole))
	act := newAct(ActWork, "fishing", st...)
	act.Interruptible = false
	w.SetActivity(wen, act)
	got := false
	for i := 0; i < 6*60 && !got; i++ {
		runMinutes(w, 1)
		for _, h := range w.ObjectsOf(w.Over, OIceHole) {
			if h.Owner == wen {
				got = true
			}
		}
	}
	if !got || len(w.ObjectsOf(w.Over, OIceHole)) <= before {
		t.Fatalf("Wen cut no hole (%s at %.0f,%.0f)", wen.NPC.Act.Label, wen.X, wen.Y)
	}
	// with the hole there he fishes without cutting another
	if st := w.iceFisherSteps(wen, spot); len(st) != 2 {
		t.Fatalf("%d steps with a hole already cut", len(st))
	}
}

// Every bank spot faces the river (two used to stand in a dry meadow).
func TestFishSpotsOnTheBank(t *testing.T) {
	w := newTestWorld(t)
	spots := w.ObjectsOf(w.Over, OFishSpot)
	if len(spots) < 4 {
		t.Fatalf("%d fishing spots", len(spots))
	}
	for _, s := range spots {
		if f := w.Over.At(s.TX+dirOfSpot(s), s.TY); !f.IsWater() && f != TIce {
			t.Fatalf("the spot at %d,%d faces %v, not water", s.TX, s.TY, f)
		}
	}
}
