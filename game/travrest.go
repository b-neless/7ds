package game

import "fmt"

// A travellers' rest (LIFE §93). The valley's healing is Elsie's practice,
// Brother Aldo's sick beds at the chapel (a village work), and what Elsie
// teaches her apprentices; travellers have only a corner of the Kettle's
// floor. Once a traveller has been hurt or fallen ill here, the elder adds
// a travellers' rest to the village's works: a timber shelter by the
// Kettle with a cot kept for them. Built (from what the village gives, as
// any work), hurt or sick travellers are nursed there, and a travelling
// fighter hurt at the Bouts stays until they're well before taking the
// road home.

func init() {
	workDefs = append(workDefs, workDef{Key: "travrest", Title: "A travellers' rest by the Kettle", Short: "the travellers' rest",
		Desc:  "When a traveller's hurt or taken ill here there's nowhere for them but a corner of the Kettle's floor. A shelter by the inn with a cot kept for them would let them mend before the road.",
		Needs: map[ItemID]int{IWood: 8, ICloth: 3, IHerb: 3},
		Build: travRestBuild, When: (*World).travRestWanted})
}

// travRestWanted: once a traveller's been hurt or ill in the valley.
func (w *World) travRestWanted() bool { return w.TravHurt > 0 }

// travRestBuild: a shelter and a cot, on open ground by the Kettle.
func travRestBuild(w *World, m *Map, tx, ty int) *Object {
	b := w.BuildingByKind(BTavern)
	if b == nil {
		return nil
	}
	for r := 1; r < 8; r++ {
		for _, c := range [][2]int{{b.X + b.W + r, b.Y + b.H - 2}, {b.X + b.W + r, b.Y + b.H}, {b.X - 2 - r, b.Y + b.H - 2}, {b.X + b.W/2, b.Y + b.H + r}} {
			x, y := c[0], c[1]
			if !w.floorClear(m, x, y) || !w.floorClear(m, x+1, y) || w.objAtTile(m, x+1, y-1) != nil || m.BldAt(x, y) >= 0 {
				continue
			}
			sh := w.put(m, OShelter, x+1, y, 2, 1, nativeArt(18, 31, PaintShelter(2, true)))
			sh.Name = "The travellers' rest"
			cot := w.bed(m, x, y, false, 0xe8e0d0)
			cot.Name = "Travellers' cot"
			cot.Infirmary = true
			return cot
		}
	}
	return nil
}

// travellersCot: the cot kept for travellers, free for this one.
func (w *World) travellersCot(a *Actor) *Object {
	for _, o := range w.Over.Objects {
		if o.Kind == OBed && o.Name == "Travellers' cot" && !o.Hidden && (a.Seat == o || o.FreeSpot(SpSleep, a) >= 0) {
			return o
		}
	}
	return nil
}

// noteTravellerHurt: a traveller hurt or ill here; the rest is wanted.
func (w *World) noteTravellerHurt(a *Actor) {
	if a.NPC == nil || a.NPC.Role != RoleTraveller {
		return
	}
	if w.TravHurt == 0 {
		w.PostNotice(fmt.Sprintf("Day %d: %s, a traveller, was hurt here with nowhere to mend but the Kettle's floor. The elder means to put up a travellers' rest.", w.Day(), a.Name))
	}
	w.TravHurt++
}
