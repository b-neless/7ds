package game

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"math"
	"sort"
)

// The valley's birds, every one of them (FIXES §47-62). They used to be a
// show put on around you: as you walked, the birds of the part of the
// valley you were in were made up near you (thirty-odd at a time), and
// taken away when they fell behind. Walk anywhere and the air filled with
// birds; turn back and they were new ones.
//
// Now each bird of the valley is one bird, living whether anyone's near or
// not. It has its kind, its part of the valley and the place it keeps to
// (its territory, or the colony's eaves), and it lives its day there: it
// perches in the real trees, on ridges, posts and bushes, drops to the
// grass to feed, flies on to the next perch, comes down to food put out,
// bathes and drinks, carries stuff to its nest in the nesting season, and
// roosts at dark (the owls the other way about). Near you it's watched
// moment by moment; out of sight it lives the same life a step at a time.
// The country's own counts (birds.go) are their number: a bird hatched is
// one more, a bird dead is one fewer, a summer visitor arrives with the
// spring and leaves in the autumn. Nothing is made up because you came,
// nothing taken away because you left.
//
// Fear is earned: anyone coming close puts a bird up (the player, any of
// the villagers, a dog), sooner if they come running or riding, later if
// they're still or creeping; a bird grows used to the people it sees about
// its place every day, and the one who feeds it, until it lets them come
// close; and a fright makes it warier for a while. A flock goes together.

// birdFam: how used a bird is to someone.
type birdFam struct {
	Who int     `json:"w"`
	Fam float32 `json:"f"`
}

// birdSave: a bird as it's kept (its moment-to-moment state starts again on
// loading, from where it was).
type birdSave struct {
	I  int32     `json:"i"`
	S  int       `json:"s"`
	R  int       `json:"r"`
	X  float64   `json:"x"`
	Y  float64   `json:"y"`
	HX float64   `json:"hx"`
	HY float64   `json:"hy"`
	F  []birdFam `json:"f,omitempty"`
	K  int       `json:"k,omitempty"` // the flock it goes about with
}

// birdNear: how close to the player a bird is watched moment by moment.
const (
	birdNearX = 24 * TS
	birdNearY = 16 * TS
	birdHome  = 9 * TS // how far from its place a bird strays before turning back
)

// lbAnchor: where a bird looks for its next perch: about where it is, or
// back toward its own place if it has strayed.
func (w *World) lbAnchor(b *LiveBird) (float64, float64) {
	if b.ID == 0 || dist(b.X, b.Y, b.HomeX, b.HomeY) < birdHome {
		return b.X, b.Y
	}
	return b.HomeX, b.HomeY
}

// lbSitesFor: the perches, ground and water about a bird's own place
// (cached for the valley in blocks, and found afresh every few hours, as
// trees fall and fences go up).
func (w *World) lbSitesFor(b *LiveBird) *lbSites {
	cx, cy := b.X, b.Y
	if b.ID != 0 {
		cx, cy = b.HomeX, b.HomeY
	}
	if w.lbSiteCache == nil || w.Clock-w.lbSiteT > 240 || w.lbSiteT > w.Clock {
		w.lbSiteCache, w.lbSiteT = map[[2]int]*lbSites{}, w.Clock
	}
	k := [2]int{int(cx) / (8 * TS), int(cy) / (8 * TS)}
	if s := w.lbSiteCache[k]; s != nil {
		return s
	}
	s := w.lbFindSitesAt(float64(k[0]*8*TS+4*TS), float64(k[1]*8*TS+4*TS), 14)
	w.lbSiteCache[k] = s
	return s
}

