package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// The home fire. In a house of your own, the stove only warms the place
// while there's a fire in it, and you keep that fire: use a log of
// firewood inside and it burns about six hours (it'll take a day's worth
// at most). Lit, the firebox glows, it lights the room at night and your
// chimney smokes; out, the stove is cold iron and the house is only as
// warm as its walls. The weekly firewood arrangement feeds it. A spouse
// keeps the fire in their own home, so there it never goes out.

const (
	logBurn     = 6 * 60  // game minutes a log burns
	homeFireMax = 24 * 60 // the most the stove will hold
)

// keptHouse: the house whose fire is yours to keep, if you're in it.
func (w *World) keptHouse(a *Actor) *Building {
	b := w.BuildingAt(a.Map, a.X, a.Y)
	if b == nil || !w.firesYouKeep(b) {
		return nil
	}
	return b
}

// firesYouKeep: a house you own outright (not your spouse's home).
func (w *World) firesYouKeep(b *Building) bool {
	p := w.Player
	if b == nil || p == nil || p.P == nil || b.Owner != p {
		return false
	}
	return w.homeOfSpouse(p) != b
}

// homeFireLit: the stove in your house has a fire in it.
func (w *World) homeFireLit() bool {
	p := w.Player
	return p != nil && p.P != nil && p.P.HomeFire > 0
}

// heatOn: whether a stove or hearth gives off heat (and glows).
func (w *World) heatOn(o *Object) bool {
	if o.Kind != OStove && o.Kind != OHearth {
		return true
	}
	if o.Bld < 0 || o.Bld >= len(w.Buildings) || !w.firesYouKeep(w.Buildings[o.Bld]) {
		return true
	}
	return w.homeFireLit()
}

// StokeHomeFire lays a log in the stove of your house.
func (w *World) StokeHomeFire(a *Actor) string {
	b := w.keptHouse(a)
	if b == nil {
		return ""
	}
	var st *Object
	for _, o := range b.Map.Objects {
		if (o.Kind == OStove || o.Kind == OHearth) && o.Bld == b.ID && !o.Hidden {
			st = o
			break
		}
	}
	if st == nil {
		return "There's no stove in here to burn it in. (A stove kit is made at the anvil.)"
	}
	pd := a.P
	if pd.HomeFire > homeFireMax-logBurn {
		return "The stove's full. It'll take another log when it's burned down a bit."
	}
	if !a.Inv.Take(IFirewood, 1) {
		return ""
	}
	was := pd.HomeFire > 0
	pd.HomeFire += logBurn
	w.syncHomeFire()
	a.FaceToward(st.X, st.Y)
	a.PlayAnim(AnWork, HNone, 0.8)
	w.EmitAmb(st.Map, PEmber, st.X, st.Y-14, 10, 6, 0xffa040)
	w.Sound("fire", a)
	hours := int(math.Round(pd.HomeFire / 60))
	if was {
		return fmt.Sprintf("You lay another log on. The fire will last about %d hours.", hours)
	}
	return fmt.Sprintf("You lay a fire in the stove and coax it alight. It'll burn about %d hours.", hours)
}

// syncHomeFire makes the stoves in your house match the fire: the glowing
// firebox and its light, or cold iron.
func (w *World) syncHomeFire() {
	lit := w.homeFireLit()
	for _, b := range w.Buildings {
		if !w.firesYouKeep(b) {
			continue
		}
		for _, o := range b.Map.Objects {
			if o.Kind != OStove || o.Bld != b.ID || o.Hidden {
				continue
			}
			if a := stoveArt(lit); o.Lit != lit || o.Art != a {
				o.Lit, o.Art = lit, a
			}
		}
	}
}

var stoveArts [2]*Art

// stoveArt: the stove with a fire in, or cold.
func stoveArt(lit bool) *Art {
	i := 0
	if lit {
		i = 1
	}
	if stoveArts[i] == nil {
		m := PaintStove(0)
		if !lit {
			// the firebox dark, a little grey ash
			m.FillRect(10, 32, 16, 4, e.Hex(0x2a2224))
			for _, x := range []int{12, 15, 19, 23} {
				m.Set(x, 35, e.Hex(0x8a8480))
			}
		}
		stoveArts[i] = single(m, 18, 46)
	}
	return stoveArts[i]
}

// homeFireTick burns the fire down a minute at a time, and once a day in
// the cold tells you when you walk into a cold house.
func (w *World) homeFireTick() {
	p := w.Player
	if p == nil || p.P == nil {
		return
	}
	pd := p.P
	if pd.HomeFire > 0 {
		pd.HomeFire = math.Max(0, pd.HomeFire-1)
		if pd.HomeFire == 0 && w.keptHouse(p) != nil {
			w.Toast("The fire in the stove has burned out.", 0xc8b890)
		}
	}
	w.syncHomeFire() // a house just bought starts cold
	if pd.HomeFire <= 0 && (w.Season() == 3 || w.Season() == 2 && w.IsNight()) && pd.ColdHomeDay != w.today1() {
		if w.keptHouse(p) != nil {
			pd.ColdHomeDay = w.today1()
			w.Toast("The stove's cold and so is the house. A log of firewood would warm it.", 0xc8b890)
		}
	}
}
