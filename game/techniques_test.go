package game

import (
	"strings"
	"testing"
)

// An advanced practitioner works out a technique of their own from what
// fighting really allows; it changes how they fight, can be taught and
// written down, learned from the writing, and is lost with the last who
// knows it unless it was written.
func TestInventedTechniques(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	p.Inv.Add(ISword, 1)
	p.P.Weapon = ISword
	s := w.activeStyle(p)
	if s == nil {
		pr := w.ensurePractice(p)
		for _, st := range Styles {
			if st.fits(p) {
				pr.Level[st.Key] = 10
				break
			}
		}
		s = w.activeStyle(p)
	}
	if s == nil {
		t.Skip("no style to practise with a sword")
	}
	if _, why := w.Invent(p, "guard", "The Closed Door"); why == "" {
		t.Fatal("a beginner invented a technique")
	}
	pr := w.ensurePractice(p)
	pr.Level[s.Key] = 80
	pr.Ceil[s.Key] = 100
	through0, _, _ := w.styleBlock(p)
	tech, why := w.Invent(p, "guard", "The Closed Door")
	if tech == nil {
		t.Fatal(why)
	}
	through1, _, _ := w.styleBlock(p)
	if through1 >= through0 {
		t.Fatal("the guard you made doesn't change how you block")
	}
	if _, why := w.Invent(p, "flying kick of doom", "X"); why == "" {
		t.Fatal("an impossible technique was allowed")
	}
	// teach it to someone who practises the style
	var student *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !isChild(a) {
			student = a
			break
		}
	}
	sp := w.ensurePractice(student)
	sp.Level[s.Key] = 40
	student.NPC.R(p.ID).Aff = 40
	if msg := w.TeachInvented(p, student, tech); !strings.HasPrefix(msg, "You show") {
		t.Fatalf("couldn't teach it: %q", msg)
	}
	// written down, it can be learned by reading
	p.Inv.Add(IJournal, 1)
	w.WriteTechnique(p, tech)
	j := w.ownJournal(p)
	tech.Known = nil
	w.techniquesDay()
	if !tech.Lost {
		t.Fatal("known to nobody, and not lost")
	}
	if msg := w.LearnFromWriting(p, j); !strings.Contains(msg, "Closed Door") || !hasInt(tech.Known, p.ID) {
		t.Fatalf("couldn't learn it back from the writing: %q", msg)
	}
	// a technique survives a save
	g := newTestGame(t)
	g.W = w
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	if len(g.W.Techniques) == 0 || g.W.Techniques[0].Name != "The Closed Door" {
		t.Fatal("the technique didn't survive a save")
	}
}
