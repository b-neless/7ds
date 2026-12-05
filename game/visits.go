package game

import (
	"fmt"
	"math"
)

// Visitors. Once you have a house of your own, good friends drop by of an
// evening every so often. They walk over, knock, come in for a while and
// talk, sometimes with something from their kitchen or their trade, and
// you can thank them for coming. If you're out, they leave a note in your
// post box instead.

// Visit is a friend's call, arranged in the morning.
type Visit struct {
	Who     int
	Day     int
	Hour    float64
	Told    bool   `json:",omitempty"` // they've knocked / left a note
	Thanked bool   `json:",omitempty"`
	Gift    ItemID `json:",omitempty"`
}

// visitsDay: perhaps a friend means to call this evening.
func (w *World) visitsDay() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Dead || w.playerHouse() == nil {
		w.Visit = nil
		return
	}
	if v := w.Visit; v != nil && v.Day >= w.dayIndex() {
		return
	}
	w.Visit = nil
	if w.postOnce("visit") > w.today1()-4 || !w.amb().Chance(0.4) {
		return
	}
	var friends []*Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Kind != KNPC || a.Removed || n.Dead || n.Away != "" || n.Role == RoleChild || n.Companion {
			continue
		}
		if r := n.Rel[p.ID]; r != nil && r.Aff >= 50 && w.homeOfSpouse(p) != n.Home {
			friends = append(friends, a)
		}
	}
	if len(friends) == 0 {
		return
	}
	a := friends[w.amb().Intn(len(friends))]
	gift, _ := thanksGift(a.NPC.Role)
	w.Visit = &Visit{Who: a.ID, Day: w.dayIndex(), Hour: 17.5 + w.amb().Float()*2, Gift: gift}
	w.markPost("visit", w.today1())
}

// visitFor: the call this villager should be making now.
func (w *World) visitFor(a *Actor) *Visit {
	v := w.Visit
	if v == nil || v.Who != a.ID || v.Day != w.dayIndex() {
		return nil
	}
	if h := w.Hour(); h < v.Hour || h >= v.Hour+1.5 {
		return nil
	}
	return v
}

// playerAtHome: in their own house right now.
func (w *World) playerAtHome() bool {
	p := w.Player
	b := w.playerHouse()
	return p != nil && b != nil && w.BuildingAt(p.Map, p.X, p.Y) == b
}

// planCall: over to the player's, a knock, then in for a talk.
func (w *World) planCall(a *Actor, v *Visit) *Activity {
	b := w.playerHouse()
	if b == nil {
		return nil
	}
	ox, oy := b.Outside()
	dx, dy := tileCenter(ox, oy+1)
	cx, cy := b.Center()
	until := float64(v.Day-w.DayOffset)*1440 + (v.Hour+1.5)*60
	knock := fxS(func(w *World, a *Actor) bool {
		if w.playerAtHome() {
			a.Say(pickAmb(w, "Knock knock! Only me!", "Hello? Anyone home?", "*knock knock*"), 3)
			if !v.Told {
				w.Toast(firstName(a.Name)+" is at your door.", 0xf0e0b0)
				w.Sound("hit", a)
			}
			v.Told = true
			return true
		}
		// nobody in: a note through the door, and home again
		if !v.Told {
			v.Told = true
			m := w.mailFrom(a, "I called round", pickAmb(w,
				"I came by this evening but you weren't in. Nothing important; I just fancied a chat. Another time!",
				"Knocked, but you were out. I'll catch you in the square.",
				"Came to see your house! You'll have to show me round another day."))
			m.Day = w.dayIndex()
			if v.Gift != INone {
				m.Gift, m.GiftN = v.Gift, 1
			}
			w.sendLetter(m)
		}
		return false // and home again
	})
	act := newAct(ActVisit, "visiting you", goTo(b.Map, dx, dy), knock,
		goTo(b.Map, cx+float64(a.ID%3-1)*14, cy+10),
		useTick(AnTalk, HNone, 90, func(w *World, a *Actor, dm float64) {
			p := w.Player
			if p != nil && p.Map == a.Map {
				a.FaceToward(p.X, p.Y)
			}
			n := a.NPC
			n.Needs[NSocial] = math.Min(100, n.Needs[NSocial]+dm*0.3)
			if a.BubbleT <= 0 && w.amb().Chance(dm*0.04) {
				a.Say(pickAmb(w, "It's cosy, this. You've done well.", "I brought you something. Don't make a fuss.", "Did you hear about the Kettle's new barrel?", "I can't stay long. Well. Maybe one more story."), 3.5)
			}
		}, nil))
	act.Until = until
	return act
}

// ThankVisitor: the player's thanks for the call, and whatever they
// brought.
func (w *World) ThankVisitor(a *Actor) string {
	v := w.Visit
	p := w.Player
	if v == nil || v.Who != a.ID || v.Thanked {
		return ""
	}
	v.Thanked = true
	r := a.NPC.R(p.ID)
	r.Aff = math.Min(100, r.Aff+3)
	a.NPC.Remember(w, MemHelped, p.ID, 0.3, "had me round for the evening")
	msg := pickAmb(w, "Thank YOU. I'll come again, if you'll have me.", "Any time. Next time you come to mine.", "It was lovely. Your house suits you.")
	if v.Gift != INone {
		p.Inv.Add(v.Gift, 1)
		msg += fmt.Sprintf(" (%s leaves you %s.)", firstName(a.Name), aOrAn(Items[v.Gift].Name))
		v.Gift = INone
	}
	return msg
}
