package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Living apart. Now and then someone leaves the village to make a home of
// their own out in the country: a solitary soul who never took to company,
// someone with no roof of their own, a widow or widower who wants the
// quiet. They choose a spot in the woods near water, sleep rough by a fire
// while they gather timber (felling real trees), and build: a lean-to, then
// a turf-roofed hut, then a log cabin. Each home keeps its whole history:
// who built it, when and why, who has lived there, what happened to it.
// If its people leave or die it stands empty and falls slowly to ruin, and
// someone else may take it on. Nothing here is made when the player comes
// near: every dwelling was built, day by day, by the person who lives in
// it.

// dwelling stages: what the timber has built.
var dwellStages = []struct {
	Kind   string
	Timber int // timber needed to have built it
	Desc   string
}{
	{"camp", 0, "a bedroll by a fire ring"},
	{"lean-to", 6, "a lean-to of poles and boughs against a bank"},
	{"hut", 16, "a round hut of wattle and turf with a door of planks"},
	{"cabin", 32, "a log cabin with a stone chimney"},
}

// Dwelling: a home someone made outside the village, and its history.
type Dwelling struct {
	ID          int
	Stage       int
	TX, TY      int
	Built       int // the day it was begun (day index + 1)
	Builder     int
	BuilderName string
	Why         string
	Timber      int
	Residents   []int // who lives there now
	Story       []DwellNote
	Empty       int  `json:",omitempty"` // the day it was left empty (day index + 1)
	Ruined      bool `json:",omitempty"`
	shelter     *Object
	bed         *Object
	fire        *Object
}

// DwellNote: something that happened at a dwelling.
type DwellNote struct {
	Day  int
	Text string
}

func (d *Dwelling) note(w *World, text string) {
	d.Story = append(d.Story, DwellNote{Day: w.Day(), Text: text})
}

// dwellingOf: the home someone has made for themselves, if any.
func (w *World) dwellingOf(a *Actor) *Dwelling {
	for _, d := range w.Dwellings {
		for _, id := range d.Residents {
			if id == a.ID {
				return d
			}
		}
	}
	return nil
}

// settleMotive: why this person might leave to live apart ("" if they
// wouldn't). Rare by nature: most people are content in the village.
func (w *World) settleMotive(a *Actor) string {
	n := a.NPC
	if n == nil || n.Dead || n.Jailed || a.Removed || n.Role == RoleChild || n.Age < 20 || a == w.Player || n.Role == RoleTraveller {
		return ""
	}
	if n.Spouse != 0 || len(n.Children) > 0 {
		return "" // a family to keep (a whole household moving is another matter)
	}
	switch {
	case n.Home == nil:
		return "had no roof of their own"
	case n.Tr.Social < 0.22 && n.Age >= 30:
		return "never took to company"
	case strings.Contains(strings.ToLower(n.Ambition), "alone") || strings.Contains(strings.ToLower(n.Ambition), "woods") || strings.Contains(strings.ToLower(n.Ambition), "quiet"):
		return "always dreamed of a life in the woods"
	}
	return ""
}

// settlersDay: each day, perhaps someone decides to go; those who have gone
// work on their homes; empty homes decay.
func (w *World) settlersDay() {
	living := 0
	for _, d := range w.Dwellings {
		if len(d.Residents) > 0 {
			living++
		}
	}
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Region != "" {
			continue
		}
		if d := w.dwellingOf(a); d != nil {
			if n.Dead || a.Removed && n.Away == "" {
				w.leaveDwelling(d, a, "died")
			}
			continue
		}
		if living >= 3 || n.Goal != nil && !n.Goal.Done && n.Goal.Kind == GoalSettle {
			continue
		}
		why := w.settleMotive(a)
		if why == "" || !w.Rng.Chance(0.02) {
			continue
		}
		n.Goal = &Goal{Kind: GoalSettle, Since: w.Day(), Note: why}
		living++
	}
	for _, d := range w.Dwellings {
		if len(d.Residents) == 0 && d.Empty > 0 && !d.Ruined && w.Day()-d.Empty > 3*DaysPerSeason {
			d.Ruined = true
			d.note(w, "fell into ruin, empty and unmended")
			w.placeDwelling(d)
		}
	}
	// someone who has gone settles: a site, a fire, a bedroll
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Goal == nil || n.Goal.Done || n.Goal.Kind != GoalSettle || a.Removed || n.Dead {
			continue
		}
		if w.dwellingOf(a) == nil {
			w.foundDwelling(a, n.Goal.Note)
		}
	}
}

