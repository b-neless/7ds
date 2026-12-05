package game

import (
	"strings"
	"testing"
)

// The gift you're born with: none (no casting, more wind, hardier), faint
// or modest (asleep until Mira wakes it over days of lessons; weaker and
// slower to master), or strong (as before). Spend your mana to nothing
// and you're spent for a while.
func TestMagicalGift(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	mk := func(gift int) *Actor {
		pd := NewPlayerData()
		pd.Race = Human
		pd.Aff = AffEmber
		pd.Gift = gift
		return w.NewPlayer("Test", pd)
	}
	strong, none := mk(giftStrong), mk(giftNone)
	if msg := w.Cast(none, false, 1, 0); !strings.Contains(msg, "no gift") {
		t.Fatalf("cast with no gift: %q", msg)
	}
	if none.MaxSt <= strong.MaxSt || none.MaxMP >= strong.MaxMP {
		t.Fatal("no gift, no compensation")
	}
	v := none.P.Vigor
	w.Grow(none, "vigor", 1, 0)
	vs := strong.P.Vigor
	w.Grow(strong, "vigor", 1, 0)
	if none.P.Vigor-v <= strong.P.Vigor-vs {
		t.Fatal("the ungifted don't grow hardier faster")
	}
	// modest: asleep till woken
	w.Player = mk(giftModest)
	p := w.Player
	p.P.Codex = map[string]bool{}
	if msg := w.Cast(p, false, 1, 0); !strings.Contains(msg, "asleep") {
		t.Fatalf("a sleeping gift cast: %q", msg)
	}
	mira := w.ByName["Mira Venn"]
	lesson := func() string {
		mira.Sleeping = false
		for _, o := range g.talkOptions(mira) {
			if strings.HasPrefix(o.label, "Magic lesson") {
				return o.fn()
			}
		}
		t.Fatal("Mira offers no lesson")
		return ""
	}
	for d := 0; d < 3; d++ {
		p.Coins = 50
		lesson()
		if d < 2 && p.P.awake() {
			t.Fatal("woke in fewer than three lessons")
		}
		w.Clock += 1440
	}
	if !p.P.awake() {
		t.Fatal("three lessons and still asleep")
	}
	p.MP = p.MaxMP
	if msg := w.Cast(p, false, 1, 0); msg != "" {
		t.Fatalf("an awake modest gift can't cast: %q", msg)
	}
	if w.spellPower(p) >= w.spellPower(strong) {
		t.Fatal("a modest gift casts as strong as a strong one")
	}
	m := p.P.Mastery
	w.Grow(p, "mastery", 10, 0)
	ms := strong.P.Mastery
	w.Grow(strong, "mastery", 10, 0)
	if p.P.Mastery-m >= strong.P.Mastery-ms {
		t.Fatal("a modest gift masters as fast")
	}
	// spent
	p.MP = 1
	p.Cb.CD = 0
	p.MP = spellCost(p.P.Aff, false) * 1.15
	w.Cast(p, false, 1, 0)
	if p.P.SpentT <= 0 {
		t.Fatal("cast to the last drop and not spent")
	}
	p.MP = p.MaxMP
	p.Cb.CD = 0
	if msg := w.Cast(p, false, 1, 0); !strings.Contains(msg, "spent") {
		t.Fatalf("cast while spent: %q", msg)
	}
	p.St = p.MaxSt
	for i := 0; i < 61*60; i++ {
		w.spentTick(p, 1.0/60)
	}
	if p.P.SpentT != 0 {
		t.Fatal("spent forever")
	}
}
