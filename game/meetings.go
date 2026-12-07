package game

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Arranging to meet. In conversation (typed, or spoken aloud) you can ask
// someone to meet you somewhere at a time: "Meet me at the well at noon
// tomorrow", "See you at the Kettle this evening", "Come to my house on
// Fireday at six". They need to know where and when, and they say no if
// they hardly know you, if they're working then, at an unreasonable hour,
// too far off, or if you've already a meeting with them. If they agree,
// they really come: they set off in time, wait there an hour, and greet
// you when you turn up. Stand them up and they'll remember it. If they're
// taken ill or a storm blows up, they don't come, and they'll tell you why
// next time you speak. Ask them round to supper and the old invitation is
// made the same way.

const (
	meetPending = iota
	meetGoing
	meetMet
	meetMissed   // you didn't come
	meetCantCome // they couldn't
)

type Meeting struct {
	Who      int
	Map      string
	X, Y     float64
	Place    string
	Day      int // dayIndex
	Hour     float64
	State    int
	Why      string `json:",omitempty"` // why they couldn't come
	Answered bool   `json:",omitempty"` // they've told you about it since
	Reminded bool   `json:",omitempty"` // you've had the hour's reminder
	Invite   bool   `json:",omitempty"` // they asked you (prefs.go): missing it is a pity, not a broken promise
	What     string `json:",omitempty"` // what they asked you to
	Service  int    `json:",omitempty"` // a move of their power they'll use for you there (threads_talk.go)
	Fee      int    `json:",omitempty"` // what you agreed to pay (0: a favour)
	Served   bool   `json:",omitempty"`
}

// clockOfDay: a dayIndex and hour as the world clock.
func (w *World) clockOfDay(day int, hour float64) float64 {
	return float64(day-w.DayOffset)*1440 + hour*60
}