// foundDwelling: they choose a spot and make camp (or take on an empty
// home someone else left).
func (w *World) foundDwelling(a *Actor, why string) {
	n := a.NPC
	for _, d := range w.Dwellings {
		if len(d.Residents) == 0 {
			d.Residents = append(d.Residents, a.ID)
			d.Empty = 0
			if d.Ruined {
				d.Ruined = false
				d.Stage = 0
				d.Timber = 0
				d.note(w, fmt.Sprintf("%s found the ruin and began to make it a home again (%s)", a.Name, why))
			} else {
				d.note(w, fmt.Sprintf("%s came to live here (%s)", a.Name, why))
			}
			w.placeDwelling(d)
			w.settleIn(a, d)
			return
		}
	}
	tx, ty, ok := w.dwellingSite(a)
	if !ok {
		return // nowhere suitable this time
	}
	w.NextDwellID++
	d := &Dwelling{ID: w.NextDwellID, TX: tx, TY: ty, Built: w.dayIndex() + 1, Builder: a.ID, BuilderName: a.Name, Why: why}
	d.note(w, fmt.Sprintf("%s left the village and made camp here: %s", a.Name, why))
	d.Residents = []int{a.ID}
	w.Dwellings = append(w.Dwellings, d)
	w.placeDwelling(d)
	w.settleIn(a, d)
	w.PostNotice(fmt.Sprintf("%s has gone to live out in %s.", a.Name, w.placeName(float64(tx*TS), float64(ty*TS))))
	n.Remember(w, MemQuestDone, 0, 0.7, "left the village to live apart")
}

// settleIn: their bed is at the dwelling now.
func (w *World) settleIn(a *Actor, d *Dwelling) {
	n := a.NPC
	if n.Bed != nil && n.Bed.Spots != nil && n.BedSpot < len(n.Bed.Spots) && n.Bed.Spots[n.BedSpot].Res == a {
		n.Bed.Spots[n.BedSpot].Res = nil
	}
	n.Bed, n.BedSpot = d.bed, 0
	if n.Home != nil {
		var keep []*Actor
		for _, r := range n.Home.Residents {
			if r != a {
				keep = append(keep, r)
			}
		}
		n.Home.Residents = keep
		n.Home = nil
	}
}

// leaveDwelling: someone goes (or dies); an empty home starts to decay.
func (w *World) leaveDwelling(d *Dwelling, a *Actor, how string) {
	var keep []int
	for _, id := range d.Residents {
		if id != a.ID {
			keep = append(keep, id)
		}
	}
	d.Residents = keep
	d.note(w, fmt.Sprintf("%s %s", a.Name, how))
	if len(keep) == 0 {
		d.Empty = w.Day()
	}
}

// dwellingSite: somewhere in the woods, near water, well away from the
// village, nobody else's home, and not on anyone's path.
func (w *World) dwellingSite(a *Actor) (int, int, bool) {
	m := w.Over
	r := e.NewRand(uint64(a.ID)*0x9e3779b97f4a7c15 + uint64(w.dayIndex()))
	type site struct {
		x, y  int
		score float64
	}
	var sites []site
	taken := w.grid().taken
	for tries := 0; tries < 400; tries++ {
		tx, ty := 4+r.Intn(m.W-8), 4+r.Intn(m.H-8)
		if m.At(tx, ty) != TGrass || !m.Walkable(tx, ty) || taken[ty*m.W+tx] || taken[ty*m.W+tx+1] {
			continue
		}
		if math.Hypot(float64(tx)-60, float64(ty)-45.5) < 24 || w.nearHouses(tx, ty, 8) || w.inHayField(tx, ty) {
			continue
		}
		near := false
		for _, d := range w.Dwellings {
			if iabs(d.TX-tx) < 12 && iabs(d.TY-ty) < 12 {
				near = true
			}
		}
		for _, h := range w.Eco.Homes {
			if h.TX >= 0 && iabs(int(h.TX)-tx) < 4 && iabs(int(h.TY)-ty) < 4 {
				near = true // not on top of a den
			}
		}
		if near {
			continue
		}
		trees := w.treesNear(tx, ty, 4)
		if trees < 3 {
			continue
		}
		score := float64(min(trees, 10))
		if w.waterWithin(tx, ty, 10) {
			score += 8
		}
		// apart, but not so far they can't walk in for work, market and
		// chapel
		if dv := math.Hypot(float64(tx)-60, float64(ty)-45.5); dv > 34 {
			score -= (dv - 34) / 3
		}
		if score > 0 {
			sites = append(sites, site{tx, ty, score})
		}
	}
	sort.SliceStable(sites, func(i, j int) bool { return sites[i].score > sites[j].score })
	// the best site they can actually walk to from the village
	ax, ay := a.TileXY()
	if a.Map != m {
		ax, ay = 60, 46
	}
	for i, s := range sites {
		if i >= 6 {
			break
		}
		if w.FindPath(a, m, ax, ay, s.x, s.y, nil) != nil {
			return s.x, s.y, true
		}
	}
	return 0, 0, false
}

