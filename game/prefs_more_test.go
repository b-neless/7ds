package game

import (
	"strings"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// Tell a friend the animal you love: they remember, ask you to come and
// see them where they really are, and may carve you one; you can look
// back at who made it, or give it to a child.
func TestFavouriteAnimalRemembered(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	a := villager(w)
	a.Sleeping = false
	n := a.NPC
	n.R(p.ID).Aff = 70
	if reply, _ := w.converseCore(a, "My favourite animal is the horse"); n.KnowsAnimal != "horses" {
		t.Fatalf("not remembered: %q", reply)
	}
	if p.P.FavAnimal != "horses" {
		t.Fatal("your own favourite isn't kept")
	}
	// the invitation goes where horses really are
	iv := w.animalInvite(a)
	if iv == nil || !strings.Contains(iv.What, "horses") {
		t.Fatal("no invitation to see the horses")
	}
	m, x, y, ok := iv.Spot(w, a)
	if !ok || m != w.Over {
		t.Fatal("the invitation has nowhere to be")
	}
	near := false
	for _, h := range w.Actors {
		near = near || h.Kind == KHorse && !h.Removed && dist(h.X, h.Y, x, y) < 3*TS
	}
	gx, gy := tileCenter(40, 62)
	if !near && dist(x, y, gx, gy) > TS {
		t.Fatal("invited to see horses where there are none")
	}
	asked := false
	for d := 0; d < 30 && !asked; d++ {
		w.Clock += 1440
		asked = w.inviteFor(a) != nil && strings.Contains(w.inviteFor(a).What, "horses")
	}
	if !asked {
		t.Fatal("never once asked to see the horses in a month")
	}
	// a carving, some day, and who made it
	got := false
	for d := 0; d < 40 && !got; d++ {
		w.Clock += 1440
		got = w.carvingGift(a)
	}
	if !got || p.Inv.Count(ICarving) == 0 {
		t.Fatal("never carved you one")
	}
	if s := w.LookAtKeepsakes(p); !strings.Contains(s, "horse") || !strings.Contains(s, a.Name) {
		t.Fatalf("the keepsake doesn't remember who made it: %q", s)
	}
	// a fox lover's invitation is to where a fox is, or none at all
	n.KnowsAnimal = "foxes"
	if iv := w.animalInvite(a); iv != nil {
		m, x, y, _ := iv.Spot(w, a)
		fox := false
		for _, f := range w.Actors {
			fox = fox || f.Pet != nil && f.Pet.Kind == PetFox && f.Map == m && dist(f.X, f.Y, x, y) < 3*TS
		}
		if !fox {
			t.Fatal("invited to see a fox where there isn't one")
		}
	}
}

// How you like to sleep is remembered; a good friend puts you up as you
// like it, and the night is better for it; told while you're there, they
// move your bed; the pallet goes away in the morning; and it survives a
// save.
func TestStayingTheNight(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	var host *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !isChild(a) && a.NPC.Home != nil && !a.NPC.Dead {
			if w.objIn(a.NPC.Home, OHearth) != nil {
				host = a
				break
			}
		}
	}
	if host == nil {
		t.Fatal("nobody with a hearth")
	}
	host.Sleeping = false
	n := host.NPC
	// not someone you hardly know, and not at midday
	w.Clock = float64(w.dayIndex())*1440 + 12*60
	n.R(p.ID).Aff = 10
	if s := w.StayTheNight(host); p.P.Guest != nil || !strings.Contains(s, "know you well enough") {
		t.Fatalf("put up by a near stranger: %s", s)
	}
	n.R(p.ID).Aff = 60
	if s := w.StayTheNight(host); p.P.Guest != nil || !strings.Contains(s, "evening") {
		t.Fatalf("put up at midday: %s", s)
	}
	// they don't know yet: a pallet somewhere, and they ask
	w.Clock = float64(w.dayIndex())*1440 + 20*60
	s := w.StayTheNight(host)
	g1 := p.P.Guest
	if g1 == nil || w.guestBed() == nil || !strings.Contains(s, "say so") {
		t.Fatalf("not put up: %s", s)
	}
	bed := w.guestBed()
	hearth := w.objIn(n.Home, OHearth)
	before := dist(bed.X, bed.Y, hearth.X, hearth.Y)
	// say how you like it while you're there: they move it
	if reply, _ := w.converseCore(host, "I sleep cold, I like to be by the fire, with an extra blanket"); !n.KnowsSleep["warm"] || !n.KnowsSleep["blanket"] {
		t.Fatalf("how you sleep wasn't remembered: %q", reply)
	}
	bed = w.guestBed()
	if bed == nil || dist(bed.X, bed.Y, hearth.X, hearth.Y) > before || !p.P.Guest.Warm || !p.P.Guest.Blanket {
		t.Fatal("they didn't move your bed by the fire")
	}
	if bed.Map != n.Home.Map || w.BuildingAt(bed.Map, bed.X, bed.Y-8) != n.Home && n.Home.Map == w.Over {
		t.Fatal("the pallet isn't in their house")
	}
	// it survives a save
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	if err := g.loadSave(sd); err != nil {
		t.Fatal(err)
	}
	w = g.W
	p = w.Player
	host = w.actorByID(host.ID)
	if p.P.Guest == nil || w.guestBed() == nil || !host.NPC.KnowsSleep["warm"] {
		t.Fatal("the stay was lost in the save")
	}
	// a night as you like it
	if w.objectAction(p, w.guestBed()) != "Your bed for the night" {
		t.Fatalf("the pallet is called %q", w.objectAction(p, w.guestBed()))
	}
	fam := host.NPC.R(p.ID).Fam
	p.P.Needs.Energy = 100 // as a night's sleep leaves you, before how it went
	note := w.wakeAsGuest(p, w.guestBed())
	if !strings.Contains(note, "like a log") || p.P.Needs.Energy < 99 {
		t.Fatalf("a night by the fire as you like it: %q (energy %.0f)", note, p.P.Needs.Energy)
	}
	if p.P.Guest != nil || w.guestBed() != nil || host.NPC.R(p.ID).Fam <= fam {
		t.Fatal("the stay didn't end in the morning")
	}
	// through the sleep menu itself: woken at first light, as they know
	// you like it, and the stay ends
	host.NPC.KnowsSleep["early"] = true
	w.Clock = float64(w.dayIndex())*1440 + 21*60
	w.StayTheNight(host)
	sm := &SleepMenu{Bed: w.guestBed()}
	g.UI.open(sm)
	g.In = &e.Input{}
	g.In.SetAction(e.AConfirm, true)
	if !sm.Update(g) || g.skipTo == 0 {
		t.Fatal("couldn't go to sleep on the pallet")
	}
	if h := int(g.skipTo) % 1440; h != 330 {
		t.Fatalf("woken at %d minutes past midnight, not first light", h)
	}
	w.Clock = g.skipTo
	g.skipDone()
	if p.P.Guest != nil || w.guestBed() != nil {
		t.Fatal("the stay didn't end on waking")
	}
	// a cool sleeper put by the fire sleeps worse
	p.P.SleepWay = map[string]bool{"cool": true}
	p.P.Needs.Energy = 100
	w.Clock = float64(w.dayIndex())*1440 + 21*60
	if s := w.StayTheNight(host); p.P.Guest == nil {
		t.Fatalf("not put up a second time: %s", s)
	}
	p.P.Guest.Warm, p.P.Guest.Cool = true, false
	if note := w.wakeAsGuest(p, w.guestBed()); p.P.Needs.Energy > 80 || !strings.Contains(note, "hot") {
		t.Fatalf("a hot sleeper by the fire slept well: %q", note)
	}
}
