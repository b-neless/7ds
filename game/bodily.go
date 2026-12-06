package game

import (
	"fmt"
	"math"
	"strings"
)

// The body's needs, kept discreet. Two needs now, not one: the bladder
// (sooner after drink) and the bowels (after a meal). You choose where
// to see to them. A privy, or the chamber pot in your own room or house,
// is the right place. Out in the wild, cover and nobody in sight will do.
// You can do it anywhere you like, but in the street, someone's garden,
// a shop or the tavern, people see it for what it is: some look away,
// some are disgusted, some angry, children squeal, and a householder will
// want an apology. A Warden counts it a public nuisance, and so does the
// gossip. Near water it fouls the water for whoever drinks downstream;
// indoors it fouls the floor until it's cleaned.
//
// Ignore it long enough and there's an accident: rare, and never sudden.
// Clothes must then be washed (at a well, a washstand, a bath or in the
// river), and fouled bedding changed for clean cloth or washed through
// with a flask of water. Villagers have the same needs and keep to their
// own privies, never the street. The old and the ill sometimes don't make
// it in time, and the people around them are kind, awkward or put off as
// they are. How often any of this comes up can be set (Settings, Survival:
// Bodily needs), or turned off.

const (
	bowelPerHr = 2.2
	bowelSoon  = 65
	bowelUrge  = 92
	accidentT  = 90 // minutes at bursting before there's an accident
)

var BodyPaceNames = []string{"Off", "Gentle", "Normal", "Frequent"}

// bodyPace: how fast the needs come on.
func (w *World) bodyPace() float64 {
	return []float64{0, 0.6, 1, 1.5}[min(max(w.BodyPace, 0), 3)]
}

// bowelTick: the other need, alongside the bladder.
func (w *World) bowelTick(a *Actor, h float64) {
	p := a.P
	k := w.bodyPace()
	if k == 0 || w.Survival == 0 {
		p.Relief, p.Bowel = 0, 0
		return
	}
	rate := bowelPerHr
	if a.Sleeping {
		rate *= 0.3
	}
	if p.Sick != nil && p.Sick.Kind == 3 {
		rate *= 3 // the flux
	}
	p.Bowel = math.Min(100, p.Bowel+rate*h*k)
	switch {
	case p.Bowel >= bowelUrge && !p.warnBowel2:
		p.warnBowel2 = true
		w.Toast("You need a privy, and soon.", 0xffc080)
	case p.Bowel >= bowelSoon && !p.warnBowel:
		p.warnBowel = true
		w.Toast("Your stomach's telling you it'll want a privy.", 0xe0d0a0)
	}
	// holding on at bursting point can't last
	if p.Relief >= 100 || p.Bowel >= 100 {
		p.burstT += h * 60
		if p.burstT >= accidentT {
			w.accident(a)
		}
	} else {
		p.burstT = 0
	}
}

// ateFor: a meal goes through in time.
func (w *World) ateFor(p *PlayerData, it *ItemDef) {
	if it != nil && it.Food > 0 && w.bodyPace() > 0 {
		p.Bowel = math.Min(100, p.Bowel+it.Food*0.12*w.bodyPace())
	}
}

// relievedAll: both needs seen to.
func (p *PlayerData) relievedAll() {
	p.relieved()
	p.Bowel, p.warnBowel, p.warnBowel2, p.burstT = 0, false, false, 0
}

// bodyStatus: the HUD's word for it, if any.
func (p *PlayerData) bodyStatus() string {
	if s := p.reliefStatus(); s != "" {
		return s
	}
	switch {
	case p.Bowel >= bowelUrge:
		return "needs a privy!"
	case p.Bowel >= bowelSoon:
		return "needs a privy"
	}
	return ""
}

// ---- where you are, and what people make of it

type reliefPlace int

const (
	rpFine    reliefPlace = iota // a privy, a chamber pot, the wild out of sight
	rpStreet                     // among the houses, in the open
	rpGarden                     // by someone's house
	rpIndoors                    // inside someone's home, a shop, the tavern
	rpWater                      // by the water
)