// birdRests: roosting at dark (an owl by day), sheltering in heavy rain.
// True while it rests.
func (w *World) birdRests(b *LiveBird, dt float64) bool {
	hb := birdHabits[Birds[b.Sp].Key]
	day := w.Daylight()
	dark := day < 0.25
	if hb.Mode == bmNight {
		dark = day > 0.45
	}
	wet := w.Weather.Rain > 0.7 || w.Weather.Kind == WStorm
	rest := dark || wet && hb.Mode != bmSwimmer && hb.Mode != bmWader
	if !rest {
		if b.Roost {
			b.Roost = false
			b.Wait = w.lbRand().FRange(1, 6) // stirring
		}
		return false
	}
	switch b.State {
	case lbPerch:
		b.Roost = true
		b.Food, b.Peck, b.Look = nil, 0, 0
		return true
	case lbSwim:
		b.Roost = true // asleep on the water, head under the wing
		return true
	case lbFly, lbStoop:
		return false // let it land first
	}
	// on the ground or in the air: off to a roost in a tree or under the eaves
	if b.Roost {
		return true
	}
	s := w.lbSitesFor(b)
	ax, ay := w.lbAnchor(b)
	if x, y, h, id, ok := w.lbPickPerch(b.Sp, s, ax, ay, 0, 0, 0); ok {
		b.Perch = id
		w.lbFlyTo(b, b.X, b.Y, b.H, x, y, h, lbPerch)
		return true
	}
	if hb.Perch == 0 {
		// walkers and swimmers sleep where they are
		b.Roost = true
		return true
	}
	return false
}

// birdWariest: who a bird is keeping away from just now, and how far: the
// nearest person about, at the distance this bird lets them come.
func (w *World) birdWariest(b *LiveBird) (float64, float64, float64) {
	hb := birdHabits[Birds[b.Sp].Key]
	p := w.Player
	if p == nil || p.Map != w.Over {
		return 0, 0, 0
	}
	return p.X, p.Y, hb.Flush * TS * 1.3 * w.birdEase(b, p)
}

// birdEase: how much closer than its kind's flight distance a bird lets
// someone come (1: not at all), by how used to them it is and how lately
// it was frightened.
func (w *World) birdEase(b *LiveBird, a *Actor) float64 {
	k := 1.0
	for _, f := range b.Fam {
		if f.Who == a.ID {
			k -= 0.65 * float64(f.Fam)
		}
	}
	if since := w.Clock - b.scared; b.scared > 0 && since < 60 {
		k *= 1 + 0.6*(1-since/60) // still jumpy from the last fright
	}
	return math.Max(0.25, k)
}

// moverPace: how alarming someone's movement is to a bird: running or
// riding, walking, creeping, or still.
func moverPace(a *Actor) float64 {
	switch {
	case a.Riding != nil || a.Horse != nil && a.Moving:
		return 1.7
	case a.Moving && a.Cb.Dodge > 0:
		return 1.8
	case a.Moving && a.Anim == AnRun:
		return 1.55
	case a.P != nil && a.P.Sneaking && a.Moving:
		return 0.55
	case a.Moving:
		return 1
	}
	return 0.45
}

// birdGrowsUsed: a bird near someone who hasn't harmed it, day after day,
// grows used to them; one fed by them, faster.
func (w *World) birdGrowsUsed(b *LiveBird, a *Actor, amt float64) {
	for i := range b.Fam {
		if b.Fam[i].Who == a.ID {
			b.Fam[i].Fam = float32(math.Min(1, float64(b.Fam[i].Fam)+amt))
			return
		}
	}
	if len(b.Fam) >= 6 {
		// it forgets the one it knows least
		sort.Slice(b.Fam, func(i, j int) bool { return b.Fam[i].Fam > b.Fam[j].Fam })
		b.Fam = b.Fam[:5]
	}
	b.Fam = append(b.Fam, birdFam{Who: a.ID, Fam: float32(amt)})
}

// birdFright: put up by someone: a little warier of them for a while.
func (w *World) birdFright(b *LiveBird, a *Actor) {
	for i := range b.Fam {
		if b.Fam[i].Who == a.ID {
			b.Fam[i].Fam = float32(math.Max(0, float64(b.Fam[i].Fam)-0.08))
		}
	}
}

// ---------------------------------------------------------------------------
// The day's step

