package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Gestures. Press the gesture key to wave, bow, laugh, cheer, dance, wink
// or make a rude gesture, and the people around you react according to
// who they are, how well they know you and what's going on. A wave to
// friends is waved back; elders, priests and Wardens like a bow; laughter
// is catching among the merry; cheering and dancing belong at festivals,
// weddings and the Kettle of an evening; a wink lands only with an adult
// who's already sweet on you; and a rude gesture is remembered. At a
// funeral, anything but a bow goes down very badly.

type Gesture int

const (
	GWave Gesture = iota
	GBow
	GLaugh
	GCheer
	GDance
	GWink
	GRude
	NumGestures
)

var gestureNames = [NumGestures]string{"Wave", "Bow", "Laugh", "Cheer", "Dance", "Wink", "Rude gesture"}

var gestureAnim = [NumGestures]Anim{AnWave, AnPray, AnTalk, AnWave, AnDance, AnTalk, AnWave}
var gestureDur = [NumGestures]float64{1.4, 1.2, 1.6, 1.4, 4, 0.8, 1.2}
var gestureSay = [NumGestures]string{"", "", "Ha ha ha!", "Hurrah!", "", "*winks*", "*makes a rude gesture*"}

// gestureMood: what's happening around the player.
type gestureMood struct {
	funeral, wedding, festive bool
}

func (w *World) moodAt(p *Actor) gestureMood {
	var m gestureMood
	for _, c := range w.Ceremonies {
		if !c.live(w) {
			continue
		}
		switch c.Kind {
		case "funeral":
			if gx, gy := w.graveOf(c); p.Map == w.Over && dist(p.X, p.Y, gx, gy) < 10*TS {
				m.funeral = true
			}
		case "wedding", "naming":
			if ch := w.chapel(); ch != nil && w.BuildingAt(p.Map, p.X, p.Y) == ch {
				m.wedding = true
			}
		}
	}
	b := w.BuildingAt(p.Map, p.X, p.Y)
	m.festive = w.Festival || w.festivalHours() || b != nil && b.Kind == BTavern && w.Hour() >= 17
	return m
}

// gestureWitnesses: awake people near enough to see.
func (w *World) gestureWitnesses(p *Actor) []*Actor {
	var out []*Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Kind != KNPC || a.Removed || n.Dead || a.Sleeping || a.KO || a.Map != p.Map {
			continue
		}
		if dist(a.X, a.Y, p.X, p.Y) > 6*TS || !w.LineOfSight(a.Map, a.X, a.Y-14, p.X, p.Y-14) {
			continue
		}
		out = append(out, a)
	}
	return out
}

func isChild(a *Actor) bool {
	return a.Sheet != nil && a.Sheet.Look.Child || a.NPC != nil && a.NPC.Role == RoleChild
}

// Gesture performs one and lets the onlookers react. Returns how many
// people reacted.
func (w *World) Gesture(p *Actor, gs Gesture) int {
	p.PlayAnim(gestureAnim[gs], HNone, gestureDur[gs])
	if s := gestureSay[gs]; s != "" {
		p.Say(s, 2)
	}
	mood := w.moodAt(p)
	seen := w.gestureWitnesses(p)
	if gs == GWink {
		// a wink is for one person: the nearest grown-up facing you
		var best *Actor
		bd := 1e9
		for _, a := range seen {
			if isChild(a) {
				continue
			}
			if d := dist(a.X, a.Y, p.X, p.Y); d < bd {
				best, bd = a, d
			}
		}
		seen = seen[:0]
		if best != nil {
			seen = append(seen, best)
		}
	}
	n := 0
	for _, a := range seen {
		if w.reactToGesture(a, p, gs, mood) {
			n++
		}
	}
	return n
}

