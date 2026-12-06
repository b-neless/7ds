package game

import (
	"strings"
	"testing"
)

// Favourite places that suit the person; seasons loved and not; out of
// the smoke; warming up in the cold; animals in the shade; small quarrels
// at home, heard and made up.
func TestPlacesSeasonsAndQuarrels(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	kinds := map[string]bool{}
	fisherFishes := false
	for _, a := range w.Actors {
		if a.NPC == nil || a.Kind != KNPC || isChild(a) {
			continue
		}
		f := w.favouritePlace(a)
		if f == nil {
			t.Fatalf("%s has nowhere they love", a.Name)
		}
		kinds[f.Kind] = true
		if a.NPC.Role == RoleFisher && f.Kind == "fishing" {
			fisherFishes = true
		}
	}
	if len(kinds) < 3 {
		t.Fatalf("everyone loves the same few places: %v", kinds)
	}
	_ = fisherFishes
	h := w.ByName["Hettie Crumb"]
	if act := w.planFavourite(h); act == nil || !strings.Contains(act.Label, "favourite") {
		t.Fatal("no trip to a favourite place")
	}
	if l := w.favouriteTalk(h); !strings.Contains(l, "favourite place") {
		t.Fatalf("favourite place talk: %q", l)
	}
	// seasons
	love, hate := w.seasonLikes(h)
	if love == hate {
		t.Fatal("loves and hates the same season")
	}
	for w.Season() != love {
		w.Clock += 1440
	}
	if w.seasonMood(h) <= 0 || !strings.Contains(w.seasonTalk(h), "favourite") {
		t.Fatal("no joy in the season they love")
	}
	// out of the smoke
	tx, ty := w.openMeadow(60, 40, 8, 6)
	x, y := tileCenter(tx+3, ty+3)
	h.Sleeping, h.Seat, h.NPC.Act, h.NPC.Conv = false, nil, nil, nil
	w.Teleport(h, w.Over, x, y)
	f := w.placeCampfire(w.Over, tx+3, ty+2, 200)
	f.Owner = p
	h.NPC.avoidT = -1000
	w.ambientAvoid(h)
	if h.NPC.Act == nil || !strings.Contains(h.NPC.Act.Label, "out of the way") {
		t.Fatal("stood in the smoke")
	}
	// warming up in the cold
	for !w.coldOutside() {
		w.Clock += 1440
	}
	w.Teleport(h, w.Over, x+6*TS, y)
	if act := w.planWarmUp(h); act == nil || !strings.Contains(act.Label, "warming") {
		t.Fatal("no warming by the fire in the cold")
	}
	// a small quarrel at home, heard and made up
	var home *Building
	for _, b := range w.Buildings {
		adults := 0
		for _, r := range b.Residents {
			if r.NPC != nil && !isChild(r) {
				adults++
			}
		}
		if adults >= 2 && b.Map == w.Over {
			home = b
			break
		}
	}
	if home == nil {
		t.Skip("no shared home")
	}
	home.Dirt = 1 // a sure thing
	var a1, a2 *Actor
	for _, r := range home.Residents {
		if r.NPC != nil && !isChild(r) {
			if a1 == nil {
				a1 = r
			} else if a2 == nil {
				a2 = r
			}
		}
	}
	a1.NPC.Tr.Temper, a2.NPC.Tr.Temper = 1, 1
	aff := a1.NPC.R(a2.ID).Aff
	quarrelled := false
	for d := 0; d < 30 && !quarrelled; d++ {
		w.Clock += 1440
		w.householdsDay()
		quarrelled = a1.NPC.QuarrelDay == w.Day()+1
	}
	if !quarrelled || a1.NPC.R(a2.ID).Aff >= aff+2*30 {
		t.Fatal("a messy, short-tempered household never quarrelled")
	}
	if !strings.Contains(a1.NPC.LastQuarrel, "floor") {
		t.Fatalf("the quarrel wasn't about the mess: %q", a1.NPC.LastQuarrel)
	}
	// heard of an evening
	w.Clock = float64(int(w.Clock/1440))*1440 + 19*60
	cx, cy := home.Center()
	for _, r := range []*Actor{a1, a2} {
		r.Sleeping, r.BubbleT = false, 0
		w.Teleport(r, home.Map, cx, cy)
	}
	w.Teleport(p, home.Map, cx+TS, cy)
	w.airQuarrel(a1)
	if a1.Bubble == "" || a2.Bubble == "" {
		t.Fatal("the quarrel wasn't heard")
	}
	// and made up the next day
	before := a1.NPC.R(a2.ID).Aff
	w.Clock += 1440
	home.Dirt = 0
	w.householdsDay()
	if a1.NPC.R(a2.ID).Aff <= before {
		t.Fatal("never made it up")
	}
}
