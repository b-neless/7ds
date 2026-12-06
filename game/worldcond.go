package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// The kind of world you ask for. Chosen when the world is made and kept
// with it: how big the realm is, who lives in it, how common magic is, how
// often the land turns on people, how quarrelsome its kingdoms are, and
// how finely the world away from you is simulated. The default is the
// world as it's meant to be: mostly peaceful communities living ordinary
// lives, magic rare and great magic rarer, disasters uncommon, many
// peoples, and history left to make itself. A peaceful world has fewer
// wars, raids and quarrels; a harsh one more, and harder seasons; in
// either the people are as sensible as ever and look after themselves the
// same (no setting makes anyone foolish). Population, general difficulty
// and survival are chosen here too, as the settings they are.

type WorldConditions struct {
	Size      int // 0 compact, 1 standard, 2 vast
	Peoples   int // 0 many peoples, 1 mostly human, 2 every people alike
	Magic     int // 0 rare, 1 uncommon, 2 common
	Disasters int // 0 rare, 1 uncommon, 2 frequent
	Temper    int // 0 peaceful, 1 balanced, 2 harsh
	Detail    int // 0 full, 1 light (for slower machines)
	Set       bool
}

var condSizeNames = []string{"Compact realm", "Standard realm", "Vast realm"}
var condPeopleNames = []string{"Many peoples, humans the most", "Mostly human", "Every people alike"}
var condMagicNames = []string{"Rare (great magic rarer still)", "Uncommon", "Common"}
var condDisasterNames = []string{"Rare", "Uncommon", "Frequent"}
var condTemperNames = []string{"Peaceful", "Balanced", "Harsh"}
var condDetailNames = []string{"Full", "Light (for slower machines)"}

// DefaultConditions: the balanced world.
func DefaultConditions() WorldConditions {
	return WorldConditions{Size: 1, Peoples: 0, Magic: 0, Disasters: 1, Temper: 1, Detail: 0, Set: true}
}

// pendingConditions: what the next world made should be (set by world
// creation before it's generated).
var pendingConditions = DefaultConditions()

func (w *World) cond() WorldConditions {
	if !w.Cond.Set {
		return DefaultConditions()
	}
	return w.Cond
}

// realmScale: the realm's extent, against the standard.
func (c WorldConditions) realmScale() float64 { return []float64{0.8, 1, 1.3}[clampIdx(c.Size, 3)] }

// disasterFactor: floods, droughts, hard winters, plague.
func (c WorldConditions) disasterFactor() float64 {
	return []float64{0.5, 1, 2}[clampIdx(c.Disasters, 3)]
}

// strifeFactor: wars, border quarrels, raids.
func (c WorldConditions) strifeFactor() float64 { return []float64{0.3, 1, 1.8}[clampIdx(c.Temper, 3)] }

// magicFactor: how often people are born with a strong gift.
func (c WorldConditions) magicFactor() float64 { return []float64{1, 1.6, 2.4}[clampIdx(c.Magic, 3)] }

func clampIdx(i, n int) int { return max(0, min(n-1, i)) }

// newcomerRace: who settles in the valley, by the world's peoples.
func (c WorldConditions) newcomerRace(r *e.Rand) Race {
	switch c.Peoples {
	case 1:
		if r.Chance(0.9) {
			return Human
		}
	case 2:
		all := []Race{Human, Sylph, Stoneborn, Duskborn, Lumen, Wildkin, Faelorn, Cinderkin, Wyrmblood, Giant}
		return all[r.Intn(len(all))]
	}
	race := []Race{Human, Human, Human, Human, Sylph, Stoneborn, Duskborn, Lumen, Wildkin, Wildkin, Faelorn, Cinderkin, Wyrmblood, Giant}[r.Intn(14)]
	if r.Chance(0.01) {
		race = Hollowborn // very rarely, one of them comes looking for a quiet life
	}
	return race
}

// strongerGift: a born gift under the world's magic.
func (c WorldConditions) strongerGift(p float64) float64 {
	f := c.magicFactor()
	if f == 1 {
		return p
	}
	return math.Min(1, math.Pow(p, 1/f)*0.9+p*0.1)
}

// npcTiers: how often people away from you are thought for (light detail
// thinks for them less often, never less truly: they still walk real paths
// and do real work, in coarser steps).
func (c WorldConditions) farEvery() (sameMap, otherMap int) {
	if c.Detail == 1 {
		return 2, 8
	}
	return 1, 4
}

// worldField: a creation choice about the world, not the character.
func worldField(f string) bool {
	switch f {
	case "History", "Realm size", "Peoples", "Population", "Difficulty", "Magic", "Disasters", "Temper", "Detail":
		return true
	}
	return false
}