func (w *World) waterWithin(tx, ty, r int) bool {
	m := w.Over
	for y := ty - r; y <= ty+r; y++ {
		for x := tx - r; x <= tx+r; x++ {
			if t := m.At(x, y); m.In(x, y) && (t == TWater || t == TDeep) {
				return true
			}
		}
	}
	return false
}

// placeDwelling puts a dwelling's things on the map as it now stands
// (they're rebuilt from the record on load).
func (w *World) placeDwelling(d *Dwelling) {
	m := w.Over
	for _, o := range []*Object{d.shelter, d.fire} {
		if o != nil {
			w.RemoveObject(o)
		}
	}
	d.shelter, d.fire = nil, nil
	x, y := tileCenter(d.TX, d.TY)
	if d.Ruined {
		o := w.put(m, OShelter, d.TX, d.TY, 2, 1, nativeArt(18, 31, PaintShelter(d.Stage, true)))
		o.Name, o.dwell, o.Var = "Tumbledown "+dwellStages[d.Stage].Kind, d.ID, d.Stage
		d.shelter = o
		if d.bed != nil {
			w.RemoveObject(d.bed)
			d.bed = nil
		}
		return
	}
	if d.Stage > 0 {
		o := w.put(m, OShelter, d.TX, d.TY, 2, 1, nativeArt(18, 31, PaintShelter(d.Stage, false)))
		o.Name, o.dwell, o.Var = capFirst(dwellStages[d.Stage].Kind), d.ID, d.Stage
		d.shelter = o
	}
	if d.bed == nil {
		b := &Object{Kind: OBedroll, Map: m, X: x - 10, Y: y + 14, TX: d.TX, TY: d.TY + 1, Bld: -1}
		b.Art = single(PaintBedroll(), 14, 9)
		b.Flat, b.dwell = true, d.ID
		b.addSpot(0, -8, DirDown, SpSleep)
		w.AddObject(b)
		d.bed = b
	}
	if d.Stage < 3 {
		f := w.put(m, OCampfire, d.TX+2, d.TY+1, 1, 1, &Art{Frames: []*Img{PaintCampfire(0), PaintCampfire(1), PaintCampfire(2), PaintCampfire(3)}, OX: 15, OY: 26})
		f.dwell = d.ID
		d.fire = f
	}
	for _, id := range d.Residents {
		if a := w.actorByID(id); a != nil && a.NPC != nil {
			a.NPC.Bed, a.NPC.BedSpot = d.bed, 0
		}
	}
	if g := w.ecoG; g != nil {
		g.taken[d.TY*m.W+d.TX] = true
	}
}

// restoreDwellings: after loading, the dwellings' things go back on the map.
func (w *World) restoreDwellings() {
	for _, d := range w.Dwellings {
		d.shelter, d.bed, d.fire = nil, nil, nil
		w.placeDwelling(d)
	}
}

// --------------------------------------------------------------------------
// Building it

// planSettling: someone living apart works on their home: felling a tree
// for timber, or building with what they've gathered.
func (w *World) planSettling(a *Actor) *Activity {
	d := w.dwellingOf(a)
	if d == nil || d.Ruined || d.Stage >= len(dwellStages)-1 || w.IsNight() || w.Weather.Rain > 0.5 {
		return nil
	}
	next := dwellStages[d.Stage+1]
	sx, sy := tileCenter(d.TX, d.TY+2)
	if d.Timber >= next.Timber {
		return newAct(ActLeisure, "building "+aOrAn(next.Kind), goTo(w.Over, sx, sy), useTick(AnWork, HHammer, 90, func(w *World, a *Actor, dm float64) {
			if w.Rng.Chance(dm * 0.8) {
				w.Sound("hammer", a)
				w.Emit(w.Over, PDebris, a.X, a.Y-10, 4, 2, 0xa07848)
			}
		}, func(w *World, a *Actor) bool {
			if d.Stage+1 < len(dwellStages) && d.Timber >= dwellStages[d.Stage+1].Timber {
				d.Stage++
				d.note(w, fmt.Sprintf("%s built %s", a.Name, dwellStages[d.Stage].Desc))
				w.placeDwelling(d)
				a.Say(pickStr(w, "There. A roof of my own.", "That'll keep the rain off.", "Not bad, if I say so myself."), 3)
			}
			return true
		}))
	}
	// timber: fell a tree near the site, one they can actually get to
	// (not across the river or up a crag)
	var near []*Object
	for _, o := range w.Over.Objects {
		if o.Kind == OTree && !o.Hidden && o.Var != 3 {
			if dd := dist(o.X, o.Y, sx, sy); dd > 2*TS && dd < 12*TS {
				near = append(near, o)
			}
		}
	}
	sort.Slice(near, func(i, j int) bool {
		return dist(near[i].X, near[i].Y, sx, sy) < dist(near[j].X, near[j].Y, sx, sy)
	})
	var best *Object
	ax, ay := a.TileXY()
	for i, o := range near {
		if i >= 8 {
			break
		}
		tx, ty := int(o.X)/TS, int(o.Y+12)/TS
		if a.Map == w.Over && w.FindPath(a, w.Over, ax, ay, tx, ty, nil) != nil {
			best = o
			break
		}
	}
	if best == nil {
		return nil
	}
	t := best
	return newAct(ActLeisure, "felling timber for "+possessive(a)+" "+next.Kind, goTo(t.Map, t.X, t.Y+12), &Step{Kind: SFace, X: t.X, Y: t.Y},
		useTick(AnWork, HAxe, 40, func(w *World, a *Actor, dm float64) {
			if w.Rng.Chance(dm * 1.2) {
				w.Sound("chop", a)
				w.Emit(t.Map, PDebris, t.X, t.Y-10, 8, 2, 0xc89a68)
				t.HitT = 0.1
			}
		}, func(w *World, a *Actor) bool {
			if !t.Hidden {
				w.FellTree(t)
				d.Timber += 4
			}
			return true
		}))
}

