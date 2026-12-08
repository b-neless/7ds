package game

// What a child grows into isn't set at birth (BIRTH §29). Strength comes
// of use: fetching water and wood, a hand at a parent's trade, play that
// runs and climbs; a child well fed grows on it fully, one kept short
// grows less for the same work, one ill less again, one in a hard home
// (no roof, a poor household) a little less. So two children with the same
// parents can come of age as strong as their childhoods made them.

// childGrowth: a piece of a child's work or play, and its strength.
func (w *World) childGrowth(p *Actor, what string) {
	if p == nil || p.P == nil || !bornInWorld(p) || !w.isMinor(p) {
		return
	}
	amt := map[string]float64{"water": 0.25, "firewood": 0.3, "help": 0.3, "sweep": 0.1, "bread": 0.1, "play": 0.15}[what]
	if amt == 0 {
		return
	}
	w.Grow(p, "vigor", amt*w.growthConditions(p), 0)
}

// growthConditions: how much of the work a child grows on, by how they
// live: fed, well, housed (1 at best).
func (w *World) growthConditions(p *Actor) float64 {
	f := 1.0
	if c := w.careOf(p); c != nil {
		f *= 0.5 + 0.5*c.Thrive // kept short of food: less of it
	}
	if p.P.Sick != nil {
		f *= 0.5 // ill: less again
	}
	if lp := w.familyPlace(p); lp != nil {
		for _, h := range lp.Homes {
			if h.House == w.familyHouse(p) {
				switch {
				case h.Lodging == "none" || h.Lodging == "road":
					f *= 0.85 // no roof of their own
				case h.Means == 0:
					f *= 0.9 // a poor household's plate and bed
				}
			}
		}
	}
	return f
}
