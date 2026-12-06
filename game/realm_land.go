package game

import "math"

// The land a town lives on. Every town in the realm is fed by the country
// round it, and that country feeds so many and no more: the plains most,
// then the savanna, hills and woods; marsh, pine, tundra and desert little;
// mountains and snow next to nothing. The sea and the lakes feed those on
// the shore. Where towns sit close they share their country. Resting the
// fields keeps more of it in heart; tired soil feeds fewer; a store-house
// and a cistern carry a town through the lean years; a city draws food
// from further off along its roads. Below what its land will feed a town
// can grow; at it, growth stalls; past it, people go hungry and leave.

// landYield: the people one cell of country feeds, by what it is.
var landYield = [NumRBiomes]float64{
	RBSea: 0, RBCoast: 260, RBPlains: 520, RBForest: 220, RBPine: 120, RBHills: 260, RBMountain: 30,
	RBSnow: 5, RBTundra: 60, RBDesert: 40, RBSavanna: 300, RBMarsh: 110, RBJungle: 160, RBAshland: 70,
	RBHollow: 10, RBLake: 0,
}

// landReach: how far a town's country runs (in realm cells).
const landReach = 2

// landCapacity: how many the land round a town can feed, today.
func (w *World) landCapacity(s *Settlement) float64 {
	r := w.Realm
	cap := 0.0
	water := false
	for dy := -landReach; dy <= landReach; dy++ {
		for dx := -landReach; dx <= landReach; dx++ {
			x, y := s.X+dx, s.Y+dy
			b := r.at(x, y)
			if b == RBSea || b == RBLake {
				water = true
				continue
			}
			// shared with the other towns whose country this is too
			share := 0
			for _, o := range r.Settlements {
				if !o.Abandoned && abs(o.X-x) <= landReach && abs(o.Y-y) <= landReach {
					share++
				}
			}
			near := 1.0
			if abs(dx) == landReach || abs(dy) == landReach {
				near = 0.6 // the far edge of its country is worked less
			}
			cap += landYield[b] * near / float64(max(1, share))
		}
	}
	if water {
		cap += 600 // the catch
	}
	cap *= 1 - s.SoilUse // tired fields
	if s.adapted(AdRotation) {
		cap *= 1.15
	}
	if s.adapted(AdStore) {
		cap *= 1.05
	}
	switch s.Kind {
	case "city":
		cap *= 2.5 // food comes in along its roads from further off
	case "town":
		cap *= 1.4
	}
	if s.Home {
		cap = math.Max(cap, float64(s.Pop)) // the valley keeps its own count
	}
	return cap
}

// landPressure: how a town's growth goes against what its land feeds.
// Below its land's capacity the town can grow at whatever rate its
// fortunes allow, slowing as it fills; at or past it, there's no growing,
// and past it the hungry leave or don't live.
func landPressure(pop, cap float64, growth float64) float64 {
	if cap <= 0 {
		return -0.002
	}
	fill := pop / cap
	if growth > 0 {
		growth *= math.Max(0, 1-fill)
	}
	if fill > 1 {
		growth -= 0.0008 * math.Min(2, fill-1)
	}
	return growth
}
