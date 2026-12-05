package game

import (
	"math"
	"sort"

	e "github.com/b-neless/7ds/engine"
)

// Birds you can see. Around you outdoors in the valley, the birds of the
// part of the valley you stand in are shown as they live: as many of each
// kind as there are about (and none of a kind that isn't there), each
// where its kind belongs and doing what its kind does. Small birds sit in
// the crowns of the real trees, on ridges, posts and bushes, and drop to
// the grass to feed; woodpeckers cling to the trunks; partridges, pheasants
// and crows walk the fields; herons stand at the water's edge and swans
// and geese swim; kestrels hang over the meadow and drop on what they see;
// buzzards and eagles circle high up; swallows sweep low over the grass;
// owls come out at dusk. Come too close and they go, as their kind does
// (a robin lets you near, a heron won't), off to another perch or away;
// a flock goes together. They roost at dark and shelter in heavy rain.
//
// These are the country's counted birds made visible, not separate
// creatures: they come and go at the edge of sight, and they're no more
// and no fewer than the numbers living here. Every one you see goes in
// your bird book.

// live bird states
const (
	lbPerch = iota
	lbGround
	lbFly
	lbSoar
	lbHover
	lbStoop
	lbSwim
	lbWade
	lbSweep // a swallow's endless low hunting flight
)

// how a kind of bird lives, to be seen
const (
	bmPercher = iota // sits up, feeds on the ground or in the trees
	bmWalker         // walks the ground (partridge, pheasant, crane)
	bmClimber        // clings to trunks (woodpecker)
	bmAerial         // always on the wing (swallow)
	bmSoarer         // circles high (buzzard, eagle, raven)
	bmHoverer        // hangs in the air over grass (kestrel)
	bmHigh           // fast and high (falcon)
	bmWader          // stands at the water's edge
	bmSwimmer        // swims (swan, goose)
	bmDiver          // sits over water and dives (kingfisher)
	bmNight          // an owl
)

// perch kinds, as a mask
const (
	pkTree = 1 << iota
	pkRoof
	pkPost
	pkBush
	pkRock
)

type birdHabit struct {
	Mode   int
	Perch  int     // where it sits
	Ground float64 // how much of its time it feeds on the ground
	Flush  float64 // how close (tiles) you can come before it goes
	Flock  [2]int  // how many go about together
	Speed  float64 // flying speed, world units a second
	Seen   float64 // how easily it's seen (0..1+)
}

var birdHabits = map[string]birdHabit{
	"sparrow":    {bmPercher, pkRoof | pkPost | pkBush | pkTree, 0.5, 2.5, [2]int{3, 6}, 75, 1},
	"chaffinch":  {bmPercher, pkTree | pkPost | pkBush, 0.35, 2.5, [2]int{1, 2}, 75, 0.8},
	"goldfinch":  {bmPercher, pkBush | pkTree | pkPost, 0.15, 2.5, [2]int{4, 8}, 75, 0.9},
	"robin":      {bmPercher, pkPost | pkBush | pkTree, 0.4, 1.8, [2]int{1, 1}, 70, 1},
	"blackbird":  {bmPercher, pkTree | pkRoof | pkPost | pkBush, 0.5, 3, [2]int{1, 2}, 75, 1},
	"swallow":    {bmAerial, pkRoof, 0, 2, [2]int{2, 5}, 120, 1},
	"starling":   {bmPercher, pkRoof | pkTree, 0.55, 3, [2]int{4, 10}, 90, 1},
	"woodpecker": {bmClimber, pkTree, 0, 4, [2]int{1, 1}, 80, 0.7},
	"bluetit":    {bmPercher, pkTree | pkBush, 0.05, 2, [2]int{1, 3}, 70, 0.8},
	"woodpigeon": {bmPercher, pkTree | pkRoof, 0.5, 3.5, [2]int{1, 3}, 95, 1},
	"dove":       {bmPercher, pkRoof | pkPost | pkTree, 0.4, 3, [2]int{1, 2}, 90, 1},
	"pheasant":   {bmWalker, 0, 1, 3, [2]int{1, 2}, 85, 0.8},
	"partridge":  {bmWalker, 0, 1, 4, [2]int{3, 8}, 85, 0.6},
	"quail":      {bmWalker, 0, 1, 2, [2]int{1, 1}, 80, 0.2},
	"crow":       {bmPercher, pkTree | pkRoof | pkPost, 0.65, 5, [2]int{1, 3}, 80, 1.2},
	"raven":      {bmSoarer, pkRock | pkTree, 0.2, 6, [2]int{1, 2}, 85, 2},
	"magpie":     {bmPercher, pkTree | pkPost | pkRoof, 0.5, 4, [2]int{1, 2}, 75, 1.1},
	"jay":        {bmPercher, pkTree, 0.3, 4, [2]int{1, 1}, 75, 0.8},
	"kestrel":    {bmHoverer, pkPost | pkTree, 0, 5, [2]int{1, 1}, 85, 3},
	"buzzard":    {bmSoarer, pkTree | pkPost, 0.1, 6, [2]int{1, 2}, 70, 3},
	"falcon":     {bmHigh, pkRock | pkRoof, 0, 6, [2]int{1, 1}, 170, 3},
	"eagle":      {bmSoarer, pkRock, 0, 8, [2]int{1, 1}, 75, 4},
	"tawnyowl":   {bmNight, pkTree, 0, 3, [2]int{1, 1}, 60, 0.6},
	"barnowl":    {bmNight, pkRoof | pkPost, 0, 3, [2]int{1, 1}, 55, 1},
	"heron":      {bmWader, pkTree, 0, 7, [2]int{1, 1}, 50, 1.5},
	"kingfisher": {bmDiver, pkPost | pkTree | pkBush, 0, 4, [2]int{1, 1}, 130, 1},
	"goose":      {bmSwimmer, 0, 0.4, 5, [2]int{3, 8}, 80, 1.2},
	"swan":       {bmSwimmer, 0, 0, 4, [2]int{1, 2}, 70, 1.5},
	"gull":       {bmSoarer, pkRoof | pkPost, 0.2, 4, [2]int{2, 6}, 80, 1.5},
	"stork":      {bmWader, pkRoof, 0.3, 6, [2]int{1, 2}, 65, 1.5},
	"crane":      {bmWader, 0, 0.6, 8, [2]int{2, 4}, 70, 1.5},
}