// liveBirdsStep: every tick. The birds near the player are watched moment
// by moment; the rest live their lives a step every couple of seconds.
func (w *World) liveBirdsStep(dt float64) {
	if w.Eco == nil || w.Over == nil {
		w.LiveBirds = nil
		return
	}
	if !w.birdsMade || w.birdSyncDay != w.Eco.Day {
		w.birdfolkSync()
	}
	p := w.Player
	watching := w.liveBirdsActive()
	w.lbT -= dt
	if w.lbT <= 0 {
		w.lbT = 1.5
		if w.lbClock > 0 && w.Clock > w.lbClock {
			w.lbFoodsFound(math.Min(30, w.Clock-w.lbClock))
		}
		w.lbClock = w.Clock
		w.lbFoodsC = nil
	}
	near := w.LiveBirds[:0]
	for _, b := range w.Birdfolk {
		close := watching && math.Abs(b.X-p.X) < birdNearX && math.Abs(b.Y-p.Y) < birdNearY
		if close {
			w.liveBirdUpdate(b, dt)
			b.lastStep = w.Clock
			near = append(near, b)
			continue
		}
		// out of sight: a step at a time
		if (w.Tick+int(b.ID))%120 == 0 {
			w.liveBirdUpdate(b, dt*120)
			if b.State == lbFly && b.T >= b.Dur {
				b.X, b.Y, b.H = b.TX, b.TY, b.TH
			}
			b.lastStep = w.Clock
		}
	}
	w.LiveBirds = near
	if watching {
		w.birdDisputes(dt) // neighbours squabbling over a patch (birdterritory.go)
		w.birdsFlushed()
		if int(w.Tick)%90 == 0 {
			w.liveBirdsSeen()
			w.birdsGetUsed()
		}
	}
}

// birdsFlushed: anyone coming close puts the birds up: a flock goes
// together, to somewhere further off in its own place.
func (w *World) birdsFlushed() {
	if len(w.LiveBirds) == 0 {
		return
	}
	var movers []*Actor
	for _, a := range w.Actors {
		if a.Map == w.Over && !a.Removed && a.CarriedBy == nil && (a == w.Player || a.NPC != nil || a.Pet != nil || a.Horse != nil) {
			movers = append(movers, a)
		}
	}
	flushed := map[int]*Actor{}
	for _, b := range w.LiveBirds {
		if b.Leaving || b.State == lbFly || b.State == lbSoar || b.State == lbSweep || b.State == lbHover && b.H-w.Over.GroundY(b.X, b.Y) > 30 {
			continue
		}
		hb := birdHabits[Birds[b.Sp].Key]
		var by *Actor
		for _, a := range movers {
			d := dist(a.X, a.Y, b.X, b.Y)
			if d > hb.Flush*TS*2 {
				continue
			}
			reach := hb.Flush * TS * moverPace(a) * w.birdEase(b, a)
			if b.Roost {
				reach *= 0.6 // asleep: you come close before it wakes
			}
			if d < reach {
				by = a
				break
			}
		}
		if by == nil {
			continue
		}
		if b.Flock != 0 {
			flushed[b.Flock] = by
		}
		w.birdFright(b, by)
		w.lbFlush(b, w.lbSitesFor(b), by.X, by.Y)
	}
	// the rest of a flock that was put up go with it
	if len(flushed) > 0 {
		for _, b := range w.LiveBirds {
			if by := flushed[b.Flock]; b.Flock != 0 && by != nil && !b.Leaving && b.State != lbFly {
				w.lbFlush(b, w.lbSitesFor(b), by.X, by.Y)
			}
		}
	}
}

