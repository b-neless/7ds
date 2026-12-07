package game

import (
	"fmt"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Deeds: things you've done in this world, recorded the day you first did
// them. Nothing here is required; it's a diary of a life, not a checklist.

type deed struct {
	id, title, desc string
	done            func(w *World) bool
}

func (w *World) relicsFound() int {
	n := 0
	for _, r := range w.Relics {
		if r.Found {
			n++
		}
	}
	return n
}

var deeds = []deed{
	{"warden", "Sworn", "Become a Warden of Kingsbridge.", func(w *World) bool { return w.Player.P.Rank >= 1 }},
	{"bronze", "Bronze and better", "Pass the Captain's exam.", func(w *World) bool { return w.Player.P.Rank >= 2 }},
	{"relic", "Threads of the world", "Find one of the seven relics.", func(w *World) bool { return w.relicsFound() >= 1 }},
	{"relics7", "All seven", "Hold all seven relics.", func(w *World) bool { return w.relicsFound() >= 7 }},
	{"married", "Wed", "Marry at the Chapel of the Dawn.", func(w *World) bool { return w.Player.P.Spouse != 0 }},
	{"parent", "A new thread", "Have a child.", func(w *World) bool { return len(w.Player.P.Children) > 0 }},
	{"home", "A roof of your own", "Own a house.", func(w *World) bool {
		for _, b := range w.Buildings {
			if b.Owner == w.Player {
				return true
			}
		}
		return false
	}},
	{"horse", "Hooves", "Own a horse.", func(w *World) bool { return w.myHorse() != nil }},
	{"friend", "A true friend", "Be loved by someone (affection 80+).", func(w *World) bool {
		for _, a := range w.Actors {
			if a.NPC != nil && !a.NPC.Dead && a.NPC.R(w.Player.ID).Aff >= 80 {
				return true
			}
		}
		return false
	}},
	{"enemy", "Bad blood", "Be hated by someone (affection -60 or less).", func(w *World) bool {
		for _, a := range w.Actors {
			if a.NPC != nil && !a.NPC.Dead && a.NPC.R(w.Player.ID).Aff <= -60 {
				return true
			}
		}
		return false
	}},
	{"lore", "Keeper of stories", "Learn 40 pieces of the world's history.", func(w *World) bool { return len(w.Player.P.Lore) >= 40 }},
	{"reader", "Bookworm", "Finish 8 books.", func(w *World) bool { return len(w.Player.P.ReadTitles) >= 8 }},
	{"smith", "Hand of the forge", "Reach 25 smithing.", func(w *World) bool { return w.Player.P.Skill("smithing") >= 25 }},
	{"rich", "Strongbox", "Have 1,000 gold, carried or saved.", func(w *World) bool { return w.Player.Coins+w.Player.P.Bank >= 1000 }},
	{"famous", "Known in Hearthmoor", "Be talked about across the kingdom (renown 30+ in Hearthmoor).", func(w *World) bool { return w.Player.P.Fame["Hearthmoor"] >= 30 }},
	{"iron", "Iron and will", "Lose an arm and wear an iron one.", func(w *World) bool { return w.Player.P.Prosthetic }},
	{"scarred", "Old wounds", "Carry three scars.", func(w *World) bool { return w.Player.P.Injury.Scars >= 3 }},
	{"companion", "Not alone", "Travel with a companion.", func(w *World) bool { return len(w.companions()) > 0 }},
	{"wanted", "Notorious", "Reach three stars of notoriety.", func(w *World) bool { return w.Crime.Stars() >= 3 }},
	{"year", "A year in the valley", "Live through a whole year.", func(w *World) bool { return w.Player.P.Days >= DaysPerYear }},
	{"naturalist", "Naturalist of the valley", "Fill the Archive's cabinet: every fish, wild food and insect.", func(w *World) bool { return w.Player.P.collectionDone() }},
	{"heir", "The family goes on", "Carry on as your own child.", func(w *World) bool { return len(w.Ancestors) > 0 && w.Player.P.Codex["heir"] }},
}

// checkDeeds records any newly done deeds (with the day).
func (w *World) checkDeeds() {
	p := w.Player
	if p == nil || p.P == nil {
		return
	}
	if p.P.Deeds == nil {
		p.P.Deeds = map[string]int{}
	}
	for _, d := range deeds {
		if _, ok := p.P.Deeds[d.id]; ok {
			continue
		}
		if d.done(w) {
			p.P.Deeds[d.id] = w.Day()
			w.Toast("Deed: "+d.title, 0xffe0a0)
		}
	}
}

func (m *JournalMenu) deedRows(w *World) []string {
	var r []string
	for _, d := range deeds {
		mark := "[ ] "
		if _, ok := w.Player.P.Deeds[d.id]; ok {
			mark = "[x] "
		}
		r = append(r, mark+d.title)
	}
	return r
}

// family rows: you, spouse, children, grandchildren, and lives before.
type famRow struct {
	label string
	a     *Actor
	note  string
}

func (w *World) familyRows() []famRow {
	p := w.Player
	var out []famRow
	out = append(out, famRow{label: "You: " + p.Name, a: p, note: fmt.Sprintf("%s, %s", RaceNames[p.P.Race], w.ageLabel(p))})
	// the family you were born into (the tree has them all: Enter)
	for _, row := range w.familyTree(p) {
		for _, n := range row {
			if n.you || n.a == nil || n.a.ID == p.P.Spouse || hasParent(parentIDs(n.a), p.ID) {
				continue
			}
			lbl := n.kin + ": " + n.a.Name
			if n.a.NPC != nil && n.a.NPC.Dead {
				lbl += " (died)"
			}
			out = append(out, famRow{label: lbl, a: n.a})
		}
	}
	if sp := w.actorByID(p.P.Spouse); sp != nil {
		out = append(out, famRow{label: "Spouse: " + sp.Name, a: sp})
	}
	for _, id := range p.P.Children {
		c := w.actorByID(id)
		if c == nil || c.NPC == nil {
			continue
		}
		lbl := "Child: " + c.Name
		if c.NPC.Dead {
			lbl += " (died)"
		}
		out = append(out, famRow{label: lbl, a: c})
		for _, gid := range c.NPC.Children {
			if gc := w.actorByID(gid); gc != nil {
				out = append(out, famRow{label: "  Grandchild: " + gc.Name, a: gc})
			}
		}
	}
	for i := len(w.Ancestors) - 1; i >= 0; i-- {
		an := w.Ancestors[i]
		out = append(out, famRow{label: "Before you: " + an.Name, note: deathPhrase(an.Died)})
	}
	return out
}

func (m *JournalMenu) drawFamily(g *Game, fb *Img, dx int) {
	w := g.W
	rows := w.familyRows()
	if m.l.sel >= len(rows) {
		return
	}
	r := rows[m.l.sel]
	if r.a == nil {
		fb.Text(dx, 72, strings.TrimPrefix(r.label, "Before you: "), uiSel, 1)
		fb.Text(dx, 86, r.note+".", uiInk, 1)
		fb.Text(dx, 100, "Their grave stands on chapel hill.", uiInk2, 1)
		return
	}
	a := r.a
	if a.Sheet != nil {
		pt := actorPortrait(a, false, 0)
		fb.FillRect(dx-1, 65, pt.W+2, pt.H+2, uiFrame)
		fb.FillRect(dx, 66, pt.W, pt.H, e.Hex(0x2a3a52))
		fb.Draw(pt, dx, 66)
	}
	fb.Text(dx+90, 70, a.Name, uiSel, 1)
	fb.Text(dx, 300, "Enter: the family tree", uiInk2, 1)
	if a == w.Player {
		fb.Text(dx+90, 82, r.note, uiInk2, 1)
		return
	}
	n := a.NPC
	if n == nil {
		return
	}
	fb.Text(dx+90, 82, fmt.Sprintf("%s · %s · age %d", n.Title, RaceNames[raceOf(a)], int(w.AgeOf(a))), uiInk2, 1)
	if n.Dead {
		fb.Text(dx+90, 94, w.deathLine(a), uiInk, 1)
		return
	}
	mood, _ := n.Mood()
	fb.Text(dx+90, 94, "Mood: "+mood, uiInk, 1)
	y := 66 + 80 + 10
	for _, l := range e.Wrap(w.whereIs(w.Player, a), 290) {
		fb.Text(dx, y, l, uiInk, 1)
		y += 10
	}
}
