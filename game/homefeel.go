package game

import "math"

// Home, known (BIRTH §95). Home is what a little one sees first and most,
// and they come to know it as nowhere else: every minute awake in it adds
// to it (its rooms, its smells, its sounds), quickly at first. Once it's
// known, being taken away from its place (on the road, to another town, to
// the camp) is felt, and coming back to it is a comfort: a little one
// settles faster at home, and the first homecoming is kept.

func (w *World) homeFeel(p *Actor) {
	if p == nil || p.P == nil || p.Map == nil {
		return
	}
	d := w.devOf(p)
	home := w.homeOfParents(p)
	switch {
	case home != nil && w.BuildingAt(p.Map, p.X, p.Y) == home:
		d.HomeFam = math.Min(1, d.HomeFam+0.002*(1.1-d.HomeFam))
		if d.Away != 0 {
			if d.HomeFam > 0.3 {
				c := w.ensureCare(p)
				c.Comfort = math.Min(100, c.Comfort+15) // home again
				if _, ok := d.Seen["homecoming"]; !ok {
					d.Seen["homecoming"] = w.dayIndex() + 1
					w.rememberChildhood(p, carrierID(p), "came home again after being away: the smell of it, the sounds, all known, with")
				}
			}
			d.Away = 0
		}
	case home != nil && d.HomeFam > 0.3 && d.Away == 0 && w.awayFromHome(p, home):
		d.Away = w.dayIndex() + 1
	}
}

// awayFromHome: whether you're out of home's own place (another map that
// isn't its street or the valley's houses about it).
func (w *World) awayFromHome(p *Actor, home *Building) bool {
	if p.Map == home.Map {
		return false
	}
	hp, pp := w.livePlaceOf(home.Map), w.livePlaceOf(p.Map)
	if hp != nil || pp != nil {
		return hp != pp
	}
	return p.Map != w.Over && !p.Map.Indoor // (in the valley: off its map, out in the world)
}
