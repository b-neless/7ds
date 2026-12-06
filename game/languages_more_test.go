package game

import (
	"strings"
	"testing"
)

// The realm's tongues beyond talk: a grammar of each tongue the scholar
// knows is on the Archive's shelves and teaches a little a day, only so
// far; a stranger without a town's tongue pays more at its market and is
// offered less, until they hire an interpreter at the inn (or learn it);
// an envoy who speaks the court's tongue gets a warmer answer.
func TestTonguesInTradeStudyAndDiplomacy(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	var gram *Book
	for _, b := range w.Books() {
		if b.Lang != "" {
			gram = b
			break
		}
	}
	if gram == nil {
		t.Fatal("no grammar on the Archive's shelves")
	}
	before := p.P.Langs[gram.Lang]
	w.studyGrammar(gram)
	if p.P.Langs[gram.Lang] <= before {
		t.Fatal("studying the grammar taught nothing")
	}
	if again := w.studyGrammar(gram); !strings.Contains(again, "enough for one day") {
		t.Fatalf("studied twice in a day: %s", again)
	}
	for d := 0; d < 60; d++ {
		w.Clock += 1440
		w.studyGrammar(gram)
	}
	if p.P.Langs[gram.Lang] > grammarCap {
		t.Fatal("learnt a tongue to fluency from a book")
	}
	// a foreign market town
	var s *Settlement
	ec := w.econ()
	for _, st := range w.Realm.Settlements {
		if !st.Home && !st.Abandoned && ec.Markets[st.Name] != nil && w.tongueOf(st.Kingdom) != common && w.tongueOf(st.Kingdom) != gram.Lang {
			s = st
			break
		}
	}
	if s == nil {
		t.Skip("no foreign market")
	}
	lang := w.tongueOf(s.Kingdom)
	p.P.Langs[lang] = 0
	p.P.Away = s.Name
	w.parkPlayer()
	if f := w.tradeTongue(s); f <= 1 {
		t.Fatal("a stranger without the tongue pays the same")
	}
	price := func() int {
		m := &JourneyMenu{page: 1, buy: true}
		n := -1
		w.townOptions(g, func(l string, f func(*Game) bool) {
			if strings.HasPrefix(l, "Buy ") {
				var k int
				for _, part := range strings.Fields(strings.SplitN(l, ":", 2)[1]) {
					if v := atoiSafe(part); v > 0 {
						k = v
						break
					}
				}
				n = max(n, k) // the dearest good: rounding can't hide the difference
			}
		}, m)
		return n
	}
	stranger := price()
	p.Coins = 10
	if msg := w.HireInterpreter(s); !w.interpreting(lang) || p.Coins != 7 {
		t.Fatalf("hiring an interpreter: %s", msg)
	}
	if fair := price(); fair >= stranger {
		t.Fatalf("an interpreter didn't get fairer prices: %d vs %d", fair, stranger)
	}
	// diplomacy
	k := w.Realm.K(s.Kingdom)
	p.P.InterpDay = 0
	cool, _ := w.envoyTongue(k.Name)
	p.P.Langs[lang] = 0.6
	warm, line := w.envoyTongue(k.Name)
	if warm <= cool || !strings.Contains(line, lang) {
		t.Fatal("speaking the court's tongue made no difference to the envoy")
	}
}

func atoiSafe(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0
		}
		n = n*10 + int(r-'0')
	}
	return n
}
