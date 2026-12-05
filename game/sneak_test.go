package game

import (
	"strings"
	"testing"
)

func TestSneakAndPickpocket(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	oswin := w.ByName["Oswin Pell"]
	// put Oswin out in the open facing left, the player behind him
	x, y := tileCenter(70, 50)
	w.Teleport(oswin, w.Over, x, y)
	oswin.NPC.Act, oswin.Sleeping, oswin.Dir = nil, false, DirLeft
	w.Teleport(p, w.Over, x+20, y)
	p.Dir = DirLeft
	st := &Stimulus{Kind: StCrime, Map: w.Over, X: p.X + 200, Y: p.Y, Radius: 9 * TS, NeedLOS: true, Actor: p, Severity: 1}
	if !w.perceives(oswin, st) {
		t.Fatal("unhidden, a crime 200 units away should be noticed")
	}
	w.ToggleSneak(p)
	if !p.P.Sneaking || w.perceives(oswin, st) {
		t.Fatal("sneaking behind him, the same crime should go unnoticed")
	}
	// the pickpocket prompt
	it := w.FindInteract(p)
	if it == nil || it.Act != oswin || !strings.HasPrefix(it.Label, "Pickpocket") {
		t.Fatalf("behind him and sneaking: %+v", it)
	}
	// success and failure, made certain
	oswin.Coins = 50
	oswin.NPC.Emo.Suspicion = 0
	p.P.Guild = &Membership{Kind: "thieves"}
	oswin.Sleeping = true
	before := p.Coins
	ok := false
	for i := 0; i < 20 && !ok; i++ {
		oswin.NPC.PickedDay = 0
		oswin.Sleeping = true
		p.P.Sneaking = true
		msg := w.Pickpocket(p, oswin)
		ok = strings.Contains(msg, "Nobody notices")
	}
	if !ok || p.Coins <= before {
		t.Fatal("a sleeping mark should be robbed at least once in twenty tries")
	}
	// once a day per person
	if msg := w.Pickpocket(p, oswin); !strings.Contains(msg, "empty") {
		t.Fatalf("second try the same day: %q", msg)
	}
	// get caught: it's theft
	caught := false
	for i := 0; i < 40 && !caught; i++ {
		oswin.NPC.PickedDay = 0
		oswin.Sleeping = false
		oswin.NPC.Emo.Suspicion = 1
		p.P.Guild = nil
		p.P.Sneaking = true
		off := w.Crime.Offences
		msg := w.Pickpocket(p, oswin)
		caught = strings.Contains(msg, "catches")
		if caught && w.Crime.Offences <= off {
			t.Fatal("getting caught should be a crime")
		}
	}
	if !caught {
		t.Fatal("a suspicious mark should catch you sometimes")
	}
	if p.P.Sneaking {
		t.Fatal("caught: no longer sneaking")
	}
}
