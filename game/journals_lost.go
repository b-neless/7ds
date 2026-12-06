package game

import (
	"fmt"
	"math"
)

// Journals sold, and journals found (LIFE §160). Mira at the Archive will
// buy a journal you carry: the older and fuller, the more it's worth to her,
// paid from her own purse. And a journal nobody holds (dropped with someone
// who died far from anyone, lying among things never claimed) doesn't vanish:
// some decades on it turns up in a mouldering satchel by the old watchtower,
// for whoever looks, its author and words intact.

const lostSatchel = "A mouldering satchel"

// journalWorth: what the Archive would pay for a journal.
func (w *World) journalWorth(j *Journal) int {
	if j == nil || len(j.Entries) == 0 {
		return 0
	}
	years := float64(w.dayIndex()-j.Entries[0].Day) / DaysPerYear
	v := 4 + len(j.Entries) + int(math.Min(40, years/5))
	return int(float64(v) * (1 - 0.6*j.Wear))
}

// SellJournal: your newest-held journal (not your own) to the Archive.
func (w *World) SellJournal(p, mira *Actor) string {
	pd := p.P
	var j *Journal
	for i := len(pd.Journals) - 1; i >= 0; i-- {
		if x := w.journalByID(pd.Journals[i]); x != nil && x.AuthorID != p.ID {
			j = x
			pd.Journals = append(pd.Journals[:i], pd.Journals[i+1:]...)
			break
		}
	}
	if j == nil {
		return "You've no one else's journal to sell."
	}
	price := min(w.journalWorth(j), mira.Coins)
	if price <= 0 {
		pd.Journals = append(pd.Journals, j.ID)
		return "Mira turns the pages. \"There's nothing in it I could keep, I'm afraid.\""
	}
	mira.Coins -= price
	p.Coins += price
	p.Inv.Take(IJournal, 1)
	j.Holder = -1
	w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s sold %s's journal to the Archive.", p.Name, j.Author), p.ID)
	return fmt.Sprintf("Mira pays you %d gold for %s's journal. \"It'll be read here long after both of us.\"", price, j.Author)
}

// journalsToRuins: unclaimed journals turn up by the old watchtower,
// decades on.
func (w *World) journalsToRuins() {
	var ruin *Object
	for _, o := range w.Over.Objects {
		if o.Kind == ORuin && !o.Hidden {
			ruin = o
		}
	}
	if ruin == nil {
		return
	}
	for _, j := range w.Journals {
		if j.Holder != 0 || len(j.Entries) == 0 {
			continue
		}
		last := j.Entries[len(j.Entries)-1].Day
		if w.dayIndex()-last < 40*DaysPerYear || hash01(fmt.Sprintf("ruinjournal:%d:%d", j.ID, w.Year())) > 0.25 {
			continue
		}
		// a free spot by the tower
		for k := 0; k < 12; k++ {
			tx, ty := ruin.TX-2+k%5, ruin.TY+1+k/5
			if !w.Over.Walkable(tx, ty) || w.objAtTile(w.Over, tx, ty) != nil {
				continue
			}
			o := w.put(w.Over, OChest, tx, ty, 1, 1, single(PaintCrate(), 10, 18))
			o.Name = lostSatchel
			o.Items = map[ItemID]int{IJournal: 1}
			o.Var = j.ID
			o.useBelow()
			j.Holder = -2 // in the ruins
			break
		}
	}
}

// foundJournal: taking a journal from a satchel in the ruins.
func (w *World) foundJournal(a *Actor, o *Object) {
	if a.P == nil || o.Name != lostSatchel {
		return
	}
	if j := w.journalByID(o.Var); j != nil && j.Holder == -2 {
		w.heldJournals(a)
		a.P.Journals = append(a.P.Journals, j.ID)
		j.Holder = a.ID
		years := (w.dayIndex() - j.Entries[len(j.Entries)-1].Day) / DaysPerYear
		w.Toast(fmt.Sprintf("%s's journal, its last page written %d years ago.", j.Author, years), 0xe0d0b0)
		w.ChronicleKind(HGeneral, 2, fmt.Sprintf("%s found %s's lost journal by the old watchtower.", a.Name, j.Author), a.ID)
	}
}
