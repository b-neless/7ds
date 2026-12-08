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
	Lift       float64 // how much higher this flight must go to clear what's between
	// following its flock: after a moment, off to where the other went
	FollowT                   float64
	FollowX, FollowY, FollowH float64
	FollowS                   int
	follow                    bool
	Seen                      bool
	Leaving                   bool
	Perch                     int         // what it sits on: an object ID, -1-building index for a roof, 0 none
	Food                      *lbFoodSpot // the food or water it's at
	// its own life (birdfolk.go): who it is, the part of the valley it
	// lives in and the place it keeps to, whether it's roosting, and the
	// people it has grown used to
	ID           int32
	Region       int
	HomeX, HomeY float64
	Roost        bool
	Fam          []birdFam
	Look         float64 // turning its head about, while > 0
	Bathe        float64 // splashing in the water, while > 0
	Twig         bool    // carrying nest stuff
	scared       float64 // how recently something put it up
	lastStep     float64 // the world's clock at its last coarse step
	disputeAt    float64 // the clock before which it won't squabble again (birdterritory.go)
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

// lbFindSitesAt: the places a bird might be about a point.
func (w *World) lbFindSitesAt(cx, cy float64, rng int) *lbSites {
	m := w.Over
	ptx, pty := int(cx)/TS, int(cy)/TS
	s := &lbSites{}
	R := float64(rng * TS)
	for _, o := range m.Objects {
		if o.Hidden || math.Abs(o.X-cx) > R || math.Abs(o.Y-cy) > R {
			continue
		}
		switch o.Kind {
		case OTree:
			if o.Art != nil && len(o.Art.Frames) > 0 {
				s.trees = append(s.trees, o)
			}
		case OFence, OGate, OSign, OLamp, OWell, OTrainingPost, ONestBox:
			s.posts = append(s.posts, o)
		case OShrine, OScarecrow, OGrave, OCairn, OMailbox, OParkSign:
			// the carved figure of a wayside shrine, a scarecrow's arm (of
			// course), a headstone, a cairn, the post box: (FIXES §53)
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
		bx, by := float64((b.X*2+b.W)*TS/2), float64((b.Y*2+b.H)*TS/2)
		if math.Abs(bx-cx) < R+float64(b.W*TS/2) && math.Abs(by-cy) < R {
			s.roofs = append(s.roofs, b)
		}
	}
	for ty := pty - rng; ty <= pty+rng; ty++ {
		for tx := ptx - rng; tx <= ptx+rng; tx++ {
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
	case OLamp, OSign, OShrine, OScarecrow, OGrave, OCairn, OMailbox, OParkSign:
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
	m := w.Over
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
	m := w.Over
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

// lbFlyTo: off on a flight.
func (w *World) lbFlyTo(b *LiveBird, fx, fy, fh, tx, ty, th float64, next int) {
	sp := birdHabits[Birds[b.Sp].Key].Speed
	if next == lbPerch && b.ID != 0 && w.buildingNest(b) && w.lbRand().Chance(0.5) {
		b.Twig = true // back to the nest with stuff for it
	}
	if next == lbGround || next == lbSwim || next == lbWade {
		tx, ty = w.flockSpace(b, tx, ty)
	}
	if (next == lbGround || next == lbPerch) && b.ID != 0 && w.Over != nil {
		w.flockFollow(b, tx, ty, th, next)
	}
	b.FX, b.FY, b.FH = fx, fy, fh
	b.TX, b.TY, b.TH = tx, ty, th
	arc := math.Min(60, math.Hypot(tx-fx, ty-fy)*0.2)
	b.Lift = 0
	if w.Over != nil && b.ID != 0 {
		b.Lift = w.flightLift(fx, fy, fh, tx, ty, th, arc)
	}
	d := math.Hypot(tx-fx, ty-fy) + math.Abs(th-fh)*0.5 + b.Lift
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
	b.Food = nil
	if b.ID != 0 {
		// one of the valley's own: away over the hedges to the far side of
		// the place it keeps to, and down there
		s := w.lbSitesFor(b)
		ns, ok := w.lbPlace(b.Sp, s, b.HomeX+dx/l*6*TS, b.HomeY+dy/l*6*TS, fromX, fromY, 9*TS)
		if ok {
			w.lbFlyTo(b, b.X, b.Y, b.H, ns.X, ns.Y, ns.H, ns.State)
			b.Perch, b.CX, b.CY, b.R, b.Ang = ns.Perch, ns.CX, ns.CY, ns.R, ns.Ang
			return
		}
	}
	b.Leaving = true
	w.lbFlyTo(b, b.X, b.Y, b.H, b.X+dx/l*18*TS, b.Y+dy/l*12*TS, b.H+120, lbFly)
}

// ---------------------------------------------------------------------
// Life, moment to moment

func (w *World) liveBirdUpdate(b *LiveBird, dt float64) {
	r := w.lbRand()
	m := w.Over
	if w.birdRests(b, dt) {
		return // roosting (birdfolk.go)
	}
	bd := Birds[b.Sp]
	hb := birdHabits[bd.Key]
	b.Flap += dt
	if b.Peck > 0 {
		b.Peck -= dt
	}
	if b.Look > 0 {
		b.Look -= dt
	}
	if b.Bathe > 0 {
		b.Bathe -= dt
	}
	switch b.State {
	case lbFly:
		b.T += dt
		t := math.Min(1, b.T/b.Dur)
		e := t * t * (3 - 2*t)
		b.X = b.FX + (b.TX-b.FX)*e
		b.Y = b.FY + (b.TY-b.FY)*e
		arc := math.Min(60, math.Hypot(b.TX-b.FX, b.TY-b.FY)*0.2) + b.Lift
		b.H = b.FH + (b.TH-b.FH)*e + arc*math.Sin(math.Pi*t)
		if t >= 1 && !b.Leaving {
			b.State = b.Next
			b.Wait = r.FRange(4, 16)
			b.Twig = false // (left at the nest)
			if b.State == lbStoop {
				// over the spot: down on it
				b.FH, b.TH, b.T = b.H, m.GroundY(b.X, b.Y), 0
				return
			}
			if b.State == lbSoar && b.Food != nil && b.Food.Carrion {
				// over the carcass: the circle's about it (set before it came)
				b.CX, b.CY = b.Food.X, b.Food.Y
				b.Ang = math.Atan2((b.Y-b.CY)/0.7, b.X-b.CX)
			} else if b.State == lbSoar || b.State == lbHover || b.State == lbSweep {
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
		over := b.Food != nil && b.Food.Carrion // circling over a carcass: it stays over it
		if over {
			b.Ang += dt * 0.5
		} else {
			b.CX += math.Cos(b.Ang*0.13) * dt * 6
			b.CY += math.Sin(b.Ang*0.11) * dt * 4
		}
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
		if over && b.Wait <= 0 {
			// down to it at last
			f := b.Food
			x, y := f.X+r.FRange(-7, 7), f.Y+r.FRange(-4, 4)
			w.lbFlyTo(b, b.X, b.Y, b.H, x, y, m.GroundY(x, y), lbGround)
			b.Food = f
			b.Wait = r.FRange(6, 14)
			return
		}
		if b.Wait <= 0 && hb.Perch != 0 && r.Chance(0.35) {
			s := w.lbSitesFor(b)
			ax, ay := w.lbAnchor(b)
			if x, y, h, id, ok := w.lbPickPerch(b.Sp, s, ax, ay, 0, 0, 0); ok {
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
	// its flock went: after it
	if b.FollowT > 0 {
		b.FollowT -= dt
		if b.FollowT <= 0 {
			b.follow = true
			w.lbFlyTo(b, b.X, b.Y, b.H, b.FollowX, b.FollowY, b.FollowH, b.FollowS)
			b.follow = false
			return
		}
	}
	// sitting about: now and then a look round
	if b.Look <= 0 && r.Chance(dt*0.18) {
		b.Look = 0.7
	}
	// at the food: a peck at a time, till it's gone
	if b.Food != nil {
		if b.Peck <= 0 && r.Chance(dt*0.9) {
			b.Peck = 0.25
			if b.Food.Bath && r.Chance(0.35) {
				b.Bathe = 1.4 // in it, wings going
			}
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
			if f.Carrion && dist(f.X, f.Y, b.X, b.Y) > 2*TS && hb.Mode != bmWalker {
				// carrion: they gather over it first, circling, before they
				// come down (WORLD §68)
				b.CX, b.CY, b.R, b.Ang = f.X, f.Y, r.FRange(18, 40), r.FRange(0, 6.28)
				h := m.GroundY(f.X, f.Y) + r.FRange(45, 80)
				w.lbFlyTo(b, b.X, b.Y, b.H, b.CX+math.Cos(b.Ang)*b.R, b.CY+math.Sin(b.Ang)*b.R*0.7, h, lbSoar)
				b.Food = f
				b.Wait = r.FRange(5, 12)
				return
			}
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
	s := w.lbSitesFor(b)
	ax, ay := w.lbAnchor(b) // it keeps to its own place
	px, py, pr := w.birdWariest(b)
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
		if x, y, ok := w.lbPickTile(s.grass, ax, ay, px, py, pr); ok && dist(x, y, b.X, b.Y) < 8*TS {
			w.lbFlyTo(b, b.X, b.Y, b.H, x, y, m.GroundY(x, y), lbGround)
		}
	case (b.State == lbGround && hb.Mode != bmWalker && hb.Mode != bmSwimmer) || (b.State == lbPerch && r.Chance(0.4)):
		if hb.Mode == bmSoarer && r.Chance(0.5) {
			ns, ok := w.lbPlace(b.Sp, s, ax, ay, 0, 0, 0)
			if ok && ns.State == lbSoar {
				w.lbFlyTo(b, b.X, b.Y, b.H, ns.X, ns.Y, ns.H, lbSoar)
				b.CX, b.CY, b.R = ns.CX, ns.CY, ns.R
				return
			}
		}
		if hb.Mode == bmHoverer {
			ns, ok := w.lbPlace(b.Sp, s, ax, ay, 0, 0, 0)
			if ok && ns.State == lbHover {
				w.lbFlyTo(b, b.X, b.Y, b.H, ns.X, ns.Y, ns.H, lbHover)
				return
			}
		}
		if x, y, h, id, ok := w.lbPickPerch(b.Sp, s, ax, ay, px, py, pr); ok && dist(x, y, b.X, b.Y) < 10*TS {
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

func (w *World) lbFlush(b *LiveBird, s *lbSites, fx, fy float64) {
	hb := birdHabits[Birds[b.Sp].Key]
	r := w.lbRand()
	m := w.Over
	b.scared = w.Clock
	b.Roost, b.Look, b.Bathe = false, 0, 0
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
	p := w.Player
	for _, b := range w.Birdfolk {
		if Birds[b.Sp].Key != key || b.Leaving || b.Roost || p == nil {
			continue
		}
		if math.Abs(b.X-p.X) > 16*TS || math.Abs(b.Y-p.Y) > 12*TS {
			continue
		}
		if best == nil || b.State == lbPerch && best.State != lbPerch {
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