// LiveBird: one bird in sight.
type LiveBird struct {
	Sp         int
	X, Y, H    float64 // where (H is the height above the world's zero)
	State      int
	FX, FY, FH float64 // a flight from
	TX, TY, TH float64 // and to
	T, Dur     float64
	Next       int     // the state on arrival
	Wait       float64 // till it next does something
	Face       int     // -1 left, 1 right
	Flap       float64
	Peck       float64 // head down while > 0
	CX, CY, R  float64 // soaring circle, or a swimmer's water
	Ang        float64
	Flock      int
	Seen       bool
	Leaving    bool
	Perch      int         // what it sits on: an object ID, -1-building index for a roof, 0 none
	Food       *lbFoodSpot // the food or water it's at
}

// lbSites: the places about you a bird might be.
type lbSites struct {
	trees, posts, bushes, rocks []*Object
	roofs                       []*Building
	grass, edge, water          [][2]int
}

const lbRange = 18 // tiles about you

func (w *World) liveBirdsActive() bool {
	p := w.Player
	return p != nil && p.Map != nil && p.Map == w.Over && w.Eco != nil && !p.Map.Indoor && !p.Map.Under
}

// liveBirdsStep: every tick.
func (w *World) liveBirdsStep(dt float64) {
	if !w.liveBirdsActive() {
		w.LiveBirds, w.lbFilled = nil, false
		return
	}
	p := w.Player
	if w.lbFilled && dist(p.X, p.Y, w.lbPX, w.lbPY) > 30*TS {
		w.LiveBirds, w.lbFilled = nil, false // somewhere else entirely
	}
	if !w.lbFilled {
		// coming out: the birds are already about
		w.lbFilled, w.lbPX, w.lbPY = true, p.X, p.Y
		for i := 0; i < 6; i++ {
			w.liveBirdsCensus(true)
		}
	}
	w.lbT -= dt
	if w.lbT <= 0 {
		w.lbT = 1.5
		w.lbPX, w.lbPY = p.X, p.Y
		if w.lbClock > 0 && w.Clock > w.lbClock {
			w.lbFoodsFound(math.Min(30, w.Clock-w.lbClock))
		}
		w.lbClock = w.Clock
		w.liveBirdsCensus(false)
		w.liveBirdsSeen()
	}
	keep := w.LiveBirds[:0]
	for _, b := range w.LiveBirds {
		w.liveBirdUpdate(b, dt)
		if b.Leaving && b.State == lbFly && b.T >= b.Dur {
			continue
		}
		if math.Abs(b.X-p.X) > 26*TS || math.Abs(b.Y-p.Y) > 20*TS {
			continue // out of sight behind you
		}
		keep = append(keep, b)
	}
	w.LiveBirds = keep
	w.liveBirdsFlush()
}

// birdCountHere: how many of a kind live in the part of the valley you're
// in (here, not away).
func (w *World) birdCountHere(bi int) (float64, *EcoRegion) {
	p := w.Player
	ri := w.ecoRegionAt(p.Map, p.X, p.Y)
	if ri < 0 {
		return 0, nil
	}
	rg := w.Eco.Regions[ri]
	if bi >= len(rg.Birds) {
		return 0, rg
	}
	return rg.Birds[bi].count(), rg
}

// liveBirdsWant: how many of each kind you'd see about you now.
func (w *World) liveBirdsWant() []float64 {
	want := make([]float64, len(Birds))
	p := w.Player
	ri := w.ecoRegionAt(p.Map, p.X, p.Y)
	if ri < 0 {
		return want
	}
	rg := w.Eco.Regions[ri]
	area := math.Max(400, float64((rg.X1-rg.X0)*(rg.Y1-rg.Y0)))
	// what's in view, measured as the country measures a land: the birds
	// are spread over their land by its woods, grass, water, gardens and
	// crags, so the heron's at the river and the jay in the woods
	m := p.Map
	ptx, pty := p.TileXY()
	loc := &EcoRegion{X0: ptx - 11, Y0: pty - 8, X1: ptx + 12, Y1: pty + 9}
	var trees []*Object
	for _, o := range m.Objects {
		if o.Kind == OTree && o.TX >= loc.X0 && o.TX < loc.X1 && o.TY >= loc.Y0 && o.TY < loc.Y1 {
			trees = append(trees, o)
		}
	}
	loc.measure(m, trees)
	view := float64((loc.X1 - loc.X0) * (loc.Y1 - loc.Y0))
	foods := w.lbFoods()
	day := w.Daylight()
	wet := 1.0
	if w.Weather.Rain > 0.5 || w.Weather.Kind == WStorm {
		wet = 0.35 // sheltering
	}
	for bi, b := range Birds {
		h, ok := birdHabits[b.Key]
		if !ok || bi >= len(rg.Birds) {
			continue
		}
		n := rg.Birds[bi].count()
		if n <= 0 {
			continue
		}
		active := day > 0.3
		if h.Mode == bmNight {
			active = day < 0.45
		}
		if !active {
			continue
		}
		share := view / area
		if hr := rg.birdHabitat(b); hr > 0 {
			hl := loc.birdHabitat(b) / hr
			if h.Mode == bmSoarer || h.Mode == bmHigh || h.Mode == bmHoverer {
				hl = math.Max(hl, share) // they range over everything
			}
			share = hl
		}
		v := n * share * 0.5 * h.Seen * wet
		// food put out draws the birds of the neighbourhood to it
		for _, f := range foods {
			if f.Bath && b.Size <= 1 || !f.Bath && !f.Carrion && seedEater(b) && (!f.SmallOnly || b.Size <= 1) || f.Carrion && b.Food[BFCarrion] >= 0.1 {
				v += math.Min(n*0.03, 3)
			}
		}
		cap := 4.0
		if b.Flock {
			cap = 10
		}
		if len(foods) > 0 && seedEater(b) {
			cap += 4
		}
		if b.Size >= 3 {
			cap = 2
		}
		want[bi] = math.Min(cap, math.Min(v, n))
	}
	return want
}

