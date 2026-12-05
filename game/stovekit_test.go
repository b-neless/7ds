package game

import "testing"

// A stove of your own: cook at home without a fee.
func TestStoveKit(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	cottage := w.buildingNamed("Vacant Cottage")
	p.Coins = cottagePrice
	w.BuyCottage(w.ByName["Oswin Pell"])
	p.Inv.Add(IStoveKit, 1)
	msg := ""
place:
	for ty := cottage.Y + 1; ty < cottage.Y+cottage.H-1; ty++ {
		for tx := cottage.X + 1; tx < cottage.X+cottage.W-1; tx++ {
			x, y := tileCenter(tx, ty)
			w.Teleport(p, cottage.Map, x, y)
			for _, d := range []int{DirUp, DirLeft, DirRight} {
				p.Dir = d
				msg = w.PlaceKit(p, IStoveKit)
				if p.Inv.Count(IStoveKit) == 0 {
					break place
				}
			}
		}
	}
	if p.Inv.Count(IStoveKit) != 0 {
		t.Fatalf("couldn't place the stove: %q", msg)
	}
	var st *Object
	for _, o := range cottage.Map.Objects {
		if o.Kind == OStove && o.Owner == p {
			st = o
		}
	}
	if st == nil {
		t.Fatal("no stove")
	}
	if lbl := w.objectAction(p, st); lbl != "Work at the stove" {
		t.Fatalf("stove offers %q", lbl)
	}
	if fee, _, why := w.stationAccess(p, st); fee != 0 || why != "" {
		t.Fatalf("charged at your own stove: %d %q", fee, why)
	}
}
