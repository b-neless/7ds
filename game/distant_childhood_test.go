package game

import (
	"strings"
	"testing"
)

// Childhoods far away (BIRTH §178, §226): an unrelated child of the
// realm's records, a long way from the player, goes on being cared for and
// coming on as days pass, with nobody near: a parent has the care of them;
// hard times feed them worse than good; a child who loses both parents is
// taken in and remembers it; a school of the place teaches them, and a
// parent's trade is learnt at their side; and when the place is lived in,
// all of it is theirs.
func TestChildhoodsFarAway(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	for d := 0; d < 3; d++ {
		w.Clock += 1440
		w.realmDayAt(w.dayIndex())
	}
	if !w.Realm.FolkSet {
		t.Skip("the realm's people aren't counted")
	}
	ix := w.folkIdx()
	idx := w.folkNow()
	far := func(f *Folk) bool {
		s := w.Realm.S(f.At)
		return s != nil && !s.Home && !f.Live && f.Died == 0 && f.To == "" && f.Keep == ""
	}
	withParents := func(f *Folk) bool {
		for _, id := range f.Parents {
			if p := ix.byID[id]; p == nil || p.Died != 0 || p.At != f.At {
				return false
			}
		}
		return f.Parents[0] != 0
	}
	var small, big *Folk
	for _, f := range w.Folk {
		age := w.folkAge(f, idx)
		switch {
		case small == nil && far(f) && age >= 3 && age < 5 && withParents(f):
			small = f
		case big == nil && far(f) && age >= 10 && age < 11 && withParents(f) && ix.byID[f.Parents[0]].Work != "" && ix.byID[f.Parents[0]].Work != "none" && !tradesTravelling(ix.byID[f.Parents[0]].Work) && !tradesTravelling(ix.byID[f.Parents[1]].Work) && (small == nil || f.At != small.At):
			big = f
		}
	}
	if small == nil || big == nil {
		t.Skip("no children far off with their parents")
	}
	// the ordinary days of the realm, nine weeks, nobody near
	for d := 0; d < 63; d++ {
		w.Clock += 1440
		w.realmDayAt(w.dayIndex())
	}
	if small.Died != 0 || small.Live || big.Died != 0 || big.Live || big.To != "" {
		t.Skip("the children's lives went another way")
	}
	k := small.Kid
	if k == nil || k.Weeks < 8 || k.Fed <= 0 || k.Fed > 1 {
		t.Fatalf("nine weeks far off and the childhood not reckoned: %+v", k)
	}
	if k.Carer != small.Parents[0] && k.Carer != small.Parents[1] {
		t.Fatalf("cared for by %d, not a parent (%v)", k.Carer, small.Parents)
	}
	if small.Live {
		t.Fatal("made live by being looked at")
	}
	// good times and hard: a prosperous place feeds a child better than
	// one sacked in a plague year
	ix = w.folkIdx()
	idx = w.folkNow()
	s := w.Realm.S(small.At)
	keep := *s
	saved := *small.Kid
	run := func(weeks int) float64 {
		for i := 0; i < weeks; i++ {
			d := idx + 7*i
			w.folkChildWeek(small, ix, d, w.folkAge(small, d), map[string]bool{})
		}
		return small.Kid.Fed
	}
	s.Prosper, s.Plague, s.Sacked = 90, 0, 0
	good := run(20)
	cp := saved
	small.Kid = &cp
	s.Prosper, s.Plague, s.Sacked = 10, 60, idx
	hard := run(20)
	*s = keep
	if hard >= good-0.1 {
		t.Fatalf("fed %.2f in good times and %.2f in a plague and a sacking", good, hard)
	}
	if !strings.Contains(strings.Join(small.Kid.Mem, "; "), "sacked") {
		t.Fatalf("no memory of the sacking: %v", small.Kid.Mem)
	}
	// both parents dead: taken in, and remembered
	for _, id := range small.Parents {
		if p := ix.byID[id]; p != nil && p.Died == 0 {
			w.folkDies(p, idx, "a fever")
		}
	}
	ix = w.folkIdx()
	w.folkChildWeek(small, ix, idx+150, w.folkAge(small, idx+150), map[string]bool{})
	if small.Kid.Carer == small.Parents[0] || small.Kid.Carer == small.Parents[1] || small.Kid.Carer == 0 {
		t.Fatalf("orphaned, and the carer is %d", small.Kid.Carer)
	}
	if !strings.Contains(strings.Join(small.Kid.Mem, "; "), "losing my") {
		t.Fatalf("no memory of the loss: %v", small.Kid.Mem)
	}
	// a school of the place, and the trade at a parent's side
	w.Realm.FaithHouses = append(w.Realm.FaithHouses, &FaithHouse{Faith: "the Light", Kind: "school", Where: big.At, Founded: idx})
	schools := map[string]bool{big.At: true}
	ix = w.folkIdx()
	for i := 0; i < 26; i++ {
		d := idx + 7*i
		w.folkChildWeek(big, ix, d, w.folkAge(big, d), schools)
	}
	bk := big.Kid
	par := ix.byID[bk.Carer]
	if bk.Lessons <= 0 || bk.Craft <= 0 || par == nil || bk.Trade != par.Work {
		t.Fatalf("half a year at a school and a parent's side: lessons %.0f, %s %.2f (carer %v)", bk.Lessons, bk.Trade, bk.Craft, par != nil)
	}
	if !strings.Contains(strings.Join(bk.Mem, "; "), "school") || !strings.Contains(strings.Join(bk.Mem, "; "), "learning to be") {
		t.Fatalf("memories: %v", bk.Mem)
	}
	// lived in at last: it's all theirs
	if lp, _ := w.activate(big.At, big.House); lp == nil {
		t.Skip("the place can't be lived in")
	}
	a := w.actorByID(big.ID)
	if a == nil || a.NPC == nil {
		t.Fatal("not lived as themselves")
	}
	n := a.NPC
	if n.Lessons != bk.Lessons || n.Craft != bk.Craft || n.Trade != tradeRole(bk.Trade) {
		t.Fatalf("lived: lessons %.0f (had %.0f), craft %.2f (had %.2f)", n.Lessons, bk.Lessons, n.Craft, bk.Craft)
	}
	if r := n.R(bk.Carer); r.Fam < 90 {
		t.Fatalf("no closeness to the one who raised them: %+v", r)
	}
	mems := 0
	for _, m := range n.Mem {
		if m.Kind == MemGrewUp {
			mems++
		}
	}
	if mems < 2 {
		t.Fatalf("%d childhood memories lived", mems)
	}
}
