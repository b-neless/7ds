package game

import "testing"

func TestThreeCrowns(t *testing.T) {
	if diceBeats(diceThrow{2, 2, 2}, diceThrow{6, 6, 5}) != 1 {
		t.Fatal("three of a kind beats a pair")
	}
	if diceBeats(diceThrow{1, 3, 1}, diceThrow{6, 5, 4}) != 1 {
		t.Fatal("a pair beats a plain throw")
	}
	if diceBeats(diceThrow{4, 4, 1}, diceThrow{4, 2, 4}) != -1 {
		t.Fatal("equal pairs go to the higher total")
	}
	if diceBeats(diceThrow{6, 2, 1}, diceThrow{1, 2, 6}) != 0 {
		t.Fatal("identical throws draw")
	}
	g := newTestGame(t)
	w := g.W
	p := w.Player
	tavern := w.BuildingByKind(BTavern)
	var opp *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role != RoleChild && a.NPC.Role != RoleInnkeeper && a.NPC.Role != RoleCook && a.NPC.Tr.Social > 0.4 {
			opp = a
			break
		}
	}
	cx, cy := tavern.Center()
	w.Teleport(opp, tavern.Map, cx, cy)
	opp.Sleeping = false
	opp.NPC.Act = newAct(ActTavern, "at the tavern")
	opp.Coins = 50
	if !w.willDice(opp) {
		t.Fatal("a sociable villager at the inn with coin should play")
	}
	found := false
	for _, o := range g.talkOptions(opp) {
		if o.label == "Fancy a game of dice?" {
			found = true
		}
	}
	if !found {
		t.Fatal("no dice option in conversation")
	}
	// a game: two winning throws take the stake
	p.Coins = 30
	m := &DiceMenu{Opp: opp, stake: 10, started: true}
	m.mine, m.theirs = diceThrow{5, 5, 5}, diceThrow{1, 2, 3}
	m.settleThrow(w)
	m.mine, m.theirs = diceThrow{6, 6, 2}, diceThrow{1, 2, 4}
	m.settleThrow(w)
	if !m.finished || p.Coins != 40 || opp.Coins != 40 {
		t.Fatalf("winning best of three: finished %v, coins %d / %d", m.finished, p.Coins, opp.Coins)
	}
	// and losing pays out
	m = &DiceMenu{Opp: opp, stake: 10, started: true}
	for i := 0; i < 2; i++ {
		m.mine, m.theirs = diceThrow{1, 2, 4}, diceThrow{3, 3, 3}
		m.settleThrow(w)
	}
	if p.Coins != 30 || opp.Coins != 50 {
		t.Fatalf("losing: coins %d / %d", p.Coins, opp.Coins)
	}
	// nobody plays at home in bed
	opp.Sleeping = true
	if w.willDice(opp) {
		t.Fatal("asleep, no dice")
	}
}
