package game

import (
	"fmt"
	"strings"
	"testing"
)

// Lies come only with a motive (a thief about the theft and about last
// night; dislike hidden by fear or politeness); an out-of-sight guess
// about where someone is can be wrong without being a lie; Truthsense
// tells a lie from a sincere mistake, uncertainty and a misunderstanding,
// never the truth itself, costs mana, and grows with use; a valley's
// hidden practitioner owns to it only to a close friend and can teach it
// over three days; few valleys have one and few are born with it.
func TestTruthAndTruthsense(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	w.Clock = float64(int(w.Clock/1440))*1440 + 14*60
	var adults []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && a.NPC.Role != RoleChild && a.NPC.Home != nil && !a.NPC.Dead {
			a.Sleeping = false
			adults = append(adults, a)
		}
	}
	thief, witness := adults[0], adults[1]
	store := w.BuildingByKind(BStore)
	cs := w.PettyTheft(thief, store)
	if cs == nil {
		t.Fatal("no case")
	}
	w.AskAboutCase(cs, thief)
	if w.lastClaim(thief) != VLie {
		t.Fatal("the thief's denial isn't a lie")
	}
	w.claim(witness, VHonest)
	w.AskAboutCase(cs, witness)
	if v := w.lastClaim(witness); v == VLie {
		t.Fatal("an honest witness lied")
	}
	w.Converse(thief, "What were you doing last night?")
	if w.lastClaim(thief) != VLie {
		t.Fatal("the thief told the truth about last night")
	}
	w.Converse(witness, "What were you doing last night?")
	if w.lastClaim(witness) != VHonest {
		t.Fatal("an honest account of last night counted as a lie")
	}
	// hidden dislike
	r := witness.NPC.R(p.ID)
	r.Aff, r.Fam, r.Fear = -20, 20, 40
	if reply, _ := w.Converse(witness, "What do you think of me?"); w.lastClaim(witness) != VLie || !strings.Contains(strings.ToLower(reply), "like") && !strings.Contains(reply, "nothing against") {
		t.Fatalf("a frightened dislike spoken plainly: %q", reply)
	}
	r.Fear = 0
	witness.NPC.Tr.Social, witness.NPC.Tr.Temper = 0.2, 0.8
	w.Converse(witness, "What do you think of me?")
	if w.lastClaim(witness) == VLie {
		t.Fatal("a blunt one lied without cause")
	}
	// a sincere mistake
	var asker, away *Actor
	for _, a := range adults {
		for _, b := range adults {
			if a == b || a.NPC.Home == b.NPC.Home || a.NPC.Work != nil && a.NPC.Work == b.NPC.Work || a.NPC.R(b.ID).Fam > 60 || a.NPC.Spouse == b.ID {
				continue
			}
			if b.NPC.BlockAt(w.Hour()) == ActWork && b.NPC.Work != nil {
				asker, away = a, b
			}
		}
	}
	if away != nil {
		x, y := tileCenter(20, 70)
		w.Teleport(away, w.Over, x, y)
		w.Teleport(asker, w.Over, x+40*TS, y)
		reply := w.whereIs(asker, away)
		if w.lastClaim(asker) != VMistaken || !strings.Contains(reply, away.NPC.Work.Name) {
			t.Fatalf("an out-of-sight guess: %q (%d)", reply, w.lastClaim(asker))
		}
	}
	// Truthsense: none, then mastered
	p.P.Truthsense = 0
	w.claim(thief, VLie)
	if w.senseClaim(thief) != "" {
		t.Fatal("felt a lie without the gift")
	}
	p.P.Truthsense, p.MP = 1, p.MaxMP
	for _, c := range []struct {
		v    Veracity
		want string
	}{{VLie, "false"}, {VMistaken, "believe"}, {VUnsure, "sure"}, {VMisheard, "follow"}, {VRefusal, "holding"}} {
		w.claim(thief, c.v)
		mp := p.MP
		note := w.senseClaim(thief)
		if !strings.Contains(note, c.want) || p.MP >= mp {
			t.Fatalf("Truthsense on %d: %q (mana %.0f→%.0f)", c.v, note, mp, p.MP)
		}
		if strings.Contains(note, store.Name) {
			t.Fatal("Truthsense told the truth itself")
		}
	}
	p.MP = 0
	w.claim(thief, VLie)
	if note := w.senseClaim(thief); !strings.Contains(note, "drained") {
		t.Fatalf("sensed with no mana: %q", note)
	}
	// practice
	p.P.Truthsense, p.MP = 0.3, p.MaxMP
	w.claim(thief, VMisheard)
	w.senseClaim(thief)
	if p.P.Truthsense <= 0.3 {
		t.Fatal("use didn't grow the gift")
	}
	// the hidden practitioner
	p.P.Truthsense = 0
	for s := uint64(0); s < 10; s++ {
		if s%5 < 2 {
			w.Seed = w.Seed - w.Seed%5 + s%5
			break
		}
	}
	ts := w.truthsenser()
	if ts == nil {
		t.Fatal("no practitioner in a valley that should have one")
	}
	ts.Sleeping = false
	tr := ts.NPC.R(p.ID)
	tr.Aff, tr.Fam = 20, 30
	w.Converse(ts, "Can you tell when people lie?")
	if w.lastClaim(ts) != VLie {
		t.Fatal("owned to the gift to an acquaintance")
	}
	tr.Aff = 65
	if reply, _ := w.Converse(ts, "Can you tell when people lie?"); !strings.Contains(reply, "guessed") || !p.P.TSKnown {
		t.Fatalf("a friend wasn't told: %q", reply)
	}
	tr.Aff = 80
	for d := 0; d < 3; d++ {
		w.Converse(ts, "Will you teach me truthsense?")
		if d < 2 && p.P.Truthsense > 0 {
			t.Fatal("learnt in fewer than three sittings")
		}
		w.Clock += 1440
	}
	if p.P.Truthsense <= 0 {
		t.Fatal("three sittings and no gift")
	}
	// rarity
	have := 0
	for i := 0; i < 2000; i++ {
		if truthsenseInnate(uint64(i), fmt.Sprint("Rowan", i)) {
			have++
		}
	}
	if have < 10 || have > 100 {
		t.Fatalf("%d in 2000 born with it", have)
	}
}
