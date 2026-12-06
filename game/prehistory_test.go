package game

import (
	"strings"
	"testing"
)

// The realm is lived for decades before play: rulers change, wars are
// fought, things are founded and lost, all dated before the start and
// already known; mapmakers record it; and the records, the census and
// your own questions draw on what happened.
func TestPrehistoryAndRecords(t *testing.T) {
	w := GenerateWorld(777)
	if w.Realm == nil {
		t.Skip("no realm")
	}
	before := len(w.History)
	w.Prehistory(60)
	w.SpawnRoster()
	pd := NewPlayerData()
	pd.Look = Look{Race: Human, Skin: 0xe2ad80, Top: TopTunic}
	w.NewPlayer("Tester", pd)
	added := w.History[before:]
	if len(added) < 20 {
		t.Fatalf("sixty years made only %d entries", len(added))
	}
	for _, h := range added {
		if h.Year >= StartYear || h.Year < StartYear-61 {
			t.Fatalf("an entry dated %d, outside the sixty years before play: %s", h.Year, h.Text)
		}
	}
	causal := 0
	for _, h := range added {
		switch h.Kind {
		case HRuler, HWar, HDisaster, HFounding:
			causal++
		}
	}
	if causal == 0 {
		t.Fatal("sixty years with no rulers, wars, disasters or foundings")
	}
	if len(w.Maps2) < 5 {
		t.Fatalf("only %d maps from sixty years", len(w.Maps2))
	}
	if d := compareMaps(w.Maps2[0], w.Maps2[len(w.Maps2)-1]); len(d) == 0 {
		t.Fatal("comparing maps says nothing")
	}
	for _, n := range w.Realm.News {
		if !n.Delivered {
			t.Fatal("old news still waiting to arrive")
		}
	}
	// a census, the register, an investigation
	for w.Season() != 0 || w.SeasonDay() != 1 {
		w.Clock += 1440
	}
	w.censusDay()
	if len(w.Censuses) == 0 || w.Censuses[0].People == 0 {
		t.Fatal("no census")
	}
	if s := w.Investigate("Thistledown"); !strings.Contains(s, "Thistledown") {
		t.Fatalf("nothing on the village: %q", s)
	}
	if s := w.Investigate("your fighting style"); !strings.Contains(s, "no style") {
		t.Fatalf("an answer about a style you don't have: %q", s)
	}
	// worn books are lost without a keeper
	w.Journals = append(w.Journals, &Journal{ID: 99, Author: "Old Hand", Holder: -1, Wear: 0.9999})
	w.archiveDay()
	for _, j := range w.Journals {
		if j.ID == 99 {
			t.Fatal("a crumbled book is still on the shelf")
		}
	}
}
