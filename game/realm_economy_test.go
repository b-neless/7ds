package game

import (
	"strings"
	"testing"
)

// Towns make what their land gives and use what they need; prices follow;
// merchants carry real loads for real money; a mine runs out; and you can
// put coin into a run and get your real share back.
func TestRealmTrade(t *testing.T) {
	w := newTestWorld(t)
	if w.Realm == nil {
		t.Skip("no realm")
	}
	ec := w.econ()
	if len(ec.Markets) == 0 || len(ec.Merchants) == 0 {
		t.Fatal("no markets or merchants")
	}
	// different lands, different goods
	makes := map[string]bool{}
	for _, s := range w.Realm.Settlements {
		for _, g := range tradeGoods {
			if !s.Home && biomeGoods[uint8(s.Biome)][g] > 0 {
				makes[g] = true
			}
		}
	}
	if len(makes) < 3 {
		t.Fatalf("the realm's lands all give the same: %v", makes)
	}
	// a season of trade
	rng := w.realmRand(1)
	coins0 := 0.0
	for _, m := range ec.Merchants {
		coins0 += m.Coin
	}
	for d := 0; d < 30; d++ {
		w.econDay(100+d, rng)
	}
	done := 0
	for _, run := range ec.Runs {
		if run.Done && run.Fate == "sold" && run.Qty > 0 && run.Paid > 0 {
			done++
		}
	}
	if done == 0 {
		t.Fatal("no load was carried and sold")
	}
	// prices answer to stock
	var s *Settlement
	for _, x := range w.Realm.Settlements {
		if ec.Markets[x.Name] != nil {
			s = x
			break
		}
	}
	m := ec.Markets[s.Name]
	m.Stock["salt"] = 0
	w.econDay(200, rng)
	if m.Price["salt"] <= goodBase["salt"] {
		t.Fatal("no salt, and it isn't dear")
	}
	// a mine runs out
	var mine *Settlement
	for name, r := range ec.Reserve {
		if r > 0 {
			mine = w.Realm.S(name)
			break
		}
	}
	if mine != nil {
		ec.Reserve[mine.Name] = 0.01
		w.econDay(300, rng)
		if w.makes(mine, "ore") != 0 {
			t.Fatal("a worked-out mine still gives ore")
		}
	}
	// your stake
	p := w.Player
	p.Coins = 100
	msg := w.Invest(50)
	if p.Coins != 50 || !strings.Contains(msg, "Corin") {
		t.Fatalf("couldn't put money in: %q", msg)
	}
	if w.stakeLine() == "" {
		t.Fatal("Corin doesn't know where your money is")
	}
	for d := 0; d < 40 && len(p.P.Stakes) == 0; d++ {
		w.econDay(400+d, rng)
	}
	if len(p.P.Stakes) == 0 {
		t.Fatal("the run never came back")
	}
	out := w.collectStakes()
	if !strings.Contains(out, "your 50") {
		t.Fatalf("no account of the stake: %q", out)
	}
	// it keeps
	g := newTestGame(t)
	g.W = w
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	if g.W.Realm.Econ == nil || len(g.W.Realm.Econ.Markets) == 0 {
		t.Fatal("the economy didn't survive a save")
	}
}

// Over thirty years the realm's towns neither collapse nor run away: wars
// and worked-out mines pull them down, peace and trade bring them back.
func TestRealmEconomyHoldsUp(t *testing.T) {
	for _, seed := range []uint64{777, 4242} {
		w := GenerateWorld(seed)
		if w.Realm == nil {
			continue
		}
		for d := 0; d < 1200; d++ {
			w.Clock += 1440
			w.realmDay()
		}
		sum, n := 0.0, 0
		for _, s := range w.Realm.Settlements {
			if !s.Abandoned {
				sum += s.Prosper
				n++
			}
		}
		avg := sum / float64(n)
		if avg < 30 || avg > 80 {
			t.Fatalf("seed %d: the realm's towns average %.0f after thirty years", seed, avg)
		}
		ec := w.econ()
		gone := 0
		for _, m := range ec.Merchants {
			if m.Gone {
				gone++
			}
		}
		if gone > len(ec.Merchants)/2 {
			t.Fatalf("seed %d: %d of %d merchants bankrupt", seed, gone, len(ec.Merchants))
		}
		for name, m := range ec.Markets {
			for g, p := range m.Price {
				if p != p || p <= 0 || p > goodBase[g]*5 {
					t.Fatalf("seed %d: %s's price of %s is %v", seed, name, g, p)
				}
			}
		}
	}
}
