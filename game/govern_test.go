package game

import (
	"strings"
	"testing"
)

// The elder of the place you founded: chosen when it's founded; a
// carrier's wagon runs to it on the founders' road; its elders' hall
// stands in its lane; each season the families bring a quarrel, which you
// can hear out and judge (justly, and the place steadies; unjustly, and a
// wronged family leaves); your laws have their effect each season; the
// elder's dues come in by the season; you can step down.
func TestElderOfYourOwnPlace(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	r := w.Realm
	kb := r.S("Kingsbridge")
	if kb == nil {
		t.Skip("no Kingsbridge")
	}
	f := &Founding{Name: "Rowanford", Kingdom: kb.Kingdom, From: kb.Name, X: kb.X + 3, Y: kb.Y + 2, Founder: p.Name, Player: true, Stage: 7, Settlers: 9, Began: w.dayIndex() - 3*DaysPerYear}
	r.Foundings = append(r.Foundings, f)
	day := w.dayIndex()
	w.completeFounding(f, day)
	s := r.S("Rowanford")
	if s == nil || !w.youGovern(s) {
		t.Fatal("not chosen as its elder")
	}
	// a carrier runs there
	w.services()
	there := false
	for _, sv := range w.servicesFrom(kb.Name) {
		there = there || sv.To == s.Name
	}
	if !there {
		t.Fatal("no way to get to your own place")
	}
	// there, its hall offers the elder's business
	p.P.Away = s.Name
	w.parkPlayer()
	w.WalkTown()
	if hall := townFind(p.Map, "court"); hall == nil || !reach(w, p, hall) {
		t.Fatal("no elders' hall to walk to")
	}
	houses := 0
	for _, b := range p.Map.Facades {
		if b.Kind == BHouse {
			houses++
		}
	}
	if fam := s.Pop / familySize; houses < min(fam, 8) {
		t.Fatalf("%d families and %d houses", fam, houses)
	}
	w.leaveStreets()
	// a season turns: a quarrel, and the laws
	start := (day/DaysPerSeason + 1) * DaysPerSeason
	w.governDay(start)
	for d := start + DaysPerSeason; s.Dispute == nil && d < start+10*DaysPerSeason; d += DaysPerSeason {
		w.governDay(d)
	}
	if s.Dispute == nil {
		t.Fatal("no quarrel in ten seasons")
	}
	var labels []string
	w.governOptions(g, s, func(l string, f func(*Game) bool) { labels = append(labels, l) }, &JourneyMenu{})
	all := strings.Join(labels, "|")
	if !strings.Contains(all, "Hear the") || !strings.Contains(all, "Find for the "+s.Dispute.A+"s") || !strings.Contains(all, "Make it law: a market day") || !strings.Contains(all, "Step down") {
		t.Fatalf("the hall's business: %v", labels)
	}
	d := s.Dispute
	heard := w.HearWitnesses(s)
	want := []string{d.A + "s have the right", d.B + "s have the right", "fair claim"}[d.Right]
	if !strings.Contains(heard, want) {
		t.Fatalf("the witnesses: %s (right %d)", heard, d.Right)
	}
	pr := s.Prosper
	w.Judge(s, d.Right)
	if s.Prosper <= pr || s.Dispute != nil || s.Standing <= 0 {
		t.Fatal("a just judgment did nothing")
	}
	// unjust ones, again and again: families leave
	pop := s.Pop
	for i := 0; i < 6; i++ {
		s.Dispute = &PlaceDispute{Kind: "a debt of seed corn", A: "Marsh", B: "Hale", Day: w.dayIndex(), Right: 0}
		w.Judge(s, 1)
	}
	if s.Pop >= pop || s.Standing >= 0 {
		t.Fatal("wronged families stayed")
	}
	// a law, and a season under it
	pop, pr = s.Pop, s.Prosper
	if msg := w.MakeLaw(s, "common"); !hasStr(s.Laws, "common") {
		t.Fatalf("no law: %s", msg)
	}
	s.Dispute = &PlaceDispute{Kind: "x", A: "A", B: "B", Day: start + 20*DaysPerSeason}
	w.governDay(start + 20*DaysPerSeason)
	if s.Prosper <= pr {
		t.Fatal("common work did nothing")
	}
	// the dues, by the season, once
	s.DuesFrom = w.dayIndex() - 2*DaysPerSeason
	coins := p.Coins
	owed := w.elderDues(s)
	if msg := w.TakeDues(s); owed <= 0 || p.Coins != coins+owed {
		t.Fatalf("dues: %s (owed %d)", msg, owed)
	}
	if again := w.TakeDues(s); !strings.Contains(again, "Nothing's owed") {
		t.Fatalf("paid twice: %s", again)
	}
	// stepping down
	w.StepDown(s)
	if w.youGovern(s) || !s.Charter {
		t.Fatal("still elder after stepping down")
	}
}
