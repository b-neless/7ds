package game

import "testing"

// Tables laid for meals (FIXES §21): someone sat eating at a table has a
// bowl and a cup at their place; got up, it's cleared.
func TestTableLaidForAMeal(t *testing.T) {
	w := newTestWorld(t)
	var table, chair *Object
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind != OTable || o.Hidden || table != nil {
				continue
			}
			for _, c := range m.Objects {
				if c.Kind == OChair && !c.Hidden && dist(c.X, c.Y, o.X, o.Y) < 1.5*TS && len(c.Spots) > 0 {
					table, chair = o, c
					break
				}
			}
		}
	}
	if table == nil {
		t.Skip("no table with a chair at it")
	}
	var a *Actor
	for _, x := range w.Actors {
		if x.NPC != nil && !x.Removed && !isChild(x) {
			a = x
			break
		}
	}
	bare := w.furnArt(table)
	w.Teleport(a, chair.Map, chair.X+chair.Spots[0].DX, chair.Y+chair.Spots[0].DY)
	a.Seat = chair
	a.Anim = AnSitEat
	laid := w.furnArt(table)
	if laid == bare || len(w.tableDiners(table)) != 1 {
		t.Fatalf("eating at the table and nothing set before them (%d diners)", len(w.tableDiners(table)))
	}
	diff := false
	for i := range laid.Frames[0].Pix {
		diff = diff || laid.Frames[0].Pix[i] != bare.Frames[0].Pix[i]
	}
	if !diff {
		t.Fatal("the laid table looks bare")
	}
	a.Anim = AnSit
	if w.furnArt(table) != bare {
		t.Fatal("not cleared after the meal")
	}
}
