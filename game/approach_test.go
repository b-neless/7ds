package game

import (
	"strings"
	"testing"
)

// A good friend walks over to say hello (once a day); someone with a
// favour to ask comes to ask; nobody comes while wolves are about.
func TestPeopleComeOver(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	for _, a := range w.Actors {
		if a.Mon != nil {
			a.Removed = true
		}
	}
	tx, ty := w.openMeadow(0, 0, 10, 6)
	if tx < 0 {
		t.Skip("no meadow")
	}
	x, y := tileCenter(tx+5, ty+3)
	w.Teleport(p, w.Over, x, y)
	w.Clock = float64(w.Day()-1)*1440 + 10*60
	var friend *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !isChild(a) && a.NPC.Role != RoleWarden {
			if b := a.NPC.BlockAt(w.Hour()); b != ActWork && b != ActSleep && b != ActMorning {
				friend = a
				break
			}
		}
	}
	if friend == nil {
		t.Skip("nobody at leisure at ten")
	}
	w.StandUp(friend)
	friend.Sleeping = false
	friend.NPC.Quest = nil
	w.SetActivity(friend, newAct(ActLeisure, "standing about", waitS(300)))
	r := friend.NPC.R(p.ID)
	r.Aff, r.Fam = 50, 40
	w.Teleport(friend, w.Over, x+6*TS, y)
	if w.approachReason(friend) != whyFriend {
		t.Fatalf("a friend with nothing to do has no reason to come over: %d", w.approachReason(friend))
	}
	came, said := false, false
	for i := 0; i < 20*60*60 && !said; i++ {
		w.Step(tick)
		if friend.NPC.Act != nil && friend.NPC.Act.Label == approachLabel {
			came = true
		}
		if came && friend.BubbleT > 0 && dist(friend.X, friend.Y, p.X, p.Y) < 40 {
			said = true
		}
		w.Teleport(p, w.Over, x, y) // you stand still
	}
	if !came || !said {
		t.Fatalf("the friend never came over (came %v, said %v)", came, said)
	}
	if w.approachReason(friend) != whyNone {
		t.Fatal("the same friend would come again today")
	}
	// wolves about: nobody comes
	w.SpawnWolf(w.Over, x+5*TS, y, false, false, false)
	if w.playerApproachable() {
		t.Fatal("people would stroll up with a wolf beside you")
	}
}

// A close friend now and then presses a gift on you, once a week.
func TestFriendsBringGifts(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	var friend *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !isChild(a) && len(a.NPC.Likes) > 0 {
			friend = a
			break
		}
	}
	friend.NPC.Act = nil
	friend.NPC.Quest = nil
	w.StandUp(friend)
	friend.Sleeping = false
	r := friend.NPC.R(p.ID)
	r.Aff, r.Fam = 80, 60
	if w.approachReason(friend) != whyGift {
		t.Fatal("a close friend has nothing for you")
	}
	n := 0
	for _, c := range p.Inv.Items {
		n += c
	}
	w.arriveWith(friend, whyGift)
	m := 0
	for _, c := range p.Inv.Items {
		m += c
	}
	if m != n+1 {
		t.Fatal("no gift")
	}
	friend.NPC.Approached = 0
	if w.approachReason(friend) == whyGift {
		t.Fatal("another gift the same week")
	}
}

// A friend's hello can carry the news, and never trips over the player
// not being a villager.
func TestFriendBringsNews(t *testing.T) {
	w := newTestWorld(t)
	marta := w.ByName["Marta Hollis"]
	oswin := w.ByName["Oswin Pell"]
	ev := w.NewEvent(EvTheft, oswin, marta, "square", 0.9, true)
	ev.Text = "Someone's been at Marta's till."
	marta.NPC.Knows[ev.ID] = true
	got := false
	for i := 0; i < 40; i++ {
		if s := w.friendGreeting(marta); strings.Contains(s, "till") {
			got = true
		}
	}
	if !got {
		t.Fatal("never mentioned the news")
	}
}
