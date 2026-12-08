package game

import (
	"fmt"
	"math"
)

// The Midwinter Vigil (LIFE §45): the valley's survival challenge, held
// by the elder on a winter evening. Those who enter go out onto the
// common at dusk and stay there in the open until the midnight bell: no
// fire, no roof, nothing but what they wear and carry. The cold is the
// real cold of the night (the season, the snow, the rain, how wet they
// are, what they wear); a villager stays as long as their nerve holds
// against how chilled they've got, and goes in when it doesn't. You stay
// as long as you can keep warm enough; light a fire or step off the
// common and you're out. Those who see midnight are placed by how well
// they've borne it, the rest by how long they lasted.

const vigilEnd = 23.9 // the midnight bell

func init() {
	tourneyDefs = append(tourneyDefs,
		&tourneyDef{Key: "vigil", Name: "the Midwinter Vigil", What: "the vigil", Kind: "vigil on the common", Judged: "vigil", Season: 3, Day: 6, Hour: 18, Fee: 1, Max: 8, MaxGold: 12,
			Venue: "common", Where: "the common west of the square, from dusk to the midnight bell",
			Rules:    "Out on the common from dusk to the midnight bell, in the open: no fire, no roof, nothing but what you wear and carry. Go in, step off the common or light a fire and you're out. Those who see midnight are placed by how well they've borne it; the rest by how long they lasted.",
			Eligible: "Anyone sixteen or older who isn't sick.",
			orgRole:  RoleElder,
			prize: func(w *World) (ItemID, int, *Building) {
				b := w.BuildingByKind(BTavern)
				if b != nil && b.Stock[IStew] > 0 {
					return IStew, 1, b // a hot supper, after
				}
				return INone, 0, b
			}})
}

func vigilTourney(t *Tourney) bool { return t.def().Judged == "vigil" }

// vigilSpot: the common, and where each sits out the night on it.
func vigilSpot(i int) (float64, float64) {
	return tileCenter(36+(i%4)*3, 50+(i/4)*3)
}

// onCommon: out on the common still.
func onCommon(a *Actor) bool {
	cx, cy := vigilSpot(5)
	return a.Map != nil && a.Map.ID == "over" && dist(a.X, a.Y, cx, cy) < 9*TS
}

// vigilNerve: how chilled a villager can get before they go in.
func vigilNerve(a *Actor) float64 {
	n := a.NPC
	s := 25 + 30*n.Tr.Brave + 10*hash01(fmt.Sprintf("nerve%d", a.ID))
	switch raceOf(a) {
	case Stoneborn, Giant, Wyrmblood:
		s += 10 // the hardy peoples
	}
	if n.Age > 60 {
		s -= 10
	}
	return s
}

// vigilState: the vigil under way (not kept: one broken off by a reload
// begins again from the call).
type vigilState struct {
	key   string
	at    float64
	left  map[int]float64 // when each went in
	why   map[int]string
	begun bool
}

// runVigil: from the call to the midnight bell.
func (w *World) runVigil(t *Tourney) {
	vs := w.vigil
	p := w.Player
	if vs == nil || vs.key != t.Key {
		vs = &vigilState{key: t.Key, left: map[int]float64{}, why: map[int]string{}}
		w.vigil = vs
		for i, m := range t.Matches {
			a := w.actorByID(m.A)
			if a == nil || a.NPC == nil {
				continue
			}
			if a.Seat != nil || a.Sleeping {
				w.StandUp(a)
				a.Sleeping = false
			}
			x, y := vigilSpot(i)
			act := newAct(ActFestival, "keeping the vigil", goTo(w.Over, x, y), use(AnSit, HNone, 400, nil))
			act.Interruptible = false
			act.Until = w.Clock + 400
			a.NPC.Act = act
			w.SetActivity(a, act)
		}
		if org := w.tOrg(t); org != nil {
			org.Say("Out onto the common, all of you, and stay there till the midnight bell. No fires!", 4)
		}
		if t.entered(p.ID) {
			w.Toast("The vigil: out onto the common west of the square, and stay in the open till midnight. No fire.", 0xffe060)
		}
		t.CalledAt = w.Clock
		return
	}
	if !vs.begun {
		if w.Clock-t.CalledAt < 30 {
			return // half an hour to get out there
		}
		vs.begun, vs.at = true, w.Clock
		t.FightAt = w.Clock
		for _, m := range t.Matches {
			if a := w.actorByID(m.A); a != nil && !onCommon(a) {
				vs.left[m.A], vs.why[m.A] = w.Clock, "didn't come out"
			}
		}
	}
	for _, m := range t.Matches {
		if _, gone := vs.left[m.A]; gone {
			continue
		}
		a := w.actorByID(m.A)
		why := ""
		switch {
		case a == nil:
			why = "gone"
		case a.P != nil && !onCommon(a):
			why = "left the common"
		case a.P != nil && w.shelterWarmth(a) > 0.5:
			why = "warmed themselves at a fire"
		case a.P != nil && a.P.Needs.Warmth < 12:
			why = "went in, chilled to the bone"
			w.Toast("You can't feel your hands. You give up and go in.", 0xffc080)
		case a.NPC != nil && a.NPC.Chill >= vigilNerve(a):
			why = "went in, chilled to the bone"
			a.Say(pickAmb(w, "That's me. I can't feel my feet.", "I'm going in. Good luck to you.", "Enough. A fire, and soup."), 3)
			a.NPC.Act = nil // off to get warm
		case a.NPC != nil && (!onCommon(a) || w.shelterWarmth(a) > 0.5):
			// called away (a fire in the village, a fright) or their body had
			// the last word before their nerve did: either way they didn't
			// see it out, and aren't placed for how warm they got after
			why = "went in"
			if act := a.NPC.Act; act != nil {
				switch act.Label {
				case "fighting a fire":
					why = "went to fight the fire"
				case "fleeing to safety":
					why = "ran from the fire"
				}
			}
		}
		if why != "" {
			vs.left[m.A], vs.why[m.A] = w.Clock, why
		}
	}
	stayed := 0
	for _, m := range t.Matches {
		if _, gone := vs.left[m.A]; !gone {
			stayed++
		}
	}
	if w.Hour() >= vigilEnd || stayed == 0 {
		w.endVigil(t)
	}
}

// endVigil: the midnight bell, and the places.
func (w *World) endVigil(t *Tourney) {
	vs := w.vigil
	for _, m := range t.Matches {
		a := w.actorByID(m.A)
		m.Done = true
		if at, gone := vs.left[m.A]; gone {
			mins := math.Max(0, at-vs.at)
			if vs.why[m.A] == "didn't come out" || vs.why[m.A] == "warmed themselves at a fire" || vs.why[m.A] == "left the common" {
				m.How = vs.why[m.A]
				t.setOut(m.A, vs.why[m.A])
				continue
			}
			m.Score, m.How = math.Min(49, mins/8), "marked"
			what := vs.why[m.A]
			if what == "went in, chilled to the bone" {
				what = "went in"
			}
			m.What = fmt.Sprintf("%s after %d hours", what, int(mins/60))
			continue
		}
		// saw midnight: placed by how well they've borne it
		warm := 50.0
		if a != nil && a.P != nil {
			warm = a.P.Needs.Warmth
		} else if a != nil && a.NPC != nil {
			warm = 100 - a.NPC.Chill
			a.NPC.Act = nil
		}
		m.Score, m.How = 50+warm/2, "marked"
		m.What = "saw the midnight bell"
	}
	w.vigil = nil
	w.judgeAll(t)
}
