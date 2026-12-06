package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Privies and the call of nature, kept discreet. You'll need to step
// aside now and then, sooner after a few drinks. Thistledown is a
// village: each house has a privy out at the side, set well back from the
// well and the river, and the Kettle keeps one for its customers; a bed
// of your own (or a rented one) has a chamber pot under it, so you wake
// with nothing pressing, though a night on a bedroll doesn't. Out in the
// wilds there's no privy: step behind the trees, if there's cover, nobody
// in sight and no water close (it would foul it for everyone downstream);
// among the houses that's not done, and the privy is for it. Left too
// long it slows you a little and puts you off your stride; it never goes
// further than that.
//
// Across the realm, sanitation follows wealth and size: hamlets and
// camps have pits and the woods; villages privies; prosperous towns
// drains and a public bathhouse; the great capitals conduits, bathhouses
// and the garderobes of their castles. Towns build their works up in good
// years and let them fall in bad; the poorly kept ones take the fevers
// worse.

const (
	reliefSoon   = 60
	reliefUrgent = 90
	reliefPerHr  = 6.0
)

// reliefTick: in step with the other needs.
func (w *World) reliefTick(a *Actor, h float64) {
	p := a.P
	if p == nil {
		return
	}
	rate := reliefPerHr
	if a.Sleeping {
		rate = 2
	}
	rate *= w.bodyPace()
	p.Relief = math.Min(100, p.Relief+rate*h)
	switch {
	case p.Relief >= reliefUrgent && !p.warnRelief2:
		p.warnRelief2 = true
		w.Toast("You really need to find a privy, or somewhere private.", 0xffc080)
	case p.Relief >= reliefSoon && !p.warnRelief:
		p.warnRelief = true
		w.Toast("You'll want a privy before long.", 0xe0d0a0)
	}
}

// drankFor: what a drink does to it.
func (p *PlayerData) drankFor(it *ItemDef) {
	if it != nil && it.Drink > 0 {
		p.Relief = math.Min(100, p.Relief+it.Drink*0.35)
	}
}

// relieved: done.
func (p *PlayerData) relieved() {
	p.Relief = 0
	p.warnRelief, p.warnRelief2 = false, false
}

// ReliefSpeed: holding on slows you a little.
func (p *PlayerData) ReliefSpeed() float64 {
	if p.Relief >= reliefUrgent {
		return 0.9
	}
	return 1
}

// reliefStatus: for the HUD.
func (p *PlayerData) reliefStatus() string {
	switch {
	case p.Relief >= reliefUrgent:
		return "needs a privy!"
	case p.Relief >= reliefSoon:
		return "needs a privy"
	}
	return ""
}

// UsePrivy: in, and out again.
func (w *World) UsePrivy(a *Actor, o *Object) string {
	if a.P == nil {
		return ""
	}
	if a.P.Relief < 15 && a.P.Bowel < 15 {
		return "You don't need it just now."
	}
	a.P.relievedAll()
	a.P.Needs.Hygiene = math.Max(0, a.P.Needs.Hygiene-3)
	w.Sound("door", a)
	return "You use the privy. A wash at the well wouldn't go amiss."
}

// wildReliefOK: whether you can step aside here, and if not, why.
func (w *World) wildReliefOK(a *Actor) (bool, string) {
	m := a.Map
	if m == nil || m.Indoor || m.Under {
		return false, "Not in here."
	}
	tx, ty := a.TileXY()
	for dy := -8; dy <= 8; dy += 2 {
		for dx := -8; dx <= 8; dx += 2 {
			if m.BldAt(tx+dx, ty+dy) >= 0 {
				return false, "Not among the houses: that's what the privies are for."
			}
		}
	}
	if waterNear(m, tx, ty, 3) > 0 {
		return false, "Not this close to the water: it would foul it for everyone downstream."
	}
	if treesNear(w, m, tx, ty, 2) == 0 {
		return false, "There's no cover here. Find some trees."
	}
	for _, b := range w.Actors {
		if b == a || b.Removed || b.Map != m || b.NPC == nil || b.Sleeping {
			continue
		}
		if dist(a.X, a.Y, b.X, b.Y) < 10*TS && w.LineOfSight(m, b.X, b.Y, a.X, a.Y) {
			return false, "Not with " + firstName(b.Name) + " in sight."
		}
	}
	return true, ""
}

// StepAside: out in the wilds.
func (w *World) StepAside(a *Actor) string {
	if ok, why := w.wildReliefOK(a); !ok {
		return why
	}
	a.P.relievedAll()
	a.P.Needs.Hygiene = math.Max(0, a.P.Needs.Hygiene-6)
	return "You step behind the trees for a moment, well away from the path and the water."
}

// ---- privies in the village