// liveBirdsCensus: birds arrive and leave so that what you see matches
// what lives here. fill: the scene is new (you've just come out), so
// they're already about rather than flying in.
func (w *World) liveBirdsCensus(fill bool) {
	want := w.liveBirdsWant()
	have := make([]int, len(Birds))
	for _, b := range w.LiveBirds {
		if !b.Leaving {
			have[b.Sp]++
		}
	}
	r := w.lbRand()
	rare := 0.12 // a scarce kind turns up now and then
	if fill {
		rare = 1.0 / 6 // (six passes on coming out)
	}
	var sites *lbSites
	total := 0
	for _, n := range have {
		total += n
	}
	for bi, b := range Birds {
		wt := want[bi]
		switch {
		case have[bi] > 0 && wt == 0:
			// none here now (or it's their hour to roost): they all go
			for k := 0; k < have[bi]; k++ {
				w.liveBirdLeave(bi)
			}
		case have[bi] > 0 && float64(have[bi]) > wt+1.5:
			w.liveBirdLeave(bi)
		case wt < 1 && have[bi] > 0 && r.Chance((1-wt)*0.04):
			w.liveBirdLeave(bi)
		case total < 32 && (float64(have[bi]) < math.Floor(wt+0.5) || wt < 1 && have[bi] == 0 && r.Chance(wt*rare)):
			if sites == nil {
				sites = w.lbFindSites()
			}
			n := 1
			if b.Flock {
				h := birdHabits[b.Key]
				n = h.Flock[0] + r.Intn(h.Flock[1]-h.Flock[0]+1)
				n = max(1, min(n, int(math.Ceil(wt))-have[bi]))
			}
			total += w.liveBirdArrive(bi, n, sites, fill)
		}
	}
}

// lbFindSites: what's about you.
func (w *World) lbFindSites() *lbSites {
	p := w.Player
	m := p.Map
	ptx, pty := p.TileXY()
	s := &lbSites{}
	R := float64(lbRange * TS)
	for _, o := range m.Objects {
		if o.Hidden || math.Abs(o.X-p.X) > R || math.Abs(o.Y-p.Y) > R {
			continue
		}
		switch o.Kind {
		case OTree:
			if o.Art != nil && len(o.Art.Frames) > 0 {
				s.trees = append(s.trees, o)
			}
		case OFence, OGate, OSign, OLamp, OWell, OTrainingPost, ONestBox:
			s.posts = append(s.posts, o)
		case OBush:
			s.bushes = append(s.bushes, o)
		case ORock:
			s.rocks = append(s.rocks, o)
		}
	}
	for _, b := range w.Buildings {
		if b.Map != m {
			continue
		}
		cx, cy := float64((b.X*2+b.W)*TS/2), float64((b.Y*2+b.H)*TS/2)
		if math.Abs(cx-p.X) < R+float64(b.W*TS/2) && math.Abs(cy-p.Y) < R {
			s.roofs = append(s.roofs, b)
		}
	}
	for ty := pty - lbRange; ty <= pty+lbRange; ty++ {
		for tx := ptx - lbRange; tx <= ptx+lbRange; tx++ {
			t := m.At(tx, ty)
			switch {
			case t.IsWater():
				s.water = append(s.water, [2]int{tx, ty})
			case (t == TGrass || t == TFarm || t == TDirt) && m.BldAt(tx, ty) < 0:
				s.grass = append(s.grass, [2]int{tx, ty})
				if m.At(tx+1, ty).IsWater() || m.At(tx-1, ty).IsWater() || m.At(tx, ty+1).IsWater() || m.At(tx, ty-1).IsWater() {
					s.edge = append(s.edge, [2]int{tx, ty})
				}
			}
		}
	}
	return s
}

// ---------------------------------------------------------------------
// Where a bird sits, and how high that is

// treeCrown: the crown of a tree, from the same measures its model is
// built from: the height of its top, the crown's middle and its radius.
func treeCrown(o *Object) (top, mid, rad, trunk float64) {
	plant, width, height, _ := treeDims(o)
	switch plant {
	case plantPine:
		th := height * 0.16
		return height, th + (height-th)*0.35, width * 0.5 * 0.8, th
	case plantBirch:
		th := height * 0.5
		r := width * 0.36
		return th + r*1.6 + r*0.7, th + r*0.7, r, th
	}
	th := height * 0.34
	r := width * 0.42
	cy := th + r*0.62
	return cy + r*0.62 + r*0.5, cy, r, th
}

