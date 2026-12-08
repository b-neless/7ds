package game

import (
	"fmt"
	"strings"
)

// Burials out in the realm (WORLD BIRTH §17). Someone who dies in a place
// out in the realm is buried there, not in the valley's yard: in the yard
// beside their town's chapel or temple if it has one, or in the burial
// ground at the edge of the houses if not; by the road, or by the camp,
// for those who die travelling. The grave has their name on it and stays
// (kept with the place's record, laid again whenever the place is), and
// the place's chronicle has it.

// LiveGrave: someone buried in a live place.
type LiveGrave struct {
	ID   int    `json:"i"`
	Name string `json:"n"`
	Day  int    `json:"d"`
	X, Y int
}

// buryAbroad: one of a live place's people laid to rest there.
func (w *World) buryAbroad(a *Actor) {
	lp := w.livePlace(regionOf(a))
	if lp == nil {
		return
	}
	for _, g := range lp.Graves {
		if g.ID == a.ID {
			return // (buried once)
		}
	}
	m := w.liveMap(lp)
	if m == nil {
		return
	}
	x, y, where := w.graveSpot(lp, m)
	if x < 0 {
		return
	}
	g := &LiveGrave{ID: a.ID, Name: a.Name, Day: w.dayIndex(), X: x, Y: y}
	lp.Graves = append(lp.Graves, g)
	w.layGrave(m, g)
	w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s was buried %s.", a.Name, where), a.ID)
}

// layGrave: a grave's stone on the place's ground.
func (w *World) layGrave(m *Map, g *LiveGrave) {
	if w.objAtTile(m, g.X, g.Y) != nil {
		return
	}
	o := w.put(m, OGrave, g.X, g.Y, 1, 1, graveArt(uint32(g.ID)))
	o.Name = g.Name
}

// graveSpot: where the next of a place's dead is laid: beside its chapel
// or temple, or at the burial ground by the houses' edge (rows from its
// corner), or by the road or the camp; and how to say where.
func (w *World) graveSpot(lp *LivePlace, m *Map) (int, int, string) {
	ox, oy, where := 2, 2, "in the burial ground at the edge of "+lp.Name
	switch lp.Facts.S.Kind {
	case "road":
		ox, oy, where = m.W/2+6, m.H/2+5, "by the road, where the family had stopped"
	case "sea":
		ox, oy, where = m.W/2-6, m.H/2, "given to the sea from the deck, as sailors are" // (ships.go)
	case "wild", "camp":
		ox, oy, where = m.W/2+7, m.H/2+5, "by the camp at "+strings.TrimPrefix(lp.Name, "the camp at ")
	default:
		for _, b := range m.Facades {
			if b.Kind == BChapel && (strings.HasPrefix(b.Name, "Chapel ") || strings.HasPrefix(b.Name, "Temple ")) {
				ox, oy, where = b.X+b.W+1, b.Y, "in the yard by the "+b.Name
				break
			}
		}
	}
	for r := 0; r < 12; r++ {
		for dy := 0; dy <= r; dy++ {
			for dx := 0; dx <= r; dx++ {
				if max(dx, dy) != r {
					continue
				}
				x, y := ox+dx*2, oy+dy*2 // rows a step apart
				if !m.In(x, y) || !m.Walkable(x, y) || m.BldAt(x, y) >= 0 || m.facAt != nil && m.facAt[y*m.W+x] >= 0 {
					continue
				}
				if t := m.At(x, y); t == TCobble || t == TDirt || t == TFarm || t == TBridge {
					continue // not in the street or the fields
				}
				if w.objAtTile(m, x, y) != nil || w.objAtTile(m, x, y+1) != nil {
					continue
				}
				return x, y, where
			}
		}
	}
	return -1, -1, ""
}
