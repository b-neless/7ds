package game

import (
	"strings"
	"testing"
)

// A champion is asked to fight elsewhere: a letter from a town with a
// ground of its own (never a cruel pit), a day and a purse; in that town on
// the day the bouts are fought out round by round; a win pays the purse,
// adds the title, tells the realm, and the town knows your face after.
func TestInvitedToFightAbroad(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	if len(w.inviteHosts()) == 0 {
		t.Skip("no town with a friendly ground within reach")
	}
	// no letters for someone who's won nothing
	for d := 0; d < 60; d++ {
		w.Clock += 1440
		w.abroadInvitesDay()
	}
	if len(p.P.Invites) != 0 {
		t.Fatal("asked abroad without ever winning anything")
	}
	p.P.Honours = append(p.P.Honours, "Champion of the Warden's Bouts, 1")
	iv := w.inviteAbroad()
	if iv == nil {
		t.Fatal("no invitation for a champion")
	}
	letter := false
	for _, m := range p.P.Post {
		letter = letter || strings.Contains(m.Subject, iv.Town) && strings.Contains(m.Body, "purse")
	}
	if !letter {
		t.Fatal("no letter")
	}
	k := w.Realm.K(w.Realm.S(iv.Town).Kingdom)
	if k.Arena != ArenaFriendly && k.Arena != ArenaKnightly {
		t.Fatalf("invited to a %s ground", k.Arena)
	}
	if iv.Day <= w.dayIndex()+7 {
		t.Fatal("not enough time to get there")
	}
	// not there, or not the day: nothing to fight
	if s := w.FightAbroad(iv); iv.Done || !strings.Contains(s, iv.Town) {
		t.Fatalf("fought without being there: %s", s)
	}
	// there on the day, offered in the town
	p.P.Away = iv.Town
	w.Clock = float64(iv.Day-w.DayOffset)*1440 + 10*60
	var fight func(*Game) bool
	w.townOptions(g, func(s string, f func(*Game) bool) {
		if strings.HasPrefix(s, "Fight in the") {
			fight = f
		}
	}, &JourneyMenu{})
	if fight == nil {
		t.Fatal("the town doesn't offer the fight on the day")
	}
	// strong and well armed, to see the whole of it through
	p.Valor = 2000
	p.HP = p.MaxHP
	coins := p.Coins
	m := &JourneyMenu{}
	msg := w.FightAbroad(iv)
	_ = m
	if !iv.Done || iv.Result == "" {
		t.Fatalf("the tourney wasn't decided: %s", msg)
	}
	if again := w.FightAbroad(iv); !strings.Contains(again, "had your day") {
		t.Fatal("fought the same tourney twice")
	}
	// keep at it (more letters come to a champion) until you win one
	for tries := 0; tries < 15 && iv.Result != "champion"; tries++ {
		if iv.Result != "champion" && !strings.Contains(msg, "lose") {
			t.Fatalf("lost but not told: %s", msg)
		}
		w.Clock += 1440
		iv = w.inviteAbroad()
		if iv == nil {
			t.Fatal("no further invitation")
		}
		p.P.Away = iv.Town
		w.Clock = float64(iv.Day-w.DayOffset)*1440 + 10*60
		p.HP = p.MaxHP
		coins = p.Coins
		msg = w.FightAbroad(iv)
	}
	if iv.Result == "champion" {
		if p.Coins != coins+iv.Purse || !strings.Contains(strings.Join(p.P.Honours, "|"), iv.Town) || !p.P.KnownIn[iv.Town] {
			t.Fatal("won abroad but not paid, titled or known")
		}
		if s := w.recognised(iv.Town); !strings.Contains(s, "won here") {
			t.Fatal("the town doesn't know you after")
		}
		heard := false
		for _, nw := range w.Realm.News {
			heard = heard || strings.Contains(nw.Text, p.Name) && strings.Contains(nw.Text, iv.Town)
		}
		if !heard {
			t.Fatal("the realm never heard")
		}
	} else {
		t.Fatal("fifteen tourneys abroad and never once a champion, at full strength")
	}
}
