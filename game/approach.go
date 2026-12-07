package game

import (
	"math"
	"strings"
)

// People come up to you. Until now the village waited for you to speak
// first; now, now and then, someone walks over: a friend who hasn't seen
// you today comes to say hello (and a close one may press a little
// something on you), someone who needs a hand comes to ask, and a child
// who's heard of you comes to stare. They say their piece as they arrive;
// talk to them if you like. Never more than one at a time, each of them
// once a day at most, and nobody bothers you while you're busy, running,
// fighting, hiding or in trouble with the Wardens.

const approachLabel = "coming over to you"

type approachWhy int

const (
	whyNone approachWhy = iota
	whyFriend
	whyRequest
	whyChild
	whyGift
	whyMagic // an awakened villager who saw you use yours (threads_talk.go)
	whyFarewell
	whyWelcome // your family's moving: old neighbours and new (family_move.go)
)

// playerApproachable: you're somewhere and doing something people might
// walk up to.
func (w *World) playerApproachable() bool {
	p := w.Player
	if p == nil || p.P == nil || p.KO || p.Sleeping || p.Riding != nil || p.InBoat != nil || p.Swimming || p.P.Sneaking {
		return false
	}
	if w.Crime.Pursuing || w.Crime.Stars() > 0 || p.Cb.SinceHit < 30 {
		return false
	}
	for _, b := range w.Actors {
		if b.Mon != nil && !b.Removed && b.Map == p.Map && dist(b.X, b.Y, p.X, p.Y) < 14*TS {
			return false
		}
	}
	return true
}

// approachReason: why this person would come over now, if at all.
func (w *World) approachReason(a *Actor) approachWhy {
	n := a.NPC
	p := w.Player
	if n == nil || n.Approached == w.today1() || a.Sleeping || a.Talking != nil || !a.Alive() || n.Dead || n.Companion {
		return whyNone
	}
	if n.Act != nil && n.Act.Kind != ActIdle && n.Act.Kind != ActLeisure && n.Act.Kind != ActStroll && n.Act.Kind != ActWander && n.Act.Kind != ActRelax && n.Act.Kind != ActSocial && n.Act.Kind != ActPlay {
		return whyNone
	}
	if n.Act != nil && !n.Act.Interruptible {
		return whyNone
	}
	r := n.R(p.ID)
	if r.Aff < -10 {
		return whyNone
	}
	if why := w.movingGreeting(a); why != whyNone {
		return why
	}
	if q := n.Quest; q != nil && q.State == QOffered && r.Aff > -5 {
		return whyRequest
	}
	if isChild(a) {
		if r.Fam < 20 && (w.fameTotal() > 15 || p.P.Equip[SlotCloak] == IWardenCloak) {
			return whyChild
		}
		return whyNone
	}
	if n.Magic.Awake && n.Magic.SawYourMagic && !n.Magic.SpokeOfMagic {
		return whyMagic
	}
	if r.Aff > 70 && (n.GiftedDay == 0 || w.today1()-n.GiftedDay >= 7) && len(n.Likes) > 0 {
		return whyGift
	}
	if r.Aff > 40 && r.Fam > 25 && w.today1()-n.Greeted1 >= 1 {
		return whyFriend
	}
	return whyNone
}

// approachTick: once a game minute, maybe someone comes over.
func (w *World) approachTick() {
	if w.approachCool > 0 {
		w.approachCool--
		return
	}
	if !w.playerApproachable() {
		return
	}
	p := w.Player
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == approachLabel && !a.NPC.Act.Done {
			return // someone's already on their way
		}
	}
	var best *Actor
	var bw approachWhy
	bd := 12.0 * TS
	for _, a := range w.Actors {
		if a.Map != p.Map || a.NPC == nil {
			continue
		}
		d := dist(a.X, a.Y, p.X, p.Y)
		if d > bd || d < 2*TS {
			continue
		}
		// indoors, only people in the same room
		if w.BuildingAt(a.Map, a.X, a.Y) != w.BuildingAt(p.Map, p.X, p.Y) {
			continue
		}
		if why := w.approachReason(a); why != whyNone {
			best, bw, bd = a, why, d
		}
	}
	if best == nil || !w.amb().Chance(0.25) {
		return
	}
	best.NPC.Approached = w.today1()
	w.SetActivity(best, w.planApproach(best, bw))
	w.approachCool = 10
}

