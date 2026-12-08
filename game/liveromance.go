package game

import (
	"fmt"
	"sort"
	"strings"
)

// Courtship and marriage out in the realm (WORLD BIRTH §17, §2). Grown,
// unmarried people living in a place out in the realm marry, as the
// realm's records have its people do: someone of the place of their own
// people and the other sex, free, not close kin; one of the household
// people already living as themselves, or one of the place's people from
// its records (who steps out of them to come and live there). The one
// marrying in moves into the other's home, takes the household's name if
// they're the wife (as the records do), and the wedding is in the place's
// chapel or temple if it has one. Only grown people court or marry.

// liveCourtshipDay: now and then, someone free in a live place marries.
func (w *World) liveCourtshipDay() {
	day := w.dayIndex()
	for _, lp := range w.Live {
		if w.Realm.S(lp.Name) == nil {
			continue // (not on the road, at a camp in the wild or a founding's camp)
		}
		var singles []*Actor
		for _, a := range w.Actors {
			if w.liveMarriageable(a, lp, day) {
				singles = append(singles, a)
			}
		}
		sort.Slice(singles, func(i, j int) bool { return singles[i].ID < singles[j].ID })
		for _, a := range singles {
			if a.NPC.Spouse != 0 || hash01(fmt.Sprintf("court:%d:%d", a.ID, day)) > 1.0/DaysPerYear {
				continue // (about a year, mostly, before they find someone)
			}
			if b := w.liveMatch(a, lp, singles, day); b != nil {
				w.regionMarry(a, b, lp)
			}
		}
	}
}

// liveMarriageable: grown, free, alive, living in this place (never you:
// your own courting is yours).
func (w *World) liveMarriageable(a *Actor, lp *LivePlace, day int) bool {
	if a == nil || a.NPC == nil || a.NPC.Dead || a.Removed || a.NPC.Region != lp.Name || a.NPC.Spouse != 0 || a.NPC.Courting != 0 {
		return false
	}
	if p := w.Player; p != nil && p.P != nil && p.P.Courting == a.ID {
		return false // (you're courting them)
	}
	f := w.folkIdx().byID[a.ID]
	return f != nil && w.folkMarriageable(f, day) && w.folkAge(f, day) >= adultAge(f.Race)+2
}

// liveMatch: someone for them: of the place's people already living, or of
// its records.
func (w *World) liveMatch(a *Actor, lp *LivePlace, singles []*Actor, day int) *Actor {
	fa := w.folkIdx().byID[a.ID]
	ok := func(f *Folk) bool {
		return f != nil && f != fa && f.Fem != fa.Fem && f.Race == fa.Race && w.folkMarriageable(f, day) && !folkKin(fa, f) && f.House != fa.House
	}
	for _, b := range singles {
		if b != a && b.NPC.Spouse == 0 && ok(w.folkIdx().byID[b.ID]) {
			return b
		}
	}
	// someone of the place from its records, the same one for the same
	// person on the same day
	var cands []*Folk
	for _, f := range w.folkIdx().living(lp.Name) {
		if !f.Live && f.To == "" && f.Ret == "" && ok(f) {
			cands = append(cands, f)
		}
	}
	if len(cands) == 0 {
		return nil
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].ID < cands[j].ID })
	f := cands[int(hash01(fmt.Sprintf("match:%d:%d", a.ID, day))*float64(len(cands)))%len(cands)]
	// they step out of the records into the home they'll share
	h := w.liveHomeOf(a)
	if h == nil {
		return nil
	}
	f.House, f.Lodging = h.House, h.Lodging
	return w.folkActor(f, lp, w.liveMap(lp), w.liveHomeBld(h), h)
}

// regionMarry: two of a live place's people marry: the one marrying in
// moves into the other's home.
func (w *World) regionMarry(a, b *Actor, lp *LivePlace) {
	na, nb := a.NPC, b.NPC
	na.Spouse, nb.Spouse = b.ID, a.ID
	na.Courting, nb.Courting = 0, 0
	for _, p := range [][2]*Actor{{a, b}, {b, a}} {
		r := p[0].NPC.R(p[1].ID)
		r.Romance, r.Family, r.Kin, r.Tag = 4, true, "spouse", "spouse"
		r.Aff = 70 + 25*hash01(fmt.Sprintf("love:%d", min(a.ID, b.ID)))
		r.Trust = 60
		p[0].NPC.Remember(w, MemMarried, p[1].ID, 1, "married "+firstName(p[1].Name))
	}
	// she takes his family's name, as the records have it; she, or the one
	// without a house, moves in
	wife, husband := a, b
	if nb.Pron == "she" {
		wife, husband = b, a
	}
	host, mover := husband, wife
	if husband.NPC.Home == nil && wife.NPC.Home != nil {
		host, mover = wife, husband
	}
	if sur := lastName(husband.Name); sur != "" && lastName(wife.Name) != sur {
		old := wife.Name
		wife.Name = strings.TrimSuffix(wife.Name, lastName(wife.Name)) + sur
		wife.NPC.Surname = sur
		if w.ByName[old] == wife {
			delete(w.ByName, old)
		}
		if w.ByName[wife.Name] == nil {
			w.ByName[wife.Name] = wife
		}
	}
	hostF, moverF := w.folkIdx().byID[host.ID], w.folkIdx().byID[mover.ID]
	if hostF != nil && moverF != nil {
		moverF.House, moverF.Lodging = hostF.House, hostF.Lodging
		moverF.Spouse, hostF.Spouse = hostF.ID, moverF.ID
		if wf := w.folkIdx().byID[wife.ID]; wf != nil {
			wf.Name = wife.Name
		}
	}
	mover.NPC.House = host.NPC.House
	if host.NPC.Home != nil && mover.NPC.Home != host.NPC.Home {
		w.MoveHouse(mover, host.NPC.Home)
		// the one bed, if it'll take two
		if hb := host.NPC.Bed; hb != nil && len(hb.Spots) > 1 {
			mover.NPC.Bed, mover.NPC.BedSpot = hb, 1-host.NPC.BedSpot
		}
	} else if host.NPC.Home == nil {
		if mover.NPC.Home != nil {
			w.leaveHome(mover)
			mover.NPC.Home = nil
		}
		mover.NPC.Bed = nil
	}
	if mover.Map != host.Map && w.livePlaceOf(mover.Map) != lp {
		w.Teleport(mover, host.Map, host.X+TS, host.Y)
		w.Unstick(mover)
	}
	// they know each other's families now
	for _, o := range w.Actors {
		if o.NPC == nil || o.NPC.Dead || o.NPC.Region != lp.Name || o == a || o == b {
			continue
		}
		for _, p := range []*Actor{a, b} {
			if o.NPC.House == host.NPC.House {
				r := o.NPC.R(p.ID)
				r.Family = true
				r.Aff = max(r.Aff, 45)
			}
		}
	}
	w.ChronicleKind(HMarriage, 2, fmt.Sprintf("%s and %s were married %s.", a.Name, b.Name, w.weddingAt(lp.Name)), a.ID, b.ID)
}

// weddingAt: where a wedding of a place's people is held, in words.
func (w *World) weddingAt(place string) string {
	if place == "" {
		return "at the Chapel of the Dawn"
	}
	if lp := w.livePlace(place); lp != nil {
		if m := w.liveMap(lp); m != nil {
			for _, b := range m.Facades {
				if b.Kind == BChapel && (strings.HasPrefix(b.Name, "Chapel ") || strings.HasPrefix(b.Name, "Temple ")) {
					return "at the " + b.Name + " in " + place
				}
			}
		}
	}
	return "in " + place
}
