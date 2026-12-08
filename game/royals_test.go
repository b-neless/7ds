package game

import (
	"strings"
	"testing"
)

// The crown's family (WORLD BIRTH §7, §9; BIRTH §149): each hereditary
// crown's ruler, consort and children are real people of its capital in
// the records, the heir the eldest; when the ruler dies the heir in the
// records takes the crown and the next heir comes from the family; they
// aren't carried off by the year's lot; their children are of the blood;
// lived in, theirs is the palace.
func TestTheCrownsFamily(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	w.worldCensus()
	var k *Kingdom
	for _, kk := range w.Realm.Kingdoms {
		if kk.Royal > 0 && kk.RulerAge >= 30 {
			k = kk
			break
		}
	}
	if k == nil {
		t.Fatal("no crown's family in the records")
	}
	fam := w.royalFolk(k)
	var ruler, heir *Folk
	for _, f := range fam {
		if f.Name == k.Ruler {
			ruler = f
		}
		if f.Name == k.Heir {
			heir = f
		}
	}
	if ruler == nil || ruler.Work != "ruler" || ruler.At != k.Capital || !w.crowned(ruler) {
		t.Fatalf("%s's ruler %s isn't in the records at %s", k.Name, k.Ruler, k.Capital)
	}
	if heir == nil || heir.Parents[0] == 0 || !w.crowned(heir) {
		t.Fatalf("%s's heir %s isn't the ruler's child in the records", k.Name, k.Heir)
	}
	// a child born to them is of the blood
	var mother *Folk
	for _, f := range fam {
		if f.Fem && f.Spouse != 0 && (f.Spouse == ruler.ID || f.ID == ruler.ID) {
			mother = f
		}
	}
	if mother != nil {
		day := w.dayIndex()
		mother.Due = day
		w.folkIdx().due[day] = append(w.folkIdx().due[day], mother)
		n := len(w.Folk)
		w.folkBirthsDue(day)
		if len(w.Folk) == n || w.Folk[len(w.Folk)-1].Work != "royal" {
			t.Fatal("a child of the crown isn't of the blood")
		}
	}
	// lived in: the palace, its means, its people's titles
	lp, h := w.activate(k.Capital, k.Royal)
	if lp == nil || h == nil || !h.Palace || h.Means != 2 || !strings.Contains(h.Name, "palace") {
		t.Fatalf("the crown's household doesn't live in the palace: %+v", h)
	}
	if a := w.actorByID(ruler.ID); a == nil || a.NPC == nil || (a.NPC.Title != "King" && a.NPC.Title != "Queen" && a.NPC.Title != "Prince" && a.NPC.Title != "Princess") {
		t.Fatal("the ruler isn't called by their crown")
	}
	if b := w.liveHomeBld(h); b == nil || b.W < 12 {
		t.Fatal("the palace is no bigger than a house")
	}
	// the ruler dies: the heir in the records takes the crown
	old := k.Ruler
	w.succession(k, w.realmRand(99), w.dayIndex(), "of a fever")
	if ruler.Died == 0 {
		t.Fatal("the old ruler's record lives on")
	}
	if k.Ruler != heir.Name || heir.Work != "ruler" || k.Ruler == old {
		t.Fatalf("the crown passed to %s, not the heir %s", k.Ruler, heir.Name)
	}
	if a := w.folkAge(heir, w.dayIndex()); k.RulerAge < a-0.1 || k.RulerAge > a+0.1 {
		t.Fatalf("the new ruler is %.1f, the realm says %.1f", a, k.RulerAge)
	}
	next := false
	for _, f := range w.royalFolk(k) {
		next = next || f.Name == k.Heir && f.Died == 0
	}
	if !next && len(fam) > 3 {
		t.Fatalf("the next heir %s isn't of the family in the records", k.Heir)
	}
}

// Born to the crown (BIRTH §149): controlled (the crown's consort made
// due), a child born in the palace, into its means; their parents hope to
// see them fit to rule; and once they can follow it, the court's talk of
// the kingdom's affairs reaches them.
func TestBornToTheCrown(t *testing.T) {
	g := bornGameHow(t, 777, func(w *World, p Pregnancy) bool {
		f := w.folkIdx().byID[p.Mother]
		return f != nil && royalWork(f.Work)
	}, func(w *World) {
		for _, k := range w.Realm.Kingdoms {
			fam := w.royalFolk(k)
			var ruler *Folk
			for _, f := range fam {
				if f.Name == k.Ruler && f.Work == "ruler" && f.House == k.Royal {
					ruler = f
				}
			}
			if ruler == nil || k.Fallen {
				continue
			}
			for _, f := range fam {
				if f.Fem && f.House == k.Royal && (f == ruler || f.Spouse == ruler.ID) && f.Due == 0 && w.folkFertile(f, w.dayIndex()) {
					f.Due = w.dayIndex() + 3
					w.folkIdx().due[f.Due] = append(w.folkIdx().due[f.Due], f)
					return
				}
			}
		}
	})
	w := g.W
	p := w.Player
	mo := w.actorByID(p.P.Parents[0])
	h := w.liveHomeOf(mo)
	if h == nil || !h.Palace || h.Means != 2 {
		f := w.folkIdx().byID[mo.ID]
		var hh []string
		if f != nil {
			for _, g := range w.folkHousehold(f.At, f.House) {
				hh = append(hh, g.Name+"/"+g.Work)
			}
		}
		t.Fatalf("not born in the palace: %+v; %s (%s) household %v", h, mo.Name, mo.NPC.Occupation, hh)
	}
	if b := w.liveHomeBld(h); b == nil || w.BuildingAt(p.Map, p.X, p.Y) != b {
		t.Fatal("the baby isn't in the palace")
	}
	for _, id := range p.P.Parents {
		if a := w.actorByID(id); a != nil && a.NPC != nil && w.hopesOf(a) != "ruler" {
			t.Fatalf("%s hopes for %q, not a child fit to rule", a.Name, w.hopesOf(a))
		}
	}
	k := w.Realm.K(w.kingdomOf(mo.NPC.Region))
	if k == nil {
		t.Fatal("no kingdom")
	}
	p.P.BornAt -= 7 * DaysPerYear * 1440 * growScale(p) // (controlled: seven)
	w.realmNews(w.dayIndex(), w.Realm.S(k.Capital), 0.5, HGeneral, "The harvest in "+k.Name+" is the best in years.")
	w.courtNews()
	heard := false
	for _, m := range w.devOf(p).Memories {
		heard = heard || strings.Contains(m.Text, "heard at court") && strings.Contains(m.Text, k.Name)
	}
	if !heard {
		t.Fatal("the court's talk of the kingdom doesn't reach a child of the crown")
	}
}
