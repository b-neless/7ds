package game

import (
	"fmt"
	"sort"
)

// Libraries close (LIFE §89). The Venn Archive is kept by Mira Venn, and
// after her by whoever takes it on. With nobody to keep it, it closes:
// the door's locked, no one reads or borrows there, the books wear fast
// and some crumble past reading, and the valley hears of it. It opens
// again when someone takes it on: a villager who loves books, in time,
// or you (ask the elder): keep it by being there now and then, as a
// keeper should, or the books wear as if it had none.

// archiveKeeper: who keeps the Archive now, if anyone.
func (w *World) archiveKeeper() *Actor {
	if mv := w.ByName["Mira Venn"]; mv != nil && mv.NPC != nil && !mv.NPC.Dead && !mv.Removed && w.ArchiveKeeper == 0 {
		return mv
	}
	if w.ArchiveKeeper != 0 {
		if a := w.actorByID(w.ArchiveKeeper); a != nil && !a.Removed && (a.NPC == nil || !a.NPC.Dead) && (a.P == nil || !a.P.Dead) {
			return a
		}
	}
	return nil
}

// archiveKept: kept today: a keeper, and (if it's you) you've been there
// lately.
func (w *World) archiveKept() bool {
	k := w.archiveKeeper()
	if k == nil {
		return false
	}
	if k == w.Player {
		return w.dayIndex()-w.ArchiveVisit <= 10
	}
	return true
}

// archiveKeepDay: the door shut or open, and successors found.
func (w *World) archiveKeepDay() {
	b := w.BuildingByKind(BLibrary)
	if b == nil {
		return
	}
	if p := w.Player; p != nil && w.archiveKeeper() == p && p.Map == b.Map && w.BuildingAt(p.Map, p.X, p.Y) == b {
		w.ArchiveVisit = w.dayIndex()
	}
	k := w.archiveKeeper()
	switch {
	case k == nil && !b.Shut:
		b.Shut, w.ArchiveShut, b.Locked = true, true, true
		w.ArchiveKeeper = 0
		w.PostNotice(fmt.Sprintf("Day %d: The %s is closed: there's nobody to keep it. The books are locked in.", w.Day(), b.Name))
		w.ChronicleKind(HGeneral, 2, fmt.Sprintf("The %s closed, with nobody left to keep it.", b.Name))
	case k == nil && b.Shut && hash01(fmt.Sprintf("arch:%d", w.dayIndex())) < 0.03:
		if a := w.bookishVillager(); a != nil {
			w.takeOnArchive(a)
		}
	case k != nil && b.Shut:
		b.Shut, w.ArchiveShut, b.Locked = false, false, false
	}
}

// bookishVillager: someone who'd take the Archive on.
func (w *World) bookishVillager() *Actor {
	var c []*Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || isChild(a) || a.Kind != KNPC || n.Away != "" {
			continue
		}
		if n.Role == RoleScholar || n.Tr.Curious > 0.7 && n.Tr.Social < 0.6 {
			c = append(c, a)
		}
	}
	sort.Slice(c, func(i, j int) bool { return c[i].ID < c[j].ID })
	if len(c) == 0 {
		return nil
	}
	return c[0]
}

// takeOnArchive: a new keeper, and the door open again.
func (w *World) takeOnArchive(a *Actor) {
	b := w.BuildingByKind(BLibrary)
	w.ArchiveKeeper = a.ID
	w.ArchiveVisit = w.dayIndex()
	if b != nil {
		b.Shut, w.ArchiveShut, b.Locked = false, false, false
	}
	w.PostNotice(fmt.Sprintf("Day %d: %s has taken on the keeping of the Archive. It's open again.", w.Day(), a.Name))
	w.ChronicleKind(HGeneral, 2, fmt.Sprintf("%s took on the keeping of the Archive.", a.Name), a.ID)
}

// KeepTheArchive: you ask the elder to let you keep it.
func (w *World) KeepTheArchive() string {
	p := w.Player
	if w.isMinor(p) {
		return "\"When you're grown, perhaps.\""
	}
	if k := w.archiveKeeper(); k != nil {
		return fmt.Sprintf("\"%s keeps the Archive.\"", k.Name)
	}
	w.takeOnArchive(p)
	return "\"The Archive's yours to keep, then. Air it, dust it, mend what you can, and be there; the books know when they're left.\""
}

// restoreArchiveShut: after a load.
func (w *World) restoreArchiveShut() {
	if b := w.BuildingByKind(BLibrary); b != nil {
		b.Shut = w.ArchiveShut
		if b.Shut {
			b.Locked = true
		}
	}
}
