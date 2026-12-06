package game

import (
	"strings"
	"testing"
)

// LIFE §160: a journal nobody holds turns up by the old tower decades on,
// author and words intact; you can take it, and sell it to the Archive.
func TestLostJournalsFoundAndSold(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	author := villager(w)
	j := &Journal{ID: 9001, Author: author.Name, AuthorID: author.ID, Holder: 0,
		Entries: []JournalEntry{{Day: w.dayIndex() - 60*DaysPerYear, Text: "The river came up to the door today."}, {Day: w.dayIndex() - 55*DaysPerYear, Text: "We moved the hens to the loft."}}}
	w.Journals = append(w.Journals, j)
	for y := 0; y < 40 && j.Holder == 0; y++ {
		w.DayOffset += DaysPerYear
		w.journalsToRuins()
	}
	if j.Holder != -2 {
		t.Fatal("the lost journal never turned up")
	}
	var satchel *Object
	for _, o := range w.Over.Objects {
		if o.Name == lostSatchel && o.Var == j.ID {
			satchel = o
		}
	}
	if satchel == nil || satchel.Items[IJournal] != 1 {
		t.Fatal("no satchel by the tower")
	}
	stolen := len(w.Crime.Stolen)
	w.TakeFrom(p, satchel, IJournal)
	if j.Holder != p.ID || p.Inv.Count(IJournal) == 0 || len(w.Crime.Stolen) > stolen {
		t.Fatalf("taking it: holder %d, in pack %d", j.Holder, p.Inv.Count(IJournal))
	}
	if j.Entries[0].Text != "The river came up to the door today." || j.Author != author.Name {
		t.Fatal("the words or the author changed")
	}
	mira := w.ByName["Mira Venn"]
	mc, pc := mira.Coins, p.Coins
	msg := w.SellJournal(p, mira)
	if !strings.Contains(msg, "gold") || j.Holder != -1 || mira.Coins >= mc || p.Coins-pc != mc-mira.Coins {
		t.Fatalf("selling it: %q", msg)
	}
}
