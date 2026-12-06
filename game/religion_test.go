package game

import (
	"strings"
	"testing"
)

// LIFE §110: original faiths tied to peoples and history; villagers hold
// them devoutly, doubtfully or not at all.
func TestFaithsAndBelievers(t *testing.T) {
	w := newTestWorld(t)
	w.beliefDay()
	stances := map[string]int{}
	faiths := map[string]int{}
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !isChild(a) && !a.NPC.Dead {
			stances[stance(a.NPC)]++
			faiths[a.NPC.Faith]++
		}
	}
	if stances["devout"] == 0 || stances["devout"] == len(w.Actors) || len(stances) < 3 {
		t.Fatalf("everyone believes alike: %v", stances)
	}
	if al := w.ByName["Brother Aldo"]; al == nil || al.NPC.Faith != "dawn" || stance(al.NPC) != "devout" {
		t.Fatal("the priest isn't devout in the Dawn")
	}
	// every kingdom has its faith, and its holy city
	seen := map[string]bool{}
	for _, k := range w.Realm.Kingdoms {
		seen[w.faithOfKingdom(k)] = true
	}
	if len(seen) < 2 {
		t.Fatalf("one faith for the whole realm: %v", seen)
	}
	for _, f := range faithDefs {
		if f.Origin == "" || f.Observance == "" || w.holyCity(f.Key) == nil {
			t.Fatalf("%s has no origin, observance or holy city", f.Name)
		}
	}
	// a believer of another faith keeps their own observance, not the chapel
	var other *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !isChild(a) && a.NPC.Role != RolePriest {
			other = a
			break
		}
	}
	other.NPC.Faith, other.NPC.Devotion = "fires", 0.9
	if w.attendsChapel(other) {
		t.Fatal("a fire-keeper goes to the Dawn's service")
	}
	w.Clock = float64(w.Day()-1)*1440 + 18*60
	if act := w.planObservance(other); act == nil || !strings.Contains(act.Label, "fire") {
		t.Fatalf("no observance for the fire-keeper: %v", act)
	}
}

// LIFE §113: beliefs change: a devout spouse of another faith, grief,
// what's seen on the road.
func TestBeliefsChange(t *testing.T) {
	w := newTestWorld(t)
	w.beliefDay()
	var a, b *Actor
	for _, x := range w.Actors {
		if x.NPC != nil && x.NPC.Spouse != 0 && !x.NPC.Dead && x.Kind == KNPC {
			a = x
			b = w.actorByID(x.NPC.Spouse)
			break
		}
	}
	if a == nil || b == nil {
		t.Skip("no married couple")
	}
	a.NPC.Faith, a.NPC.Devotion = "dawn", 0.3
	b.NPC.Faith, b.NPC.Devotion = "quiet", 1
	converted := false
	for d := 0; d < 2000 && !converted; d++ {
		w.DayOffset++
		b.NPC.Devotion = 1
		w.beliefDay()
		converted = a.NPC.Faith == "quiet"
	}
	if !converted {
		t.Fatal("years married to a devout Quiet and never took it up")
	}
	found := false
	for _, h := range w.History {
		found = found || strings.Contains(h.Text, a.Name+" took up the Quiet Way")
	}
	if !found {
		t.Fatal("the conversion wasn't recorded")
	}
	// the road changes people
	d0, u0 := a.NPC.Devotion, a.NPC.Doubt
	w.travelShapesBelief(a, "the heart of the Hollowed land, where the weave runs thin")
	if a.NPC.Devotion == d0 && a.NPC.Doubt == u0 {
		t.Fatal("the Hollowed land changed nothing")
	}
}

// LIFE §111: the chapel's alms feed the hungry; the realm's faiths found
// and lose temples, monasteries, schools and almshouses; pilgrimages.
func TestReligiousInstitutions(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	p.Coins = 50
	w.GiveAlms(10)
	if w.Alms != 10 {
		t.Fatal("the alms box didn't take the coins")
	}
	var poor *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !isChild(a) && a.NPC.Role != RolePriest {
			poor = a
			break
		}
	}
	poor.Coins = 0
	poor.NPC.Needs[NHunger] = 10
	bread := poor.Inv.Count(IBread)
	w.almsDay()
	if poor.Inv.Count(IBread) != bread+1 || w.DoleGiven == 0 {
		t.Fatal("the hungry weren't fed from the alms")
	}
	// the realm's houses of faith come and go with the faithful
	for d := 1; d < 3000; d++ {
		w.faithHousesDay(d)
	}
	kinds := map[string]int{}
	for _, h := range w.Realm.FaithHouses {
		kinds[h.Kind]++
	}
	if len(kinds) < 3 {
		t.Fatalf("houses of faith: %v", kinds)
	}
	// a pilgrimage to Kingsbridge
	kb := w.Realm.S("Kingsbridge")
	p.P.Faith, p.P.Devotion = "dawn", 0.4
	res := p.P.Resolve
	if msg := w.Pilgrimage(kb); !p.P.PilgrimTo["dawn"] || p.P.Devotion <= 0.4 || p.P.Resolve <= res {
		t.Fatalf("the pilgrimage: %q", msg)
	}
	// the scriptures are on the Archive's shelves
	n := 0
	for _, b := range w.Books() {
		for _, f := range faithDefs {
			if b.Title == f.Book {
				n++
			}
		}
	}
	if n != len(faithDefs) {
		t.Fatalf("%d of %d scriptures in the Archive", n, len(faithDefs))
	}
}

// LIFE §112: tales grow out of real events, and the record is kept apart.
func TestMythsFromHistory(t *testing.T) {
	w := newTestWorld(t)
	ms := w.myths()
	if len(ms) < 4 {
		t.Fatalf("only %d tales", len(ms))
	}
	var weaver, night *Myth
	for _, m := range ms {
		if strings.HasPrefix(m.Name, "the weaver ") {
			weaver = m
		}
		if m.Name == "the Long Night" {
			night = m
		}
	}
	if weaver == nil || night == nil {
		t.Fatal("no myth of a relic-weaver or of the Burning")
	}
	// the record is untouched
	found := false
	for _, h := range w.History {
		found = found || h.Text == night.Source
	}
	if !found {
		t.Fatal("the tale replaced the record")
	}
	// older events have grown further in the telling
	if w.mythAge(weaver) == 0 {
		t.Fatal("a weaver of ancient relics is remembered plainly")
	}
	lines := strings.Join(w.mythLines(), "\n")
	if !strings.Contains(lines, "The record says") || !strings.Contains(lines, night.Source) {
		t.Fatal("the Archive doesn't set the tale beside the record")
	}
	// they grow over the generations
	lv := night.Level
	for y := 0; y < 400 && night.Level == lv; y++ {
		w.DayOffset += DaysPerYear - w.dayIndex()%DaysPerYear
		w.mythsDay()
	}
	if night.Level == lv {
		t.Fatal("four centuries and the tale never grew")
	}
	// a believer tells one
	al := w.ByName["Brother Aldo"]
	if msg := w.TellMyth(al); !strings.Contains(msg, "We hold that") {
		t.Fatalf("Aldo's tale: %q", msg)
	}
}
