package game

import (
	"fmt"
	"strings"
)

// Royal households (WORLD BIRTH §7, §9; BIRTH §149). A kingdom or a
// principality's crown passes in a family, and that family is real people
// of its capital, in the realm's records like everyone else: the ruler,
// their consort, their children (the heir the eldest), living in the
// palace, with the revenues of the crown. When the ruler dies the heir in
// the records takes the crown, and the next heir is the new ruler's eldest
// child, or a brother or sister; their marriages, births and deaths are
// their own. A child born to them is born in the palace, into the
// household's means (a servant, a tutor), with the court's talk of the
// kingdom's affairs about them (the kingdom's news reaches a royal child
// as it happens: political exposure), and with what's expected of a child
// of the crown: their parents hope to see them fit to rule.

// hereditary: a government whose crown passes in a family.
func hereditary(k *Kingdom) bool { return k.Gov == "kingdom" || k.Gov == "principality" }

// royalWork: the crown's people's own "trade".
func royalWork(work string) bool { return work == "ruler" || work == "royal" }

// seedRoyals: a hereditary crown's family, once, at its capital: a new
// crown's (a kingdom divided), come to its capital with its court, the
// place's count grown by them.
func (w *World) seedRoyals(day int) {
	r := w.Realm
	for _, k := range r.Kingdoms {
		if s := w.royalSeat(k); s != nil {
			s.Pop += w.seedRoyalHousehold(k, s, day)
		}
	}
}

// royalSeat: the capital a crown's family is still to be made at (nil if
// it has one, or none's to be made).
func (w *World) royalSeat(k *Kingdom) *Settlement {
	if k.Fallen || k.Royal != 0 || !hereditary(k) || k.Ruler == "" {
		return nil
	}
	s := w.Realm.S(k.Capital)
	if s == nil || s.Home || s.Abandoned {
		return nil
	}
	for _, f := range w.Folk {
		if f.Died == 0 && f.Name == k.Ruler && royalWork(f.Work) {
			// already someone of a crown's family in the records (a kingdom
			// divided between heirs): not made twice
			k.Royal = -1
			return nil
		}
	}
	return s
}

// seedRoyalHousehold: a crown's family at its capital; how many they are.
func (w *World) seedRoyalHousehold(k *Kingdom, s *Settlement, day int) int {
	house := w.NewID()
	k.Royal = house
	h := func(key string) float64 { return hash01(fmt.Sprintf("royal:%s:%s", k.Name, key)) }
	dyn := "of " + k.Capital
	mk := func(name string, age float64, fem bool, work string) *Folk {
		f := &Folk{ID: w.NewID(), Name: name, Fem: fem, Born: day - int(age*DaysPerYear), Race: Human, At: s.Name, House: house, Lodging: "house", Work: work}
		w.Folk = append(w.Folk, f)
		if w.folkI != nil {
			w.folkI.add(f)
		}
		return f
	}
	rng := w.realmRand(int(h("names") * 1e6))
	ruler := mk(k.Ruler, k.RulerAge, h("fem") < 0.35, "ruler")
	if k.RulerAge < 20 {
		return 1 // a young ruler, not yet married
	}
	spouse := mk(w.cultureName(k.Name, rng)+" "+dyn, k.RulerAge+(h("sage")-0.5)*8, !ruler.Fem, "royal")
	ruler.Spouse, spouse.Spouse = spouse.ID, ruler.ID
	mother := spouse
	if ruler.Fem {
		mother = ruler
	}
	count := 2
	n := 1 + int(h("kids")*3.99)
	eldest := k.RulerAge - 20 - h("first")*6
	for i := 0; i < n && eldest-float64(i)*2.5 >= 0; i++ {
		age := eldest - float64(i)*(2+h(fmt.Sprint("gap", i))*2)
		if age < 0 || w.folkAge(mother, day)-age < adultAge(Human) {
			break
		}
		name := w.cultureName(k.Name, rng) + " " + dyn
		if i == 0 && k.Heir != "" {
			name = k.Heir // the heir the realm speaks of
		}
		c := mk(name, age, h(fmt.Sprint("cfem", i)) < 0.5, "royal")
		c.Parents = [2]int{mother.ID, ruler.ID + spouse.ID - mother.ID}
		count++
	}
	return count
}

// royalHouseholdOf: a kingdom's crown's household in the records.
func (w *World) royalFolk(k *Kingdom) []*Folk {
	if k.Royal <= 0 {
		return nil
	}
	var out []*Folk
	for _, f := range w.Folk {
		if f.Died == 0 && royalWork(f.Work) && (f.House == k.Royal || strings.HasSuffix(f.Name, " of "+k.Capital) || f.Name == k.Ruler || f.Name == k.Heir) {
			out = append(out, f)
		}
	}
	return out
}

// crowned: the ruler or the heir of a crown, in the records (their lives
// end as the crown's story has it, not by the year's lot).
func (w *World) crowned(f *Folk) bool {
	if !royalWork(f.Work) {
		return false
	}
	for _, k := range w.Realm.Kingdoms {
		if k.Royal > 0 && (f.Name == k.Ruler || f.Name == k.Heir) {
			return true
		}
	}
	return false
}

