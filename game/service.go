package game

import (
	"math"
)

// The Restday service. Every Restday morning Brother Aldo rings the bell
// at a quarter past nine and the village walks up to the Chapel of the
// Dawn: the pews fill, the rest stand at the back, and Aldo speaks from
// the altar about what's on the valley's mind (the flood, the harvest,
// the long nights, the ones they've lost). The pious nearly always come;
// the rest most weeks. Be there for it (in a pew if you come early, at
// the back if not) and you come away steadier (a little resolve), and
// Aldo notices who was there.

const (
	serviceBell  = 9.25
	serviceStart = 9.5
	serviceEnd   = 10.5
)

// serviceTime: the bell's rung and the service is on (or about to be).
func (w *World) serviceTime() bool {
	h := w.Hour()
	return w.IsRestDay() && h >= serviceBell && h < serviceEnd
}

// goesToService: this villager will be at the chapel this Restday.
func (w *World) goesToService(a *Actor) bool {
	n := a.NPC
	if n == nil || n.Dead || n.Companion || n.Sick.bedridden() || n.Injured || n.Role == RolePriest {
		return false
	}
	switch n.Role {
	case RoleInnkeeper, RoleCook:
		return false // the Kettle's breakfasts don't make themselves
	case RoleWarden:
		if n.BlockAt(w.Hour()) == ActWork {
			return false // someone has to keep the peace
		}
	}
	if !w.attendsChapel(a) {
		return false // another faith, or none (religion.go)
	}
	week := w.Day() / 7
	if n.Devotion > 0.6 {
		return (a.ID+week)%10 != 0 // nearly always
	}
	if n.Devotion < 0.35 {
		return (a.ID+week)%2 == 0 // every other week
	}
	return (a.ID+week)%4 != 0 // most weeks
}

// planService: up to the chapel, a pew if there's one free, else the back.
func (w *World) planService(a *Actor) *Activity {
	ch := w.BuildingByKind(BChapel)
	if ch == nil || !w.serviceTime() || !w.goesToService(a) {
		return nil
	}
	var st []*Step
	seated := false
	for _, o := range ch.Map.Objects {
		if o.Kind == OPew && o.Bld == ch.ID {
			if i := o.FreeSpot(SpSit, a); i >= 0 {
				st = append(st, &Step{Kind: SGoObj, Obj: o, Spot: i, SpotK: SpSit})
				seated = true
				break
			}
		}
	}
	if !seated {
		x, y := w.insidePoint(ch)
		st = append(st, goTo(ch.Map, x, y))
	}
	st = append(st, useTick(AnPray, HNone, 70, func(w *World, a *Actor, dm float64) {
		a.NPC.Emo.Sad = math.Max(0, a.NPC.Emo.Sad-dm*0.002)
	}, nil))
	act := newAct(ActPray, "at the Restday service", st...)
	act.Until = float64(int(w.Clock/1440))*1440 + serviceEnd*60
	return act
}

// sermon: what Aldo preaches on this week.
func (w *World) sermon() []string {
	switch {
	case w.flooding():
		return []string{"The Wend rose, and it will fall. So it is with every trouble.", "Help your neighbours dry their floors. That is the whole of the law this week."}
	case w.Season() == 3:
		return []string{"The nights are long. The Dawn comes all the same.", "Keep a light in your window for those still on the road."}
	case w.Season() == 2:
		return []string{"We bring in what we sowed. Not more, not less.", "Share the harvest. A full barn and an empty neighbour is no harvest at all."}
	case w.Season() == 1:
		return []string{"The long days are a gift. Spend some of them on each other.", "Mind the river with the little ones, and the sun on your necks in the fields."}
	}
	return []string{"Everything comes up again in the spring. Even us.", "Plant something this week. A seed, a kindness, an apology."}
}

// sermonSteps: Brother Aldo at the altar.
func (w *World) sermonSteps(a *Actor) []*Step {
	ch := a.NPC.Work
	if ch == nil {
		return nil
	}
	al := w.objIn(ch, OAltar)
	if al == nil {
		return nil
	}
	lines := append([]string{"Welcome, all of you. Sit, sit."}, w.sermon()...)
	lines = append(lines, "Go in the light of the Dawn.")
	st := []*Step{goObj(al, SpUse), {Kind: SFace, X: al.X, Y: al.Y + 60}}
	for _, l := range lines {
		l := l
		st = append(st, &Step{Kind: SFx, Fx: func(w *World, a *Actor) bool {
			a.Say(l, 6)
			return true
		}}, useTick(AnTalk, HNone, 10, nil, nil))
	}
	return st
}

// serviceTick: the bell for service; and if you sat through it, you
// come away the better.
func (w *World) serviceTick() {
	if !w.IsRestDay() {
		return
	}
	h := w.Hour()
	if h >= serviceBell && h < serviceStart && w.serviceBellDay != w.today1() {
		w.serviceBellDay = w.today1()
		w.Sound("bell", nil)
		w.Broadcast(&Stimulus{Kind: StBell, Global: true})
	}
	p := w.Player
	if p == nil || p.P == nil || h < serviceStart || h >= serviceEnd {
		return
	}
	ch := w.BuildingByKind(BChapel)
	if ch == nil || w.BuildingAt(p.Map, p.X, p.Y) != ch {
		// in a pew or standing at the back, as long as you're there
		p.P.ServiceMins = 0
		return
	}
	p.P.ServiceMins++
	if p.P.ServiceMins == 20 && p.P.ServiceDay != w.today1() {
		p.P.ServiceDay = w.today1()
		p.P.Resolve += 0.3
		if al := w.ByName["Brother Aldo"]; al != nil && al.NPC != nil {
			r := al.NPC.R(p.ID)
			r.Aff = math.Min(100, r.Aff+2)
		}
		w.Toast("You sit through the service. You come out steadier than you went in (resolve +0.3).", 0xf0e0b0)
	}
}