// lbPerchAt: a spot on a perch: where, and how high.
func (w *World) lbPerchAt(m *Map, kind int, o *Object, b *Building, r interface{ FRange(a, b float64) float64 }) (x, y, h float64) {
	switch kind {
	case pkTree:
		top, mid, rad, _ := treeCrown(o)
		g := m.GroundY(o.X, o.Y)
		lean := shapeOf(o).Lean
		a := r.FRange(0, 1)
		if a < 0.4 {
			return o.X + r.FRange(-rad*0.2, rad*0.2) + top*lean, o.Y + rad*0.25, g + top - 2
		}
		side := 1.0
		if a < 0.7 {
			side = -1
		}
		h := mid + rad*r.FRange(0, 0.4)
		return o.X + side*rad*r.FRange(0.75, 0.95) + h*lean, o.Y + rad*0.3, g + h
	case pkRoof:
		zb, zf := float64(b.Y*TS)+6, float64((b.Y+b.H)*TS)
		half := (zf - zb) / 2
		rise := half * 0.44
		if b.Style.Roof == 1 {
			rise = half * 0.54
		}
		ridge := b.base3D() + float64(facadeHeight(b.Style))*kV + rise + 3
		return float64(b.X*TS) + r.FRange(8, float64(b.W*TS)-8), (zb + zf) / 2, ridge
	case pkRock:
		g := m.GroundY(o.X, o.Y)
		hh := 10 * kV
		if o.Art != nil {
			hh = float64(o.Art.scaled().OY) * kV * 0.8
		}
		return o.X + r.FRange(-4, 4), o.Y - 2, g + hh
	case pkBush:
		g := m.GroundY(o.X, o.Y)
		hh := 8 * kV
		if o.Art != nil {
			hh = float64(o.Art.scaled().OY) * kV * 0.85
		}
		return o.X + r.FRange(-5, 5), o.Y, g + hh
	}
	// a post: the top of it
	g := m.GroundY(o.X, o.Y)
	hh := 15 * kV
	switch o.Kind {
	case OWell:
		hh = 22 * kV
	case OLamp, OSign:
		if o.Art != nil {
			hh = float64(o.Art.scaled().OY) * kV * 0.95
		}
	}
	return o.X, o.Y, g + hh
}

// lbPickPerch: a perch of the kinds the bird uses, near (x, y) if it can.
func (w *World) lbPickPerch(bi int, s *lbSites, nearX, nearY, avoidX, avoidY, avoidR float64) (x, y, h float64, id int, ok bool) {
	b := Birds[bi]
	hb := birdHabits[b.Key]
	r := w.lbRand()
	m := w.Player.Map
	type cand struct {
		kind int
		o    *Object
		bl   *Building
		x, y float64
		wt   float64
	}
	var cs []cand
	add := func(kind int, o *Object, bl *Building, x, y, wt float64) {
		if hb.Perch&kind == 0 || wt <= 0 {
			return
		}
		if avoidR > 0 && dist(x, y, avoidX, avoidY) < avoidR {
			return
		}
		d := dist(x, y, nearX, nearY)
		q := d / (5 * TS)
		cs = append(cs, cand{kind, o, bl, x, y, wt / (1 + q*q*q)})
	}
	forest := b.Forest + 0.002
	garden := b.Garden + 0.002
	meadow := b.Meadow + 0.002
	for _, o := range s.trees {
		add(pkTree, o, nil, o.X, o.Y, forest+garden*0.5)
	}
	for _, o := range s.posts {
		add(pkPost, o, nil, o.X, o.Y, (garden+meadow)*0.6)
	}
	for _, o := range s.bushes {
		add(pkBush, o, nil, o.X, o.Y, (garden+meadow)*0.7)
	}
	for _, o := range s.rocks {
		add(pkRock, o, nil, o.X, o.Y, b.Cliff+meadow*0.3+0.002)
	}
	for _, bl := range s.roofs {
		add(pkRoof, nil, bl, float64((bl.X*2+bl.W)*TS/2), float64((bl.Y*2+bl.H)*TS/2), garden*1.5)
	}
	if len(cs) == 0 {
		return 0, 0, 0, 0, false
	}
	tot := 0.0
	for _, c := range cs {
		tot += c.wt
	}
	pick := r.Float() * tot
	c := cs[len(cs)-1]
	for _, cc := range cs {
		if pick < cc.wt {
			c = cc
			break
		}
		pick -= cc.wt
	}
	x, y, h = w.lbPerchAt(m, c.kind, c.o, c.bl, r)
	if c.o != nil {
		id = c.o.ID
	} else {
		for i, bl := range w.Buildings {
			if bl == c.bl {
				id = -1 - i
			}
		}
	}
	return x, y, h, id, true
}

// lbPickTile: a tile from a list, near (x, y), away from danger.
func (w *World) lbPickTile(list [][2]int, nearX, nearY, avoidX, avoidY, avoidR float64) (float64, float64, bool) {
	if len(list) == 0 {
		return 0, 0, false
	}
	r := w.lbRand()
	best := -1
	bd := math.MaxFloat64
	for k := 0; k < 24; k++ {
		i := r.Intn(len(list))
		x, y := tileCenter(list[i][0], list[i][1])
		if avoidR > 0 && dist(x, y, avoidX, avoidY) < avoidR {
			continue
		}
		if d := dist(x, y, nearX, nearY) + r.FRange(0, 2*TS); d < bd {
			bd, best = d, i
		}
	}
	if best < 0 {
		return 0, 0, false
	}
	x, y := tileCenter(list[best][0], list[best][1])
	return x + r.FRange(-10, 10), y + r.FRange(-10, 10), true
}