// reliefPlaceAt: how fitting this spot is, with the building if indoors.
func (w *World) reliefPlaceAt(a *Actor) (reliefPlace, *Building, string) {
	m := a.Map
	if w.townHere() != nil && a == w.Player {
		// a town abroad: its own privies, pits or latrines, or the street
		for _, o := range m.Objects {
			if (o.Town == "privy" || o.Town == "pit" || o.Town == "latrine") && dist(a.X, a.Y, o.X, o.Y) < 1.6*TS {
				return rpFine, nil, strings.ToLower(o.Name)
			}
		}
		return rpStreet, nil, "in the street"
	}
	if m.ID == "kettle_up" && a.P != nil && a.P.RentDays > 0 {
		return rpFine, nil, "the chamber pot" // your rented room
	}
	if b := w.BuildingAt(m, a.X, a.Y); b != nil {
		if b.Owner == a || w.homeOfSpouse(a) == b || w.playerHouse() == b {
			return rpFine, b, "the chamber pot"
		}
		return rpIndoors, b, "inside " + b.Name
	}
	if m.Indoor {
		return rpIndoors, nil, "indoors"
	}
	tx, ty := a.TileXY()
	if waterNear(m, tx, ty, 3) > 0 {
		return rpWater, nil, "by the water"
	}
	for dy := -3; dy <= 3; dy++ {
		for dx := -3; dx <= 3; dx++ {
			if bi := m.BldAt(tx+dx, ty+dy); bi >= 0 && bi < len(w.Buildings) {
				b := w.Buildings[bi]
				if (b.Kind == BHouse || b.Kind == BFarmhouse || b.Kind == BCabin) && b.Owner != a {
					return rpGarden, b, "by " + b.Name
				}
			}
		}
	}
	if ok, _ := w.wildReliefOK(a); ok {
		return rpFine, nil, "behind the trees"
	}
	return rpStreet, nil, "out in the open"
}

// RelieveHere: wherever you are. The right places are quiet about it;
// the wrong ones aren't.
func (w *World) RelieveHere(a *Actor) string {
	p := a.P
	if p == nil {
		return ""
	}
	if p.Relief < 15 && p.Bowel < 15 {
		return "You don't need to just now."
	}
	place, b, where := w.reliefPlaceAt(a)
	if s := w.townHere(); s != nil && a == w.Player {
		p.relievedAll()
		if place == rpFine {
			p.Needs.Hygiene = math.Max(0, p.Needs.Hygiene-3)
			return "You use the " + where + "."
		}
		p.Needs.Hygiene = math.Max(0, p.Needs.Hygiene-8)
		return w.townNuisance(a, s)
	}
	if place == rpFine {
		p.relievedAll()
		p.Needs.Hygiene = math.Max(0, p.Needs.Hygiene-4)
		if where == "the chamber pot" {
			return "You use the chamber pot. Discreetly done."
		}
		return "You step behind the trees for a moment, well away from the path and the water."
	}
	p.relievedAll()
	p.Needs.Hygiene = math.Max(0, p.Needs.Hygiene-8)
	switch place {
	case rpIndoors:
		if b != nil {
			b.Dirt = math.Min(1, b.Dirt+0.6) // it'll need cleaning
		}
	case rpWater:
		tx, ty := a.TileXY()
		w.fouledWater = append(w.fouledWater, FouledSpot{Map: a.Map.ID, TX: tx, TY: ty, Day: w.Day()})
	}
	seen := w.nuisanceSeen(a, place, b, where)
	if seen == 0 {
		return fmt.Sprintf("You relieve yourself %s. Nobody saw. You hope.", where)
	}
	return fmt.Sprintf("You relieve yourself %s, and you're seen.", where)
}

