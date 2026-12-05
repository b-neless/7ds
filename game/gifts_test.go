package game

import (
	"fmt"
	"strings"
	"testing"
)

// Rare gifts: about one in forty born with one; Beastspeech reads an
// animal's real state; Appraisal reads a thing's magic and nothing else;
// Earthsense finds sinking mud and digs near you; Presence costs mana
// while held; Night Sight lifts the dark; Second Breath heals wounds
// faster; a villager with a teachable gift hands it on over three days.
func TestRareGifts(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	born := 0
	for i := 0; i < 4000; i++ {
		if birthGift(uint64(i), fmt.Sprint("Wren", i)) != "" {
			born++
		}
	}
	if born < 40 || born > 200 {
		t.Fatalf("%d in 4000 born with a gift", born)
	}
	// Beastspeech
	h := &Actor{Horse: &Horse{FedDay: w.dayIndex() - 2}}
	if f := w.beastFeeling(h); f != "hungry" {
		t.Fatalf("an unfed horse feels %q", f)
	}
	h.Horse.FedDay, h.Horse.Bond = w.dayIndex(), 80
	if f := w.beastFeeling(h); f != "trusts you" {
		t.Fatalf("a well-kept horse feels %q", f)
	}
	deer := &Actor{Wild: &Wildlife{fleeT: 3}}
	if f := w.beastFeeling(deer); f != "frightened" {
		t.Fatalf("a fleeing deer feels %q", f)
	}
	if w.beastFeeling(&Actor{NPC: &NPC{}}) != "" {
		t.Fatal("Beastspeech read a person")
	}
	// Appraisal
	p.P.Gifts = nil
	if w.appraise(p.P, IRelicEmber) != "" {
		t.Fatal("appraised without the gift")
	}
	w.grantGift(p, "appraisal")
	if a := w.appraise(p.P, IRelicEmber); !strings.Contains(a, "Ember") {
		t.Fatalf("a relic appraised: %q", a)
	}
	if a := w.appraise(p.P, IBread); !strings.Contains(a, "no magic") {
		t.Fatalf("bread appraised: %q", a)
	}
	// Earthsense by the sinking mud
	if ms := w.Over.mireSpots(); len(ms) > 0 {
		w.grantGift(p, "earthsense")
		x, y := tileCenter(ms[0][0][0], ms[0][0][1]+2)
		w.Teleport(p, w.Over, x, y)
		p.P.Insight = true
		mud := false
		for _, mk := range w.earthsenseMarks(p) {
			if mk[2] == 1 {
				mud = true
			}
		}
		if !mud {
			t.Fatal("Earthsense didn't feel the sinking mud two steps off")
		}
		p.P.Insight = false
		if len(w.earthsenseMarks(p)) != 0 {
			t.Fatal("Earthsense without Insight")
		}
	}
	// Presence costs mana
	w.grantGift(p, "presence")
	p.P.Insight, p.MP = true, 20
	if !w.presenceDrain(p, 1) || p.MP >= 20 {
		t.Fatal("Presence took no mana")
	}
	p.MP = 0
	if w.presenceDrain(p, 1) {
		t.Fatal("Presence with no mana")
	}
	// Night Sight
	w.Clock = float64(int(w.Clock/1440))*1440 + 60
	r0, _, _ := g.ambient(w.Over)
	w.grantGift(p, "nightsight")
	r1, _, _ := g.ambient(w.Over)
	if r1 <= r0+0.1 {
		t.Fatalf("Night Sight lifted the dark from %.2f to %.2f", r0, r1)
	}
	// Second Breath
	p.P.Injury.Leg = 10
	w.updateInjuries(p, 0, 60)
	plain := 10 - p.P.Injury.Leg
	w.grantGift(p, "secondbreath")
	p.P.Injury.Leg = 10
	w.updateInjuries(p, 0, 60)
	if 10-p.P.Injury.Leg < plain*2.5 {
		t.Fatal("Second Breath healed no faster")
	}
	// taught by a villager who has it
	var teacher *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && a.NPC.Role != RoleChild {
			teacher = a
			break
		}
	}
	teacher.NPC.Magic.Rare = "Stonevoice: can ask rock which way it would break"
	teacher.Sleeping = false
	delete(p.P.Gifts, "earthsense")
	teacher.NPC.R(p.ID).Aff = 40
	if reply, _ := w.Converse(teacher, "Will you teach me your gift?"); !strings.Contains(reply, "better") {
		t.Fatalf("taught to an acquaintance: %q", reply)
	}
	teacher.NPC.R(p.ID).Aff = 80
	for d := 0; d < 3; d++ {
		w.Converse(teacher, "Will you teach me your gift?")
		if d < 2 && p.P.hasGift("earthsense") {
			t.Fatal("learnt in fewer than three sittings")
		}
		w.Clock += 1440
	}
	if !p.P.hasGift("earthsense") {
		t.Fatal("three sittings and no Earthsense")
	}
}
