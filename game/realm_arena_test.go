package game

import (
	"strings"
	"testing"
)

// Kingdoms keep different customs about fighting for sport, towns have real
// grounds, a colosseum takes years and money and stops for war, and the
// rare captives forced into a pit are freed one way or another.
func TestRealmArenas(t *testing.T) {
	w := newTestWorld(t)
	r := w.Realm
	if r == nil {
		t.Skip("no realm")
	}
	w.arenasSet()
	customs := map[string]int{}
	for _, k := range r.Kingdoms {
		if k.Arena == "" {
			t.Fatalf("%s has no custom", k.Name)
		}
		customs[k.Arena]++
	}
	if len(customs) < 2 {
		t.Fatalf("every kingdom keeps the same custom: %v", customs)
	}
	if customs[ArenaCruel] > 1 {
		t.Fatal("cruel customs should be rare")
	}
	if hk := r.K(r.Home().Kingdom); hk.Arena == ArenaForbidden || hk.Arena == ArenaCruel {
		t.Fatal("the valley's own kingdom must allow its Bouts")
	}
	grounds := 0
	for _, s := range r.Settlements {
		k := r.K(s.Kingdom)
		if s.Arena != "" {
			grounds++
			if k.Arena == ArenaForbidden {
				t.Fatalf("%s has a ground where it's forbidden", s.Name)
			}
		}
	}
	if grounds == 0 {
		t.Fatal("no fighting grounds anywhere")
	}
	// a colosseum: years of work, paid for, stopped by war
	var k *Kingdom
	for _, x := range r.Kingdoms {
		if !x.Fallen && x.Arena != ArenaForbidden && x.Arena != ArenaFriendly && r.InWar(x.Name) == nil {
			k = x
		}
	}
	if k == nil {
		k = r.Kingdoms[0]
		k.Arena = ArenaKnightly
	}
	c := r.S(k.Capital)
	c.Arena, c.ArenaWork = "", 0.001
	k.Wealth, k.Stability = 90, 80
	rng := w.realmRand(5)
	before := k.Wealth
	days := 0
	for c.Arena != "colosseum" && days < DaysPerYear*8 {
		k.Wealth = 90
		w.arenaDay(1000+days, rng)
		days++
	}
	if c.Arena != "colosseum" || days < DaysPerYear*3 {
		t.Fatalf("colosseum in %d days", days)
	}
	_ = before
	c.Arena, c.ArenaWork = "", 0.5
	k.Wealth = 10
	w.arenaDay(5000, rng)
	if !c.ArenaPaused {
		t.Fatal("work went on with an empty treasury")
	}
	// captives: freed when the custom ends
	r.Captives = append(r.Captives, &ArenaCaptivity{Kingdom: k.Name, Where: c.Name, Who: "prisoners", Start: 4000})
	k.Arena = ArenaKnightly
	w.arenaCaptives(5001, rng)
	if r.Captives[len(r.Captives)-1].State != 1 {
		t.Fatal("the captives weren't freed when the custom ended")
	}
	// the realm map says what each place has
	if l := arenaLine(c, k); l == "" {
		t.Fatal("no arena line for the map")
	}
	news := 0
	for _, n := range r.News {
		if strings.Contains(n.Text, "colosseum") {
			news++
		}
	}
	if news == 0 {
		t.Fatal("no news of the colosseum")
	}
}

// SIN can inspect the arenas and set up a controlled competition and a
// controlled captivity, both marked as tests.
func TestArenaSIN(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	out, err := g.SinExec("tourney create bouts 1")
	if err != nil {
		t.Fatal(err)
	}
	tt := w.tourneyFor("bouts", w.dayIndex()+1)
	if tt == nil || !tt.Admin {
		t.Fatalf("not created or not marked: %s", out)
	}
	if _, err := g.SinExec("tourney enter Wen Lo"); err != nil && !strings.Contains(err.Error(), "already") && !strings.Contains(err.Error(), "can't enter") {
		t.Fatal(err)
	}
	w.Player.Coins = 30
	if _, err := g.SinExec("tourney fund 10"); err != nil || w.Player.Coins != 20 {
		t.Fatal("funding didn't come from your coins")
	}
	out, _ = g.SinExec("arena inspect")
	for _, k := range []string{"Warden's Bouts", "organiser", "Entrants", "SIN"} {
		if !strings.Contains(out, k) {
			t.Fatalf("inspection doesn't show %q: %s", k, out)
		}
	}
	if w.Realm != nil {
		out, err = g.SinExec("arena captives " + w.Realm.Kingdoms[0].Name)
		if err != nil {
			t.Fatal(err)
		}
		cp := w.Realm.Captives[len(w.Realm.Captives)-1]
		if !cp.Admin || cp.State != 0 {
			t.Fatal("controlled captivity not marked, or not held")
		}
		// it ends through the realm's own workings
		rng := w.realmRand(9)
		for d := 0; d < 400 && cp.State == 0; d++ {
			w.arenaCaptives(w.Day()+d+10, rng)
		}
		if cp.State != 1 || cp.How == "" {
			t.Fatal("the captives were never freed")
		}
		if out, _ := g.SinExec("arena realm"); !strings.Contains(out, "Captives") {
			t.Fatal("realm inspection doesn't show the captives")
		}
	}
}
