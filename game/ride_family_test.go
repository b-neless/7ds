package game

import (
	"testing"
)

// Up on the family's mount with a parent (BIRTH §153): a household with a
// riding horse of its own rides her on a day out a good way from home.
// You, a little one, are lifted up in front of your mother or father and
// held; older, you're given a hand up behind and hold on. You go where
// they ride; at the far end they get down, lift you down and tie her up,
// and ride you home the same way. Lame, she's not ridden; near, they walk.
var debugRide = false

func TestRidingOutWithAParent(t *testing.T) {
	g := bornGame(t, trySeed())
	w := g.W
	p := w.Player
	par := w.actorByID(p.P.Parents[0])
	if par == nil || par.NPC == nil {
		t.Skip("no parent")
	}
	if par.NPC.Home == nil || par.NPC.Home.Map != w.Over {
		// a family housed in the valley for the test (a world's history
		// may have them anywhere)
		for _, h := range w.Buildings {
			if isDwelling(h) && len(h.Doors) > 0 && h.Map == w.Over {
				for _, id := range p.P.Parents {
					if a := w.actorByID(id); a != nil && a.NPC != nil {
						w.MoveHouse(a, h)
					}
				}
				break
			}
		}
	}
	if par.NPC.Home == nil || par.NPC.Home.Map != w.Over {
		t.Skip("no home in the valley")
	}
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	hx, hy := par.NPC.Home.DoorTile(0)
	homeX, homeY := tileCenter(hx, hy+1)
	// somewhere a good way off they can get to
	var tx, ty float64
	probe := &Actor{Map: w.Over, X: homeX, Y: homeY, Speed: 50}
	for r := 30; r < 45 && tx == 0; r += 3 {
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
			x, y := hx+d[0]*r, hy+1+d[1]*r
			if w.Over.In(x, y) && w.Over.Walkable(x, y) && w.Over.BldAt(x, y) < 0 && !w.Over.At(x, y).IsWater() {
				cx, cy := tileCenter(x, y)
				if w.GoTo(probe, w.Over, cx, cy) && !probe.PathFail {
					tx, ty = cx, cy
					break
				}
			}
		}
	}
	if tx == 0 {
		t.Skip("nowhere far enough to ride to")
	}
	// a horse of their own, saddled, fed and watered, by the door
	h := w.SpawnHorse(w.Over, homeX+2*TS, homeY, 1, "Bramble", par.ID)
	hs := h.Horse
	hs.Saddle, hs.Bridle, hs.Trained, hs.Bond = true, true, 3, 50
	hs.FedDay, hs.WaterDay = w.today1(), w.today1()
	start := func() *Outing {
		w.Teleport(par, w.Over, homeX, homeY)
		w.Teleport(p, w.Over, homeX+TS, homeY)
		par.NPC.Act, par.Sleeping = nil, false
		hs.Tire, hs.Lame = 0, 0
		o := &Outing{Parent: par.ID, Child: p.ID, Kind: "meadow", Day: w.dayIndex(), Hour: w.Hour(), X: tx, Y: ty}
		w.Outing = o
		return o
	}
	keepClose := func() {
		if p.Behind == nil && p.CarriedBy == nil && par.Map == w.Over && dist(par.X, par.Y, p.X, p.Y) > 2*TS {
			w.Teleport(p, w.Over, par.X+TS, par.Y)
		}
	}
	// four: up in front, held
	p.P.BornAt -= 4 * DaysPerYear * 1440 * growScale(p)
	o := start()
	rodeHeld, rodeHome, tied := false, false, false
	for i := 0; i < 60*60*6 && w.Outing != nil; i++ {
		keepClose()
		w.Step(tick)
		if debugRide && i%600 == 0 {
			lbl, idx := "", -1
			if par.NPC.Act != nil {
				lbl, idx = par.NPC.Act.Label, par.NPC.Act.I
			}
			t.Logf("i %d stage %d act %q step %d par %.0f,%.0f horse %.0f,%.0f child %.0f,%.0f carried %v riding %v", i, o.Stage, lbl, idx, par.X/TS, par.Y/TS, h.X/TS, h.Y/TS, p.X/TS, p.Y/TS, p.CarriedBy == par, par.Riding == h)
		}
		if par.Riding == h {
			if o.Stage == 1 && p.CarriedBy == par && upWithSomeone(p) == par && mountUnder(par) == h {
				rodeHeld = true
			}
			if o.Stage == 3 {
				rodeHome = true
			}
			if p.Behind != nil {
				t.Fatal("a four-year-old put up behind, not held in front")
			}
		}
		if o.Stage == 2 && !tied {
			tied = par.Riding == nil && dist(h.X, h.Y, tx, ty) < 4*TS && upWithSomeone(p) == nil
		}
	}
	if !rodeHeld || !tied || !rodeHome {
		t.Fatalf("four: rode there held %v, got down and tied her %v, rode home %v (outing %v stage %d)", rodeHeld, tied, rodeHome, w.Outing != nil, o.Stage)
	}
	if par.Riding != nil || upWithSomeone(p) != nil || dist(h.X, h.Y, homeX, homeY) > 6*TS {
		t.Fatalf("home: still riding %v, child up %v, horse %.0f tiles from the door", par.Riding != nil, upWithSomeone(p) != nil, dist(h.X, h.Y, homeX, homeY)/TS)
	}
	// eight: up behind, holding on, and she tires the sooner for it
	p.P.BornAt -= 4 * DaysPerYear * 1440 * growScale(p)
	if p.CarriedBy != nil {
		w.SetDownLittle(p.CarriedBy)
	}
	o = start()
	rodeBehind := false
	for i := 0; i < 60*60*3 && w.Outing != nil && o.Stage < 2; i++ {
		keepClose()
		w.Step(tick)
		if par.Riding == h && par.Pillion == p && p.Behind == par && mountUnder(p) == h && upWithSomeone(p) == par {
			rodeBehind = true
			if passengerPace(par) >= 1 || passengerTire(par) <= 1 {
				t.Fatal("a child up behind and she's no slower and tires no sooner")
			}
		}
	}
	if !rodeBehind || o.Stage < 2 || p.Behind != nil {
		t.Fatalf("eight: rode behind %v, stage %d, still behind %v", rodeBehind, o.Stage, p.Behind != nil)
	}
	if hs.Tire <= 0 {
		t.Fatal("she carried two all that way and isn't tired at all")
	}
	w.endOuting(par, false)
	// lame: they walk
	w.Teleport(h, w.Over, homeX+2*TS, homeY)
	hs.HomeX, hs.HomeY = h.X, h.Y
	o = start()
	hs.Lame = 3
	for i := 0; i < 60*60 && w.Outing != nil && o.Stage < 2; i++ {
		keepClose()
		w.Step(tick)
		if par.Riding != nil {
			t.Fatal("rode a lame horse with a child")
		}
	}
	w.endOuting(par, false)
	// near: they walk
	hs.Lame = 0
	o = start()
	o.X, o.Y = homeX+5*TS, homeY
	if w.outingMount(par, p, o.X, o.Y) != nil {
		t.Fatal("rode five tiles")
	}
	w.endOuting(par, false)
}
