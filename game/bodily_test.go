package game

import (
	"strings"
	"testing"
)

// Two needs; the right places are quiet and the wrong ones aren't;
// holding on too long ends in an accident that has to be washed out;
// villagers go to their privies; and the pace can be set or turned off.
func TestBodilyNeeds(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	w.Survival = 1
	// a meal fills the other need
	before := p.P.Bowel
	w.ateFor(p.P, Items[IStew])
	if p.P.Bowel <= before {
		t.Fatal("a meal made no difference")
	}
	// in your own room: the chamber pot
	p.P.Relief, p.P.Bowel = 70, 70
	w.Teleport(p, w.Maps["kettle_up"], p.X, p.Y)
	p.P.RentDays = 2
	if msg := w.RelieveHere(p); !strings.Contains(msg, "chamber pot") || p.P.Relief != 0 || p.P.Bowel != 0 {
		t.Fatalf("no chamber pot in your own room: %q", msg)
	}
	// in the street, seen
	sq := w.buildingNamed("Gilded Kettle")
	if sq == nil {
		sq = w.BuildingByKind(BTavern)
	}
	var house *Building
	for _, b := range w.Buildings {
		if b.Kind == BHouse && len(b.Residents) > 0 && b.Map == w.Over && b.Owner != p {
			house = b
			break
		}
	}
	host := house.Residents[0]
	host.Sleeping, host.Seat, host.NPC.Act = false, nil, nil
	cx, cy := house.Center()
	w.Teleport(host, w.Over, cx+TS, cy)
	w.Teleport(p, w.Over, cx, cy)
	r := host.NPC.R(p.ID)
	r.Aff = 30
	p.P.Relief = 80
	dirt := house.Dirt
	offences := w.Crime.Offences
	msg := w.RelieveHere(p)
	if !strings.Contains(msg, "seen") || r.Aff >= 30 || house.Dirt <= dirt {
		t.Fatalf("relieving yourself in someone's home went unremarked: %q (aff %.0f, dirt %.2f)", msg, r.Aff, house.Dirt)
	}
	if host.NPC.RecallAbout(p.ID, MemInsult) == nil || !strings.Contains(host.Bubble, "apologise") && !strings.Contains(host.Bubble, "answer") {
		t.Fatalf("the householder didn't demand an apology: %q", host.Bubble)
	}
	if w.Crime.Offences <= offences {
		t.Fatal("no nuisance charge for fouling someone's home")
	}
	// by the water, it fouls the water downstream
	x, y, _, ok := shoreSpot(w.Over, false)
	if ok {
		w.Teleport(p, w.Over, x, y)
		tx, ty := p.TileXY()
		base := w.waterRisk(w.Over, tx, ty)
		for _, a := range w.Actors {
			if a.NPC != nil && a.Map == w.Over && dist(a.X, a.Y, x, y) < 14*TS {
				w.Teleport(a, w.Over, x+40*TS, y+40*TS)
			}
		}
		p.P.Relief = 80
		w.RelieveHere(p)
		if w.waterRisk(w.Over, tx, ty) <= base {
			t.Fatal("fouling the river made the water no worse")
		}
	}
	// holding on at bursting point ends in an accident
	p.P.Relief, p.P.Bowel, p.P.Soiled = 100, 0, false
	for i := 0; i < 120 && !p.P.Soiled; i++ {
		w.bowelTick(p, 1.0/60)
	}
	if !p.P.Soiled || p.P.Relief != 0 {
		t.Fatal("held at bursting point for two hours with no accident")
	}
	// and the clothes must be washed
	for _, o := range w.Over.Objects {
		if o.Kind == OWell {
			w.Teleport(p, w.Over, o.X, o.Y+TS)
			w.UseObject(p, o)
			break
		}
	}
	if p.P.Soiled {
		t.Fatal("a wash at the well didn't clean your clothes")
	}
	// fouled bedding wants changing
	bed := &Object{Kind: OBed, Foul: true, Owner: p}
	if msg := w.ChangeBedding(p, bed); !bed.Foul || !strings.Contains(msg, "fresh cloth") {
		t.Fatalf("changed the bedding with nothing: %q", msg)
	}
	p.Inv.Add(ICloth, 1)
	w.ChangeBedding(p, bed)
	if bed.Foul {
		t.Fatal("fresh cloth didn't change the bedding")
	}
	// villagers go to the privy
	vill := w.ByName["Hettie Crumb"]
	vill.Sleeping, vill.NPC.Act, vill.NPC.Conv = false, nil, nil
	vill.NPC.Relief = 85
	if !w.wantsPrivy(vill) {
		t.Fatal("a villager in need doesn't want the privy")
	}
	if act := w.planPrivy(vill); act == nil || !strings.Contains(act.Label, "privy") && !strings.Contains(act.Label, "aside") {
		t.Fatal("no privy trip planned")
	}
	// turned off, it never comes up
	w.BodyPace = 0
	p.P.Relief, p.P.Bowel = 50, 50
	w.bowelTick(p, 1)
	w.reliefTick(p, 1)
	if p.P.Relief != 0 || p.P.Bowel != 0 {
		t.Fatal("bodily needs still came up with them turned off")
	}
}
