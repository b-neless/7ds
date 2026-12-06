package game

import (
	"strings"
	"testing"
)

// A journal is a real book: written in, put down and picked up with its
// words, given to the Archive for anyone to read, saved; villagers keep
// diaries found among their things when they die; meetings show on the
// calendar and are reminded of.
func TestJournalsAndDiaries(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	if msg := w.WriteEntry(p, "Arrived today."); !strings.Contains(msg, "nothing to write in") && p.Inv.Count(IJournal) == 0 {
		t.Fatalf("wrote with no book: %q", msg)
	}
	p.Inv.Add(IJournal, 1)
	w.WriteEntry(p, "Met Hettie at the bakery. Kind woman.")
	j := w.ownJournal(p)
	if j == nil || len(j.Entries) != 1 || j.Author != p.Name {
		t.Fatal("nothing written")
	}
	// put down and picked up, the words with it
	tx, ty := w.openMeadow(60, 40, 6, 4)
	x, y := tileCenter(tx+2, ty+1)
	w.Teleport(p, w.Over, x, y)
	w.DropItem(p, IJournal)
	if len(w.heldJournals(p)) != 0 {
		t.Fatal("still holding the book after putting it down")
	}
	var o *Object
	for _, ob := range w.Over.Objects {
		if ob.Kind == OItem && ItemID(ob.Var) == IJournal {
			o = ob
		}
	}
	w.PickUpItem(p, o)
	if b := w.heldJournals(p); len(b) != 1 || len(b[0].Entries) != 1 {
		t.Fatal("the book came back blank")
	}
	// it keeps across a save
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w, p = g.W, g.W.Player
	if b := w.heldJournals(p); len(b) != 1 || !strings.Contains(b[0].Entries[0].Text, "Hettie") {
		t.Fatal("the journal didn't survive a save")
	}
	// given to the Archive, anyone may read it
	mira := w.ByName["Mira Venn"]
	if msg := w.GiveGift(mira, IJournal); !strings.Contains(msg, "Archive") || len(w.archiveJournals()) != 1 {
		t.Fatalf("the Archive didn't take it: %q", msg)
	}
	// a villager's diary
	aldo := w.ByName["Brother Aldo"]
	if !keepsDiary(aldo) {
		t.Fatal("the priest keeps no diary")
	}
	aldo.NPC.Mem = append(aldo.NPC.Mem, &Memory{Kind: MemGrief, Who: 0, Day: w.Day(), Sev: 1, Note: "buried an old friend", Str: 1})
	w.Clock += 1440
	w.diariesDay()
	d := w.journalByID(aldo.NPC.Diary)
	if d == nil || len(d.Entries) == 0 || !strings.Contains(d.Entries[0].Text, "buried") {
		t.Fatal("nothing in the priest's diary")
	}
	// among his things when he dies, and readable
	w.KillActor(aldo, "old age", nil)
	var body *Object
	for _, ob := range w.MapList {
		for _, x := range ob.Objects {
			if x.Kind == ORemains && x.Var == aldo.ID {
				body = x
			}
		}
	}
	if body == nil || body.Items[IJournal] != 1 {
		t.Fatal("his diary isn't among his things")
	}
	w.TakeFrom(p, body, IJournal)
	found := false
	for _, b := range w.heldJournals(p) {
		if b.AuthorID == aldo.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("took his diary but don't have it")
	}
	// meetings on the calendar, with a reminder
	h := w.ByName["Hettie Crumb"]
	w.Meetings = append(w.Meetings, &Meeting{Who: h.ID, Place: "the well", Day: w.dayIndex(), Hour: w.Hour() + 0.5, State: meetPending})
	on := false
	for _, c := range w.calendarRows() {
		for _, n := range c.notes {
			if strings.Contains(n, "Meet Hettie") {
				on = true
			}
		}
	}
	if !on {
		t.Fatal("the meeting isn't on the calendar")
	}
	w.meetingsTick()
	if !w.Meetings[len(w.Meetings)-1].Reminded {
		t.Fatal("no reminder an hour before")
	}
}
