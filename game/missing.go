package game

import (
	"fmt"
	"math"
)

// Missing people (NO PREDETERMINED LIFE §9, §20, §56). An expedition may
// lose someone without anyone seeing them die: in a river crossing, a
// storm, the wilds. They come home missing, not dead. What really happened
// is settled then, and kept from everyone but SIN:
//
//   - some did die out there, on a day nobody knows;
//   - some lived: taken in by a far community, held by strangers, or simply
//     a long way from any road, and come home years later with that story,
//     their children grown in the meantime.
//
// Meanwhile the family doesn't know. They grieve as for the missing, not
// the dead; the spouse is still married; children left with someone stay
// there. After seven years without word the family takes them for dead:
// a spouse is free to marry again, and if they truly died, they're
// counted dead from then. Anyone who comes back finds the valley as it now
// is, a remarried spouse included.

// Missing: what the family knows, and the truth.
type Missing struct {
	Since    int    // the day word came home
	Where    string // what the family were told
	Back     int    // the day they'll walk home (0: never, they died out there)
	Story    string // where they really were, or how they really died
	Believed bool   // the family has taken them for dead
	Alive    bool   // alive elsewhere, not coming home (a child taken away, taken.go)
}

// missingYears: how long before a family stops hoping.
const missingYears = 7

// goneMissing: word comes home with the expedition that someone was lost.
func (w *World) goneMissing(t *Actor, x *Expedition, m *ExpMember) {
	n := t.NPC
	key := fmt.Sprintf("missing:%d:%d", x.ID, t.ID)
	mi := &Missing{Since: w.dayIndex(), Where: m.Fate + " on " + x.Name}
	if hash01(key+":lived") < 0.35 {
		years := 2 + int(hash01(key+":years")*14)
		mi.Back = w.dayIndex() + years*DaysPerYear
		mi.Story = []string{
			"carried off by the river and taken in, half drowned, by a far valley's herders, who kept them through the winters till they were fit to walk home",
			"held by the people of the hills, who took them for a spy, until a new headman let them go",
			"lamed by the fall and living years in a forest community that had never seen a road, until they could make the journey",
			"lost and walking, then working their passage from settlement to settlement, a season at a time",
		}[int(hash01(key+":story")*4)%4]
	} else {
		mi.Story = "died " + m.Fate + ", where nobody saw"
	}
	n.Missing = mi
	n.Expedition = 0
	w.keeperGone(t) // their workplace stands vacant (work_change.go)
	t.Removed = true
	n.Away = "missing"
	w.leaveHome(t)
	w.ChronicleKind(HGeneral, 2, fmt.Sprintf("%s did not come home from %s: %s. Nobody knows if they're alive.", t.Name, x.Name, m.Fate), t.ID)
	for _, o := range w.Actors {
		if o.NPC == nil || o == t || o.NPC.Dead {
			continue
		}
		if r := o.NPC.Rel[t.ID]; r != nil && (r.Aff > 30 || r.Family) || o.NPC.Spouse == t.ID {
			o.NPC.Remember(w, MemGrief, t.ID, 0.7, firstName(t.Name)+" went missing, out past the maps")
			o.NPC.Emo.Sad = math.Min(1, o.NPC.Emo.Sad+0.5)
		}
	}
}

// missingDay: seven years without word, and the family stops hoping; a
// missing person who lived walks home on their day.
func (w *World) missingDay() {
	today := w.dayIndex()
	for _, t := range w.Actors {
		n := t.NPC
		if n == nil || n.Missing == nil || n.Dead {
			continue
		}
		mi := n.Missing
		if mi.Back > 0 && today >= mi.Back {
			w.comesHome(t)
			continue
		}
		if !mi.Believed && today-mi.Since >= missingYears*DaysPerYear {
			mi.Believed = true
			if sp := w.actorByID(n.Spouse); sp != nil && sp.NPC != nil && sp.NPC.Spouse == t.ID {
				sp.NPC.Spouse = 0 // free to marry again, believing themselves widowed
				sp.NPC.Remember(w, MemGrief, t.ID, 0.6, "gave up hoping "+firstName(t.Name)+" would come home")
			}
			w.ChronicleKind(HDeath, 1, fmt.Sprintf("%s, missing these %d years, is taken for dead.", t.Name, missingYears), t.ID)
			if mi.Back == 0 && !mi.Alive {
				// truly gone: counted dead from now, the day itself never known
				n.Dead, n.DeathCause, n.DeathDay = true, mi.Story, mi.Since
				w.childrenBackHome(t)
			}
		}
	}
}

// comesHome: a missing person walks back into the valley, years on.
func (w *World) comesHome(t *Actor) {
	n := t.NPC
	mi := n.Missing
	n.Missing = nil
	n.Away = ""
	t.Removed = false
	if sp := w.actorByID(n.Spouse); n.Spouse != 0 && (sp == nil || sp.NPC == nil || sp.NPC.Dead || sp.NPC.Spouse != t.ID) {
		n.Spouse = 0 // married again, believing them dead, or gone themselves
	}
	if h := n.Home; h != nil {
		h.Residents = append(h.Residents, t)
		if len(h.Doors) > 0 {
			dx, dy := h.DoorTile(0)
			w.Teleport(t, h.Map, float64(dx)*TS+TS/2, float64(dy+1)*TS+TS/2)
		}
	}
	years := (w.dayIndex() - mi.Since) / DaysPerYear
	n.Remember(w, MemRescued, 0, 0.9, "came home after "+itoa(years)+" years: "+mi.Story)
	for _, o := range w.Actors {
		if o.NPC == nil || o == t || o.NPC.Dead {
			continue
		}
		if r := o.NPC.Rel[t.ID]; r != nil && (r.Aff > 30 || r.Family) {
			o.NPC.Remember(w, MemHelped, t.ID, 0.8, firstName(t.Name)+" came home, alive, after "+itoa(years)+" years")
			o.NPC.Emo.Sad = math.Max(0, o.NPC.Emo.Sad-0.5)
		}
	}
	w.childrenBackHome(t)
	w.ChronicleKind(HGeneral, 3, fmt.Sprintf("%s came home after %d years, believed lost: %s.", t.Name, years, mi.Story), t.ID)
}