var numberWords = map[string]int{"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10, "eleven": 11, "twelve": 12}

// parseWhen: a day and an hour from what was said.
func (w *World) parseWhen(u *utter) (int, float64, bool) {
	today := w.dayIndex()
	now := w.Hour()
	day := -1
	switch {
	case u.any("tomorrow", "tomorrow's"):
		day = today + 1
	case u.any("today", "tonight", "this morning", "this afternoon", "this evening", "later"):
		day = today
	}
	for i, d := range WeekDays {
		if u.any(strings.ToLower(d)) {
			ahead := (i - w.WeekDay() + 7) % 7
			if ahead == 0 {
				ahead = 7
			}
			day = today + ahead
		}
	}
	hour := -1.0
	pm, am := u.any("pm", "p.m", "evening", "tonight", "afternoon"), u.any("am", "a.m", "morning")
	for i, word := range u.words {
		if word != "at" || i+1 >= len(u.words) {
			continue
		}
		nx := u.words[i+1]
		nx = strings.TrimSuffix(strings.TrimSuffix(nx, "pm"), "am")
		v, err := strconv.Atoi(nx)
		if err != nil {
			if n, ok := numberWords[nx]; ok {
				v, err = n, nil
			}
		}
		if err == nil && v >= 0 && v <= 23 {
			hour = float64(v)
			if strings.HasSuffix(u.words[i+1], "pm") {
				pm = true
			}
			if strings.HasSuffix(u.words[i+1], "am") {
				am = true
			}
			if i+2 < len(u.words) && u.words[i+2] == "thirty" {
				hour += 0.5
			}
		}
	}
	if hour >= 0 && hour < 12 && (pm || (!am && hour <= 7 && hour >= 1)) {
		hour += 12 // "at six" means the evening
	}
	if hour < 0 {
		switch {
		case u.any("noon", "midday"):
			hour = 12
		case u.any("lunch", "lunchtime"):
			hour = 12.5
		case u.any("dawn", "sunrise", "first light"):
			hour = 6
		case u.any("breakfast"):
			hour = 8
		case u.any("morning"):
			hour = 9
		case u.any("afternoon"):
			hour = 15
		case u.any("supper", "dinner"):
			hour = 18.5
		case u.any("dusk", "sunset", "evening"):
			hour = 18
		case u.any("tonight", "night"):
			hour = 20
		}
	}
	if hour < 0 {
		return 0, 0, false
	}
	if day < 0 {
		day = today
		if hour <= now+0.3 {
			day = today + 1 // that time's gone today: tomorrow, then
		}
	}
	return day, hour, true
}

// parseWhere: somewhere both of you know.
func (w *World) parseWhere(u *utter) (string, *Map, float64, float64, bool) {
	p := w.Player
	if u.any("my house", "my home", "my place", "my cottage", "round mine", "come round", "come over") {
		if b := w.playerHouse(); b != nil {
			ox, oy := b.Outside()
			x, y := tileCenter(ox, oy+1)
			return "your house", b.Map, x, y, true
		}
	}
	if u.any("here", "right here", "this spot") && p.Map != nil {
		return w.placeName(p.X, p.Y), p.Map, p.X, p.Y, true
	}
	if name, x, y, ok := w.placeQuery(u); ok {
		return name, w.Over, x, y, true
	}
	return "", nil, 0, 0, false
}

// meetingWith: a meeting not yet past with this person.
func (w *World) meetingWith(id int) *Meeting {
	for _, m := range w.Meetings {
		if m.Who == id && (m.State == meetPending || m.State == meetGoing) {
			return m
		}
	}
	return nil
}

// ArrangeMeeting: asked to meet. The answer, said aloud.
func (w *World) ArrangeMeeting(npc *Actor, u *utter) string {
	p := w.Player
	n := npc.NPC
	r := n.R(p.ID)
	if n.Role == RoleChild || w.AgeOf(npc) < 16 {
		return "I'd have to ask at home first."
	}
	if r.Fam < 10 || r.Aff < 5 {
		return pickAmb(w, "I hardly know you.", "Meet you? I don't think so.")
	}
	if m := w.meetingWith(npc.ID); m != nil {
		return fmt.Sprintf("We're already meeting at %s, %s.", m.Place, w.whenWords(m.Day, m.Hour))
	}
	day, hour, okWhen := w.parseWhen(u)
	place, mp, x, y, okWhere := w.parseWhere(u)
	switch {
	case !okWhen && !okWhere:
		return "Where, and when?"
	case !okWhen:
		return "When, though?"
	case !okWhere:
		return "Where, though?"
	}
	at := w.clockOfDay(day, hour)
	close := n.Spouse == p.ID || r.Attract > 40
	switch {
	case at < w.Clock+20:
		return "That's a bit soon. I couldn't get there."
	case day > w.dayIndex()+7:
		return "That's a long way off. Ask me nearer the time."
	case (hour >= 22 || hour < 6) && !close:
		return "At that hour? No."
	case n.Work != nil && n.BlockAt(hour) == ActWork && (day-w.DayOffset)%7 != 6 && n.Role != RoleNone:
		return "I'm working then. Some other time?"
	}
	w.Meetings = append(w.Meetings, &Meeting{Who: npc.ID, Map: mp.ID, X: x, Y: y, Place: place, Day: day, Hour: hour})
	r.Aff = math.Min(100, r.Aff+0.5)
	return pickAmb(w, "Right you are: ", "All right. ", "I'll be there: ") + place + ", " + w.whenWords(day, hour) + "."
}

// whenWords: "tomorrow at noon", "on Fireday at six in the evening".
func (w *World) whenWords(day int, hour float64) string {
	d := ""
	switch day - w.dayIndex() {
	case 0:
		d = "today"
	case 1:
		d = "tomorrow"
	default:
		d = "on " + WeekDays[(w.WeekDay()+day-w.dayIndex())%7]
	}
	h := int(hour)
	switch {
	case h == 12 && hour-float64(h) < 0.25:
		return d + " at noon"
	case h < 12:
		return fmt.Sprintf("%s at %d in the morning", d, max(h, 1))
	case h < 17:
		return fmt.Sprintf("%s at %d in the afternoon", d, h-12)
	}
	return fmt.Sprintf("%s at %d in the evening", d, h-12)
}

// meetingsTick: each minute, set off in good time, or find you can't.
func (w *World) meetingsTick() {
	keep := w.Meetings[:0]
	for _, m := range w.Meetings {
		a := w.actorByID(m.Who)
		start := w.clockOfDay(m.Day, m.Hour)
		if a == nil || a.NPC == nil || a.NPC.Dead {
			continue // gone
		}
		if m.State == meetPending && !m.Reminded && w.Clock >= start-60 && w.Clock < start {
			m.Reminded = true
			w.Toast(fmt.Sprintf("In an hour you're to meet %s at %s.", firstName(a.Name), m.Place), 0xf0e0a0)
		}
		switch m.State {
		case meetPending:
			if w.Clock >= start-40 {
				switch {
				case a.NPC.Sick.bedridden() || a.NPC.Injured:
					m.State, m.Why = meetCantCome, "I was laid up ill"
				case w.Weather.Kind == WStorm && m.Map == w.Over.ID:
					m.State, m.Why = meetCantCome, "that storm blew up and I wasn't going out in it"
				case a.NPC.Away != "" || a.Removed:
					m.State, m.Why = meetCantCome, "I was away"
				case a.NPC.Act != nil && !a.NPC.Act.Interruptible:
					// caught up in something; try again next minute, till it's too late
					if w.Clock > start+20 {
						m.State, m.Why = meetCantCome, "something came up that I couldn't leave"
					}
				default:
					m.State = meetGoing
					w.SetActivity(a, w.planMeeting(a, m))
				}
			}
		case meetGoing:
			if w.Clock > start+70 {
				m.State = meetMissed
				if m.Invite {
					w.invitationMissed(a)
				} else {
					a.NPC.R(w.Player.ID).Aff -= 6
					a.NPC.Remember(w, MemBrokenPromise, w.Player.ID, -0.5, "stood me up at "+m.Place)
				}
			}
		}
		// keep a finished meeting a few days, for them to mention
		if m.State >= meetMet && w.Clock > start+3*1440 {
			continue
		}
		keep = append(keep, m)
	}
	w.Meetings = keep
}

// planMeeting: there in good time, and wait an hour.
func (w *World) planMeeting(a *Actor, m *Meeting) *Activity {
	mp := w.Maps[m.Map]
	if mp == nil {
		mp = w.Over
	}
	start := w.clockOfDay(m.Day, m.Hour)
	act := newAct(ActVisit, "meeting "+firstName(w.Player.Name)+" at "+m.Place, goTo(mp, m.X, m.Y),
		useTick(AnIdle, HNone, 90, func(w *World, a *Actor, dm float64) {
			p := w.Player
			if p == nil || p.Map != a.Map || dist(p.X, p.Y, a.X, a.Y) > 3*TS {
				return
			}
			a.FaceToward(p.X, p.Y)
			if m.State == meetGoing {
				m.State = meetMet
				r := a.NPC.R(p.ID)
				r.Aff = math.Min(100, r.Aff+3)
				a.NPC.Needs[NSocial] = math.Min(100, a.NPC.Needs[NSocial]+20)
				a.Say(pickAmb(w, "There you are!", "You came! Good.", "Right on time.", "Ah, I was hoping you'd come."), 3.5)
				w.Toast(firstName(a.Name)+" is here to meet you.", 0xf0e0b0)
			}
			if m.State == meetMet && m.Service > 0 && !m.Served && a.Cb.MoveCD[m.Service-1] <= 0 {
				// what they came to do, as soon as it's ready (threads_talk.go)
				m.Served = true
				w.Toast(firstName(a.Name)+": "+w.askService(a, m.Service, m.Fee, m.Fee == 0, nil), 0xf0e0b0)
			}
		}, nil))
	act.Until = start + 70
	act.Interruptible = false
	return act
}

// meetingApology: what they say about a meeting since it happened, once.
func (w *World) meetingNews(npc *Actor) string {
	for _, m := range w.Meetings {
		if m.Who != npc.ID || m.Answered {
			continue
		}
		switch m.State {
		case meetCantCome:
			m.Answered = true
			return "Sorry I didn't make it to " + m.Place + ". " + capFirst(m.Why) + "."
		case meetMissed:
			m.Answered = true
			if m.Invite {
				return "You didn't make it to " + m.What + ". Never mind; another time."
			}
			return "I waited at " + m.Place + " an hour for you. You never came."
		}
	}
	return ""
}
