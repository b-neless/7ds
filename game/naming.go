package game

import (
	"fmt"
	"math"
)

// Naming days. Three days after a child is born the family brings the
// little one to the Chapel of the Dawn to be named before the village:
// Brother Aldo at the altar, the parents before him with the child, friends
// and family in the pews. A notice goes up, the crier calls it, and if
// you're close to the family they'll write to ask you. Come, and they
// won't forget it; it's your own child's naming, all the more so.

const (
	namingDelay = 3  // days after the birth
	namingHour  = 14 // two bells in the afternoon
)

// scheduleNaming: set the day, put up the notice, ask the player.
func (w *World) scheduleNaming(child, mother, father *Actor) {
	if child == nil || mother == nil {
		return
	}
	if regionOf(mother) != "" {
		return // the Chapel of the Dawn and its notice board are the valley's: a child out in the realm is named at home among their own
	}
	who := []int{child.ID, mother.ID}
	parents := []*Actor{mother}
	if father != nil {
		who = append(who, father.ID)
		parents = append(parents, father)
	}
	c := &Ceremony{Kind: "naming", Day: w.dayIndex() + namingDelay, Hour: namingHour, Who: who, Guests: w.guestsFor(append([]*Actor{child}, parents...)),
		Names: firstName(child.Name)}
	w.Ceremonies = append(w.Ceremonies, c)
	w.PostNotice(fmt.Sprintf("Day %d: In %d days at two bells, %s and %s will bring little %s to the Chapel of the Dawn to be named. All are welcome.", w.Day(), namingDelay, firstName(mother.Name), firstNameOr(father, "family"), firstName(child.Name)))
	// a letter for a friend of the family (not for the child's own parent)
	p := w.Player
	if p == nil || p.P == nil || father == p {
		return
	}
	var host *Actor
	best := 24.0
	for _, x := range parents {
		if x.NPC != nil && x.NPC.R(p.ID).Aff > best {
			host, best = x, x.NPC.R(p.ID).Aff
		}
	}
	if host == nil {
		return
	}
	m := w.mailFrom(host, "A naming", fmt.Sprintf("Our little one has a name now, and we'd like the village to hear it: %s. Brother Aldo will say the words at the chapel in %d days, at two bells. Come, if you can. It would mean a great deal.", firstName(child.Name), namingDelay))
	m.Day = w.dayIndex()
	w.sendLetter(m)
}

func firstNameOr(a *Actor, or string) string {
	if a == nil {
		return or
	}
	return firstName(a.Name)
}

// planNaming: the family at the altar, the guests in the pews.
func (w *World) planNaming(a *Actor, c *Ceremony) *Activity {
	n := a.NPC
	ch := w.chapel()
	if ch == nil {
		return nil
	}
	until := float64(c.Day)*1440 - float64(w.DayOffset)*1440 + (c.Hour+1.25)*60
	altar := w.objIn(ch, OAltar)
	x, y := ch.Center()
	if altar != nil {
		x, y = altar.X, altar.Y+18
	}
	if c.isWho(a.ID) || n.Role == RolePriest {
		switch {
		case n.Role == RolePriest:
			y -= 14
		case c.Who[0] == a.ID: // the child, between the parents
			y += 4
		case c.Who[1] == a.ID:
			x -= 14
		default:
			x += 14
		}
		act := newAct(ActCeremony, "at a naming", goTo(ch.Map, x, y), useTick(AnIdle, HNone, 80, func(w *World, a *Actor, dm float64) {
			if n.Role == RolePriest {
				a.Dir = DirDown
				if a.BubbleT <= 0 && w.amb().Chance(dm*0.06) {
					a.Say(pickAmb(w, "We name this child "+c.Names+".", "A new thread in the cloth of Thistledown.", "Grow strong, little one, in harvest and in frost.", "Welcome, "+c.Names+"."), 3.5)
				}
				return
			}
			a.Dir = DirUp
			n.Emo.Happy = math.Min(1, n.Emo.Happy+dm*0.01)
			if c.Who[0] != a.ID && w.amb().Chance(dm*0.03) {
				w.Emit(a.Map, PHeart, a.X, a.Y-30, 0, 1, 0)
			}
		}, nil))
		act.Until = until
		return act
	}
	var steps []*Step
	for _, o := range ch.Map.Objects {
		if o.Bld == ch.ID && (o.Kind == OPew || o.Kind == OBench) && o.FreeSpot(SpSit, a) >= 0 {
			steps = append(steps, goObj(o, SpSit))
			break
		}
	}
	if len(steps) == 0 {
		steps = append(steps, goTo(ch.Map, x+w.amb().FRange(-30, 30), y+w.amb().FRange(20, 40)))
	}
	steps = append(steps, useTick(AnSit, HNone, 80, func(w *World, a *Actor, dm float64) {
		n.Needs[NFun] = math.Min(100, n.Needs[NFun]+dm*0.2)
		if a.BubbleT <= 0 && w.amb().Chance(dm*0.01) {
			a.Say(pickAmb(w, "Look at those little hands!", "Got the mother's eyes, that one.", c.Names+". That's a good name.", "Bless them."), 2.5)
		}
	}, nil))
	act := newAct(ActCeremony, "at a naming", steps...)
	act.Until = until
	return act
}
