package game

import (
	"strings"
	"testing"
)

// People know different dances; a villager starts one at the Kettle of an
// evening and others join and learn it; the player can dance, be watched,
// be taught, and dance with someone, who remembers it; a traveller's dance
// catches on; and what everyone knows keeps across a save.
func TestDancing(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	// different people, different dances
	kinds := map[string]bool{}
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !isChild(a) {
			for k, v := range w.dancesOf(a) {
				if v >= 0.25 {
					kinds[k] = true
				}
			}
		}
	}
	if len(kinds) < 3 {
		t.Fatalf("the village knows only %v", kinds)
	}
	// an evening at the Kettle
	w.Clock = float64(int(w.Clock/1440))*1440 + 20*60
	tav := w.BuildingByKind(BTavern)
	cx, cy := tav.Center()
	var crowd []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !isChild(a) && a.NPC.Role != RoleInnkeeper && len(crowd) < 6 {
			crowd = append(crowd, a)
		}
	}
	for i, a := range crowd {
		a.Sleeping, a.Seat, a.NPC.Act, a.Moving, a.AnimLock = false, nil, nil, false, 0
		w.Teleport(a, tav.Map, cx+float64(i%3)*TS-TS, cy+float64(i/3)*TS)
		a.NPC.Emo.Happy, a.NPC.Tipsy = 0.7, 0.3
	}
	lead := crowd[0]
	lead.NPC.Tr.Social, lead.NPC.Tr.Cheer = 1, 1
	lead.NPC.Dances = map[string]float64{"jig": 0.9}
	learner := crowd[1]
	learner.NPC.Dances = map[string]float64{}
	learner.NPC.Tr.Social = 0.2 // won't join, but watches
	w.Teleport(p, tav.Map, cx, cy+2*TS)
	p.P.Dances = map[string]float64{"reel": 0.2}
	started, joined := false, 0
	for try := 0; try < 6 && joined == 0; try++ {
		started = false
		for _, a := range crowd {
			a.AnimLock, a.Anim = 0, AnIdle
		}
		for i := 0; i < 400 && !started; i++ {
			w.lastDance = -1000
			lead.AnimLock = 0
			w.villagersDance(lead)
			started = lead.Anim == AnJig
		}
		if !started {
			t.Fatal("nobody ever started a dance at the Kettle")
		}
		for _, a := range crowd[2:] {
			if a.Anim == AnJig {
				joined++
			}
		}
	}
	if joined == 0 {
		t.Fatal("nobody joined the dance")
	}
	if learner.NPC.Dances["jig"] <= 0 || p.P.Dances["jig"] <= 0 {
		t.Fatal("watching taught nobody anything")
	}
	// the player dances: some join, some react, not all
	for _, a := range crowd {
		a.AnimLock, a.BubbleT = 0, 0
	}
	p.P.Dances["jig"] = 0.8
	if msg := w.Dance(p, "jig"); !strings.Contains(msg, "Hob jig") {
		t.Fatalf("couldn't dance: %q", msg)
	}
	if msg := w.Dance(p, "step"); !strings.Contains(msg, "don't know") {
		t.Fatalf("danced a step never learnt: %q", msg)
	}
	// asked to dance, someone who knows a dance you don't teaches it
	partner := crowd[3]
	partner.NPC.Act = nil
	partner.NPC.Dances = map[string]float64{"step": 0.9}
	partner.NPC.R(p.ID).Aff = 40
	p.P.Dances = map[string]float64{"reel": 0.3}
	msg := w.DanceWith(p, partner)
	if !strings.Contains(msg, "shows you") || p.P.Dances["step"] < 0.25 {
		t.Fatalf("no lesson in the step: %q", msg)
	}
	if partner.NPC.RecallAbout(p.ID, MemDanced) == nil {
		t.Fatal("they don't remember dancing with you")
	}
	// ask to be taught in words
	partner.NPC.Dances["lantern"] = 0.8
	reply, _ := w.Converse(partner, "Can you teach me the lantern round?")
	if p.P.Dances["lantern"] <= 0 {
		t.Fatalf("taught nothing: %q", reply)
	}
	// a traveller's dance catches on
	if w.Pilgrim == nil {
		w.Day()
	}
	trav := crowd[4]
	trav.NPC.Dances = map[string]float64{"stamp": 0.9}
	trav.NPC.Tr.Social, trav.NPC.Tr.Cheer = 1, 1
	before := 0
	for _, a := range w.Actors {
		if a.NPC != nil && knows(w.dancesOf(a), "stamp") {
			before++
		}
	}
	for night := 0; night < 30; night++ {
		for _, a := range crowd {
			a.AnimLock = 0
			a.Seat = nil
		}
		w.lastDance = -1000
		w.villagersDance(trav)
		for _, a := range crowd {
			if a != trav && a.Anim == AnStamp {
				// whoever dances it, leads it another night
				a.NPC.Tr.Social = 1
			}
		}
	}
	after := 0
	for _, a := range w.Actors {
		if a.NPC != nil && knows(w.dancesOf(a), "stamp") {
			after++
		}
	}
	if after <= before {
		t.Fatalf("the stamp never caught on (%d then %d)", before, after)
	}
	// what's known keeps across a save
	jig := learner.NPC.Dances["jig"]
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	if l := g.W.ByName[learner.Name]; l == nil || l.NPC.Dances["jig"] != jig || g.W.Player.P.Dances["step"] < 0.25 {
		t.Fatal("dances weren't saved")
	}
}
