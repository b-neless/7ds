package game

import (
	"fmt"

	e "github.com/b-neless/7ds/engine"
)

// The lost (LIFE §37). Someone who dies out in the wilds, far from the
// houses and the roads, isn't found unless someone comes by: nobody
// buries them, because nobody knows where they lie. After a week the
// family mourn them as missing. In a season the leaves and earth cover
// them, and they lie as a mound with what they had with them, food long
// gone, until someone happens on them; brush the leaves away and you'll
// know them by what's there, and the family can lay them to rest at
// last. Nothing is added that wasn't theirs.

const (
	lostMissingDays = 7
	lostCoveredDays = 45
)

// remoteSpot: far from anyone's way: no house within a long walk, off the
// roads, in the trees.
func (w *World) remoteSpot(o *Object) bool {
	if o.Map == nil || o.Map != w.Over {
		return o.Map != nil && o.Map.Under
	}
	tx, ty := o.TX, o.TY
	if w.nearHouses(tx, ty, 16) {
		return false
	}
	if t := w.Over.At(tx, ty); t == TCobble || t == TDirt {
		return false
	}
	return w.treesNear(tx, ty, 4) >= 3
}

// lostHour: whoever comes near finds them.
func (w *World) lostHour() {
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind != ORemains || o.Hidden || o.Found {
				continue
			}
			if !w.remoteSpot(o) {
				o.Found = true
				continue
			}
			for _, a := range w.Actors {
				if a.Removed || a.Map != o.Map || a.Kind != KNPC && a.Kind != KPlayer || dist(a.X, a.Y, o.X, o.Y) > 3*TS {
					continue
				}
				if a.NPC != nil && a.NPC.Dead {
					continue
				}
				if o.Covered {
					if a == w.Player {
						continue // under the leaves: only looking finds them
					}
					continue
				}
				w.foundLost(o, a)
				break
			}
		}
	}
}

// foundLost: someone's come on them; the family will lay them to rest.
func (w *World) foundLost(o *Object, by *Actor) {
	o.Found = true
	o.Stage = w.dayIndex() + 1 // laid to rest from now, as if newly dead
	d := w.deadOf(o)
	name := "someone"
	if d != nil {
		name = d.Name
	}
	if o.Missing {
		w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s, missing since they went into the woods, was found at last by %s.", name, by.Name), by.ID)
		w.PostNotice(fmt.Sprintf("Day %d: %s has been found. They'll be laid to rest.", w.Day(), name))
	}
	if by == w.Player {
		w.Toast(fmt.Sprintf("You've found %s, lying where they fell. The family will be told.", name), 0xd0c8b8)
	}
}

// lostDay: missing after a week; covered after a season.
func (w *World) lostDay() {
	today := w.dayIndex()
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind != ORemains || o.Hidden || o.Found {
				continue
			}
			died := o.Stage - 1
			d := w.deadOf(o)
			if !o.Missing && today-died >= lostMissingDays {
				o.Missing = true
				if d != nil {
					w.ChronicleKind(HDeath, 2, fmt.Sprintf("%s went into the wilds and never came back.", d.Name), d.ID)
					if h := o.Owner; h != nil && h.NPC != nil {
						h.NPC.Remember(w, MemGrief, d.ID, 0.9, "lost "+firstName(d.Name)+" in the wilds")
					}
				}
			}
			if !o.Covered && today-died >= lostCoveredDays {
				o.Covered = true
				w.coverRemains(o)
			}
		}
	}
}

// coverRemains: under the leaves and the earth.
func (w *World) coverRemains(o *Object) {
	o.Art = single(paintLeafMound(), 16, 8)
	o.Name = "A low mound under the leaves"
}

// UncoverMound: you brush the leaves away.
func (w *World) UncoverMound(p *Actor, o *Object) string {
	if !o.Covered {
		return ""
	}
	o.Covered = false
	d := w.deadOf(o)
	if d != nil {
		o.Art = single(paintRemains(d), 16, 8)
		o.Name = "The remains of " + d.Name
	}
	w.foundLost(o, p)
	what := "old bones and rotted cloth"
	if o.Items[IKeepsake] > 0 && d != nil {
		what += fmt.Sprintf(", and a keepsake you know for %s's", firstName(d.Name))
	}
	return "You brush the leaves away: " + what + "."
}

func paintLeafMound() *Img {
	m := e.NewImage(32, 14)
	m.FillEllipse(1, 2, 30, 11, e.Hex(0x6a5030))
	m.FillEllipse(4, 3, 10, 5, e.Hex(0x9a6a2a))
	m.FillEllipse(16, 5, 9, 4, e.Hex(0x8a7a2a))
	m.Set(9, 6, e.Hex(0xc08a3a))
	m.Set(20, 7, e.Hex(0xb04a2a))
	m.Outline(cOutline)
	return m
}
