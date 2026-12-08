package game

import "fmt"

// Snoring (FIXES §9). Some people snore, and the sound of it carries a
// little way in the quiet: a low, rattling breath every few seconds while
// they sleep. Who does is their own: about a third of grown people by
// habit, more of the old and the big, and anyone with ale in them or a
// cold on their chest that night; children and babies hardly ever. You hear
// it near them (muffled through a wall, as any sound is), and it's
// captioned if captions are on.

// snores: whether this sleeper snores tonight.
func (w *World) snores(a *Actor) bool {
	if a == nil || !a.Sleeping || a.Removed || isChild(a) || a.Kind != KNPC && a.P == nil {
		return false
	}
	odds := 0.3
	if a.Big {
		odds += 0.2
	}
	if n := a.NPC; n != nil {
		if age := w.AgeOf(a); age > 50 {
			odds += 0.2
		}
		if n.Tipsy > 0.2 {
			odds += 0.4 // ale in them
		}
		if n.Sick != nil && n.Sick.Kind == 0 {
			odds += 0.3 // a cold on the chest
		}
	}
	return hash01(fmt.Sprintf("snore:%d", a.ID)) < odds
}

// snoringTick: each sleeper who snores, near you, breathes out loud every
// few seconds, at their own pace.
func (w *World) snoringTick() {
	p := w.Player
	if p == nil || p.Map == nil {
		return
	}
	for _, a := range w.Actors {
		if a == p || a.Map != p.Map || !a.Sleeping || dist(a.X, a.Y, p.X, p.Y) > 10*TS {
			continue
		}
		period := 220 + a.ID%7*20 // three and a half to six seconds a breath
		if (w.Tick+a.ID*37)%period != 0 || !w.snores(a) {
			continue
		}
		w.Sound("snore", a)
	}
}
