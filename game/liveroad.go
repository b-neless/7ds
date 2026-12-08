package game

import (
	"fmt"
	"math"
)

// Lives on the road (WORLD BIRTH §4, §5, §7, §26; liveplace.go). A household
// the realm moves from one place to another is on the road the days it
// takes, and a child due meanwhile is born on the road, wherever their
// camp is that night: a cart by the roadside, a fire, bedrolls, the
// country the road runs through. Lived in, the road is made a place like
// any other; the household goes on when its days are up, and arrives as
// people where it was going (their new home made live around them, the
// road let go). Nobody turns back for the birth.

// roadFacts: a stretch of road, as a place: where it runs from and to, and
// the country halfway.
func (w *World) roadFacts(road string, f *Folk) *TownFacts {
	to := f.To
	from := ""
	prefix := "the road from "
	if onTheSea(road) {
		prefix = "the sea from "
	}
	if len(road) > len(prefix)+len(" to "+to) {
		from = road[len(prefix) : len(road)-len(" to "+to)]
	}
	fx, fy, _ := w.realmPos(from)
	tx, ty, _ := w.realmPos(to)
	mx, my := (fx+tx)/2, (fy+ty)/2
	k := ""
	if s := w.Realm.S(to); s != nil {
		k = s.Kingdom
	} else if fd := w.founding(to); fd != nil {
		k = fd.Kingdom
	}
	tf := &TownFacts{S: Settlement{Name: road, Kind: "road", Kingdom: k, X: mx, Y: my, Biome: int(w.Realm.at(mx, my))}, From: from, To: to}
	if onTheSea(road) {
		tf.S.Kind, tf.S.Biome = "sea", int(RBSea) // aboard their ship, at sea (ships.go)
	}
	if kk := w.Realm.K(k); kk != nil {
		tf.KName, tf.KColor = kk.Name, kk.Color
	}
	return tf
}

// layRoad: a stretch of the road with the household's camp beside it.
func (w *World) layRoad(f *TownFacts, id string, homes []*LiveHome) *Map {
	s := &f.S
	r := w.townRng(s)
	W, H := 48, 28
	ground, wood := TGrass, 0.06
	switch uint8(s.Biome) {
	case RBDesert, RBCoast:
		ground, wood = TSand, 0.01
	case RBSnow, RBTundra:
		ground, wood = TIce, 0.02
	case RBAshland:
		ground, wood = TBurnt, 0.01
	case RBForest, RBPine, RBJungle:
		wood = 0.16
	case RBMarsh:
		wood = 0.04
	}
	title := "The road to " + f.To
	wild := s.Kind == "wild"
	if wild {
		title = capFirst(s.Name) // the camp at the site
	}
	m := NewMap(id, title, W, H, ground)
	m.Seed = uint32(r.Intn(1 << 30))
	m.Town = s.Name
	m.facAt = make([]int16, W*H)
	for i := range m.facAt {
		m.facAt[i] = -1
	}
	w.AddMap(m)
	ry := H/2 - 1
	if !wild {
		for x := 0; x < W; x++ {
			m.Fill(x, ry+int(math.Round(math.Sin(float64(x)/7)*1.2)), 1, 2, TDirt)
		}
		east := w.put(m, OProp, W-3, ry-2, 0, 0, signArt())
		east.Name, east.Town = "The road on to "+f.To, "gate"
		west := w.put(m, OProp, 2, ry-2, 0, 0, signArt())
		west.Name, west.Town = "The road back to "+f.From, "gate"
	} else {
		w.siteSetPiece(m, w.siteOfCamp(s.Name), r) // what they came to see (liveexplore.go)
	}
	// the camp by the road: a cart, a fire, and each household's things
	cx, cy := W/2, ry+4
	m.Fill(cx-5, cy-1, 11, 5, TDirt)
	if wild {
		t := w.put(m, OTent, cx-3, cy, 0, 0, tentArt())
		t.Name = "Their tent"
		if _, _, ok := grazingOf(s.Name); ok {
			w.pastureSetPiece(m, s.Name, cx, cy) // the community's tents and the herd's pen (nomads.go)
		}
	} else {
		cart := w.put(m, OProp, cx-3, cy, 2, 1, cartArt())
		cart.Name = "Their cart"
	}
	fire := w.put(m, OCampfire, cx+1, cy+1, 1, 1, campfireArt())
	fire.AnimRate, fire.Light, fire.LightC, fire.Lit = 8, 110, 0xff8a30, true
	fire.Name = "Their fire"
	fire.addSpot(0, 18, DirUp, SpSit).addSpot(-24, 0, DirRight, SpSit).addSpot(24, 0, DirLeft, SpSit)
	for i, h := range homes {
		if h.X == 0 && h.Y == 0 {
			h.X, h.Y = cx-4, cy+2+i
		}
	}
	m.townSpawn = [2]float64{float64(cx*TS + TS/2), float64((cy+1)*TS + TS/2)}
	// the country it runs through
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			if m.At(x, y) != ground || w.objAtTile(m, x, y) != nil || abs(y-ry) < 3 || abs(x-cx) < 7 && abs(y-cy) < 4 {
				continue
			}
			if r.Float() < wood {
				if r.Chance(0.6) && ground != TSand {
					o := w.put(m, OProp, x, y, 1, 1, TreeArt(r.Intn(3), uint32(r.Intn(1<<20))))
					o.Name = "Tree"
				} else {
					o := w.put(m, OProp, x, y, 0, 0, single(PaintBush(uint32(r.Intn(1<<20)), false), 17, 25))
					o.Name = "Bush"
				}
			}
		}
	}
	return m
}

