package game

import (
	"fmt"
	"math"
)

// Waiting. Sit on a bench, a chair or by a fire and press to interact
// again to let the time go by: an hour, till noon, till evening or till
// morning. The world carries on around you (people come and go, your
// hunger and thirst keep up), but you don't rest the way you would in a
// bed. Not with enemies about, and not with the Wardens after you.

// seatedOn: you're sitting on this (not lying on it).
func (w *World) seatedOn(a *Actor, o *Object) bool {
	if a == nil || a.Seat != o || a.SeatSpot < 0 || a.SeatSpot >= len(o.Spots) {
		return false
	}
	return o.Spots[a.SeatSpot].Kind == SpSit
}

// waitDanger: why you can't sit out the time here, if you can't.
func (w *World) waitDanger(a *Actor) string {
	if w.Crime.Pursuing {
		return "Not with the Wardens after you."
	}
	for _, b := range w.Actors {
		if b.Removed || b.KO || b.Map != a.Map || dist(a.X, a.Y, b.X, b.Y) > 12*TS {
			continue
		}
		if b.Mon != nil || b.Kind == KBandit || b.Wild != nil && b.Wild.chargeT > 0 {
			return "You can't sit idle with danger this close."
		}
	}
	if br := w.Brawl; br != nil {
		if b := w.BuildingAt(a.Map, a.X, a.Y); b != nil && b.ID == br.Bld {
			return "Not in the middle of a brawl."
		}
	}
	return ""
}

type waitOpt struct {
	label string
	to    float64 // clock time
}

// waitOptions: how long you might sit, from now.
func (w *World) waitOptions() []waitOpt {
	day := math.Floor(w.Clock / 1440)
	h := w.Hour()
	at := func(hour float64) float64 {
		t := day*1440 + hour*60
		if t <= w.Clock+30 {
			t += 1440
		}
		return t
	}
	opts := []waitOpt{{"Wait an hour", w.Clock + 60}}
	if h < 11 || h >= 20 {
		opts = append(opts, waitOpt{"Wait until noon", at(12)})
	}
	if h < 17 {
		opts = append(opts, waitOpt{"Wait until evening", at(18)})
	}
	if h >= 15 || h < 5 {
		opts = append(opts, waitOpt{"Wait until morning", at(6)})
	}
	return opts
}

type WaitMenu struct {
	Seat *Object
	l    list
	opts []waitOpt
}

func (m *WaitMenu) Name() string { return "wait" }

func (m *WaitMenu) Update(g *Game) bool {
	w := g.W
	a := w.Player
	if !w.seatedOn(a, m.Seat) {
		return true
	}
	m.opts = w.waitOptions()
	m.l.items = m.l.items[:0]
	for _, o := range m.opts {
		m.l.items = append(m.l.items, o.label)
	}
	m.l.items = append(m.l.items, "Never mind")
	m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-80, 160, 180, 16
	c := m.l.update(g)
	if c == -2 || c == len(m.opts) {
		return true
	}
	if c < 0 {
		return false
	}
	if why := w.waitDanger(a); why != "" {
		w.Toast(why, 0xffc0a0)
		return true
	}
	g.SkipTime(m.opts[c].to, "You sit and let the time go by...", func() {
		w.Toast(fmt.Sprintf("You stretch and look about. %s, %s.", w.TimeString(), WeekDays[w.WeekDay()]), 0xe0e0c0)
	})
	return true
}

func (m *WaitMenu) Draw(g *Game, fb *Img) {
	h := 32 + 16*len(m.l.items)
	panel(fb, ScreenW/2-96, 130, 200, h)
	fb.Text(ScreenW/2-84, 140, "Sit a while? It's "+g.W.TimeString()+".", uiInk, 1)
	m.l.draw(fb, uiInk)
}
