package game

import (
	"fmt"
	"sort"
	"strings"
)

// The Archive's own records (LIFE §87): the valley's school keeps two
// books of its own on the shelves, written up from what has really
// happened, so anyone can read them.
//
//   - The Roll of Pupils: everyone who has sat lessons at the Archive, how
//     far their letters came, and the trade each was apprenticed to and
//     to whom.
//   - The Register of the Weave: the weaves worked out in the valley (who,
//     when, where, and how many have learnt each since), the Weaving
//     Duels and who won them, and how many in the valley have the gift.

// pupilRoll: the Roll of Pupils.
func (w *World) pupilRoll() *Book {
	type row struct {
		name string
		born int
		line string
	}
	var rows []row
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Kind != KNPC || n.Lessons < 0.2 && n.Master == 0 {
			continue
		}
		var bits []string
		switch {
		case n.Lessons >= 1:
			bits = append(bits, "reads the old letters and keeps accounts")
		case n.Lessons >= 0.2:
			bits = append(bits, "has begun on letters")
		}
		if m := w.actorByID(n.Master); m != nil && m.NPC != nil {
			trade := strings.ToLower(RoleTitles[m.NPC.Role])
			state := "apprenticed"
			if n.Craft >= 1 {
				state = "served an apprenticeship"
			}
			bits = append(bits, fmt.Sprintf("%s to %s, %s", state, m.Name, trade))
		}
		if n.Dead {
			bits = append(bits, "since passed")
		}
		rows = append(rows, row{a.Name, n.Born, strings.Join(bits, "; ")})
	}
	sort.Slice(rows, func(i, j int) bool {
		return rows[i].born < rows[j].born || rows[i].born == rows[j].born && rows[i].name < rows[j].name
	})
	paras := []string{"Kept at the Archive of Thistledown: the children who have sat lessons here, and what they went on to."}
	if len(rows) == 0 {
		paras = append(paras, "No pupils yet entered.")
	}
	for _, r := range rows {
		paras = append(paras, fmt.Sprintf("%s (born %s): %s.", r.name, dateOfDay(r.born), r.line))
	}
	return &Book{Title: "The Archive's Roll of Pupils", Author: "the keepers of the Archive", Shelf: 1, Pages: paginate(paras)}
}

// weaveRegister: the Register of the Weave.
func (w *World) weaveRegister() *Book {
	paras := []string{"Kept at the Archive of Thistledown: the weaves worked out in the valley and the duels fought with them."}
	// the weaves, oldest first
	var weaves []*Invention
	for _, v := range w.Inventions {
		if v.Kind == "weave" && v.Done {
			weaves = append(weaves, v)
		}
	}
	sort.Slice(weaves, func(i, j int) bool { return weaves[i].Day < weaves[j].Day })
	if len(weaves) == 0 {
		paras = append(paras, "No new weave has been worked out in the valley since the Register was begun.")
	}
	for _, v := range weaves {
		aff := "an unknown thread"
		if v.Aff > 0 && v.Aff-1 < int(NumAff) {
			aff = AffNames[v.Aff-1]
		}
		where := ""
		if v.Place != "" {
			where = " at " + v.Place
		}
		learnt := len(v.Learned) + v.LearnedMore
		paras = append(paras, fmt.Sprintf("%s, a weave of %s, worked out by %s%s on %s. Learnt since by %d.", v.Name, aff, v.ByName, where, dateOfDay(v.Day), learnt))
	}
	// the duels
	for _, t := range w.Tourneys {
		if t.Key != "duel" {
			continue
		}
		switch {
		case t.State == 2 && t.ChampName != "":
			line := fmt.Sprintf("The Weaving Duel of %d: won by %s", t.Year, t.ChampName)
			if t.Runner != "" {
				line += ", over " + t.Runner
			}
			paras = append(paras, line+".")
		case t.State == 3:
			paras = append(paras, fmt.Sprintf("The Weaving Duel of %d was called off.", t.Year))
		}
	}
	// the gifted
	gifted := 0
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !a.NPC.Dead && !a.Removed && w.gifted(a) {
			gifted++
		}
	}
	paras = append(paras, fmt.Sprintf("Of the valley's people now living, %d have a gift for the weave.", gifted))
	return &Book{Title: "The Archive's Register of the Weave", Author: "the keepers of the Archive", Shelf: 1, Pages: paginate(paras)}
}