// planApproach: walk up to the player and say it.
func (w *World) planApproach(a *Actor, why approachWhy) *Activity {
	p := w.Player
	act := newAct(ActApproach, approachLabel, &Step{Kind: SFollow, Who: p, Dur: 6, Fx: func(w *World, a *Actor) bool {
		w.arriveWith(a, why)
		return true
	}}, waitS(1.5))
	act.Until = w.Clock + 8
	return act
}

// arriveWith: what they say (and do) when they reach you.
func (w *World) arriveWith(a *Actor, why approachWhy) {
	p := w.Player
	n := a.NPC
	r := n.R(p.ID)
	name := firstName(p.Name)
	line := ""
	switch why {
	case whyRequest:
		line = pickAmb(w, "Have you a moment? I could use a hand with something.", "Oh good, it's you. I need a favour, if you're willing.", name+"! Just the person. Can I ask you something?")
		w.Toast(firstName(a.Name)+" would like a word.", 0xf0e0a0)
	case whyMagic:
		line = w.fellowPractitioner(a)
	case whyFarewell, whyWelcome:
		line = w.movingWords(a, why)
	case whyChild:
		line = pickAmb(w, "Are you the one everyone's talking about?", "Is it true you fought a wolf? Did it bite you?", "Can I see your sword? Just for a second?", "My nan says you're a hero. Are you?")
		r.Fam = math.Min(100, r.Fam+3)
	case whyGift:
		n.GiftedDay = w.today1()
		line = pickAmb(w, "I saw this and thought of you. Go on, take it.", "Here, I've a spare. You'd do the same for me.", "For you. No, I insist.")
		if !w.carvingGift(a) { // a little one of the animal you love, if they know it
			id := w.giftFor(a, n.Likes[w.amb().Intn(len(n.Likes))]) // what they know you love, if they know
			p.Inv.Add(id, 1)
			w.Toast(firstName(a.Name)+" gives you "+aOrAn(strings.ToLower(Items[id].Name))+".", 0xffe0c0)
		}
		w.Emit(a.Map, PHeart, a.X, a.Y-30, 10, 3, 0xff7090)
	default:
		line = w.friendGreeting(a)
		n.Greeted1 = w.today1()
		r.Fam = math.Min(100, r.Fam+1)
	}
	a.Say(strings.ReplaceAll(line, "{p}", name), 4)
	p.FaceToward(a.X, a.Y)
}

// newsToShare: the freshest, juiciest thing they know from the last two
// days that isn't about you.
func (w *World) newsToShare(a *Actor) *Event {
	n := a.NPC
	p := w.Player
	var best *Event
	bs := 0.2
	for _, ev := range w.Events {
		if ev.Text == "" || !n.Knows[ev.ID] || ev.Who == p.ID || ev.Victim == p.ID || w.Day()-ev.Day > 2 {
			continue
		}
		if ev.Crime && ev.Who == a.ID {
			continue // nobody brags of their own crimes
		}
		if s := ev.Sal * math.Pow(0.75, float64(w.Day()-ev.Day)); s > bs {
			bs, best = s, ev
		}
	}
	return best
}

// friendGreeting: a friend's hello, with whatever's on their mind.
func (w *World) friendGreeting(a *Actor) string {
	p := w.Player
	name := firstName(p.Name)
	if ev := w.newsToShare(a); ev != nil && w.amb().Chance(0.5) {
		return "Hello, " + name + "! Did you hear? " + ev.Text
	}
	switch {
	case w.Hour() < 12:
		return pickAmb(w, "Morning, "+name+"! Sleep well?", "There you are! Fine morning for it.", "Morning! Off anywhere nice?")
	case w.Hour() < 18:
		return pickAmb(w, "Afternoon, "+name+"! How's the day treating you?", "Thought that was you! Keeping well?", "Hello again, you.")
	}
	return pickAmb(w, "Evening, "+name+". Long day?", "Out late, aren't you? Mind how you go.", "Evening! Coming to the Kettle?")
}