// lbPlace: where a bird of this kind would be found about here, and how
// it'd be doing it.
func (w *World) lbPlace(bi int, s *lbSites, nearX, nearY, avoidX, avoidY, avoidR float64) (b LiveBird, ok bool) {
	bd := Birds[bi]
	hb := birdHabits[bd.Key]
	m := w.Player.Map
	r := w.lbRand()
	b.Sp = bi
	b.Face = 1
	if r.Chance(0.5) {
		b.Face = -1
	}
	ground := func(list [][2]int, state int) bool {
		x, y, ok := w.lbPickTile(list, nearX, nearY, avoidX, avoidY, avoidR)
		if !ok {
			return false
		}
		b.X, b.Y, b.H, b.State = x, y, m.GroundY(x, y), state
		b.Wait = r.FRange(3, 14)
		return true
	}
	air := func(list [][2]int, state int, hgt float64) bool {
		x, y, ok := w.lbPickTile(list, nearX, nearY, avoidX, avoidY, avoidR)
		if !ok {
			return false
		}
		b.CX, b.CY, b.R = x, y, r.FRange(2.5, 5)*TS
		b.Ang = r.FRange(0, 2*math.Pi)
		b.X, b.Y = x+math.Cos(b.Ang)*b.R, y+math.Sin(b.Ang)*b.R*0.7
		b.H, b.State = m.GroundY(x, y)+hgt, state
		b.Wait = r.FRange(8, 25)
		return true
	}
	if hb.Mode == bmPercher || hb.Mode == bmWalker || hb.Mode == bmSoarer || hb.Mode == bmSwimmer && bd.Key == "goose" {
		if f := w.lbPickFood(bi, nearX, nearY); f != nil && r.Chance(0.7) {
			b.Food = f
			b.X, b.Y, b.H = f.X+r.FRange(-7, 7), f.Y+r.FRange(-4, 4), f.H
			b.State = lbPerch
			if f.Pile != nil || f.Carrion || hb.Mode != bmPercher {
				// (a pheasant takes what's dropped under the table)
				b.State = lbGround
				b.H = m.GroundY(b.X, b.Y)
			} else {
				b.X = f.X + r.FRange(-4, 4)
				b.Y = f.Y + 2
			}
			b.Wait = r.FRange(6, 20)
			return b, true
		}
	}
	switch hb.Mode {
	case bmPercher, bmClimber, bmNight:
		if hb.Mode == bmClimber {
			if len(s.trees) == 0 {
				return b, false
			}
			o := s.trees[r.Intn(len(s.trees))]
			_, _, _, th := treeCrown(o)
			b.X, b.Y, b.H, b.State, b.Perch = o.X, o.Y+7, m.GroundY(o.X, o.Y)+th*r.FRange(0.5, 0.9), lbPerch, o.ID
			b.Wait = r.FRange(4, 12)
			return b, true
		}
		if hb.Ground > 0 && r.Chance(hb.Ground) && ground(s.grass, lbGround) {
			return b, true
		}
		x, y, h, id, ok := w.lbPickPerch(bi, s, nearX, nearY, avoidX, avoidY, avoidR)
		if !ok {
			if hb.Ground > 0 && ground(s.grass, lbGround) {
				return b, true
			}
			return b, false
		}
		b.X, b.Y, b.H, b.State, b.Perch = x, y, h, lbPerch, id
		b.Wait = r.FRange(4, 18)
		return b, true
	case bmWalker:
		return b, ground(s.grass, lbGround)
	case bmAerial:
		list := s.grass
		if len(s.water) > 0 && r.Chance(0.4) {
			list = s.water
		}
		return b, air(list, lbSweep, r.FRange(12, 40))
	case bmSoarer:
		if hb.Ground > 0 && r.Chance(hb.Ground) {
			if bd.Key == "gull" && len(s.water) > 0 {
				return b, ground(s.water, lbSwim)
			}
			if x, y, h, id, ok := w.lbPickPerch(bi, s, nearX, nearY, avoidX, avoidY, avoidR); ok {
				b.X, b.Y, b.H, b.State, b.Perch = x, y, h, lbPerch, id
				b.Wait = r.FRange(6, 20)
				return b, true
			}
		}
		list := s.grass
		if bd.Key == "gull" && len(s.water) > 0 {
			list = s.water
		}
		ok := air(list, lbSoar, r.FRange(110, 190))
		b.R *= 1.4
		return b, ok
	case bmHoverer:
		if r.Chance(0.3) {
			if x, y, h, id, ok := w.lbPickPerch(bi, s, nearX, nearY, avoidX, avoidY, avoidR); ok {
				b.X, b.Y, b.H, b.State, b.Perch = x, y, h, lbPerch, id
				b.Wait = r.FRange(6, 16)
				return b, true
			}
		}
		ok := air(s.grass, lbHover, r.FRange(55, 80))
		b.X, b.Y = b.CX, b.CY
		return b, ok
	case bmHigh:
		ok := air(s.grass, lbSoar, r.FRange(150, 210))
		b.R *= 2
		return b, ok
	case bmWader:
		if bd.Key == "stork" && r.Chance(0.25) {
			if x, y, h, id, ok := w.lbPickPerch(bi, s, nearX, nearY, avoidX, avoidY, avoidR); ok {
				b.X, b.Y, b.H, b.State, b.Perch = x, y, h, lbPerch, id
				b.Wait = r.FRange(6, 20)
				return b, true
			}
		}
		if ground(s.edge, lbWade) {
			return b, true
		}
		if hb.Ground > 0 {
			return b, ground(s.grass, lbGround)
		}
		return b, false
	case bmSwimmer:
		if hb.Ground > 0 && r.Chance(hb.Ground) && ground(s.edge, lbGround) {
			return b, true
		}
		return b, ground(s.water, lbSwim)
	case bmDiver:
		if len(s.edge) == 0 {
			return b, false
		}
		x, y, ok := w.lbPickTile(s.edge, nearX, nearY, avoidX, avoidY, avoidR)
		if !ok {
			return b, false
		}
		// a low branch or post over the water: sit at the edge, a little up
		b.X, b.Y, b.H, b.State = x, y, m.GroundY(x, y)+9*kV, lbPerch
		b.Wait = r.FRange(5, 15)
		return b, true
	}
	return b, false
}

// liveBirdArrive: n birds of a kind come into sight (a flock together).
func (w *World) liveBirdArrive(bi, n int, s *lbSites, fill bool) int {
	p := w.Player
	r := w.lbRand()
	w.lbFlock++
	nearX, nearY := p.X+r.FRange(-8, 8)*TS, p.Y+r.FRange(-5, 5)*TS
	added := 0
	for i := 0; i < n; i++ {
		b, ok := w.lbPlace(bi, s, nearX, nearY, p.X, p.Y, birdHabits[Birds[bi].Key].Flush*TS*1.2)
		if !ok {
			break
		}
		if n > 1 {
			b.Flock = w.lbFlock
			nearX, nearY = b.X, b.Y
		}
		nb := b
		if !fill {
			// it flies in from out of sight
			dx, dy := nb.X-p.X, nb.Y-p.Y
			l := math.Max(1, math.Hypot(dx, dy))
			sx, sy := p.X+dx/l*16*TS+r.FRange(-40, 40), p.Y+dy/l*11*TS+r.FRange(-40, 40)
			w.lbFlyTo(&nb, sx, sy, nb.H+110, nb.X, nb.Y, nb.H, nb.State)
		}
		w.LiveBirds = append(w.LiveBirds, &nb)
		added++
	}
	return added
}