// privySpot: a tile at the side of a house towards its back, on open
// ground, well back from the well and the water.
func (w *World) privySpot(m *Map, b *Building, well *Object) (int, int, bool) {
	var cand [][2]int
	for ty := b.Y + 1; ty < b.Y+b.H-1; ty++ {
		cand = append(cand, [2]int{b.X - 2, ty}, [2]int{b.X + b.W + 1, ty})
	}
	for tx := b.X; tx < b.X+b.W; tx++ {
		cand = append(cand, [2]int{tx, b.Y - 2})
	}
	for pass := 0; pass < 2; pass++ {
		for _, c := range cand {
			x, y := c[0], c[1]
			if ok := w.privyFits(m, x, y, well, pass == 0); ok {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

// privyFits: open ground, off the path, back from the water and the well;
// on the first look, also clear of any roof in front that would hide it.
func (w *World) privyFits(m *Map, x, y int, well *Object, inView bool) bool {
	{
		if !m.In(x, y) || m.At(x, y) != TGrass || !m.Walkable(x, y) || m.BldAt(x, y) >= 0 || w.objAtTile(m, x, y) != nil || behindRoof(m, x, y) {
			return false
		}
		if inView {
			for dy := 4; dy <= 6; dy++ {
				if m.BldAt(x, y+dy) >= 0 {
					return false
				}
			}
		}
		if waterNear(m, x, y, 4) > 0 {
			return false
		}
		if well != nil && math.Hypot(float64(x-well.TX), float64(y-well.TY)) < 7 {
			return false
		}
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			t := m.At(x+d[0], y+d[1])
			if t == TDirt || t == TCobble || m.BldAt(x+d[0], y+d[1]) >= 0 {
				return false // not on the path, not hard against a wall
			}
		}
		return true
	}
}

// placePrivies: a privy for each house and the Kettle (a new world, or an
// older save that had none).
func (w *World) placePrivies() {
	m := w.Over
	if m == nil || len(w.ObjectsOf(m, OPrivy)) > 0 {
		return
	}
	var well *Object
	if ws := w.ObjectsOf(m, OWell); len(ws) > 0 {
		well = ws[0]
	}
	for _, b := range w.Buildings {
		if b.Map != m {
			continue
		}
		switch b.Kind {
		case BHouse, BTavern, BFarmhouse, BCabin, BHerbalist, BBakery, BForge, BStore:
		default:
			continue
		}
		if x, y, ok := w.privySpot(m, b, well); ok {
			o := w.put(m, OPrivy, x, y, 1, 1, single(PaintPrivy(), 17, 59))
			o.Name = "Privy"
			if b.Kind == BTavern {
				o.Name = "The Kettle's privy"
			}
			o.Bld = -1
		}
	}
}

// PaintPrivy: a little plank hut with a pitched shingle roof and a door,
// a touch taller than a man.
func PaintPrivy() *Img {
	m := e.NewImage(34, 60)
	plank, dark := e.Hex(0x8a6a44), e.Hex(0x5a4028)
	m.FillRect(3, 16, 28, 43, plank)
	for x := 6; x < 31; x += 5 {
		m.VLine(x, 16, 58, dark)
	}
	m.FillRect(8, 24, 18, 34, e.Hex(0x7a5a38)) // the door
	m.RectLine(8, 24, 18, 34, dark)
	m.Line(9, 25, 24, 56, dark) // its brace
	m.HLine(9, 24, 33, dark)
	m.HLine(9, 24, 50, dark)
	m.FillRect(22, 40, 2, 3, e.Hex(0x3a2a1a)) // latch
	m.FillRect(13, 27, 8, 2, e.Hex(0x2a1a10)) // a vent slit
	for y := 0; y < 17; y++ {
		c := e.Hex(0x6a5a4a)
		if y%4 == 3 {
			c = e.Hex(0x524436)
		}
		m.HLine(16-y, 17+y, y, c)
	}
	m.HLine(0, 33, 16, e.Hex(0x4a3a2a))
	m.FillRect(3, 57, 28, 2, e.Hex(0x4a3a2a))
	m.Outline(cOutline)
	return m
}

// ---- across the realm

var worksNames = []string{"pits and the woods", "privies", "drains and a bathhouse", "conduits, bathhouses and castle garderobes"}

// worksFor: what a settlement of this size and wealth would have.
func worksFor(s *Settlement) int {
	switch {
	case s.Kind == "city" && s.Prosper >= 40:
		return 3
	case s.Kind == "city" || (s.Kind == "town" && s.Prosper >= 45):
		return 2
	case s.Kind == "town" || s.Kind == "village":
		return 1
	}
	return 0
}

// initWorks: each place's works to begin with (or for an older save).
func (r *Realm) initWorks() {
	if r.WorksSet {
		return
	}
	r.WorksSet = true
	for _, s := range r.Settlements {
		s.Works = worksFor(s)
	}
}

// worksDay: building them up in good years, letting them go in bad. Its
// own dice (by day and place), so the realm's other fortunes fall as they
// would have.
func (s *Settlement) worksDay(day, i int) {
	want := worksFor(s)
	roll := e.Rnd01(day, i, 991)
	switch {
	case s.Abandoned:
		s.Works = 0
	case want > s.Works && s.Prosper > 50 && roll < 0.004:
		s.Works++
	case want < s.Works && s.Prosper < 30 && roll < 0.003:
		s.Works--
	}
}

// worksRisk: how much the fevers like a place.
func worksRisk(s *Settlement) float64 {
	return []float64{1.5, 1.0, 0.75, 0.6}[min(max(s.Works, 0), 3)]
}

func worksLine(s *Settlement) string {
	return fmt.Sprintf("sanitation: %s", worksNames[min(max(s.Works, 0), 3)])
}