// reactToGesture: one onlooker's response. Feelings only move once an hour
// per person, so waving at someone all afternoon gets you nowhere.
func (w *World) reactToGesture(a, p *Actor, gs Gesture, mood gestureMood) bool {
	n := a.NPC
	r := n.R(p.ID)
	fresh := w.Clock-n.GestureT > 60 || n.GestureT == 0
	feel := func(aff, respect float64) {
		if !fresh && aff > 0 {
			aff = 0
		}
		if !fresh && respect > 0 {
			respect = 0
		}
		r.Aff = math.Max(-100, math.Min(100, r.Aff+aff))
		r.Respect = math.Max(-100, math.Min(100, r.Respect+respect))
	}
	say := func(lines ...string) {
		if a.BubbleT <= 0 {
			a.Say(pickAmb(w, lines...), 2.5)
		}
	}
	a.FaceToward(p.X, p.Y)
	defer func() { n.GestureT = w.Clock }()
	child := isChild(a)
	elder := n.Role == RoleElder || n.Role == RolePriest || n.Role == RoleWarden
	if mood.funeral && gs != GBow && gs != GWave {
		feel(-10, -8)
		n.Emo.Anger = math.Min(1, n.Emo.Anger+0.3)
		n.Remember(w, MemInsult, p.ID, 0.6, "was disrespectful at a funeral")
		say("Have you no shame? At a funeral!", "Show some respect.", "How dare you. Today of all days.")
		return true
	}
	switch gs {
	case GWave:
		if r.Fam < 10 && !child {
			say("...Hello?", "Do I know you?")
			feel(0, 0)
			r.Fam = math.Min(100, r.Fam+1)
			return true
		}
		a.PlayAnim(AnWave, HNone, 1.2)
		say("Hello!", "Morning!", "Hi there!", "*waves back*")
		feel(1, 0)
	case GBow:
		if child {
			say("Hee! You're funny.", "Are you a knight?")
			feel(1, 0)
			return true
		}
		if mood.funeral {
			feel(2, 3)
			say("Thank you for coming.", "Bless you.")
			return true
		}
		if elder {
			feel(1, 3)
			say("Courteous. I like that.", "Well met.", "And to you.")
		} else {
			feel(0, 1)
			say("Oh! How formal.", "Ha, get up, you daft thing.")
		}
	case GLaugh:
		if n.Emo.Happy > 0.4 || n.Tipsy >= drinkMerry || mood.festive || child {
			a.PlayAnim(AnTalk, HNone, 1.2)
			say("Ha ha!", "Hah! What's funny? Tell me!", "*laughs along*")
			feel(1, 0)
			n.Needs[NFun] = math.Min(100, n.Needs[NFun]+5)
		} else {
			say("What's so funny?", "Are you laughing at me?", "Hm.")
		}
	case GCheer:
		if mood.festive || mood.wedding {
			a.PlayAnim(AnWave, HNone, 1.2)
			say("Hurrah!", "Huzzah!", "Woo!")
			feel(1, 0)
			n.Needs[NFun] = math.Min(100, n.Needs[NFun]+5)
		} else {
			say("What are we cheering?", "...Hurrah? I suppose?")
		}
	case GDance:
		if mood.festive || mood.wedding {
			if n.Emo.Happy > 0.2 || child || n.Tipsy > 0 {
				a.PlayAnim(AnDance, HNone, 3)
				say("Ooh, I love this one!", "Go on then!", "Ha! Look at those feet!")
			}
			feel(1, 0)
			n.Needs[NFun] = math.Min(100, n.Needs[NFun]+8)
		} else {
			say("Are you feeling all right?", "There's no music...", "Er. Lovely.")
			r.Fam = math.Min(100, r.Fam+1)
		}
	case GWink:
		if child {
			return false // never aimed at a child
		}
		sp := w.actorByID(n.Spouse)
		switch {
		case r.Attract >= 20 || r.Romance >= RomCourting:
			feel(2, 0)
			if fresh {
				r.Attract = math.Min(100, r.Attract+3)
			}
			w.Emit(a.Map, PHeart, a.X, a.Y-30, 0, 2, 0)
			say("Oh, stop it.", "*blushes*", "You're terrible. Do it again.")
		case sp != nil && sp != p && !sp.Removed:
			feel(-2, 0)
			say("I'm married, you know.", "My spouse is right over there.")
		default:
			say("Er... something in your eye?", "...Right.")
		}
	case GRude:
		feel(-8, -4)
		n.Emo.Anger = math.Min(1, n.Emo.Anger+0.3)
		n.Remember(w, MemInsult, p.ID, 0.4, "made a rude gesture at me")
		switch {
		case child:
			say("Ooooh! I'm telling!", "You can't do that!")
		case n.Role == RoleWarden:
			say("Watch yourself.", "Do that again and see what happens.")
		default:
			say("Charming.", "Same to you!", "How rude!")
		}
	}
	return true
}

// GestureMenu: pick a gesture.
type GestureMenu struct{ l list }

func (m *GestureMenu) Name() string { return "gesture" }
func (m *GestureMenu) Update(g *Game) bool {
	if g.In.Pressed(e.AGesture) {
		g.In.Consume(e.AGesture)
		return true
	}
	m.l.items = append(m.l.items[:0], gestureNames[:]...)
	snow := g.W.snowy(g.W.Player)
	if snow {
		m.l.items = append(m.l.items, "Throw a snowball")
	}
	m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2+52, 150, 120, 14
	c := m.l.update(g)
	if c == -2 {
		return true
	}
	if c == int(NumGestures) && snow {
		g.W.ThrowSnowball(g.W.Player, nil)
		return true
	}
	if c >= 0 {
		g.W.Gesture(g.W.Player, Gesture(c))
		return true
	}
	return false
}
func (m *GestureMenu) Draw(g *Game, fb *Img) {
	panel(fb, ScreenW/2+40, 128, 144, 18+len(m.l.items)*14+6)
	fb.Text(ScreenW/2+52, 134, "Gesture", uiSel, 1)
	m.l.draw(fb, uiInk)
}