// royalSucceed: a crown passes in its family: the old ruler's record dies
// as they died, the heir's takes the crown (their age the ruler's), and the
// next heir is the new ruler's eldest child, or the eldest of their brothers
// and sisters (ok false: no family in the records to follow).
func (w *World) royalSucceed(k *Kingdom, old string, day int, cause string) (heir string, age float64, ok bool) {
	if k.Royal <= 0 {
		return "", 0, false
	}
	fam := w.royalFolk(k)
	var ruler, next *Folk
	for _, f := range fam {
		if f.Name == old && f.Work == "ruler" {
			if a := w.actorByID(f.ID); f.Live && a != nil && a.NPC != nil && !a.NPC.Dead {
				w.KillActor(a, cause, nil) // living as themselves: their death in the world too
			}
			w.folkDies(f, w.folkNow(), cause)
		}
		if f.Name == k.Ruler { // (already the heir's name)
			ruler = f
		}
	}
	if ruler == nil {
		return "", 0, false
	}
	ruler.Work = "ruler"
	k.Royal = ruler.House
	age = w.folkAge(ruler, w.folkNow())
	best := -1.0
	for _, f := range fam {
		if f.Died != 0 || f == ruler {
			continue
		}
		child := f.Parents[0] == ruler.ID || f.Parents[1] == ruler.ID
		sib := ruler.Parents[0] != 0 && f.Parents[0] == ruler.Parents[0]
		a := w.folkAge(f, w.folkNow())
		sc := a
		if child {
			sc += 1000 // the new ruler's own children first, eldest first
		}
		if (child || sib) && sc > best {
			best, next = sc, f
		}
	}
	if next == nil {
		return "", age, true
	}
	return next.Name, age, true
}

// royalHousehold: whether a household is a crown's family (and which).
func (w *World) royalHousehold(hh []*Folk) *Kingdom {
	for _, f := range hh {
		if f.Work != "ruler" {
			continue
		}
		for _, k := range w.Realm.Kingdoms {
			if k.Ruler == f.Name && k.Royal == f.House && !k.Fallen {
				return k // (a ruler deposed, or whose crown fell, lives on as they can)
			}
		}
	}
	return nil
}

// courtNews: a royal child hears the court's talk of the kingdom's affairs
// as they happen: what's said of its crown, its wars and its people comes
// to them (and is remembered once they can make sense of it).
func (w *World) courtNews() {
	p := w.Player
	if p == nil || p.P == nil || !bornInWorld(p) || w.infantPlayer() || w.Realm == nil {
		return
	}
	var k *Kingdom
	for _, id := range p.P.Parents {
		if a := w.actorByID(id); a != nil && a.NPC != nil && royalWork(a.NPC.Occupation) {
			k = w.Realm.K(w.kingdomOf(a.NPC.Region))
		}
	}
	if k == nil {
		return
	}
	if p.P.PostOnce == nil {
		p.P.PostOnce = map[string]int{}
	}
	from := max(p.P.PostOnce["courtnews"], w.dayIndex()-1) // (what's been heard: the last day's on)
	for _, nw := range w.Realm.News {
		if nw.Day < from || nw.Day > w.dayIndex() || !strings.Contains(nw.Text, k.Name) {
			continue
		}
		w.rememberChildhood(p, 0, "heard at court: "+nw.Text)
		w.Toast("At court they're saying: "+nw.Text, 0xe0d0a0)
	}
	p.P.PostOnce["courtnews"] = w.dayIndex() + 1
}

// royalTitle: what the crown's people are called: the ruler by their
// crown's kind, its children princes and princesses, the ruler's consort.
func (w *World) royalTitle(f *Folk, lp *LivePlace) string {
	k := w.Realm.K(w.kingdomOf(lp.Name))
	fem := map[bool]int{false: 0, true: 1}[f.Fem]
	if k == nil {
		return "Of the royal house"
	}
	if f.Work == "ruler" {
		if k.Gov == "principality" {
			return []string{"Prince", "Princess"}[fem]
		}
		return []string{"King", "Queen"}[fem]
	}
	var ruler *Folk
	for _, g := range w.royalFolk(k) {
		if g.Work == "ruler" {
			ruler = g
		}
	}
	switch {
	case ruler != nil && (f.Parents[0] == ruler.ID || f.Parents[1] == ruler.ID):
		return []string{"Prince", "Princess"}[fem]
	case ruler != nil && f.Spouse == ruler.ID:
		return "Consort"
	}
	return "Of the royal house"
}

// rulerDied: a ruler living as themselves who dies in the world (not by
// the realm's own reckoning): their crown passes as it would.
func (w *World) rulerDied(t *Actor, cause string) {
	if t.NPC == nil || t.NPC.Occupation != "ruler" || w.Realm == nil {
		return
	}
	for _, k := range w.Realm.Kingdoms {
		if k.Ruler == t.Name && k.Royal > 0 && !k.Fallen {
			w.succession(k, w.realmRand(w.dayIndex()*41+7), w.dayIndex(), cause)
			return
		}
	}
}
