package game

import (
	"strings"
	"testing"
)

func TestTavernBrawls(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	tav := w.BuildingByKind(BTavern)
	cx, cy := tav.Center()
	w.Clock = 21 * 60
	gil, dorrin := w.ByName["Gil Barrow"], w.ByName["Dorrin Ashby"]
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleWarden {
			w.Teleport(a, w.Over, 10*TS, 10*TS) // no Warden in the room
		}
	}
	for i, a := range []*Actor{gil, dorrin} {
		a.Sleeping, a.KO, a.Seat = false, false, nil
		w.Teleport(a, tav.Map, cx+float64(i)*24, cy)
		a.NPC.Tipsy = 4
	}
	gil.NPC.R(dorrin.ID).Aff = -10
	for i := 0; i < 200 && w.Brawl == nil; i++ {
		w.brawlCheck()
	}
	if w.Brawl == nil || !w.Brawl.in(gil.ID) {
		t.Fatal("two drunks who don't get on never came to blows")
	}
	if gil.NPC.Act == nil || gil.NPC.Act.Kind != ActBrawl {
		t.Fatal("Gil isn't brawling")
	}
	// the player steps in
	w.Teleport(p, tav.Map, cx-20, cy)
	gil.Sleeping = false
	opt := false
	for _, o := range g.talkOptions(gil) {
		opt = opt || o.label == "Break it up!"
	}
	if !opt {
		t.Fatal("no way to break it up")
	}
	resp := gil.NPC.R(p.ID).Respect
	if msg := w.BreakUpBrawl(gil); msg == "" || w.Brawl != nil {
		t.Fatal("breaking it up didn't stop it")
	}
	if gil.NPC.R(p.ID).Respect <= resp {
		t.Fatal("no respect for keeping the peace")
	}
	if gil.NPC.RecallAbout(dorrin.ID, MemAssault) == nil {
		t.Fatal("Gil has already forgotten the fight")
	}
	if !strings.Contains(w.Notices[len(w.Notices)-1], "scuffle") {
		t.Fatal("the notice board didn't hear of it")
	}
	// one a night at most
	for i := 0; i < 200; i++ {
		w.brawlCheck()
	}
	if w.Brawl != nil {
		t.Fatal("a second brawl the same night")
	}
	// left alone, a brawl blows itself out
	w.Clock += 1440
	w.startBrawl(gil, dorrin, tav)
	w.Clock += 9
	w.brawlTick()
	if w.Brawl != nil {
		t.Fatal("the brawl never ended")
	}
}
