package game

import (
	"fmt"
	"math"
	"strings"
)

// The travelling fighters' lives after the ring (LIFE §51). They don't
// stop existing when a tourney ends: between visits they fight elsewhere
// and grow seasoned (realm_arena.go), and in time they retire, each in
// their own way. One who was saving for a farm buys it outside their home
// town; one trained in a knightly household, or who has won enough to
// have a name, opens a fighting school and teaches their style there; the
// rest take an inn on the strength of their winnings. The realm hears of
// it, they stop coming to the valley's tourneys, and if you're in their
// town you can call on them: train at the school (a real lesson in their
// style), stay at their inn, or visit them at the farm.

// retirePaths: what a fighter does after.
const (
	retFarm   = "farm"
	retSchool = "school"
	retInn    = "inn"
)

// fighterLivesDay: now and then a seasoned fighter, away from the valley,
// hangs up the sword.
func (w *World) fighterLivesDay() {
	if w.Realm == nil {
		return
	}
	for _, id := range w.Fighters {
		a := w.actorByID(id)
		if a == nil || a.NPC == nil || a.NPC.Dead || a.NPC.Away == "" || a.NPC.Retired != "" {
			continue
		}
		n := a.NPC
		ready := w.AgeOf(a) >= 42 || n.Wins >= 4 || n.Injured
		if !ready || hash01(fmt.Sprintf("retire:%d:%d", a.ID, w.dayIndex())) > 0.01 {
			continue
		}
		w.retireFighter(a)
	}
}

// retireFighter: their next life.
func (w *World) retireFighter(a *Actor) {
	n := a.NPC
	town := w.homeTown(a)
	path := retInn
	switch {
	case strings.Contains(n.Bio, "farm of their own"):
		path = retFarm
	case strings.Contains(n.Bio, "knightly household") || n.Title == "Master-at-arms" || n.Wins >= 4:
		path = retSchool
	}
	n.Retired = path
	var text string
	switch path {
	case retFarm:
		n.Title = "Farmer, once a " + strings.ToLower(n.Title)
		n.Ambition = "bring in a good harvest"
		text = fmt.Sprintf("%s has hung up the sword and bought a farm outside %s with their winnings, as they always said they would.", a.Name, town)
	case retSchool:
		// they teach the style they fought in
		key := ""
		for i := 0; i < len(Styles); i++ {
			s := Styles[(a.ID+i)%len(Styles)]
			if !s.needsAffin {
				key = s.Key
				break
			}
		}
		tp := w.ensurePractice(a)
		tp.Level[key] = math.Max(tp.Level[key], 78+12*hash01(fmt.Sprintf("schlv%d", a.ID)))
		n.Teaches = key
		n.Title = "Master of a fighting school"
		n.Ambition = "teach someone who'll be better than I was"
		text = fmt.Sprintf("%s has stopped fighting for purses and opened a fighting school at %s, teaching %s.", a.Name, town, styleByKey(key).Name)
	default:
		n.Title = "Innkeeper, once a " + strings.ToLower(n.Title)
		n.Ambition = "keep the best inn on the road"
		text = fmt.Sprintf("%s has put their winnings into an inn at %s and won't be fighting again.", a.Name, town)
	}
	w.realmNews(w.Day(), w.Realm.S(town), 0.25, HGeneral, text)
	w.ChronicleKind(HGeneral, 1, text, a.ID)
}

// retiredIn: the retired fighters who live in a town.
func (w *World) retiredIn(town string) []*Actor {
	var out []*Actor
	for _, id := range w.Fighters {
		a := w.actorByID(id)
		if a != nil && a.NPC != nil && !a.NPC.Dead && a.NPC.Retired != "" && w.homeTown(a) == town {
			out = append(out, a)
		}
	}
	return out
}

// retiredOptions: what you can do with them, in their town.
func (w *World) retiredOptions(g *Game, town string, add func(string, func(*Game) bool), m *JourneyMenu) {
	p := w.Player
	for _, a := range w.retiredIn(town) {
		a := a
		n := a.NPC
		switch n.Retired {
		case retSchool:
			s := styleByKey(n.Teaches)
			if s == nil {
				continue
			}
			add(fmt.Sprintf("Train at %s's fighting school (%s)", firstName(a.Name), s.Name), func(g *Game) bool {
				if n.R(p.ID).Aff < 10 {
					n.R(p.ID).Aff = 10 // a school takes in anyone who walks through the door
				}
				m.msg = g.TakeLesson(a, s)
				return false
			})
		case retInn:
			add(fmt.Sprintf("Stay at %s's inn (4 coins)", firstName(a.Name)), func(g *Game) bool {
				if p.Coins < 4 {
					m.msg = fmt.Sprintf("\"Short? Sleep in the loft, then, and pay me next time.\" %s means it.", firstName(a.Name))
				} else {
					p.Coins -= 4
					a.Coins += 4
					p.P.Needs.Hunger = math.Min(100, p.P.Needs.Hunger+50)
					m.msg = fmt.Sprintf("%s pours your ale and tells the room about the time they fought at Thistledown. A good bed.", firstName(a.Name))
				}
				n.R(p.ID).Fam = math.Min(100, n.R(p.ID).Fam+5)
				g.PassTimeAway(math.Floor(w.Clock/1440)*1440 + 1440 + 7*60)
				return false
			})
		case retFarm:
			add(fmt.Sprintf("Visit %s at the farm", firstName(a.Name)), func(g *Game) bool {
				n.R(p.ID).Aff = math.Min(100, n.R(p.ID).Aff+4)
				m.msg = fmt.Sprintf("%s shows you the barley and the new roof, hands harder now from the plough than ever from the sword. \"Best purse I ever won, this.\"", firstName(a.Name))
				return false
			})
		}
	}
}