// liveBirdLeave: one of a kind flies off out of sight.
func (w *World) liveBirdLeave(bi int) {
	for _, b := range w.LiveBirds {
		if b.Sp == bi && !b.Leaving {
			w.lbFlyOff(b, w.Player.X, w.Player.Y)
			return
		}
	}
}

// lbFlyTo: off on a flight.
func (w *World) lbFlyTo(b *LiveBird, fx, fy, fh, tx, ty, th float64, next int) {
	sp := birdHabits[Birds[b.Sp].Key].Speed
	b.FX, b.FY, b.FH = fx, fy, fh
	b.TX, b.TY, b.TH = tx, ty, th
	d := math.Hypot(tx-fx, ty-fy) + math.Abs(th-fh)*0.5
	b.T, b.Dur = 0, math.Max(0.4, d/sp)
	b.X, b.Y, b.H = fx, fy, fh
	b.Next = next
	b.State = lbFly
	if tx > fx {
		b.Face = 1
	} else if tx < fx {
		b.Face = -1
	}
}

// lbFlyOff: away out of sight, from whatever put it up.
func (w *World) lbFlyOff(b *LiveBird, fromX, fromY float64) {
	dx, dy := b.X-fromX, b.Y-fromY
	l := math.Hypot(dx, dy)
	if l < 1 {
		dx, dy, l = 1, -0.3, 1.05
	}
	b.Leaving, b.Food = true, nil
	w.lbFlyTo(b, b.X, b.Y, b.H, b.X+dx/l*18*TS, b.Y+dy/l*12*TS, b.H+120, lbFly)
}

// ---------------------------------------------------------------------
// Life, moment to moment

