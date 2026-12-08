package game

import "fmt"

// The realm's tongues where people live (WORLD BIRTH §18). People living out
// in the realm speak the tongue of the kingdom they were born in as their
// own, and the tongue of the place they've come to live in well if it's
// another; some have Common too, as their trade brings them to it:
// merchants, travelling traders and scholars well, carters and adventurers
// some, most others a few words. A child learns a tongue the way every
// child learns one, by hearing it spoken round them (infant_play.go): a
// child of the hot south grows up speaking the south's tongue, and Common
// only if they come to learn it, so a southern child at the valley's market
// hears what a valley child would hear at theirs: a voice, and words they
// don't know. What's said in a tongue you grew up in reads plainly; what's
// said in any other comes through as much as you know of it.

// regionLangs: what someone of a kingdom speaks, by their work.
func (w *World) regionLangs(kingdom, work string, id int) map[string]float64 {
	if kingdom == "" || w.Realm == nil {
		return map[string]float64{common: 1}
	}
	own := w.tongueOf(kingdom)
	l := map[string]float64{own: 1}
	if own == common {
		return l
	}
	c := 0.05 + 0.1*hash01(fmt.Sprintf("common:%d", id))
	switch work {
	case "merchant", "trader", "scholar":
		c = 0.6 + 0.2*hash01(fmt.Sprintf("common:%d", id))
	case "carter", "adventurer":
		c = 0.35
	}
	l[common] = c
	return l
}

// folkBornKingdom: the kingdom someone of the realm grew up in: where they
// were born, if the records know; else the place they call home; else where
// they are.
func (w *World) folkBornKingdom(f *Folk, lp *LivePlace) string {
	for _, at := range []string{f.BornAt, f.Ret} {
		if s := w.Realm.S(at); s != nil {
			return s.Kingdom
		}
	}
	if lp != nil && lp.Facts != nil {
		return lp.Facts.S.Kingdom
	}
	return w.kingdomOf(f.At)
}

// folkLangs: the tongues someone of the realm speaks: their own (and their
// mother's, if she came from elsewhere), the tongue of where they live now.
func (w *World) folkLangs(f *Folk, lp *LivePlace) map[string]float64 {
	born := w.folkBornKingdom(f, lp)
	l := w.regionLangs(born, f.Work, f.ID)
	if m := w.folkIdx().byID[f.Parents[0]]; m != nil && f.Parents[0] != 0 {
		if t := w.tongueOf(w.folkBornKingdom(m, lp)); w.folkBornKingdom(m, lp) != "" && l[t] < 1 {
			l[t] = 1 // brought up in it
		}
	}
	if lp != nil && lp.Facts != nil && lp.Facts.S.Kingdom != "" && lp.Facts.S.Kind != "wild" {
		if t := w.tongueOf(lp.Facts.S.Kingdom); l[t] < 0.8 {
			l[t] = 0.8 // where they live
		}
	}
	return l
}

// realmTongues: an older save's people of the realm their own tongues.
func (w *World) realmTongues() {
	if w.Realm == nil {
		return
	}
	for _, a := range w.Actors {
		if a.NPC == nil || a.NPC.Region == "" || a.NPC.Langs != nil {
			continue
		}
		if f := w.folkIdx().byID[a.ID]; f != nil {
			a.NPC.Langs = w.folkLangs(f, w.livePlace(a.NPC.Region))
		} else {
			a.NPC.Langs = w.regionLangs(w.kingdomOf(a.NPC.Region), a.NPC.Occupation, a.ID)
		}
	}
}

// homeTongue: the tongue someone grew up in: for a life born in the world,
// the one they know best once they know one, and before that the one their
// family speaks; Common for a life that began grown.
func (w *World) homeTongue(p *Actor) string {
	if p == nil || p.P == nil || !bornInWorld(p) {
		return common
	}
	best, bv := "", 0.3
	for l, v := range p.P.Langs {
		if v > bv || v == bv && l < best {
			best, bv = l, v
		}
	}
	if best != "" {
		return best
	}
	for _, id := range p.P.Parents {
		if a := w.actorByID(id); id != 0 && a != nil && a.NPC != nil {
			return w.mainTongue(a)
		}
	}
	return common
}

// spokenTo: the tongue someone speaks to you in: their own, or yours if
// they have it well enough and you've less of theirs than of your own.
func (w *World) spokenTo(npc, p *Actor) string {
	theirs := w.mainTongue(npc)
	home := w.homeTongue(p)
	if theirs == home {
		return theirs
	}
	if w.profOf(npc, home) >= 0.6 && w.profOf(p, home) >= w.profOf(p, theirs) {
		return home
	}
	return theirs
}

// heardBy: a line someone says, as you hear it: a little one's ear for
// any tongue (infant_play.go); plainly in the tongue you grew up in; as
// much as you know of any other.
func (w *World) heardBy(a *Actor, text string) string {
	p := w.Player
	lang := w.spokenTo(a, p)
	if w.infantPlayer() {
		return w.babyHears(text, lang)
	}
	if lang == w.homeTongue(p) {
		return text
	}
	return heardIn(text, lang, w.profOf(p, lang))
}

// lessonTeacher: who teaches a child their lessons, when it's one person:
// a tutor at home, or the valley's teacher (nil for a school of the realm's).
func (w *World) lessonTeacher(p *Actor) *Actor {
	if w.familyPlace(p) == nil {
		t, _ := w.teacher()
		return t
	}
	return w.tutorFor(p)
}
