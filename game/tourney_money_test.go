package game

import (
	"strings"
	"testing"
)

// The book and the hat at the Bouts: the Kettle's keeper takes bets at
// odds set by how the two fighters are reckoned, pays winners from their
// own coin and won't take a bet on a bout from someone fighting in it;
// watchers bet on their own; the hat goes round for the purse; and if
// it's called off, every stake and every penny in the hat goes back.
func TestTheBookAndTheHat(t *testing.T) {
	w, tt := tourneyTomorrow(t)
	toTheDay(w, tt, false)
	p := w.Player
	if tt.entered(p.ID) {
		t.Fatal("the player was entered without asking")
	}
	book := w.bookie(tt)
	if book == nil {
		t.Fatal("nobody keeps a book")
	}
	book.Coins = 300
	_, vx, vy, _ := w.venue(tt)
	place := func() {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		p.Map, p.X, p.Y = w.Over, vx, vy+4*TS
	}
	mi := -1
	for i := 0; i < 600 && mi < 0; i++ {
		place()
		runMinutes(w, 1)
		mi = w.betMatch(tt)
	}
	if mi < 0 {
		t.Fatalf("no bout open for bets (state %d)", tt.State)
	}
	m := tt.Matches[mi]
	fa, fb := w.actorByID(m.A), w.actorByID(m.B)
	oa, ob := w.odds(tt, m, m.A), w.odds(tt, m, m.B)
	if oa < 1.15 || ob < 1.15 {
		t.Fatalf("odds below evens-and-a-bit: %.2f, %.2f", oa, ob)
	}
	if (w.boutPower(fa) > w.boutPower(fb)) != (oa < ob) && w.boutPower(fa) != w.boutPower(fb) {
		t.Fatalf("the stronger fighter has the longer odds: %.2f v %.2f", oa, ob)
	}
	// a fighter can't bet on their own bout
	if _, ok := w.takeBet(tt, fa, mi, m.A, 1); ok {
		t.Fatal("a fighter bet on their own bout")
	}
	// your bet: the coins go to the keeper, nothing made from nowhere
	p.Coins = 100
	sum := p.Coins + book.Coins
	msg, ok := w.takeBet(tt, p, mi, m.B, 20)
	if !ok {
		t.Fatalf("the bet wasn't taken: %s", msg)
	}
	pay := tt.betOf(p.ID, mi).Pay
	if p.Coins != 80 || p.Coins+book.Coins != sum || pay < 23 {
		t.Fatalf("stake handled wrong: you %d, book %d, pays %d", p.Coins, book.Coins, pay)
	}
	if _, ok := w.takeBet(tt, p, mi, m.A, 5); ok {
		t.Fatal("two bets on one bout")
	}
	if !strings.Contains(strings.Join(w.tourneyInfo(tt), " "), "Your 20 on") {
		t.Fatal("the notice doesn't show your bet")
	}
	// the bout is fought and the bet settled
	for i := 0; i < 600 && !m.Done; i++ {
		place()
		runMinutes(w, 1)
	}
	if !m.Done {
		t.Fatal("the bout never finished")
	}
	switch {
	case m.How == "walkover" || m.How == "withdrawal" || m.How == "forfeit":
		if p.Coins != 100 {
			t.Fatalf("a bout not fought, and the stake didn't come back: %d", p.Coins)
		}
	case m.Win == m.B:
		if p.Coins != 80+pay {
			t.Fatalf("won the bet and got %d, not %d", p.Coins-80, pay)
		}
	default:
		if p.Coins != 80 {
			t.Fatalf("lost the bet and have %d", p.Coins)
		}
	}
	// the hat has gone round, and you can put in
	for i := 0; i < 120 && !tt.HatRound; i++ {
		place()
		runMinutes(w, 1)
	}
	if !tt.HatRound {
		t.Fatal("the hat never went round")
	}
	hat, coins := tt.Hat, p.Coins
	if msg := w.PutInHat(tt, 1); tt.Hat != hat+1 || p.Coins != coins-1 {
		t.Fatalf("your penny didn't go in the hat: %s", msg)
	}
	if !strings.Contains(w.prizeLine(tt), "from the hat") {
		t.Fatal("the purse doesn't count the hat")
	}
	// the watchers bet too, over the day
	theirs := 0
	for i := 0; i < 900 && tt.State == 1; i++ {
		place()
		runMinutes(w, 1)
		for _, b := range tt.Bets {
			if b.Who != p.ID {
				theirs++
			}
		}
	}
	if theirs == 0 {
		t.Fatal("no watcher put a penny on anyone all day")
	}
	if tt.State != 2 || tt.Hat != 0 {
		t.Fatalf("the champion wasn't paid the hat (state %d, hat %d)", tt.State, tt.Hat)
	}
}

// Called off once the hat's gone round and bets are on: it all goes back.
func TestCalledOffGivesStakesBack(t *testing.T) {
	w, tt := tourneyTomorrow(t)
	toTheDay(w, tt, false)
	p := w.Player
	book := w.bookie(tt)
	book.Coins = 300
	_, vx, vy, _ := w.venue(tt)
	mi := -1
	for i := 0; i < 600 && (mi < 0 || !tt.HatRound); i++ {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		p.Map, p.X, p.Y = w.Over, vx, vy+4*TS
		runMinutes(w, 1)
		mi = w.betMatch(tt)
	}
	if mi < 0 || !tt.HatRound {
		t.Skip("no open bout once the hat had gone round")
	}
	p.Coins = 50
	if _, ok := w.takeBet(tt, p, mi, tt.Matches[mi].A, 10); !ok {
		t.Fatal("bet refused")
	}
	w.PutInHat(tt, 2)
	if p.Coins != 38 {
		t.Fatalf("coins %d after a bet and the hat", p.Coins)
	}
	w.callOff(tt, "Storm coming.")
	if p.Coins != 50 {
		t.Fatalf("called off, and you have %d of your 50 back", p.Coins)
	}
}

// The organiser engages a marshal for a wage, out of their own purse, and
// the council adds to the purse from the village chest; the marshal keeps
// the ring through the day and is paid at the end.
func TestMarshalAndCouncilPurse(t *testing.T) {
	w, tt := tourneyTomorrow(t)
	w.pol().Chest = 100
	toTheDay(w, tt, false)
	for i := 0; i < 120 && tt.State == 0; i++ {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		runMinutes(w, 1)
	}
	if tt.State != 1 {
		t.Skip("it never began")
	}
	m := w.actorByID(tt.Marshal)
	if m == nil || tt.entered(m.ID) || m == w.tOrg(tt) {
		t.Fatal("no marshal, or the marshal's fighting or running it")
	}
	if tt.Council == 0 || w.pol().Chest != 100-tt.Council {
		t.Fatal("the council's coin didn't come from the chest")
	}
	org := w.tOrg(tt)
	org.Coins = 50
	mc := m.Coins
	seen := false
	for i := 0; i < 8*60 && tt.State == 1; i++ {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		runMinutes(w, 1)
		if m.NPC.Act != nil && m.NPC.Act.Label == "marshalling the ring" {
			seen = true
		}
	}
	if !seen {
		t.Fatal("the marshal never kept the ring")
	}
	if tt.State == 2 && m.Coins < mc+marshalWage {
		t.Fatalf("the marshal wasn't paid (%d to %d)", mc, m.Coins)
	}
}