func (w *World) liveBirdUpdate(b *LiveBird, dt float64) {
	r := w.lbRand()
	m := w.Player.Map
	bd := Birds[b.Sp]
	hb := birdHabits[bd.Key]
	b.Flap += dt
	if b.Peck > 0 {
		b.Peck -= dt
	}
	switch b.State {
	case lbFly:
		b.T += dt
		t := math.Min(1, b.T/b.Dur)
		e := t * t * (3 - 2*t)
		b.X = b.FX + (b.TX-b.FX)*e
		b.Y = b.FY + (b.TY-b.FY)*e
		arc := math.Min(60, math.Hypot(b.TX-b.FX, b.TY-b.FY)*0.2)
		b.H = b.FH + (b.TH-b.FH)*e + arc*math.Sin(math.Pi*t)
		if t >= 1 && !b.Leaving {
			b.State = b.Next
			b.Wait = r.FRange(4, 16)
			if b.State == lbStoop {
				// over the spot: down on it
				b.FH, b.TH, b.T = b.H, m.GroundY(b.X, b.Y), 0
				return
			}
			if b.State == lbSoar || b.State == lbHover || b.State == lbSweep {
				b.CX, b.CY = b.X, b.Y
				if b.R == 0 {
					b.R = 3 * TS
				}
			}
		}
		return
	case lbSoar, lbSweep:
		sp := 0.25
		if b.State == lbSweep {
			sp = 1.1
		}
		if bd.Key == "falcon" {
			sp = 0.6
		}
		b.Ang += dt * sp
		b.CX += math.Cos(b.Ang*0.13) * dt * 6
		b.CY += math.Sin(b.Ang*0.11) * dt * 4
		nx, ny := b.CX+math.Cos(b.Ang)*b.R, b.CY+math.Sin(b.Ang)*b.R*0.7
		if nx > b.X {
			b.Face = 1
		} else {
			b.Face = -1
		}
		b.X, b.Y = nx, ny
		if b.State == lbSweep {
			b.H = m.GroundY(b.X, b.Y) + 14 + 16*(1+math.Sin(b.Ang*2.3))
		}
		b.Wait -= dt
		if b.Wait <= 0 && hb.Perch != 0 && r.Chance(0.35) {
			s := w.lbFindSites()
			if x, y, h, id, ok := w.lbPickPerch(b.Sp, s, b.X, b.Y, 0, 0, 0); ok {
				b.Perch = id
				w.lbFlyTo(b, b.X, b.Y, b.H, x, y, h, lbPerch)
				return
			}
		}
		if b.Wait <= 0 {
			b.Wait = r.FRange(8, 25)
		}
		return
	case lbHover:
		b.Wait -= dt
		b.X += math.Sin(b.Flap*0.7) * dt * 3
		if b.Wait <= 0 {
			g := m.GroundY(b.X, b.Y)
			if r.Chance(0.5) {
				b.State = lbStoop // it's seen something
				b.FH, b.T = b.H, 0
				b.TH = g
			} else {
				// on along the hedge to hang somewhere else
				x, y := b.X+r.FRange(-5, 5)*TS, b.Y+r.FRange(-3, 3)*TS
				w.lbFlyTo(b, b.X, b.Y, b.H, x, y, m.GroundY(x, y)+r.FRange(55, 80), lbHover)
			}
			b.Wait = r.FRange(4, 10)
		}
		return
	case lbStoop:
		// down on what it saw (a vole in the grass, a fish), and up again
		b.T += dt
		switch {
		case b.T < 0.5:
			b.H = b.FH + (b.TH-b.FH)*(b.T/0.5)*(b.T/0.5)
		case b.T < 1.4:
			b.H = b.TH
			b.Peck = 0.1
		case hb.Mode == bmDiver:
			w.lbFlyTo(b, b.X, b.Y, b.H, b.CX, b.CY, b.R, lbPerch)
			b.R = 0
		default:
			w.lbFlyTo(b, b.X, b.Y, b.H, b.X+r.FRange(-3, 3)*TS, b.Y+r.FRange(-2, 2)*TS, b.TH+r.FRange(55, 80), lbHover)
		}
		return
	case lbSwim:
		b.Ang += r.FRange(-0.6, 0.6) * dt
		nx, ny := b.X+math.Cos(b.Ang)*dt*5, b.Y+math.Sin(b.Ang)*dt*3
		if m.At(int(nx)/TS, int(ny)/TS).IsWater() {
			b.X, b.Y = nx, ny
			b.H = m.GroundY(nx, ny)
		} else {
			b.Ang += math.Pi * 0.7
		}
		if math.Cos(b.Ang) > 0 {
			b.Face = 1
		} else {
			b.Face = -1
		}
		b.Wait -= dt
		if b.Wait <= 0 {
			b.Wait = r.FRange(3, 9)
			b.Peck = 0.6 // head under
		}
		return
	}
	// at the food: a peck at a time, till it's gone
	if b.Food != nil {
		if b.Peck <= 0 && r.Chance(dt*0.9) {
			b.Peck = 0.25
			if !w.lbEat(b, b.Food) {
				b.Food = nil
				b.Wait = 0
			}
		}
	}
	// perched, on the ground or wading: now and then, something
	b.Wait -= dt
	if b.State == lbGround || b.State == lbWade {
		hop := 0.08
		if hb.Mode == bmWalker || hb.Mode == bmWader || bd.Size >= 3 {
			hop = 0.03
		}
		if r.Chance(dt / hop * 0.02) {
			x, y := b.X+r.FRange(-6, 6), b.Y+r.FRange(-4, 4)
			t := m.At(int(x)/TS, int(y)/TS)
			if (t.Walkable() || b.State == lbWade && t == TWater) && m.BldAt(int(x)/TS, int(y)/TS) < 0 {
				if x > b.X {
					b.Face = 1
				} else {
					b.Face = -1
				}
				b.X, b.Y = x, y
				b.H = m.GroundY(x, y)
			}
		}
		if r.Chance(dt * 0.8) {
			b.Peck = 0.25
		}
	}
	if b.Wait > 0 {
		return
	}
	b.Wait = r.FRange(4, 16)
	if b.Food != nil && r.Chance(0.6) {
		return // (it stays at the food a while yet)
	}
	b.Food = nil
	// food put out nearby that it knows of: down to it
	if hb.Mode == bmPercher || hb.Mode == bmWalker || hb.Mode == bmSoarer || bd.Key == "goose" {
		if f := w.lbPickFood(b.Sp, b.X, b.Y); f != nil && dist(f.X, f.Y, b.X, b.Y) < 14*TS && r.Chance(0.6) {
			x, y, h, st := f.X+r.FRange(-7, 7), f.Y+r.FRange(-4, 4), f.H, lbPerch
			if f.Pile != nil || f.Carrion || hb.Mode != bmPercher {
				h, st = m.GroundY(x, y), lbGround
			} else {
				x, y = f.X+r.FRange(-4, 4), f.Y+2
			}
			w.lbFlyTo(b, b.X, b.Y, b.H, x, y, h, st)
			b.Food = f
			return
		}
	}
	s := w.lbFindSites()
	switch {
	case hb.Mode == bmClimber:
		// up the trunk a little, or to the next tree
		if r.Chance(0.6) {
			b.H += r.FRange(2, 8)
			b.Peck = 0.4
			return
		}
		if len(s.trees) > 0 {
			o := s.trees[r.Intn(len(s.trees))]
			_, _, _, th := treeCrown(o)
			b.Perch = o.ID
			w.lbFlyTo(b, b.X, b.Y, b.H, o.X, o.Y+7, m.GroundY(o.X, o.Y)+th*r.FRange(0.4, 0.8), lbPerch)
		}
	case hb.Mode == bmDiver && r.Chance(0.5) && len(s.water) > 0:
		// a dive after a fish, and back to the perch
		x, y, ok := w.lbPickTile(s.water, b.X, b.Y, 0, 0, 0)
		if ok && dist(x, y, b.X, b.Y) < 4*TS {
			px, py, ph := b.X, b.Y, b.H
			w.lbFlyTo(b, b.X, b.Y, b.H, x, y, m.GroundY(x, y)+10, lbStoop)
			b.CX, b.CY, b.R = px, py, ph // the perch to come back to
		}
	case b.State == lbPerch && hb.Ground > 0 && r.Chance(0.45):
		if x, y, ok := w.lbPickTile(s.grass, b.X, b.Y, w.Player.X, w.Player.Y, hb.Flush*TS*1.3); ok && dist(x, y, b.X, b.Y) < 8*TS {
			w.lbFlyTo(b, b.X, b.Y, b.H, x, y, m.GroundY(x, y), lbGround)
		}
	case (b.State == lbGround && hb.Mode != bmWalker && hb.Mode != bmSwimmer) || (b.State == lbPerch && r.Chance(0.4)):
		if hb.Mode == bmSoarer && r.Chance(0.5) {
			ns, ok := w.lbPlace(b.Sp, s, b.X, b.Y, 0, 0, 0)
			if ok && ns.State == lbSoar {
				w.lbFlyTo(b, b.X, b.Y, b.H, ns.X, ns.Y, ns.H, lbSoar)
				b.CX, b.CY, b.R = ns.CX, ns.CY, ns.R
				return
			}
		}
		if hb.Mode == bmHoverer {
			ns, ok := w.lbPlace(b.Sp, s, b.X, b.Y, 0, 0, 0)
			if ok && ns.State == lbHover {
				w.lbFlyTo(b, b.X, b.Y, b.H, ns.X, ns.Y, ns.H, lbHover)
				return
			}
		}
		if x, y, h, id, ok := w.lbPickPerch(b.Sp, s, b.X, b.Y, w.Player.X, w.Player.Y, hb.Flush*TS*1.3); ok && dist(x, y, b.X, b.Y) < 10*TS {
			b.Perch = id
			w.lbFlyTo(b, b.X, b.Y, b.H, x, y, h, lbPerch)
		}
	case b.State == lbGround && hb.Mode == bmSwimmer && len(s.water) > 0 && r.Chance(0.4):
		// back onto the water
		if x, y, ok := w.lbPickTile(s.water, b.X, b.Y, 0, 0, 0); ok && dist(x, y, b.X, b.Y) < 4*TS {
			w.lbFlyTo(b, b.X, b.Y, b.H, x, y, m.GroundY(x, y), lbSwim)
		}
	}
}

