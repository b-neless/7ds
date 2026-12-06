package game

import (
	"fmt"
	"math"
	"sort"

	e "github.com/b-neless/7ds/engine"
)

// The other faiths in the valley (LIFE §111). The Dawn has the chapel;
// the rest have had only each believer's own observance. Hold to one of
// them and you can raise its house here, on your own ground or on the
// common with the council's leave: a knot-post for the Seven Threads, a
// fire-ring for the Ancestor-fires, a stone circle among the trees for
// the Quiet Way, a covered ember-lamp for the Penance. From then on the
// valley's faithful of it (villagers who've come to it, travellers who
// hold to it while they're here) keep their observance there, and every
// Restday at dusk they gather for it together: come and you're one of
// them, your devotion deepens and they know you for it.

type faithHouseDef struct {
	Name  string // the house
	Rite  string // the gathering
	Needs map[ItemID]int
}

var valleyHouses = map[string]faithHouseDef{
	"threads": {"a knot-post", "the knotting of the seven cords", map[ItemID]int{IWood: 4, IRope: 2}},
	"fires":   {"a fire-ring for the dead", "the naming of the dead at the fire", map[ItemID]int{IStone: 8, IFirewood: 4}},
	"quiet":   {"a stone circle among the trees", "the long silence", map[ItemID]int{IStone: 10}},
	"ember":   {"a covered ember-lamp", "the tending of the small flame", map[ItemID]int{IStone: 4, IIronIngot: 1, IFirewood: 2}},
}

// FaithSite: a faith's house in the valley.
type FaithSite struct {
	Faith  string
	TX, TY int
	Built  int
	By     string
}

func (w *World) faithSite(faith string) *FaithSite {
	for _, s := range w.FaithSites {
		if s.Faith == faith {
			return s
		}
	}
	return nil
}

// RaiseFaithHouse: your faith's house, where you stand.
func (w *World) RaiseFaithHouse() string {
	p := w.Player
	f := faithDef(p.P.Faith)
	hd, ok := valleyHouses[p.P.Faith]
	switch {
	case f == nil || !ok:
		return "The Dawn has its chapel already."
	case w.faithSite(p.P.Faith) != nil:
		return f.Name + " has its house in the valley already."
	case p.Map != w.Over:
		return "Out of doors, on ground you may build on."
	}
	tx, ty := p.TileXY()
	ty++
	if !w.mayBuildAt(p, tx, ty) {
		return "Not here: on your own plot, or on the common with the council's leave, clear of the roads and fields."
	}
	if !w.floorClear(w.Over, tx, ty) {
		return "Not here: the ground's not clear."
	}
	for id, n := range hd.Needs {
		if p.Inv.Count(id) < n {
			return fmt.Sprintf("You'll need %s for %s.", needsWords(hd.Needs), hd.Name)
		}
	}
	for id, n := range hd.Needs {
		p.Inv.Take(id, n)
	}
	s := &FaithSite{Faith: p.P.Faith, TX: tx, TY: ty, Built: w.dayIndex(), By: p.Name}
	w.FaithSites = append(w.FaithSites, s)
	w.placeFaithSite(s)
	p.P.Devotion = math.Min(1, p.P.Devotion+0.1)
	w.ChronicleKind(HGeneral, 2, fmt.Sprintf("%s raised %s in Thistledown, the first house of %s in the valley.", p.Name, hd.Name, f.Name), p.ID)
	w.PostNotice(fmt.Sprintf("Day %d: %s has raised %s for %s. Its faithful gather there at dusk on Restday.", w.Day(), p.Name, hd.Name, f.People))
	return fmt.Sprintf("You raise %s. %s have a house in the valley now.", hd.Name, capFirst(f.People))
}

// needsWords: what's wanted, in words.
func needsWords(m map[ItemID]int) string {
	ids := make([]int, 0, len(m))
	for id := range m {
		ids = append(ids, int(id))
	}
	sort.Ints(ids)
	s := ""
	for i, id := range ids {
		if i > 0 {
			s += ", "
		}
		s += countName(ItemID(id), m[ItemID(id)])
	}
	return s
}

// mayBuildAt: your own plot, or the common with leave.
func (w *World) mayBuildAt(p *Actor, tx, ty int) bool {
	vp := w.pol()
	for _, pl := range vp.Plots {
		if pl.Owner == p.ID && tx >= pl.X && tx < pl.X+pl.W && ty >= pl.Y && ty < pl.Y+pl.H {
			return true
		}
	}
	t := w.Over.At(tx, ty)
	return vp.Leave[p.ID] && t != TCobble && t != TDirt && t != TFarm && w.Over.BldAt(tx, ty) < 0
}