// possessive: "their" (the valley's records don't keep anyone's sex).
func possessive(a *Actor) string { return "their" }

// --------------------------------------------------------------------------
// Looking at it

// dwellLook: what a dwelling tells you, and its history as the valley
// knows it.
func (w *World) dwellLook(o *Object) string {
	var d *Dwelling
	for _, x := range w.Dwellings {
		if x.ID == o.dwell {
			d = x
		}
	}
	if d == nil {
		return "Someone's home."
	}
	desc := dwellStages[d.Stage].Desc
	var b strings.Builder
	if d.Ruined {
		fmt.Fprintf(&b, "What's left of %s: fallen in, nettles through the floor. ", desc)
	} else {
		fmt.Fprintf(&b, "%s. ", capFirst(desc))
	}
	fmt.Fprintf(&b, "%s began it on day %d (%s).", d.BuilderName, d.Built, d.Why)
	if len(d.Residents) > 0 {
		var names []string
		for _, id := range d.Residents {
			if a := w.actorByID(id); a != nil {
				names = append(names, a.Name)
			}
		}
		fmt.Fprintf(&b, " %s lives here now.", strings.Join(names, " and "))
	} else if d.Empty > 0 {
		fmt.Fprintf(&b, " Nobody has lived here since day %d.", d.Empty)
	}
	if n := len(d.Story); n > 1 {
		fmt.Fprintf(&b, " Last: %s.", d.Story[n-1].Text)
	}
	return b.String()
}

// PaintShelter: a home at each stage (and fallen in).
func PaintShelter(stage int, ruined bool) *Img {
	m := e.NewImage(36, 32)
	wood, dark, turf, stone := e.Hex(0x8a6038), e.Hex(0x5a3e24), e.Hex(0x5a7a3a), e.Hex(0x8a8a88)
	switch stage {
	case 1: // lean-to: poles slanting to the ground, boughs over them
		for i := 0; i < 6; i++ {
			m.Line(4+i*5, 30, 10+i*4, 10, wood)
		}
		m.FillRect(8, 10, 24, 3, dark)
		for i := 0; i < 14; i++ {
			m.Set(6+i*2, 14+i%3*4, e.Hex(0x3a6a2a))
		}
	case 2: // hut: a round wall and a turf dome, a plank door
		m.FillEllipse(4, 14, 28, 17, e.Hex(0x9a7a50))
		m.FillEllipse(2, 4, 32, 18, turf)
		m.FillEllipse(5, 6, 26, 9, e.Hex(0x6a8a44))
		m.FillRect(15, 21, 7, 10, dark)
		m.VLine(18, 21, 10, wood)
	default: // cabin: logs, a stone chimney, a pitched roof
		for i := 0; i < 5; i++ {
			m.FillRect(3, 16+i*3, 30, 2, wood)
			m.HLine(3, 32, 18+i*3, dark)
		}
		for i := 0; i < 10; i++ {
			m.HLine(2+i, 33-i, 15-i, e.Hex(0x6a4a2a))
		}
		m.FillRect(27, 2, 5, 14, stone)
		m.FillRect(15, 22, 7, 9, dark)
		m.FillRect(6, 20, 5, 4, e.Hex(0xd8c070))
	}
	if ruined {
		// gaps, a fallen roof, weeds
		for y := 0; y < m.H; y++ {
			for x := 0; x < m.W; x++ {
				if (x*7+y*13)%9 == 0 || y < 12 && (x+y)%4 == 0 {
					m.Set(x, y, 0)
				}
			}
		}
		for i := 0; i < 8; i++ {
			m.Set(4+i*4, 30-i%3, e.Hex(0x4a7a2a))
		}
	}
	m.Outline(cOutline)
	return m
}