// birdsGetUsed: birds about their own place, near someone who isn't
// bothering them, grow a little used to them.
func (w *World) birdsGetUsed() {
	for _, a := range w.Actors {
		if a.Map != w.Over || a.Removed || a.NPC == nil && a != w.Player {
			continue
		}
		for _, b := range w.LiveBirds {
			if b.State == lbFly || b.Roost {
				continue
			}
			hb := birdHabits[Birds[b.Sp].Key]
			if d := dist(a.X, a.Y, b.X, b.Y); d < hb.Flush*TS*3 && d > hb.Flush*TS*0.6 {
				amt := 0.004
				if b.Food != nil && b.Food.Obj != nil && b.Food.Obj.Owner == a {
					amt = 0.02 // fed by them
				}
				w.birdGrowsUsed(b, a, amt)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// The count: the country's numbers are the birds

// birdfolkSync: the birds of each part of the valley made to be the
// country's count of them: one more for each hatched or arrived, one fewer
// for each that died or left. A new bird starts at its nest, or flies in
// from the valley's edge if it came from away; one that's gone goes where
// nobody's watching it (a sparrow dying under a hedge isn't seen).
func (w *World) birdfolkSync() {
	ec := w.Eco
	w.birdsMade = true
	w.birdSyncDay = ec.Day
	if w.Over == nil {
		return
	}
	r := w.lbRand()
	p := w.Player
	inSight := func(x, y float64) bool {
		return p != nil && p.Map == w.Over && math.Abs(x-p.X) < 13*TS && math.Abs(y-p.Y) < 9*TS
	}
	have := map[[2]int][]*LiveBird{}
	for _, b := range w.Birdfolk {
		k := [2]int{b.Region, b.Sp}
		have[k] = append(have[k], b)
	}
	gone := map[*LiveBird]bool{}
	for ri, rg := range ec.Regions {
		if !rg.Valley || ri >= 9 {
			continue
		}
		for bi := range Birds {
			if bi >= len(rg.Birds) {
				continue
			}
			want := int(math.Round(rg.Birds[bi].count()))
			list := have[[2]int{ri, bi}]
			// fewer now: the ones out of sight go
			for i := len(list) - 1; i >= 0 && len(list) > want; i-- {
				if b := list[i]; !inSight(b.X, b.Y) {
					gone[b] = true
					list = append(list[:i], list[i+1:]...)
				}
			}
			// more now: hatched at a nest, or come from away
			for len(list) < want {
				b := w.newValleyBird(bi, ri, inSight)
				if b == nil {
					break
				}
				list = append(list, b)
				w.Birdfolk = append(w.Birdfolk, b)
			}
		}
	}
	if len(gone) > 0 {
		keep := w.Birdfolk[:0]
		for _, b := range w.Birdfolk {
			if !gone[b] {
				keep = append(keep, b)
			}
		}
		w.Birdfolk = keep
	}
	w.formFlocks()
	_ = r
}

// formFlocks: the birds of a flocking kind in a part of the valley go about
// in flocks of their kind's size (sparrows in sixes, starlings in tens,
// rooks in their crowds); a bird with none joins one that has room, or
// starts its own (FIXES §59). Flockmates keep the one place.
func (w *World) formFlocks() {
	type key struct{ ri, sp int }
	size := map[int]int{}
	lead := map[int]*LiveBird{}
	for _, b := range w.Birdfolk {
		if b.Flock != 0 {
			size[b.Flock]++
			if lead[b.Flock] == nil {
				lead[b.Flock] = b
			}
		}
	}
	open := map[key][]int{}
	for id, b := range lead {
		if hb := birdHabits[Birds[b.Sp].Key]; size[id] < hb.Flock[1] {
			open[key{b.Region, b.Sp}] = append(open[key{b.Region, b.Sp}], id)
		}
	}
	for k := range open {
		sort.Ints(open[k]) // the same flocks joined whatever order the map gives
	}
	for _, b := range w.Birdfolk {
		hb := birdHabits[Birds[b.Sp].Key]
		if b.Flock != 0 || hb.Flock[1] < 2 {
			continue
		}
		k := key{b.Region, b.Sp}
		if ids := open[k]; len(ids) > 0 {
			id := ids[0]
			b.Flock = id
			b.HomeX, b.HomeY = lead[id].HomeX, lead[id].HomeY
			size[id]++
			if size[id] >= hb.Flock[1] {
				open[k] = ids[1:]
			}
			continue
		}
		b.Flock = int(b.ID)
		lead[b.Flock] = b
		size[b.Flock] = 1
		open[k] = append(open[k], b.Flock)
	}
}

// flockFollow: a flock bird off to feed or to a new perch: those of its
// flock sitting near see it go and follow a moment after, down about the
// same spot.
func (w *World) flockFollow(b *LiveBird, tx, ty, th float64, next int) {
	if b.Flock == 0 || b.follow || b.Leaving {
		return
	}
	r := w.lbRand()
	for _, o := range w.LiveBirds {
		if o == b || o.Flock != b.Flock || o.Leaving || o.Roost || o.FollowT > 0 {
			continue
		}
		if o.State != lbPerch && o.State != lbGround && o.State != lbWade {
			continue
		}
		if dist(o.X, o.Y, b.X, b.Y) > 7*TS || !r.Chance(0.75) {
			continue
		}
		o.FollowT = r.FRange(0.3, 1.6)
		if next == lbGround {
			o.FollowX, o.FollowY = tx+r.FRange(-10, 10), ty+r.FRange(-6, 6)
			o.FollowH = w.Over.GroundY(o.FollowX, o.FollowY)
		} else {
			// along the same branch or ridge
			o.FollowX, o.FollowY, o.FollowH = tx+r.FRange(-5, 5), ty, th
		}
		o.FollowS = next
		o.Food = b.Food
	}
}

// newValleyBird: a bird of a kind making its home in a part of the valley.
func (w *World) newValleyBird(bi, ri int, inSight func(x, y float64) bool) *LiveBird {
	ec := w.Eco
	rg := ec.Regions[ri]
	r := w.lbRand()
	// its place: by a nest of its kind there if it has one, or somewhere in
	// the part of the valley its kind would be
	px, py, pr := 0.0, 0.0, 0.0
	if p := w.Player; p != nil && p.Map == w.Over {
		px, py, pr = p.X, p.Y, 14*TS
	}
	var ns LiveBird
	var hx, hy float64
	ok := false
	for tries := 0; tries < 12 && !ok; tries++ {
		found := false
		if tries < 2 {
			for _, n := range ec.Nests {
				if int(n.Region) == ri && int(n.Sp) == bi && n.active() && r.Chance(0.5) {
					hx, hy = tileCenter(int(n.TX), int(n.TY))
					found = true
					break
				}
			}
		}
		if !found {
			hx, hy = tileCenter(rg.X0+r.Intn(max(1, rg.X1-rg.X0)), rg.Y0+r.Intn(max(1, rg.Y1-rg.Y0)))
			if waterBird(Birds[bi]) {
				// a water bird's place is on the water: its own part's, or
				// the nearest the valley has
				wet := w.regionWater(ri)
				for k := 1; len(wet) == 0 && k < 9; k++ {
					wet = w.regionWater((ri + k) % 9)
				}
				if len(wet) > 0 {
					t := wet[r.Intn(len(wet))]
					hx, hy = tileCenter(t[0], t[1])
				}
			}
		}
		probe := &LiveBird{ID: 1, HomeX: hx, HomeY: hy}
		ns, ok = w.lbPlace(bi, w.lbSitesFor(probe), hx, hy, px, py, pr)
	}
	if !ok {
		return nil // nowhere in this part of the valley its kind can be
	}
	w.birdSeq++
	b := &LiveBird{ID: w.birdSeq}
	ns.ID, ns.Region, ns.HomeX, ns.HomeY = b.ID, ri, hx, hy
	if ns.State != lbPerch && ns.State != lbGround && ns.State != lbSwim && ns.State != lbWade {
		ns.HomeX, ns.HomeY = ns.CX, ns.CY
	}
	if inSight(ns.X, ns.Y) {
		// it comes in from out of sight
		ox, oy := ns.X+r.FRange(-1, 1)*16*TS, ns.Y-12*TS
		w.lbFlyTo(&ns, ox, oy, ns.H+110, ns.X, ns.Y, ns.H, ns.State)
	}
	return &ns
}

// ---------------------------------------------------------------------------
// Keeping them

func packBirds(bs []*LiveBird) []byte {
	if len(bs) == 0 {
		return nil
	}
	var out []birdSave
	for _, b := range bs {
		out = append(out, birdSave{I: b.ID, S: b.Sp, R: b.Region, X: math.Round(b.X), Y: math.Round(b.Y), HX: math.Round(b.HomeX), HY: math.Round(b.HomeY), F: b.Fam, K: b.Flock})
	}
	raw, _ := json.Marshal(out)
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	zw.Write(raw)
	zw.Close()
	return buf.Bytes()
}

func readBirds(z []byte) ([]birdSave, error) {
	zr, err := gzip.NewReader(bytes.NewReader(z))
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		return nil, err
	}
	var in []birdSave
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil, err
	}
	return in, nil
}

// checkBirds: a saved flock that can be read.
func (w *World) checkBirds(z []byte) error {
	_, err := readBirds(z)
	return err
}

// unpackBirds: the valley's birds as they were saved. A save from before
// they were kept has none: they're counted out afresh from the country's
// numbers on the first step.
func (w *World) unpackBirds(z []byte) error {
	w.Birdfolk, w.birdsMade = nil, false
	if len(z) == 0 {
		return nil
	}
	in, err := readBirds(z)
	if err != nil {
		return err
	}
	for _, s := range in {
		if s.S < 0 || s.S >= len(Birds) {
			continue
		}
		b := &LiveBird{ID: s.I, Sp: s.S, Region: s.R, X: s.X, Y: s.Y, HomeX: s.HX, HomeY: s.HY, Fam: s.F, Face: 1, Flock: s.K}
		// back where it was, doing what its kind does there
		if ns, ok := w.lbPlace(b.Sp, w.lbSitesFor(b), s.X, s.Y, 0, 0, 0); ok {
			ns.ID, ns.Region, ns.HomeX, ns.HomeY, ns.Fam, ns.Flock = b.ID, b.Region, b.HomeX, b.HomeY, b.Fam, b.Flock
			b = &ns
		}
		w.Birdfolk = append(w.Birdfolk, b)
		if b.ID > w.birdSeq {
			w.birdSeq = b.ID
		}
	}
	w.birdsMade = true
	if w.Eco != nil {
		w.birdSyncDay = w.Eco.Day
	}
	return nil
}

// birdVisible: whether a bird can be made out from where the player is.
// A small bird sitting in the leaves of a tree or deep in a bush is there,
// heard, and goes up if you come near, but isn't seen until you're close
// or it moves (FIXES §66): a walk through the woods shows a few birds, not
// every one in the canopy.
func (w *World) birdVisible(b *LiveBird) bool {
	p := w.Player
	if p == nil {
		return false
	}
	// a building cut away to show its rooms (you're in it): a bird on its roof,
	// or on the ground just beyond its walls, isn't in the room
	if bi := w.Over.BldAt(int(b.X)/TS, int(b.Y)/TS); bi >= 0 && bi < len(w.Buildings) && w.Buildings[bi].Fade < 0.5 {
		return false
	}
	if bi := w.Over.BldAt(int(b.X)/TS, int(b.Y)/TS-1); bi >= 0 && bi < len(w.Buildings) && w.Buildings[bi].Fade < 0.5 && b.H-w.Over.GroundY(b.X, b.Y) < 40 {
		return false
	}
	if b.State != lbPerch && b.State != lbGround {
		return true // flying, swimming, wading: out in the open
	}
	d := dist(b.X, b.Y, p.X, p.Y)
	if b.State == lbGround {
		// in the grass: a small brown bird is hard to see far off
		return d < float64(7+2*Birds[b.Sp].Size)*TS
	}
	if b.Perch <= 0 {
		return true // on a roof's ridge
	}
	o := w.Obj(b.Perch)
	if o == nil {
		return true
	}
	switch o.Kind {
	case OTree:
		top, _, _, _ := treeCrown(o)
		if b.H >= w.Over.GroundY(o.X, o.Y)+top-6 {
			return true // up on the very top, singing
		}
		return d < float64(4+Birds[b.Sp].Size)*TS
	case OBush:
		return d < 3*TS
	}
	return true // posts, rocks, the well
}

// waterBird: a kind that lives on or by the water.
func waterBird(b *BirdDef) bool {
	switch birdHabits[b.Key].Mode {
	case bmSwimmer, bmWader, bmDiver:
		return true
	}
	return b.Water > 0 && b.Meadow+b.Forest+b.Garden+b.Cliff < b.Water
}

// regionWater: the water tiles of a part of the valley (kept).
func (w *World) regionWater(ri int) [][2]int {
	if w.regionWet == nil {
		w.regionWet = map[int][][2]int{}
	}
	if l, ok := w.regionWet[ri]; ok {
		return l
	}
	var out [][2]int
	if w.Eco != nil && ri < len(w.Eco.Regions) {
		rg := w.Eco.Regions[ri]
		for y := rg.Y0; y < rg.Y1; y++ {
			for x := rg.X0; x < rg.X1; x++ {
				if w.Over.At(x, y).IsWater() {
					out = append(out, [2]int{x, y})
				}
			}
		}
	}
	w.regionWet[ri] = out
	return out
}

// buildingNest: a bird whose kind has a nest going up about its place in
// the nesting season (built, nothing laid in it yet): it carries stuff to it.
func (w *World) buildingNest(b *LiveBird) bool {
	if w.Eco == nil || w.Season() != 0 {
		return false
	}
	for _, n := range w.Eco.Nests {
		if int(n.Sp) == b.Sp && int(n.Region) == b.Region && n.Laid == 0 && n.active() {
			nx, ny := tileCenter(int(n.TX), int(n.TY))
			if dist(nx, ny, b.HomeX, b.HomeY) < 10*TS {
				return true
			}
		}
	}
	return false
}

// skyline: how high the tallest thing on each tile of the valley stands
// (roof ridges, tree crowns), for a bird's flight to clear (FIXES §60).
// Kept a few hours, as the sites are.
func (w *World) skyline() []float32 {
	m := w.Over
	if m == nil {
		return nil
	}
	if w.sky != nil && len(w.sky) == m.W*m.H && w.Clock-w.skyT < 240 && w.skyT <= w.Clock {
		return w.sky
	}
	sky := make([]float32, m.W*m.H)
	put := func(tx, ty int, h float64) {
		if tx >= 0 && ty >= 0 && tx < m.W && ty < m.H && float32(h) > sky[ty*m.W+tx] {
			sky[ty*m.W+tx] = float32(h)
		}
	}
	for _, o := range m.Objects {
		if o.Hidden || o.Kind != OTree || o.Art == nil || len(o.Art.Frames) == 0 {
			continue
		}
		top, _, rad, _ := treeCrown(o)
		g := m.GroundY(o.X, o.Y)
		r := int(rad/TS) + 1
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				put(int(o.X)/TS+dx, int(o.Y)/TS+dy, g+top)
			}
		}
	}
	for _, b := range w.Buildings {
		if b.Map != m {
			continue
		}
		ridge := b.base3D() + float64(facadeHeight(b.Style))*kV + float64(b.H*TS)*0.27
		for ty := b.Y; ty < b.Y+b.H; ty++ {
			for tx := b.X; tx < b.X+b.W; tx++ {
				put(tx, ty, ridge)
			}
		}
	}
	w.sky, w.skyT = sky, w.Clock
	return sky
}