// placeFaithSite: the house itself.
func (w *World) placeFaithSite(s *FaithSite) *Object {
	o := w.put(w.Over, OShrine, s.TX, s.TY, 1, 1, single(paintFaithHouse(s.Faith), 14, 34))
	o.Name = capFirst(valleyHouses[s.Faith].Name)
	o.Var = -100 // not the wayside shrine's own
	if s.Faith == "fires" || s.Faith == "ember" {
		o.Light, o.LightC, o.Lit = 36, 0xffa040, true
	}
	return o
}

// restoreFaithSites: after a load.
func (w *World) restoreFaithSites() {
	for _, s := range w.FaithSites {
		w.placeFaithSite(s)
	}
}

func paintFaithHouse(faith string) *Img {
	m := e.NewImage(28, 36)
	stone, wood := e.Hex(0x8a8a90), e.Hex(0x7a5a36)
	switch faith {
	case "threads":
		m.FillRect(12, 4, 4, 31, wood)
		for i, c := range []uint32{0xe05a3a, 0x7ac0f0, 0xc0e0a0, 0x9a7a5a, 0xf0e060, 0xfff0c0, 0x6a5a7a} {
			m.FillRect(8, 8+i*3, 12, 1, e.Hex(c)) // seven cords knotted round
		}
	case "fires":
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 6.283
			m.FillEllipse(12+int(9*math.Cos(a)), 26+int(4*math.Sin(a)), 4, 3, stone)
		}
		m.FillEllipse(11, 22, 6, 7, e.Hex(0xf08a2a))
		m.FillEllipse(12, 24, 4, 4, e.Hex(0xffd060))
	case "quiet":
		for i := 0; i < 5; i++ {
			x := 2 + i*5
			m.FillRect(x, 18+(i%2)*3, 4, 16-(i%2)*3, stone)
		}
	case "ember":
		m.FillRect(11, 14, 6, 21, stone)
		m.FillRect(9, 8, 10, 8, e.Hex(0x5a5a62))
		m.FillEllipse(12, 10, 4, 4, e.Hex(0xffa040))
	}
	m.Outline(cOutline)
	return m
}

// faithful: those in the valley now who hold to a faith (you not counted).
func (w *World) faithful(faith string) []*Actor {
	var out []*Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || isChild(a) || a.Kind != KNPC {
			continue
		}
		w.initBelief(a)
		if n.Faith == faith {
			out = append(out, a)
		}
	}
	return out
}

// gatheringNow: Restday at dusk, at the house.
func (w *World) gatheringNow(faith string) bool {
	h := w.Hour()
	return w.IsRestDay() && h >= 18 && h < 19.5 && w.faithSite(faith) != nil
}

// planGathering: the faithful go to their house for the rite.
func (w *World) planGathering(a *Actor) *Activity {
	n := a.NPC
	if n.Faith == "" || n.Faith == "dawn" || !w.gatheringNow(n.Faith) {
		return nil
	}
	s := w.faithSite(n.Faith)
	x, y := tileCenter(s.TX, s.TY+1)
	ox := float64(a.ID%5-2) * TS * 0.8
	act := newAct(ActPray, "at "+valleyHouses[n.Faith].Rite, goTo(w.Over, x+ox, y+TS), &Step{Kind: SFace, X: x, Y: y - TS}, use(AnIdle, HNone, 80, nil))
	act.Until = w.Clock + 90
	return act
}

// gatheringDay: you, there at the rite with the others.
func (w *World) joinGathering() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Faith == "" || p.P.Faith == "dawn" || !w.gatheringNow(p.P.Faith) || p.P.RiteDay == w.dayIndex() {
		return
	}
	s := w.faithSite(p.P.Faith)
	x, y := tileCenter(s.TX, s.TY)
	if p.Map != w.Over || dist(p.X, p.Y, x, y) > 4*TS {
		return
	}
	p.P.RiteDay = w.dayIndex()
	p.P.Devotion = math.Min(1, p.P.Devotion+0.04)
	n := 0
	for _, a := range w.faithful(p.P.Faith) {
		if a.Map == w.Over && dist(a.X, a.Y, x, y) < 5*TS {
			r := a.NPC.R(p.ID)
			r.Fam, r.Aff = math.Min(100, r.Fam+4), math.Min(100, r.Aff+3)
			n++
		}
	}
	f := faithDef(p.P.Faith)
	if n == 0 {
		w.Toast(fmt.Sprintf("You keep %s alone at the house tonight.", valleyHouses[p.P.Faith].Rite), 0xd0c8f0)
	} else {
		w.Toast(fmt.Sprintf("You keep %s with %d of %s.", valleyHouses[p.P.Faith].Rite, n, f.People), 0xd0c8f0)
	}
}