// nuisanceSeen: what onlookers make of it. Returns how many saw.
func (w *World) nuisanceSeen(a *Actor, place reliefPlace, b *Building, where string, charge ...bool) int {
	var seen []*Actor
	warden := false
	for _, o := range w.Actors {
		on := o.NPC
		if on == nil || o.Removed || o.Sleeping || o.KO || o.Map != a.Map || dist(o.X, o.Y, a.X, a.Y) > 11*TS || !w.LineOfSight(o.Map, o.X, o.Y-14, a.X, a.Y-14) {
			continue
		}
		seen = append(seen, o)
		warden = warden || on.Role == RoleWarden
	}
	if (len(charge) == 0 || charge[0]) && (warden || place == rpIndoors && b != nil && len(seen) > 0) {
		w.CrimeEvent(a, CrimeNuisance, nil, nil) // before their own words, which come after
	}
	for _, o := range seen {
		on := o.NPC
		r := on.R(a.ID)
		o.FaceToward(a.X, a.Y)
		owner := b != nil && (b.Owner == o || containsActor(b.Residents, o))
		say := func(lines ...string) {
			if o.BubbleT <= 0 {
				o.Say(pickAmb(w, lines...), 3)
			}
		}
		switch {
		case isChild(o):
			say("Ewww! I'm telling!", "Eww, gross!")
			r.Aff = math.Max(-100, r.Aff-2)
		case owner:
			r.Aff = math.Max(-100, r.Aff-12)
			on.Emo.Anger = math.Min(1, on.Emo.Anger+0.5)
			on.Remember(w, MemInsult, a.ID, 0.7, "relieved themselves "+where)
			o.Say(pickAmb(w, "How DARE you! You'll apologise for that, and clean it up!", "That's my home! Get out, and you'll answer for this!"), 3.5)
		case on.Role == RoleWarden:
			o.Say(pickAmb(w, "Oi! That's a public nuisance, that is.", "Right. You're coming with me, or paying."), 3)
		case on.Tr.Temper > 0.6:
			r.Aff = math.Max(-100, r.Aff-8)
			on.Emo.Anger = math.Min(1, on.Emo.Anger+0.3)
			on.Remember(w, MemInsult, a.ID, 0.5, "relieved themselves "+where)
			say("Have you no shame?!", "Disgusting! In front of everyone!")
		case on.Tr.Social < 0.4:
			r.Aff = math.Max(-100, r.Aff-4)
			if o.Seat == nil {
				o.PlayAnim(AnCoverFace, HNone, 1.5)
			}
			say("*looks away*", "Oh... oh no.")
		default:
			r.Aff = math.Max(-100, r.Aff-6)
			on.Remember(w, MemInsult, a.ID, 0.4, "relieved themselves "+where)
			say("Ugh! Really?", "That's what the privy's for!", "Disgusting.")
		}
	}
	return len(seen)
}

func containsActor(xs []*Actor, a *Actor) bool {
	for _, x := range xs {
		if x == a {
			return true
		}
	}
	return false
}

// FouledSpot: water someone fouled, unsafe to drink downstream for days.
type FouledSpot struct {
	Map    string
	TX, TY int
	Day    int
}

// fouledRisk: extra risk in drinking water near a fouled spot.
func (w *World) fouledRisk(m *Map, tx, ty int) float64 {
	for _, f := range w.fouledWater {
		if f.Map == m.ID && w.Day()-f.Day < 3 && abs(f.TX-tx) <= 12 && abs(f.TY-ty) <= 12 {
			return 0.35
		}
	}
	return 0
}

// ---- accidents and cleaning up

// accident: held too long, at bursting point.
func (w *World) accident(a *Actor) {
	p := a.P
	p.relievedAll()
	p.Soiled = true
	p.Needs.Hygiene = math.Max(0, p.Needs.Hygiene-40)
	if a.Sleeping || a.Seat != nil && a.Seat.Kind == OBed {
		if a.Seat != nil {
			a.Seat.Foul = true // the bedding
		}
	} else if b := w.BuildingAt(a.Map, a.X, a.Y); b != nil {
		b.Dirt = math.Min(1, b.Dirt+0.4)
	}
	w.Toast("You couldn't hold on any longer. Your clothes want washing, and soon.", 0xffb0a0)
	for _, o := range w.Actors {
		on := o.NPC
		if on == nil || o.Sleeping || o.Map != a.Map || dist(o.X, o.Y, a.X, a.Y) > 5*TS {
			continue
		}
		r := on.R(a.ID)
		if o.BubbleT > 0 {
			continue
		}
		switch {
		case r.Aff >= 30 || on.Tr.Generous > 0.65:
			o.Say(pickAmb(w, "Oh, you poor thing. Come on, let's get you cleaned up.", "It happens. Don't fret. There's water at the well."), 3)
		case isChild(o):
			o.Say("Eww!", 2)
		case on.Tr.Social < 0.4:
			o.PlayAnim(AnShy, HNone, 1.5)
			o.Say("*pretends not to notice*", 2)
		default:
			o.Say(pickAmb(w, "Oh dear.", "Ah... I'll leave you to it."), 2.5)
		}
	}
}