// flightLift: how much higher than its plain arc a flight from one place
// to another must go at its top to clear whatever stands between (the
// arc's own rise counted), so a bird goes over the roofs and the trees and
// not through them.
func (w *World) flightLift(fx, fy, fh, tx, ty, th, arc float64) float64 {
	sky := w.skyline()
	if sky == nil {
		return 0
	}
	m := w.Over
	d := math.Hypot(tx-fx, ty-fy)
	n := int(d/(TS/2)) + 1
	need := 0.0
	for i := 1; i < n; i++ {
		t := float64(i) / float64(n)
		if t < 0.08 || t > 0.92 {
			continue // its own perch, and where it comes down
		}
		x, y := fx+(tx-fx)*t, fy+(ty-fy)*t
		ix, iy := int(x)/TS, int(y)/TS
		if ix < 0 || iy < 0 || ix >= m.W || iy >= m.H {
			continue
		}
		top := float64(sky[iy*m.W+ix])
		if top == 0 {
			continue
		}
		e := t * t * (3 - 2*t)
		at := fh + (th-fh)*e + arc*math.Sin(math.Pi*t)
		if gap := top + 6 - at; gap > 0 {
			// the arc's rise is sin(πt) of its top: lift the top enough
			lift := gap / math.Max(0.15, math.Sin(math.Pi*t))
			need = math.Max(need, lift)
		}
	}
	return need
}

// flockSpace: a bird of a flock going down near its fellows keeps a little
// way from them (a body's width or two), not on top of one another.
func (w *World) flockSpace(b *LiveBird, tx, ty float64) (float64, float64) {
	if b.Flock == 0 {
		return tx, ty
	}
	gap := float64(5 + 3*Birds[b.Sp].Size)
	for pass := 0; pass < 3; pass++ {
		moved := false
		for _, o := range w.LiveBirds {
			if o == b || o.Flock != b.Flock {
				continue
			}
			ox, oy := o.X, o.Y
			if o.State == lbFly {
				ox, oy = o.TX, o.TY
			}
			dx, dy := tx-ox, ty-oy
			if l := math.Hypot(dx, dy); l < gap {
				if l < 0.5 {
					dx, dy, l = float64(b.ID%7)-3, float64(b.ID%5)-2, 1
					if dx == 0 && dy == 0 {
						dx = 1
					}
					l = math.Hypot(dx, dy)
				}
				tx += dx / l * (gap - l + 0.5)
				ty += dy / l * (gap - l + 0.5) * 0.6
				moved = true
			}
		}
		if !moved {
			break
		}
	}
	return tx, ty
}
