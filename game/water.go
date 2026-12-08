package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Water. A flask is a vessel: drink it and you're left holding the empty
// flask, to fill again at any well (clean) or at the water's edge. You can
// drink straight from the river or a pond, and that water isn't always
// safe: the open river far from anyone is usually fine, the river by the
// village less so (people and beasts live along it), and still water,
// little pools and a crowded stew pond worst. Bad water gives you the
// flux: a few days of weakness and thirst. Boil river water over a fire or
// on a stove and it's safe; a Radiance-born can clear a handful of water
// with a word, for a little mana.

func init() {
	Items[IEmptyFlask] = &ItemDef{Name: "Empty flask", Cat: CatMaterial, Price: 1, Desc: "A leather-covered flask. Fill it at a well, or at the river (and boil that before you trust it)."}
	Items[IRiverWater] = &ItemDef{Name: "Flask of river water", Cat: CatFood, Price: 0, Desc: "Water from the river or a pond. It might be fine. Boil it over a fire or on a stove to be sure."}
	Items[IRiverWater].Drink = 40
	Items[IRiverWater].Held = HMug
	Items[IWater].Desc = "Clean water. Drink it and fill the flask again at any well."
	finishItems(IEmptyFlask, IRiverWater)
	Recipes = append(Recipes,
		Recipe{IWater, 1, StCampfire, map[ItemID]int{IRiverWater: 1}, 1},
		Recipe{IWater, 1, StStove, map[ItemID]int{IRiverWater: 1}, 1},
		Recipe{IEmptyFlask, 2, StBench, map[ItemID]int{IDeerHide: 1}, 1},
	)
}

// waterRisk: the chance a drink from this water gives you the flux.
func (w *World) waterRisk(m *Map, tx, ty int) float64 {
	return math.Min(0.6, w.baseWaterRisk(m, tx, ty)+w.fouledRisk(m, tx, ty))
}

func (w *World) baseWaterRisk(m *Map, tx, ty int) float64 {
	if m.pond != nil && m.pond[ty*m.W+tx] {
		if p := w.pondAt(m, tx, ty); p != nil && p.Quality < 0.5 {
			return 0.35
		}
		return 0.2
	}
	risk := 0.04 // open, running water
	if waterBody(m, tx, ty, 80) < 80 {
		risk = 0.2 // a pool, a ditch, still water
	}
	for dy := -8; dy <= 8; dy += 2 {
		for dx := -8; dx <= 8; dx += 2 {
			if m.BldAt(tx+dx, ty+dy) >= 0 {
				return math.Max(risk, 0.12) // the village lives along it
			}
		}
	}
	return risk
}

// waterBody: how much water joins this tile (under bridges and ice too),
// counting up to most: a river runs on, a pool doesn't.
func waterBody(m *Map, tx, ty, most int) int {
	wet := func(x, y int) bool {
		t := m.At(x, y)
		return m.In(x, y) && (t.IsWater() || t == TBridge || t == TIce)
	}
	if !wet(tx, ty) {
		return 0
	}
	seen := map[int]bool{ty*m.W + tx: true}
	q := [][2]int{{tx, ty}}
	for len(q) > 0 && len(seen) < most {
		c := q[0]
		q = q[1:]
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			x, y := c[0]+d[0], c[1]+d[1]
			if k := y*m.W + x; wet(x, y) && !seen[k] {
				seen[k] = true
				q = append(q, [2]int{x, y})
			}
		}
	}
	return len(seen)
}

// waterAhead: the water you're facing, within a step.
func (w *World) waterAhead(a *Actor) (int, int, bool) {
	m := a.Map
	if m == nil || m.Indoor || m.Under || a.InBoat != nil || a.Swimming {
		return 0, 0, false
	}
	fx, fy := dirVec(a.Dir)
	tx, ty := a.TileXY()
	for r := 1; r <= 2; r++ {
		nx, ny := tx+int(fx)*r, ty+int(fy)*r
		if m.At(nx, ny).IsWater() {
			return nx, ny, true
		}
		if !m.Walkable(nx, ny) {
			break
		}
	}
	return 0, 0, false
}

// purifies: a Radiance-born clears water with a word.
func (w *World) purifies(a *Actor) bool {
	if a.P != nil && a.P.Aff == AffRadiance && a.MP >= 5 {
		a.MP -= 5
		return true
	}
	return false
}

// DrinkFromWater: straight from the river, a pond or a pool.
func (w *World) DrinkFromWater(a *Actor) string {
	tx, ty, ok := w.waterAhead(a)
	if !ok || a.P == nil {
		return ""
	}
	p := a.P
	p.Needs.Thirst = math.Min(100, p.Needs.Thirst+50+cupBonus(a))
	a.St = math.Min(a.MaxSt, a.St+20)
	w.EmitAmb(a.Map, PSplash, a.X, a.Y-6, 4, 4, 0xa0d0ff)
	if w.purifies(a) {
		return "You cup the water and it clears in your hands with a word. You drink."
	}
	risk := w.waterRisk(a.Map, tx, ty)
	if w.Rng.Chance(risk) {
		w.fluxLater(a)
	}
	switch {
	case risk >= 0.2:
		return "You drink the still water. It tastes of mud and weed."
	case risk >= 0.12:
		return "You drink from the river. It's cold, and you try not to think about upstream."
	}
	return "You drink from the river, cold and clean-tasting."
}

