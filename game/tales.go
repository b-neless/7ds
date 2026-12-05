package game

import (
	"math"
	"strings"
)

// Tales by the fire. On autumn and winter evenings, once the Kettle's
// filled up, the oldest of the regulars by the hearth calls for quiet and
// tells a story from the valley's long past. Folk drift over to listen
// (it cheers them), and if you're by the fire you hear it too: the tale
// goes into what you know of the world's history.

const (
	taleFrom = 19.0
	taleTo   = 21.5
)

// taleTick: once an evening, someone tells a tale.
func (w *World) taleTick() {
	s, h := w.Season(), w.Hour()
	if s < 2 || h < taleFrom || h >= taleTo || w.taleDay == w.today1() {
		return
	}
	inn := w.BuildingByKind(BTavern)
	if inn == nil {
		return
	}
	hearth := w.objIn(inn, OHearth)
	if hearth == nil {
		return
	}
	var teller *Actor
	n := 0
	for _, a := range w.Actors {
		nn := a.NPC
		if nn == nil || a.Removed || nn.Dead || a.Sleeping || isChild(a) || w.BuildingAt(a.Map, a.X, a.Y) != inn {
			continue
		}
		n++
		switch nn.Role {
		case RoleInnkeeper, RoleCook, RoleBard:
			continue // busy
		}
		if c := nn.Act; c != nil && !c.Interruptible {
			continue
		}
		if teller == nil || nn.Born < teller.NPC.Born {
			teller = a
		}
	}
	if teller == nil || n < 3 {
		return // not enough of a crowd yet
	}
	h0 := w.LoreFor(w.Player)
	if h0 == nil {
		return
	}
	w.taleDay = w.today1()
	w.SetActivity(teller, w.planTale(teller, hearth, h0))
}

// taleBits: a history entry told aloud, in bubble-sized pieces.
func taleBits(text string) []string {
	words := strings.Fields(text)
	var out []string
	cur := ""
	for _, wd := range words {
		if len(cur)+len(wd)+1 > 60 && cur != "" {
			out = append(out, cur)
			cur = ""
		}
		if cur != "" {
			cur += " "
		}
		cur += wd
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

func (w *World) planTale(a *Actor, hearth *Object, h *HistEntry) *Activity {
	x, y := hearth.X+w.Rng.FRange(-20, 20), hearth.Y+30
	say := func(t string) *Step {
		return &Step{Kind: SFx, Fx: func(w *World, a *Actor) bool {
			a.Say(t, 5)
			return true
		}}
	}
	st := []*Step{goTo(hearth.Map, x, y), {Kind: SFace, X: x, Y: y + 40},
		say(pickStr(w, "Settle down, settle down. I'll tell you one my grandmother told me.", "Gather round. Here's an old one.", "Quiet, now. You'll like this one.")), waitS(4)}
	for _, b := range taleBits("Long ago... " + h.Text) {
		st = append(st, say(b), waitS(5))
	}
	st = append(st, say(pickStr(w, "...and that's how it was. Or so they say.", "...and they still tell it, up and down the valley.")), waitS(3),
		&Step{Kind: SFx, Fx: func(w *World, a *Actor) bool {
			w.heardTale(a, h)
			return true
		}})
	act := newAct(ActSocial, "telling a tale by the fire", st...)
	act.Interruptible = false
	act.Until = w.Clock + 80
	return act
}

// heardTale: the room's been listening.
func (w *World) heardTale(teller *Actor, h *HistEntry) {
	for _, b := range w.Actors {
		if b.NPC != nil && b != teller && b.Map == teller.Map && dist(b.X, b.Y, teller.X, teller.Y) < 6*TS {
			b.NPC.Needs[NFun] = math.Min(100, b.NPC.Needs[NFun]+15)
		}
	}
	p := w.Player
	if p == nil || p.P == nil || p.Map != teller.Map || dist(p.X, p.Y, teller.X, teller.Y) > 7*TS {
		return
	}
	if p.P.Lore[h.Text] {
		return
	}
	p.P.LearnLore(h)
	w.Toast("You heard a tale of the old days (your chronicle has it now).", 0xe8d8a8)
}
