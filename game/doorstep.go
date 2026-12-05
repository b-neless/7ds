package game

import "math"

// Sitting out. On a fine evening from spring to early autumn the older
// folk, and anyone else who fancies it, sit out on the doorstep after
// supper: watching the lane, passing the time of day with whoever goes
// by, an old pipe going. Neighbours sitting out call across to each
// other. They go in when it gets dark and cold, or when it rains.

const (
	doorstepFrom = 18.5
	doorstepTo   = 21.5
)

// doorstepWeather: an evening to sit out in.
func (w *World) doorstepWeather() bool {
	h := w.Hour()
	s := w.Season()
	return h >= doorstepFrom && h < doorstepTo && s != 3 && !(s == 2 && w.SeasonDay() > 6) &&
		!w.Weather.Raining() && w.Weather.Fog < 0.4 && w.Weather.Wind < 0.7 && w.Daylight() > 0.15
}

// doorstepSpot: beside your own front door, on the step or the bench.
func (w *World) doorstepSpot(b *Building) (float64, float64, bool) {
	if b == nil || len(b.Doors) == 0 || b.Map != w.Over {
		return 0, 0, false
	}
	m := b.Map
	ox, oy := b.Outside()
	for _, d := range [][2]int{{-1, 0}, {1, 0}, {-2, 0}, {2, 0}, {-1, 1}, {1, 1}} {
		tx, ty := ox+d[0], oy+d[1]
		if m.Walkable(tx, ty) && m.BldAt(tx, ty) < 0 && w.objAtTile(m, tx, ty) == nil {
			x, y := tileCenter(tx, ty)
			return x, y, true
		}
	}
	return 0, 0, false
}

// planDoorstep: out on the step for the evening.
func (w *World) planDoorstep(a *Actor) *Activity {
	n := a.NPC
	home := n.Home
	if home == nil || home.Kind == BTavern || home.Kind == BWarden || home.Kind == BChapel || !w.doorstepWeather() {
		return nil
	}
	x, y, ok := w.doorstepSpot(home)
	if !ok {
		return nil
	}
	pipe := n.Role == RoleElder || (n.Age > 50 && a.ID%3 == 0)
	act := newAct(ActRelax, "sitting out on the doorstep", goTo(w.Over, x, y), &Step{Kind: SFace, X: x, Y: y + TS},
		useTick(AnSit, HNone, 40+w.Rng.Float()*40, func(w *World, a *Actor, dm float64) {
			a.NPC.Needs[NComfort] = math.Min(100, a.NPC.Needs[NComfort]+dm*0.2)
			a.NPC.Needs[NSocial] = math.Min(100, a.NPC.Needs[NSocial]+dm*0.05)
			if pipe && w.amb().Chance(dm*0.25) {
				w.EmitAmb(a.Map, PSmoke, a.X+3, a.Y-22, 4, 1, 0xd8d8d8)
			}
			if a.BubbleT > 0 || !w.amb().Chance(dm*0.2) {
				return
			}
			// anyone going by, or a neighbour sitting out
			for _, b := range w.Actors {
				if b == a || b.Removed || b.Sleeping || b.Map != a.Map || dist(a.X, a.Y, b.X, b.Y) > 7*TS {
					continue
				}
				if b.NPC != nil && b.NPC.Act != nil && b.NPC.Act.Label == "sitting out on the doorstep" {
					a.Say(pickAmb(w, "Evening, "+firstName(b.Name)+"!", "Lovely evening, "+firstName(b.Name)+".", "Still warm, isn't it?", "Did you hear about the Kettle's new ale?"), 2.5)
					return
				}
				if b.Moving && dist(a.X, a.Y, b.X, b.Y) < 4*TS {
					if b == w.Player {
						a.Say(pickAmb(w, "Evening!", "Fine night for a walk.", "Mind how you go."), 2.2)
					} else {
						a.Say(pickAmb(w, "Evening, "+firstName(b.Name)+".", "Off somewhere nice?", "Night, then!"), 2.2)
					}
					return
				}
			}
		}, nil))
	act.Until = w.Clock + 90
	return act
}
