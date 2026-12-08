package game

import (
	"fmt"
	"sort"
)

// Comfortable households (BIRTH §149; WORLD BIRTH §15). A household out in
// the realm that's well off by its own work and its place's wealth lives
// like it: in a larger house in a town or city, its people dressed in finer
// cloth (a good cloak, rich dyes), and, in a town or a city, a servant of
// the place living in, who keeps the house (its cooking and its cleaning)
// for a wage. Nothing of it is given: it comes of what the household is.

// richDyes: the colours of good cloth.
var richDyes = []uint32{0x7a2a8a, 0x2a3a8a, 0x8a1e2a, 0x1e5a3a, 0xc8962e}

// wealthDress: a comfortable household's people in finer clothes.
func (w *World) wealthDress(lp *LivePlace, h *LiveHome, made []*Actor) {
	if h == nil || h.Means < 2 {
		return
	}
	for _, a := range made {
		f := w.folkIdx().byID[a.ID]
		if f == nil {
			continue
		}
		l := w.folkLook(f, w.dayIndex())
		r := func(k string) float64 { return hash01(fmt.Sprintf("%s:%d", k, a.ID)) }
		l.C1 = richDyes[int(r("dye1")*float64(len(richDyes)))%len(richDyes)]
		if !l.Child {
			l.Cape, l.CapeC = true, richDyes[int(r("dye2")*float64(len(richDyes)))%len(richDyes)]
		}
		a.Sheet = NewSheet(l)
	}
}

// takeServant: a comfortable household of a town or city takes one of the
// place's servants to live in: a grown, unmarried person of the place whose
// work is service, out of their own household and into this one's house.
func (w *World) takeServant(lp *LivePlace, h *LiveHome) {
	s := w.Realm.S(lp.Name)
	b := w.liveHomeBld(h)
	if h == nil || h.Means < 2 || h.Servant != 0 || s == nil || s.Kind != "town" && s.Kind != "city" || b == nil {
		return
	}
	day := w.dayIndex()
	var cands []*Folk
	for _, f := range w.folkIdx().living(lp.Name) {
		if f.Work == "servant" && !f.Live && f.Spouse == 0 && f.To == "" && f.House != h.House && w.folkAge(f, day) >= adultAge(f.Race)+1 && w.folkAge(f, day)/lifespan(f.Race) < 0.6 {
			cands = append(cands, f)
		}
	}
	if len(cands) == 0 {
		return
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].ID < cands[j].ID })
	f := cands[int(hash01(fmt.Sprintf("servant:%d", h.House))*float64(len(cands)))%len(cands)]
	f.House, f.Lodging = h.House, h.Lodging
	a := w.folkActor(f, lp, w.liveMap(lp), b, h)
	h.Servant = a.ID
	for _, o := range w.Actors {
		if o.NPC != nil && !o.NPC.Dead && o.NPC.Region == lp.Name && o.NPC.House == h.House && o != a {
			r := o.NPC.R(a.ID)
			r.Aff, r.Trust, r.Tag = 40, 45, "servant"
			ra := a.NPC.R(o.ID)
			ra.Aff, ra.Trust = 40, 45
		}
	}
}

// engageTutors: a comfortable household of a town or city with a child of
// an age for lessons engages a tutor: one of the place's scholars, who
// comes to the house on working mornings to teach (BIRTH §149: tutors,
// formal education).
func (w *World) engageTutors() {
	day := w.dayIndex()
	for _, lp := range w.Live {
		s := w.Realm.S(lp.Name)
		if s == nil || s.Kind != "town" && s.Kind != "city" {
			continue
		}
		for _, h := range append([]*LiveHome(nil), lp.Homes...) {
			if h.Means < 2 || h.Tutor != 0 || w.liveHomeBld(h) == nil {
				continue
			}
			child := false
			for _, f := range w.folkHousehold(lp.Name, h.House) {
				age := w.folkAge(f, day) / (adultAge(f.Race) / 16)
				child = child || age >= 5 && age < 13
			}
			if !child {
				continue
			}
			var cands []*Folk
			for _, f := range w.folkIdx().living(lp.Name) {
				if f.Work == "scholar" && f.To == "" && f.House != h.House && w.folkAge(f, day) >= adultAge(f.Race)+2 && (f.Lodging == "house" || f.Lodging == "rooms") {
					cands = append(cands, f)
				}
			}
			if len(cands) == 0 {
				continue
			}
			sort.Slice(cands, func(i, j int) bool { return cands[i].ID < cands[j].ID })
			f := cands[int(hash01(fmt.Sprintf("tutor:%d", h.House))*float64(len(cands)))%len(cands)]
			if !f.Live {
				w.meetHousehold(lp, f.House) // a real person, at home in the street
			}
			if a := w.actorByID(f.ID); a != nil && a.NPC != nil {
				h.Tutor = a.ID
			}
		}
	}
}

// tutorFor: your tutor, if your family has engaged one.
func (w *World) tutorFor(p *Actor) *Actor {
	if p == nil || p.P == nil {
		return nil
	}
	mo := w.actorByID(p.P.Parents[0])
	if mo == nil || mo.NPC == nil {
		return nil
	}
	if h := w.liveHomeOf(mo); h != nil && h.Tutor != 0 {
		if t := w.actorByID(h.Tutor); t != nil && t.NPC != nil && !t.NPC.Dead {
			return t
		}
	}
	return nil
}

// tutoring: the home someone's tutor to, if they are.
func (w *World) tutoring(a *Actor) *LiveHome {
	if a == nil || a.NPC == nil || a.NPC.Region == "" {
		return nil
	}
	lp := w.livePlace(a.NPC.Region)
	if lp == nil {
		return nil
	}
	for _, h := range lp.Homes {
		if h.Tutor == a.ID {
			return h
		}
	}
	return nil
}
