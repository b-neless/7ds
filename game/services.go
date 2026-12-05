package game

import (
	"fmt"
	"strings"
)

// Arrangements: paying villagers to do things for you. Once you have a
// house you can come to an arrangement with the woodcutter (a stack of
// firewood every week), the baker (a fresh loaf every morning) or the
// farmer (your garden watered every day). Each is paid weekly, on the
// first day of the week, from your purse or else the bank; if you can't
// pay, the arrangement lapses and they write to say so. Deliveries come
// by the post.

type serviceDef struct {
	Key    string
	Role   Role
	Price  int // per week
	Offer  string
	Cancel string
}

var serviceDefs = []serviceDef{
	{"firewood", RoleWoodcutter, 10, "a stack of firewood every week", "the firewood"},
	{"bread", RoleBaker, 8, "a fresh loaf every morning", "the bread"},
	{"watering", RoleFarmer, 5, "your garden watered every day", "the watering"},
}

// Service is an arrangement you've made.
type Service struct {
	Key string
	Who int
}

func serviceDefFor(key string) *serviceDef {
	for i := range serviceDefs {
		if serviceDefs[i].Key == key {
			return &serviceDefs[i]
		}
	}
	return nil
}

func (pd *PlayerData) hasService(key string) *Service {
	for i := range pd.Services {
		if pd.Services[i].Key == key {
			return &pd.Services[i]
		}
	}
	return nil
}

// serviceOptions: what this villager could do for you, or stop doing.
func (w *World) serviceOptions(npc *Actor) []wheelOpt {
	p := w.Player
	var o []wheelOpt
	if w.playerHouse() == nil || npc.NPC == nil {
		return nil
	}
	for i := range serviceDefs {
		d := &serviceDefs[i]
		if npc.NPC.Role != d.Role {
			continue
		}
		if s := p.P.hasService(d.Key); s != nil && s.Who == npc.ID {
			o = append(o, wheelOpt{"Stop " + d.Cancel, func() string { return w.StopService(npc, d.Key) }})
		} else if s == nil {
			o = append(o, wheelOpt{fmt.Sprintf("Arrange %s (%d gold a week)", d.Offer, d.Price), func() string { return w.ArrangeService(npc, d.Key) }})
		}
	}
	return o
}

// ArrangeService: the first week's paid up front.
func (w *World) ArrangeService(npc *Actor, key string) string {
	p := w.Player
	d := serviceDefFor(key)
	if d == nil || p.P.hasService(key) != nil {
		return ""
	}
	if npc.NPC.R(p.ID).Aff < -10 {
		return "I'll not be working for you."
	}
	if !w.payFor(d.Price) {
		return fmt.Sprintf("It's %d gold a week, first week up front. Come back when you have it.", d.Price)
	}
	npc.Coins += d.Price
	p.P.Services = append(p.P.Services, Service{Key: key, Who: npc.ID})
	return pickAmb(w, "Done. You'll not have to think about it.", "Right you are. Leave it to me.", "A pleasure doing business.")
}

// StopService: no hard feelings.
func (w *World) StopService(npc *Actor, key string) string {
	pd := w.Player.P
	for i, s := range pd.Services {
		if s.Key == key {
			pd.Services = append(pd.Services[:i], pd.Services[i+1:]...)
			return "As you like. Just say if you want it again."
		}
	}
	return ""
}

// payFor takes money from the purse, or the bank if the purse is short.
func (w *World) payFor(n int) bool {
	p := w.Player
	switch {
	case p.Coins >= n:
		p.Coins -= n
	case p.P.Bank >= n:
		p.P.Bank -= n
	default:
		return false
	}
	return true
}

// servicesDay: weekly payments and the day's work.
func (w *World) servicesDay() {
	p := w.Player
	if p == nil || p.P == nil || len(p.P.Services) == 0 {
		return
	}
	pd := p.P
	keep := pd.Services[:0]
	for _, s := range pd.Services {
		d := serviceDefFor(s.Key)
		who := w.actorByID(s.Who)
		if d == nil || who == nil || who.NPC == nil || who.NPC.Dead || who.Removed || w.playerHouse() == nil {
			continue
		}
		if w.WeekDay() == 0 {
			if !w.payFor(d.Price) {
				m := w.mailFrom(who, "Our arrangement", fmt.Sprintf("You couldn't pay this week, so I'll stop %s for now. Settle up any time and we'll start again.", strings.TrimPrefix(d.Offer, "a ")))
				m.Day = w.dayIndex()
				w.sendLetter(m)
				continue
			}
			who.Coins += d.Price
		}
		switch s.Key {
		case "firewood":
			if w.WeekDay() == 0 {
				m := w.mailFrom(who, "Your firewood", "Stacked and split, as agreed.")
				m.Day, m.Gift, m.GiftN = w.dayIndex(), IFirewood, 6
				w.sendLetter(m)
			}
		case "bread":
			m := w.mailFrom(who, "Your loaf", pickAmb(w, "Still warm.", "Fresh this morning.", "Don't let it go stale."))
			m.Day, m.Gift, m.GiftN = w.dayIndex(), IBread, 1
			w.sendLetter(m)
		case "watering":
			for _, mp := range w.MapList {
				for _, o := range mp.Objects {
					if o.Kind == OCrop && o.Planted && o.Owner == p && !o.Hidden {
						o.Lit = true
					}
				}
			}
		}
		keep = append(keep, s)
	}
	pd.Services = keep
}