// FillFlasks: every empty flask in your bag, at a well or the water.
func (w *World) FillFlasks(a *Actor, well bool) string {
	n := a.Inv.Count(IEmptyFlask)
	clean := well || w.purifies(a)
	vs := fillVessels(a, clean) // buckets and jars too (water_vessels.go)
	if n == 0 {
		if vs == 0 {
			return ""
		}
		a.SetAnim(AnFarm, HBucket)
		if clean {
			return fmt.Sprintf("You fill %s with clean water. Heavy, full.", plural(vs, "the vessel", fmt.Sprint(vs, " vessels")))
		}
		return fmt.Sprintf("You fill %s from the water. Fine for beasts; boil it before you drink it.", plural(vs, "the vessel", fmt.Sprint(vs, " vessels")))
	}
	a.Inv.Take(IEmptyFlask, n)
	if clean {
		a.Inv.Add(IWater, n)
	} else {
		a.Inv.Add(IRiverWater, n)
	}
	what := "flask"
	if n > 1 {
		what = "flasks"
	}
	if well {
		return "You fill your " + what + " at the well."
	}
	if clean {
		return "You fill your " + what + ", and the water clears with a word."
	}
	return "You fill your " + what + " with river water. Boil it before you trust it."
}

// drankFrom: what's left after a drink: the flask, and maybe the flux.
func (w *World) drankFrom(a *Actor, id ItemID) {
	if id == IWater || id == IRiverWater {
		a.Inv.Add(IEmptyFlask, 1)
	}
	if id == IRiverWater && w.Rng.Chance(0.12) {
		w.fluxLater(a)
	}
}

// fluxLater: bad water takes a few hours to tell.
func (w *World) fluxLater(a *Actor) {
	if a.P != nil && a.P.FluxAt == 0 {
		a.P.FluxAt = w.Clock + 6*60
	}
}

// fluxTick: when it comes on.
func (w *World) fluxTick() {
	p := w.Player
	if p == nil || p.P == nil || p.P.FluxAt == 0 || w.Clock < p.P.FluxAt {
		return
	}
	p.P.FluxAt = 0
	if w.Sicken(p, 3, "bad water") {
		w.Toast("Your stomach's churning: the water you drank was bad. A few miserable days of the flux.", 0xffc080)
	}
}

// canHolds: waterings in a full can.
const canHolds = 12

// waterLabel: what the water's edge offers you now.
func (w *World) waterLabel(a *Actor) string {
	var parts []string
	if a.P.Needs.Thirst < 70 {
		parts = append(parts, "Drink")
	}
	if a.Inv.Count(IEmptyFlask) > 0 {
		parts = append(parts, "fill your flasks")
	}
	if a.Inv.Count(IBucket)+a.Inv.Count(IWaterJar) > 0 {
		parts = append(parts, "fill your bucket or jar")
	}
	if a.P.CanUsed > 0 {
		parts = append(parts, "fill the can")
	}
	if len(parts) == 0 {
		return "Drink"
	}
	s := parts[0]
	for i, p := range parts[1:] {
		if i == len(parts)-2 {
			s += " and " + p
		} else {
			s += ", " + p
		}
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// AtTheWater: kneel at the water's edge and do what's wanted.
func (w *World) AtTheWater(a *Actor) string {
	var msgs []string
	if a.P.Needs.Thirst < 70 {
		if m := w.DrinkFromWater(a); m != "" {
			msgs = append(msgs, m)
		}
	}
	if m := w.FillFlasks(a, false); m != "" {
		msgs = append(msgs, m)
	}
	if a.P.CanUsed > 0 {
		a.P.CanUsed = 0
		msgs = append(msgs, "You fill the watering can.")
	}
	a.SetAnim(AnFarm, HBucket)
	w.Sound("splash", a)
	if len(msgs) == 0 {
		return w.DrinkFromWater(a)
	}
	return strings.Join(msgs, " ")
}

func paintFlaskIcon(m *Img, id ItemID) bool {
	switch id {
	case IEmptyFlask, IRiverWater:
		m.FillEllipse(3, 5, 10, 10, e.Hex(0x9a7048))
		m.FillRect(6, 2, 4, 4, e.Hex(0x6a4428))
		if id == IRiverWater {
			m.FillEllipse(5, 8, 6, 5, e.Hex(0x7a9a80)) // greenish, not clear
		} else {
			m.FillEllipse(5, 8, 6, 5, e.Hex(0x5a3a22)) // dry inside
		}
		return true
	}
	return false
}
