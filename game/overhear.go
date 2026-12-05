package game

import (
	"fmt"
	"math"
)

// Overhearing, and the rumours you've picked up. Villagers gossip with
// each other all day; stand near enough while they do (nearer still if
// you're not sneaking) and you hear it too, in the teller's own words,
// which may not be quite what happened. If it's you they're talking
// about, you'll want to know. Linger right at their elbow, plainly
// listening, and you may get a look and a "Do you mind?".
// Everything you're told or overhear goes on the Rumours page of the
// journal, with how you came by it.

const (
	overhearRange = 4.5 // tiles
	sneakRange    = 6.0
	maxRumours    = 60
)

// RumourNote: a piece of news as it reached you.
type RumourNote struct {
	Ev   int
	Day  int
	Text string
	How  string
}

// noteRumour puts what you heard in the journal.
func (w *World) noteRumour(ev *Event, text, how string) {
	pd := w.Player.P
	for _, r := range pd.Rumours {
		if r.Ev == ev.ID {
			return
		}
	}
	pd.Rumours = append(pd.Rumours, RumourNote{Ev: ev.ID, Day: w.Day(), Text: text, How: how})
	if len(pd.Rumours) > maxRumours {
		pd.Rumours = pd.Rumours[len(pd.Rumours)-maxRumours:]
	}
}

// overhear: a gossiping pair has just finished; were you near enough to
// catch it?
func (w *World) overhear(c *Conv) {
	p := w.Player
	if c.Ev == nil || p == nil || p.P == nil || p.Sleeping || p.KO || p.Map != c.A.Map || c.A == p || c.B == p {
		return
	}
	if w.BuildingAt(p.Map, p.X, p.Y) != w.BuildingAt(c.A.Map, c.A.X, c.A.Y) {
		return // walls between
	}
	rad := overhearRange * TS
	if p.P.Sneaking {
		rad = sneakRange * TS
	}
	d := math.Min(dist(p.X, p.Y, c.A.X, c.A.Y), dist(p.X, p.Y, c.B.X, c.B.Y))
	if d > rad {
		return
	}
	pd := p.P
	if pd.Heard == nil {
		pd.Heard = map[int]bool{}
	}
	if !pd.Heard[c.Ev.ID] {
		pd.Heard[c.Ev.ID] = true
		text := c.EvText
		if text == "" {
			text = w.eventText(c.Ev, c.A)
		}
		w.noteRumour(c.Ev, text, fmt.Sprintf("Overheard %s telling %s", firstName(c.A.Name), firstName(c.B.Name)))
		if c.Ev.Who == p.ID {
			w.Toast(fmt.Sprintf("You overhear %s talking about you: \"%s\"", firstName(c.A.Name), text), 0xffd080)
		} else {
			w.Toast(fmt.Sprintf("You overhear %s: \"%s\"", firstName(c.A.Name), text), 0xd0c8b0)
		}
	}
	// right at their elbow, not even pretending
	if d < 1.8*TS && !pd.Sneaking && w.LineOfSight(p.Map, c.A.X, c.A.Y-14, p.X, p.Y-14) && w.Rng.Chance(0.5) {
		c.A.Say(pickStr(w, "Do you mind? This is private.", "Can we help you?", "Ears like a hare, that one."), 2.8)
		for _, x := range []*Actor{c.A, c.B} {
			r := x.NPC.R(p.ID)
			r.Aff = math.Max(-100, r.Aff-1)
		}
	}
}