// cleanClothes: a wash that takes care of it.
func (p *PlayerData) cleanClothes() bool {
	was := p.Soiled
	p.Soiled = false
	return was
}

// ChangeBedding: a fouled bed, stripped and made up fresh.
func (w *World) ChangeBedding(a *Actor, bed *Object) string {
	if !bed.Foul {
		return "The bed's clean."
	}
	switch {
	case a.Inv.Take(ICloth, 1), a.Inv.Take(IWoolBlanket, 1):
		bed.Foul = false
		return "You strip the bed and make it up with fresh cloth."
	case a.Inv.Take(IWater, 1):
		a.Inv.Add(IEmptyFlask, 1)
		bed.Foul = false
		return "You strip the bed and scrub the sheets through with a flask of water. They'll dry."
	}
	return "The bedding's fouled. Make it up with fresh cloth or a blanket, or wash it through with a flask of water."
}

// ---- villagers' own needs

// npcReliefTick: villagers need the privy too, and go to it.
func (w *World) npcReliefTick(a *Actor, dm float64) {
	n := a.NPC
	k := w.bodyPace()
	if k == 0 || isChild(a) && w.AgeOf(a) < 3 {
		return
	}
	rate := 5.0 / 60
	if a.Sleeping {
		rate = 1.0 / 60
	}
	n.Relief = math.Min(100, n.Relief+rate*dm*k*(1+n.Tipsy))
	if n.Relief >= 100 && (w.AgeOf(a) > 75 || n.Sick != nil) && w.amb().Chance(dm*0.0005) {
		w.npcAccident(a)
	}
}

// wantsPrivy: whether someone should go now.
func (w *World) wantsPrivy(a *Actor) bool {
	n := a.NPC
	return n.Relief >= 70 && !a.Sleeping && n.Conv == nil && (n.Act == nil || n.Act.Kind != ActWork || n.Relief >= 90)
}

// planPrivy: where someone goes, by what's there, what they're used to,
// how urgent it is, who's about, how modest they are and how well they
// know the place (privacy.go).
func (w *World) planPrivy(a *Actor) *Activity {
	return w.planPrivate(a)
}

// npcAccident: the old and the ill, sometimes.
func (w *World) npcAccident(a *Actor) {
	n := a.NPC
	n.Relief = 0
	n.Emo.Embarrass = 1
	n.Soiled = true // they'll wash their things straight away (npc_body.go)
	n.Grime = math.Max(n.Grime, 80)
	a.PlayAnim(AnShy, HNone, 2)
	if b := w.BuildingAt(a.Map, a.X, a.Y); b != nil {
		b.Dirt = math.Min(1, b.Dirt+0.3)
	}
	for _, o := range w.Actors {
		if o == a || o.NPC == nil || o.Sleeping || o.Map != a.Map || dist(o.X, o.Y, a.X, a.Y) > 5*TS || o.BubbleT > 0 {
			continue
		}
		if o.NPC.R(a.ID).Aff >= 25 || o.NPC.Tr.Generous > 0.6 {
			o.Say("Come here, let me help you.", 3)
		} else {
			o.Say("*looks away politely*", 2)
		}
		break
	}
}

// bodyPaceSetting: the setting, normal if never set.
func bodyPaceSetting(s *Settings) int {
	if !s.BodyPaceSet {
		return 2
	}
	return min(max(s.BodyPace, 0), 3)
}
