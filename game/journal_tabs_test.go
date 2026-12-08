package game

import (
	"strings"
	"testing"
)

// The journal grows with the child (FIXES §40): from the first a child's
// journal has their family, memories, the places they know and the people
// they've met; skills, the calendar, creatures and notes come at six; their
// errands, letters, learning and arts at eight; everything by twelve. A tab
// asked for before it's theirs opens the first they have, and the arrows
// step only through what's shown.
func TestTheJournalGrowsWithTheChild(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	if n := len(w.journalTabsFor(p)); n != len(journalTabs) {
		t.Fatalf("a grown life's journal has %d tabs, not all %d", n, len(journalTabs))
	}
	at := func(years float64) []int {
		p.P.BornAt = w.absMinute() - years*DaysPerYear*1440*growScale(p) - 1
		return w.journalTabsFor(p)
	}
	has := func(vis []int, t int) bool { return tabIndex(vis, t) >= 0 }
	four := at(4)
	if !has(four, jtFamily) || !has(four, jtMemories) || !has(four, jtPlaces) || has(four, jtQuests) || has(four, jtMoney) {
		t.Fatal("a four-year-old's journal isn't their family, memories and places")
	}
	six, eight, twelve := at(6.5), at(8.5), at(12.5)
	if !has(six, jtSkills) || has(six, jtLetters) || !has(eight, jtLetters) || has(eight, jtChronicle) || len(twelve) != len(journalTabs) {
		t.Fatal("the journal doesn't gain its tabs as the child grows")
	}
	if !(len(four) < len(six) && len(six) < len(eight) && len(eight) < len(twelve)) {
		t.Fatal("the journal doesn't grow")
	}
	// a tab that isn't theirs yet: the journal opens on one that is
	at(4)
	jm := &JournalMenu{tab: jtMoney}
	g.UI.open(jm)
	g.UI.Update()
	if tabIndex(w.journalTabsFor(p), jm.tab) < 0 {
		t.Fatal("the journal opened on a tab a four-year-old doesn't have")
	}
}

// A child's HUD comes piece by piece (BIRTH §160): coins from six, quests
// from eight, valor from twelve, the mana bar once a gift's found; all of
// it for a grown life.
func TestTheHUDComesPieceByPiece(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	if hp := w.hudPieces(p); !hp.gold || !hp.valor || !hp.mana || !hp.quests {
		t.Fatal("a grown life without all its HUD")
	}
	at := func(years float64) hudParts {
		p.P.BornAt = w.absMinute() - years*DaysPerYear*1440*growScale(p) - 1
		p.P.Age = w.ageYears(p)
		return w.hudPieces(p)
	}
	if hp := at(4); hp.gold || hp.valor || hp.quests || hp.mana {
		t.Fatal("a four-year-old's HUD has the grown-up pieces")
	}
	if hp := at(7); !hp.gold || hp.quests {
		t.Fatal("a seven-year-old's coins, or not their quests yet")
	}
	if hp := at(9); !hp.quests || hp.valor {
		t.Fatal("a nine-year-old's quests, or not their valor yet")
	}
	p.P.MagicKnown = true
	if hp := at(9); !hp.mana {
		t.Fatal("no mana bar once a gift's been found")
	}
}

// A child's bestiary is what they've seen (BIRTH §99): a kind gone from the
// world shows as gone to a grown-up who's heard of it, but a child knows
// only the creatures they've met; the codex is their own discoveries.
func TestAChildsBestiaryIsTheirs(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	if w.Eco == nil || len(Species) == 0 {
		t.Skip("no country's creatures")
	}
	key := Species[0].Key
	if w.Eco.Extinct == nil {
		w.Eco.Extinct = map[string]int{}
	}
	w.Eco.Extinct[key] = w.dayIndex() // (controlled: a kind gone)
	rows, _ := w.bestiaryRows()
	for _, r := range rows {
		if strings.Contains(r, "extinct") {
			t.Fatalf("a newborn's bestiary knows what's gone: %q", r)
		}
	}
	if len(p.P.Codex) > 0 {
		for k := range p.P.Codex {
			if strings.HasPrefix(k, "lore:") {
				t.Fatalf("a newborn's codex has lore they never learnt: %s", k)
			}
		}
	}
	ageTo(g, 30*growScale(p))
	rows, _ = w.bestiaryRows()
	gone := false
	for _, r := range rows {
		gone = gone || strings.Contains(r, "extinct")
	}
	if !gone {
		t.Fatal("a grown-up hasn't heard what's gone")
	}
}
