package game

import (
	"strings"
	"testing"
)

// The same deeds sit differently with different people: the brave admire
// a fighter and the timid fear one; the devout warm to a churchgoer; a
// short-tempered, reserved soul tires of being talked at; and talking to
// someone doesn't by itself make them a friend.
func TestOpinionsDiffer(t *testing.T) {
	w := newTestWorld(t)
	var brave, timid *Actor
	for _, a := range w.Actors {
		if a.NPC == nil || a.Kind != KNPC || a.NPC.Role == RoleChild {
			continue
		}
		if brave == nil {
			brave = a
		} else if timid == nil {
			timid = a
			break
		}
	}
	brave.NPC.Tr = Traits{Brave: 0.95, Social: 0.6, Temper: 0.5, Pious: 0.4, Curious: 0.5, Cheer: 0.5}
	timid.NPC.Tr = Traits{Brave: 0.05, Social: 0.6, Temper: 0.3, Pious: 0.4, Curious: 0.5, Cheer: 0.5}
	w.Player.P.Kills = 40
	if w.chemistry(brave) <= w.chemistry(timid)+0.3 {
		t.Fatalf("a fighter sits the same with the brave (%.2f) and the timid (%.2f)", w.chemistry(brave), w.chemistry(timid))
	}
	if g1, g2 := w.warmth(brave, 10), w.warmth(timid, 10); g1 <= g2 {
		t.Fatalf("the same kindness lands the same: %.1f vs %.1f", g1, g2)
	}
	brave.NPC.Rel[w.Player.ID] = &Rel{Aff: 30, Fam: 40}
	timid.NPC.Rel[w.Player.ID] = &Rel{Aff: 30, Fam: 40}
	if !strings.Contains(w.aboutPlayer(brave), "admire") || !strings.Contains(w.aboutPlayer(timid), "frighten") {
		t.Fatalf("no opinion of the fighter: %q / %q", w.aboutPlayer(brave), w.aboutPlayer(timid))
	}
	// churchgoing
	w.Player.P.Kills = 0
	brave.NPC.Tr.Pious, timid.NPC.Tr.Pious = 0.9, 0.1
	w.Player.P.Donated = 200
	if w.chemistry(brave) <= w.chemistry(timid) {
		t.Fatal("the devout don't warm to a giver more than the unbelieving")
	}
	// talking someone's ear off
	short := timid
	short.NPC.Tr.Temper, short.NPC.Tr.Social = 0.8, 0.2
	r := short.NPC.R(w.Player.ID)
	r.Aff = 10
	remark := ""
	for i := 0; i < 30; i++ {
		if l := w.chatter(short); l != "" {
			remark = l
		}
	}
	if remark == "" || r.Aff >= 10 {
		t.Fatalf("thirty things said in a day and no complaint (aff %.1f)", r.Aff)
	}
	// a sociable sort doesn't mind
	brave.NPC.Tr.Temper, brave.NPC.Tr.Social = 0.2, 0.9
	ra := brave.NPC.R(w.Player.ID)
	a0 := ra.Aff
	for i := 0; i < 30; i++ {
		w.chatter(brave)
	}
	if ra.Aff != a0 {
		t.Fatal("a sociable soul tired of talk")
	}
	// talk alone builds familiarity, not affection
	var c *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && a != brave && a != short && a.NPC.Role != RoleChild {
			c = a
			break
		}
	}
	c.Sleeping = false
	rc := c.NPC.R(w.Player.ID)
	rc.Aff, rc.Fam = 0, 0
	for i := 0; i < 12; i++ {
		w.Clock += 20
		w.Converse(c, "what's the weather like")
	}
	if rc.Fam <= 0 || rc.Aff > 2 {
		t.Fatalf("talk alone made a friend: fam %.1f aff %.1f", rc.Fam, rc.Aff)
	}
}
