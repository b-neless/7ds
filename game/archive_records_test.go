package game

import (
	"strings"
	"testing"
)

// The Archive keeps its own records on its shelves, from what really
// happened: the Roll of Pupils (who sat lessons, how far, apprenticed to
// whom) and the Register of the Weave (weaves worked out in the valley,
// the Weaving Duels and their winners, the gifted now living).
func TestArchiveRecords(t *testing.T) {
	w := newTestWorld(t)
	var pupil, master *Actor
	for _, a := range w.Actors {
		if a.NPC == nil || a.Kind != KNPC || a.NPC.Dead {
			continue
		}
		if isChild(a) && pupil == nil {
			pupil = a
		}
		if a.NPC.Role == RoleSmith && master == nil {
			master = a
		}
	}
	if pupil == nil || master == nil {
		t.Skip("no child or no smith")
	}
	pupil.NPC.Lessons = 1.2
	pupil.NPC.Master = master.ID
	var roll, reg *Book
	for _, b := range w.Books() {
		switch b.Title {
		case "The Archive's Roll of Pupils":
			roll = b
		case "The Archive's Register of the Weave":
			reg = b
		}
	}
	if roll == nil || reg == nil {
		t.Fatal("the Archive's records aren't on its shelves")
	}
	text := strings.Join(strings.Fields(strings.Join(roll.Pages, " ")), " ")
	if !strings.Contains(text, pupil.Name) || !strings.Contains(text, "apprenticed to "+master.Name) || !strings.Contains(text, "reads the old letters") {
		t.Fatalf("the roll doesn't have %s: %s", pupil.Name, text)
	}
	// a weave worked out, and a duel won
	w.Inventions = append(w.Inventions, &Invention{ID: 99, Kind: "weave", Done: true, Aff: int(AffFrost) + 1, Authorship: Authorship{Name: "Hoarwind", ByName: master.Name, Day: w.dayIndex(), Place: "Thistledown"}})
	w.Tourneys = append(w.Tourneys, &Tourney{Key: "duel", Year: 1247, State: 2, ChampName: master.Name, Runner: pupil.Name})
	for _, b := range w.Books() {
		if b.Title == "The Archive's Register of the Weave" {
			reg = b
		}
	}
	text = strings.Join(strings.Fields(strings.Join(reg.Pages, " ")), " ")
	for _, want := range []string{"Hoarwind, a weave of Frost, worked out by " + master.Name, "The Weaving Duel of 1247: won by " + master.Name + ", over " + pupil.Name, "have a gift for the weave"} {
		if !strings.Contains(text, want) {
			t.Fatalf("the register lacks %q: %s", want, text)
		}
	}
}