// roadArrivals: each day, a household living as itself on the road whose
// days are up gets there (their new home made live around them: a house,
// rooms or a corner of the street, as before; a tent if it's a camp), and
// explorers whose days at their camp in the wild are up set off home along
// the road; a road or camp nobody's on any more is let go.
func (w *World) roadArrivals() {
	today := w.dayIndex()
	for _, lp := range append([]*LivePlace(nil), w.Live...) {
		kind := lp.Facts.S.Kind
		if kind == "sea" {
			kind = "road" // (a passage by sea ends as a road does: ships.go)
		}
		if kind != "road" && kind != "wild" {
			continue
		}
		for _, h := range append([]*LiveHome(nil), lp.Homes...) {
			var fs []*Folk
			for _, f := range w.folkIdx().living(lp.Name) {
				if f.House == h.House {
					fs = append(fs, f)
				}
			}
			var lead *Folk // (one who set out: anyone born on the way has no day of their own)
			for _, f := range fs {
				if f.Arr != 0 && lead == nil {
					lead = f
				}
			}
			if lead == nil || lead.Arr > today {
				continue
			}
			to := lead.To
			if kind == "road" {
				for _, f := range fs {
					w.folkArrive(f, to)
				}
			} else {
				w.folkBreakCamp(lead, today)
				to = lead.At
				if lead.Died != 0 || to == "" {
					continue
				}
			}
			w.relocateLive(lp, h, to)
		}
		empty := true
		for _, a := range w.Actors {
			if a.NPC != nil && !a.NPC.Dead && a.NPC.Region == lp.Name {
				empty = false
			}
		}
		if p := w.Player; p != nil && w.livePlaceOf(p.Map) == lp {
			empty = false
		}
		if empty {
			w.dropLive(lp)
			for i, x := range w.Live {
				if x == lp {
					w.Live = append(w.Live[:i], w.Live[i+1:]...)
					break
				}
			}
		}
	}
}

// relocateLive: a household living as itself moves from one live place to
// another (the records already have them there): their new home made live
// around them, and they (and you, if you're with them) go there.
func (w *World) relocateLive(from *LivePlace, h *LiveHome, to string) {
	lp, h2 := w.activate(to, h.House)
	if lp == nil || h2 == nil {
		return
	}
	b := w.liveHomeBld(h2)
	m := w.liveMap(lp)
	var them []*Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || n.Region != from.Name || n.House != h.House {
			continue
		}
		them = append(them, a)
	}
	for _, a := range them {
		n := a.NPC
		w.StandUp(a)
		a.Sleeping = false
		n.Act, a.Path = nil, nil
		n.Region = lp.Name
		n.Bed = nil
		if b != nil {
			w.MoveHouse(a, b)
			x, y := w.insidePoint(b)
			w.Teleport(a, b.Map, x, y)
		} else {
			if n.Home != nil {
				w.leaveHome(a) // off the old roll (family_care.go)
				n.Home = nil
			}
			x, y := tileCenter(h2.X, h2.Y+1)
			w.Teleport(a, m, x, y)
		}
		w.Unstick(a)
		if c := a.CarryingActor; c != nil {
			w.Teleport(c, a.Map, a.X, a.Y)
		}
	}
	w.pitchBeds(lp, h2)
	// you, if you're with them
	if p := w.Player; p != nil && w.livePlaceOf(p.Map) == from {
		if cb := p.CarriedBy; cb != nil {
			w.Teleport(p, cb.Map, cb.X, cb.Y)
		} else if len(them) > 0 {
			w.Teleport(p, them[0].Map, them[0].X, them[0].Y+TS)
			w.Unstick(p)
		}
		switch lp.Facts.S.Kind {
		case "road":
			w.rememberChildhood(p, carrierID(p), "on the road to "+lp.Facts.To+" with the family: the cart, the fire, nights under the sky") // (BIRTH §154)
		case "sea":
			w.rememberChildhood(p, carrierID(p), "at sea for "+lp.Facts.To+": the deck, the sail, the water all round")
		}
		if w.Realm.S(lp.Name) != nil {
			w.cameTo(p, lp.Name) // a place you've been (isolation.go)
			if isTrader(w.folkHousehold(lp.Name, h.House)) {
				w.travellingCompanions(lp, h.House) // the others on the same round (livetraders.go)
			}
		}
	}
	if len(them) > 0 {
		switch {
		case lp.Facts.S.Kind == "road":
			w.ChronicleKind(HGeneral, 1, fmt.Sprintf("The %s family took the road to %s.", h.Family, lp.Facts.To), them[0].ID)
		case lp.Facts.S.Kind == "sea":
			w.ChronicleKind(HGeneral, 1, fmt.Sprintf("The %s family sailed for %s.", h.Family, lp.Facts.To), them[0].ID)
		default:
			w.ChronicleKind(HGeneral, 1, fmt.Sprintf("The %s family reached %s after their days on the road.", h.Family, lp.Name), them[0].ID)
		}
	}
}

// roadDay: a day on the road for someone living it: the cart, the fire, the
// children; the miles are covered between the camps (the camp is where you
// see them).
func (w *World) roadDay(a *Actor, lp *LivePlace) *Activity {
	m := w.liveMap(lp)
	for _, o := range m.Objects {
		if o.Kind == OCampfire && o.FreeSpot(SpSit, a) >= 0 && w.Rng.Chance(0.5) {
			return newAct(ActRelax, "resting by the fire, on the road", goObj(o, SpSit), use(AnSit, HNone, 30+w.Rng.Float()*30, nil))
		}
	}
	if lp.Facts.S.Kind == "sea" {
		return w.regionAtHome(a, "looking out over the water", 30) // aboard (ships.go)
	}
	return w.regionAtHome(a, "seeing to the cart", 30)
}