// liveBirdsFlush: anyone coming close puts the birds up: a flock goes
// together, to somewhere further off, or away.
func (w *World) liveBirdsFlush() {
	if len(w.LiveBirds) == 0 {
		return
	}
	var movers []*Actor
	for _, a := range w.Actors {
		if a.Map == w.Player.Map && !a.Removed && (a == w.Player || a.NPC != nil || a.Pet != nil) {
			movers = append(movers, a)
		}
	}
	var s *lbSites
	flushed := map[int]bool{}
	for _, b := range w.LiveBirds {
		if b.Leaving || b.State == lbFly || b.State == lbSoar || b.State == lbSweep || b.State == lbHover && b.H-w.Player.Map.GroundY(b.X, b.Y) > 30 {
			continue
		}
		hb := birdHabits[Birds[b.Sp].Key]
		near := hb.Flush * TS
		var by *Actor
		for _, a := range movers {
			d := dist(a.X, a.Y, b.X, b.Y)
			if a != w.Player {
				d *= 1.6 // the villagers go about the place; birds are used to them
			}
			if d < near {
				by = a
				break
			}
		}
		if by == nil && !(b.Flock != 0 && flushed[b.Flock]) {
			continue
		}
		if by == nil {
			by = w.Player
		}
		if b.Flock != 0 {
			flushed[b.Flock] = true
		}
		if s == nil {
			s = w.lbFindSites()
		}
		w.lbFlush(b, s, by.X, by.Y)
	}
	// birds in a flock that was put up go with it
	if len(flushed) > 0 {
		for _, b := range w.LiveBirds {
			if b.Flock != 0 && flushed[b.Flock] && !b.Leaving && b.State != lbFly {
				w.lbFlush(b, s, w.Player.X, w.Player.Y)
			}
		}
	}
}

func (w *World) lbFlush(b *LiveBird, s *lbSites, fx, fy float64) {
	hb := birdHabits[Birds[b.Sp].Key]
	r := w.lbRand()
	m := w.Player.Map
	if b.State == lbSwim {
		// swimmers swim off, unless you're right on them
		if dist(fx, fy, b.X, b.Y) > hb.Flush*TS*0.5 {
			b.Ang = math.Atan2(b.Y-fy, b.X-fx)
			return
		}
	}
	away := hb.Flush * TS * 2
	dx, dy := b.X-fx, b.Y-fy
	l := math.Max(1, math.Hypot(dx, dy))
	tx, ty := b.X+dx/l*away, b.Y+dy/l*away
	if r.Chance(0.75) {
		if ns, ok := w.lbPlace(b.Sp, s, tx, ty, fx, fy, away); ok {
			w.lbFlyTo(b, b.X, b.Y, b.H, ns.X, ns.Y, ns.H, ns.State)
			b.Perch, b.CX, b.CY, b.R, b.Ang, b.Food = ns.Perch, ns.CX, ns.CY, ns.R, ns.Ang, ns.Food
			return
		}
	}
	_ = m
	w.lbFlyOff(b, fx, fy)
}

// liveBirdsSeen: the birds you can make out go in your bird book.
func (w *World) liveBirdsSeen() {
	p := w.Player
	day := w.Daylight()
	for _, b := range w.LiveBirds {
		if b.Seen {
			continue
		}
		d := dist(b.X, b.Y, p.X, p.Y)
		limit := 11.0 * TS
		if day < 0.3 {
			limit = 5 * TS // an owl at dusk, close by
		}
		if Birds[b.Sp].Size == 0 && b.State == lbFly {
			limit *= 0.6
		}
		if d < limit {
			b.Seen = true
			w.birdNoted(Birds[b.Sp].Key, "seen")
		}
	}
}

// liveBirdOf: a bird of the kind in sight, if there is one (for its song).
func (w *World) liveBirdOf(key string) *LiveBird {
	var best *LiveBird
	for _, b := range w.LiveBirds {
		if Birds[b.Sp].Key == key && !b.Leaving && (best == nil || b.State == lbPerch) {
			best = b
		}
	}
	return best
}

// liveBirdCensusLine: SIN's view of what's in sight.
func (w *World) liveBirdCensusLine() []string {
	n := map[string]int{}
	for _, b := range w.LiveBirds {
		n[Birds[b.Sp].Name]++
	}
	var keys []string
	for k := range n {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []string
	for _, k := range keys {
		out = append(out, k+" ×"+itoa(n[k]))
	}
	return out
}

// lbRand: the birds in sight have their own dice, so that watching them
// changes nothing else.
func (w *World) lbRand() *e.Rand {
	if w.lbRng == nil {
		w.lbRng = e.NewRand(w.Seed*0x9E3779B97F4A7C15 + 0x51ab17d5)
	}
	return w.lbRng
}

// lbPickFood: food put out near (x, y) that this kind would use.
func (w *World) lbPickFood(bi int, x, y float64) *lbFoodSpot {
	b := Birds[bi]
	var best *lbFoodSpot
	bd := math.MaxFloat64
	for _, f := range w.lbFoods() {
		ok := f.Bath && b.Size <= 1 || !f.Bath && !f.Carrion && seedEater(b) && (!f.SmallOnly || b.Size <= 1) || f.Carrion && b.Food[BFCarrion] >= 0.1
		if !ok {
			continue
		}
		if d := dist(f.X, f.Y, x, y); d < bd {
			ff := f
			best, bd = &ff, d
		}
	}
	return best
}
