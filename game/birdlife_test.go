package game

import (
	"math"
	"testing"
)

// outdoorsAt: the player standing on open ground in the valley, a spring
// morning, dry.
func outdoorsAt(t *testing.T, w *World, want func(m *Map, x, y int) bool) {
	t.Helper()
	atSeason(w, 0)
	w.Clock = float64(int(w.Clock/1440))*1440 + 8*60
	w.SetWeather(WClear)
	w.Weather.Forced = true
	m := w.Over
	for y := 14; y < m.H-14; y += 2 {
		for x := 14; x < m.W-14; x += 2 {
			if m.Walkable(x, y) && m.BldAt(x, y) < 0 && want(m, x, y) {
				cx, cy := tileCenter(x, y)
				w.Teleport(w.Player, m, cx, cy)
				return
			}
		}
	}
	t.Skip("nowhere suitable")
}

func nearTrees(w *World, n int) func(m *Map, x, y int) bool {
	return func(m *Map, x, y int) bool {
		c := 0
		for _, o := range m.Objects {
			if o.Kind == OTree && abs(o.TX-x) < 8 && abs(o.TY-y) < 6 {
				c++
			}
		}
		return c >= n
	}
}

// birdsOf: the valley's birds of a kind in a part of it.
func birdsOf(w *World, ri, bi int) int {
	n := 0
	for _, b := range w.Birdfolk {
		if b.Region == ri && b.Sp == bi {
			n++
		}
	}
	return n
}

// The valley's birds are the country's own count of them, each one a bird
// with its own place (FIXES §62): every part of the valley has as many of
// each kind as the country says, and walking about makes and takes away
// none. A bird you saw is there when you come back, about its own place.
func TestBirdsAreTheValleys(t *testing.T) {
	w := newTestWorld(t)
	outdoorsAt(t, w, nearTrees(w, 6))
	w.Step(tick)
	ec := w.Eco
	for ri := 0; ri < 9; ri++ {
		for bi := range Birds {
			want := int(math.Round(ec.Regions[ri].Birds[bi].count()))
			if got := birdsOf(w, ri, bi); got != want {
				t.Fatalf("%s in %s: %d birds, the country counts %d", Birds[bi].Plural, ec.Regions[ri].Name, got, want)
			}
		}
	}
	for _, b := range w.Birdfolk {
		rg := ec.Regions[b.Region]
		tx, ty := int(b.HomeX)/TS, int(b.HomeY)/TS
		if waterBird(Birds[b.Sp]) && w.Over.At(tx, ty).IsWater() {
			continue // on the valley's water, wherever it is
		}
		if tx < rg.X0-14 || tx >= rg.X1+14 || ty < rg.Y0-14 || ty >= rg.Y1+14 {
			t.Fatalf("a %s of %s keeps to a place outside it", Birds[b.Sp].Name, rg.Name)
		}
	}
	// walk the valley end to end: the same birds, no more, no fewer
	before := map[int32]bool{}
	for _, b := range w.Birdfolk {
		before[b.ID] = true
	}
	p := w.Player
	var seen *LiveBird
	for _, b := range w.LiveBirds {
		if b.State == lbPerch {
			seen = b
			break
		}
	}
	m := w.Over
	for x := 8; x < m.W-8; x += 4 {
		y := m.H / 2
		for ; y < m.H-4 && !m.Walkable(x, y); y++ {
		}
		cx, cy := tileCenter(x, y)
		w.Teleport(p, m, cx, cy)
		for i := 0; i < 20; i++ {
			w.Step(tick)
		}
		if w.birdSyncDay != ec.Day {
			continue
		}
		for _, b := range w.Birdfolk {
			if !before[b.ID] {
				t.Fatalf("a %s appeared as you walked", Birds[b.Sp].Name)
			}
		}
		if len(w.Birdfolk) != len(before) {
			t.Fatalf("%d birds as you walked, from %d", len(w.Birdfolk), len(before))
		}
	}
	if seen != nil && dist(seen.X, seen.Y, seen.HomeX, seen.HomeY) > birdHome+14*TS {
		t.Fatalf("a %s you saw wandered off from its place", Birds[seen.Sp].Name)
	}
	// none of a kind that doesn't live here; as the count changes, so do the birds
	ri := w.ecoRegionAt(m, p.X, p.Y)
	rg := ec.Regions[ri]
	bi := birdIdx("chaffinch")
	rg.Birds[bi].Adult, rg.Birds[bi].Young = 0, 0
	w.birdSyncDay = -1
	far := dist(0, 0, 0, 0)
	w.Teleport(p, w.Maps["kettle_up"], 3*TS, 3*TS) // out of sight of them all
	w.Step(tick)
	_ = far
	if n := birdsOf(w, ri, bi); n != 0 {
		t.Fatalf("%d chaffinches where the country has none", n)
	}
}

// Come too close and a bird goes: off to somewhere further from you, in its
// own place; a flock goes together. Run at them and they go sooner; creep
// and you get nearer; a villager puts them up as you do; a bird grows used
// to someone about its place every day and lets them nearer (FIXES §71-77).
func TestBirdsTakeFlight(t *testing.T) {
	w := newTestWorld(t)
	outdoorsAt(t, w, nearTrees(w, 6))
	runMinutes(w, 1)
	p := w.Player
	var b *LiveBird
	for _, x := range w.LiveBirds {
		if x.State == lbPerch || x.State == lbGround {
			b = x
			break
		}
	}
	if b == nil {
		t.Skip("no bird sitting")
	}
	w.Teleport(p, p.Map, b.X+4, b.Y+4)
	w.Step(tick)
	if b.State != lbFly {
		t.Fatalf("a %s let you walk right up to it", Birds[b.Sp].Name)
	}
	if !b.Leaving && dist(b.TX, b.TY, p.X, p.Y) < birdHabits[Birds[b.Sp].Key].Flush*TS {
		t.Fatal("it flew to somewhere still too near you")
	}
	if b.Flock != 0 {
		for _, x := range w.LiveBirds {
			if x.Flock == b.Flock && x.State != lbFly {
				t.Fatal("the flock didn't go together")
			}
		}
	}
	for i := 0; i < 600 && b.State == lbFly; i++ {
		w.Step(tick)
	}
	if b.State == lbFly {
		t.Fatal("never landed")
	}
	if !containsBird(w.Birdfolk, b) {
		t.Fatal("a bird put up left the valley's count")
	}
	// how you come: running alarms a bird from further than creeping
	nb := &LiveBird{Sp: birdIdx("blackbird"), X: p.X + 200, Y: p.Y, State: lbPerch}
	hb := birdHabits["blackbird"]
	p.Moving, p.Anim = true, AnRun
	run := hb.Flush * moverPace(p)
	p.P.Sneaking, p.Anim = true, AnWalk
	creep := hb.Flush * moverPace(p)
	p.Moving, p.P.Sneaking = false, false
	still := hb.Flush * moverPace(p)
	if !(run > creep && creep > still*0.9) {
		t.Fatalf("running %.1f, creeping %.1f, still %.1f tiles", run, creep, still)
	}
	// a bird used to you lets you nearer
	before := w.birdEase(nb, p)
	for i := 0; i < 200; i++ {
		w.birdGrowsUsed(nb, p, 0.004)
	}
	if w.birdEase(nb, p) >= before*0.7 {
		t.Fatalf("a bird used to you is as wary as ever (%.2f, from %.2f)", w.birdEase(nb, p), before)
	}
	// a villager walking by puts a bird up too
	var v *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.Removed && a.Map == w.Over {
			v = a
			break
		}
	}
	var c *LiveBird
	for _, x := range w.LiveBirds {
		if x.State == lbPerch && dist(x.X, x.Y, p.X, p.Y) > 6*TS {
			c = x
			break
		}
	}
	if v != nil && c != nil {
		v.NPC.Act, v.Path, v.HasGoal = nil, nil, false
		w.Teleport(v, w.Over, c.X+3, c.Y+3)
		v.Moving = true
		w.birdsFlushed()
		if c.State != lbFly {
			t.Fatalf("a %s let a villager walk right up to it", Birds[c.Sp].Name)
		}
	}
}

func containsBird(bs []*LiveBird, b *LiveBird) bool {
	for _, x := range bs {
		if x == b {
			return true
		}
	}
	return false
}

// The day's birds roost at dark, in the same places (the owls are about
// instead); in heavy rain they shelter; indoors you see none, but they're
// all still there.
func TestBirdsKeepHours(t *testing.T) {
	w := newTestWorld(t)
	outdoorsAt(t, w, nearTrees(w, 8))
	p := w.Player
	runMinutes(w, 2)
	n := len(w.Birdfolk)
	w.Clock = float64(int(w.Clock/1440))*1440 + 23*60
	runMinutes(w, 30)
	awake := 0
	for _, b := range w.LiveBirds {
		if !Birds[b.Sp].Night && !b.Roost && b.State != lbFly && b.State != lbSwim {
			awake++
		}
	}
	if awake > 0 {
		t.Fatalf("%d day birds still about in the dark", awake)
	}
	if len(w.Birdfolk) != n {
		t.Fatal("the birds went away at dark instead of roosting")
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 9*60 + 1440
	runMinutes(w, 10)
	up := 0
	for _, b := range w.LiveBirds {
		if !b.Roost && !Birds[b.Sp].Night {
			up++
		}
	}
	if up == 0 {
		t.Fatal("no birds about in the morning")
	}
	w.SetWeather(WRain)
	w.Weather.Rain = 1
	w.Weather.Forced = true
	runMinutes(w, 20)
	wet := 0
	for _, b := range w.LiveBirds {
		if !b.Roost && b.State != lbSwim && b.State != lbWade && b.State != lbFly {
			wet++
		}
	}
	if wet >= up {
		t.Fatalf("%d birds about in the rain, %d dry", wet, up)
	}
	if room := w.Maps["kettle_up"]; room != nil {
		w.Teleport(p, room, float64(room.W*TS/2), float64(room.H*TS/2))
		w.Step(tick)
		if len(w.LiveBirds) != 0 {
			t.Fatal("birds indoors")
		}
		if len(w.Birdfolk) != n {
			t.Fatal("the valley's birds went when you went in")
		}
	}
}

// Swimmers are on the water; waders at its edge.
func TestWaterBirdsOnWater(t *testing.T) {
	w := newTestWorld(t)
	outdoorsAt(t, w, func(m *Map, x, y int) bool {
		n := 0
		for yy := y - 6; yy <= y+6; yy++ {
			for xx := x - 9; xx <= x+9; xx++ {
				if m.At(xx, yy).IsWater() {
					n++
				}
			}
		}
		return n > 30
	})
	p := w.Player
	ri := w.ecoRegionAt(p.Map, p.X, p.Y)
	rg := w.Eco.Regions[ri]
	rg.Birds[birdIdx("swan")].Adult = 12
	rg.Birds[birdIdx("heron")].Adult = 12
	w.birdSyncDay = -1
	runMinutes(w, 1)
	sw, wd := 0, 0
	for _, b := range w.Birdfolk {
		if b.Region != ri {
			continue
		}
		tx, ty := int(b.X)/TS, int(b.Y)/TS
		switch b.State {
		case lbSwim:
			sw++
			if !w.Over.At(tx, ty).IsWater() {
				t.Fatalf("a %s swimming on dry land", Birds[b.Sp].Name)
			}
		case lbWade:
			wd++
		}
	}
	if sw == 0 || wd == 0 {
		t.Fatalf("%d swimming, %d wading by the water", sw, wd)
	}
}

// The valley's birds are kept: saved and loaded, the same birds, in their
// own places, none twice (FIXES §101).
func TestBirdsAreKept(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	outdoorsAt(t, w, nearTrees(w, 6))
	runMinutes(w, 2)
	ids := map[int32][2]float64{}
	flock := map[int32]int{}
	for _, b := range w.Birdfolk {
		ids[b.ID] = [2]float64{b.HomeX, b.HomeY}
		flock[b.ID] = b.Flock
	}
	if len(ids) == 0 {
		t.Fatal("no birds")
	}
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	if err := g.loadSave(sd); err != nil {
		t.Fatal(err)
	}
	w = g.W
	if len(w.Birdfolk) != len(ids) {
		t.Fatalf("%d birds after loading, %d before", len(w.Birdfolk), len(ids))
	}
	got := map[int32]bool{}
	for _, b := range w.Birdfolk {
		if got[b.ID] {
			t.Fatal("a bird twice")
		}
		got[b.ID] = true
		h, ok := ids[b.ID]
		if !ok || math.Abs(h[0]-b.HomeX) > 1 || math.Abs(h[1]-b.HomeY) > 1 {
			t.Fatal("a bird came back somewhere else, or a stranger")
		}
		if flock[b.ID] != b.Flock {
			t.Fatal("a bird came back in another flock")
		}
	}
	// a damaged flock refuses to load rather than empty the valley
	sd.BirdsZ = []byte("not a flock")
	if err := g.loadSave(sd); err == nil {
		t.Fatal("a damaged save loaded")
	}
}

// birdsLiveNear: n birds of a kind living about the player's place (the
// country's count of them raised to match), for tests that listen to them.
func birdsLiveNear(w *World, key string, n int) {
	p := w.Player
	bi := birdIdx(key)
	ri := w.ecoRegionAt(w.Over, p.X, p.Y)
	if ri < 0 || bi < 0 {
		return
	}
	rg := w.Eco.Regions[ri]
	rg.Birds[bi].Adult += float64(n)
	if rg.birdAllot != nil {
		rg.birdAllot[bi] += float64(n) / 2
	}
	w.birdfolkSync()
	k := 0
	for _, b := range w.Birdfolk {
		if b.Sp == bi && b.Region == ri && k < n {
			b.HomeX, b.HomeY = p.X+float64(k%3-1)*3*TS, p.Y-2*TS
			b.X, b.Y = b.HomeX, b.HomeY
			k++
		}
	}
	w.lbSiteCache = nil
}

// A bird flying from one side of a house to the other goes up over the
// roof, not through it; and across a stand of trees, over the crowns
// (FIXES §60).
func TestBirdsFlyOverThings(t *testing.T) {
	w := newTestWorld(t)
	outdoorsAt(t, w, nearTrees(w, 6))
	w.Step(tick)
	m := w.Over
	sky := w.skyline()
	var bird *LiveBird
	for _, b := range w.Birdfolk {
		if Birds[b.Sp].Key == "sparrow" {
			bird = b
			break
		}
	}
	if bird == nil {
		t.Skip("no sparrows")
	}
	flown := 0
	for _, bl := range w.Buildings {
		if bl.Map != m || bl.W < 4 || bl.Y < 2 || bl.X < 4 {
			continue
		}
		y := float64((bl.Y*2+bl.H)*TS) / 2
		fx, tx := float64((bl.X-3)*TS), float64((bl.X+bl.W+3)*TS)
		g := m.GroundY(fx, y)
		w.lbFlyTo(bird, fx, y, g+2, tx, y, m.GroundY(tx, y)+2, lbGround)
		bird.Leaving = false
		for i := 0; i < 2000 && bird.State == lbFly; i++ {
			w.liveBirdUpdate(bird, 0.02)
			ix, iy := int(bird.X)/TS, int(bird.Y)/TS
			if ix > bl.X && ix < bl.X+bl.W-1 && iy >= bl.Y && iy < bl.Y+bl.H {
				if top := float64(sky[iy*m.W+ix]); bird.H < top {
					t.Fatalf("a sparrow went through the roof of %s: %.0f high, the roof %.0f", bl.Name, bird.H, top)
				}
			}
		}
		flown++
		if flown >= 6 {
			break
		}
	}
	if flown == 0 {
		t.Skip("no houses")
	}
	// and over a tree
	for _, o := range m.Objects {
		if o.Kind != OTree || o.Art == nil || o.TX < 6 || o.TX > m.W-6 {
			continue
		}
		top, _, _, _ := treeCrown(o)
		gy := m.GroundY(o.X, o.Y)
		w.lbFlyTo(bird, o.X-4*TS, o.Y, m.GroundY(o.X-4*TS, o.Y)+2, o.X+4*TS, o.Y, m.GroundY(o.X+4*TS, o.Y)+2, lbGround)
		bird.Leaving = false
		over := false
		for i := 0; i < 2000 && bird.State == lbFly; i++ {
			w.liveBirdUpdate(bird, 0.02)
			if math.Abs(bird.X-o.X) < 4 {
				over = true
				if bird.H < gy+top {
					t.Fatalf("a sparrow went through a tree: %.0f high, its top %.0f", bird.H, gy+top)
				}
			}
		}
		if !over {
			t.Fatal("the sparrow never passed the tree")
		}
		break
	}
}

// A flock coming down to feed spreads out a little: no two of them on the
// same spot (FIXES §59).
func TestFlocksKeepTheirSpace(t *testing.T) {
	w := newTestWorld(t)
	outdoorsAt(t, w, nearTrees(w, 6))
	w.Step(tick)
	var flock []*LiveBird
	for _, b := range w.Birdfolk {
		if b.Flock == 0 {
			continue
		}
		flock = flock[:0]
		for _, o := range w.Birdfolk {
			if o.Flock == b.Flock {
				flock = append(flock, o)
			}
		}
		if len(flock) >= 4 {
			break
		}
	}
	if len(flock) < 4 {
		t.Skip("no flock of four")
	}
	saved := w.LiveBirds
	w.LiveBirds = flock
	defer func() { w.LiveBirds = saved }()
	x, y := w.Player.X+4*TS, w.Player.Y
	for _, b := range flock {
		b.State, b.X, b.Y = lbPerch, x-3*TS, y-TS
	}
	for _, b := range flock {
		w.lbFlyTo(b, b.X, b.Y, 40, x, y, w.Over.GroundY(x, y), lbGround)
	}
	gap := float64(5 + 3*Birds[flock[0].Sp].Size)
	for i, a := range flock {
		for _, b := range flock[i+1:] {
			if d := math.Hypot(a.TX-b.TX, a.TY-b.TY); d < gap*0.6 {
				t.Fatalf("two %s came down %.1f apart", Birds[a.Sp].Plural, d)
			}
		}
	}
	// and they go together: one goes down to feed, the rest follow it
	for _, b := range flock {
		b.State, b.X, b.Y, b.H, b.FollowT, b.Wait = lbPerch, x-3*TS+float64(b.ID%5)*6, y-TS, 30, 0, 99
	}
	lead := flock[0]
	w.lbFlyTo(lead, lead.X, lead.Y, lead.H, x+3*TS, y, w.Over.GroundY(x+3*TS, y), lbGround)
	gx, gy := lead.TX, lead.TY
	near := map[*LiveBird]bool{}
	for i := 0; i < 300; i++ {
		for _, b := range flock {
			w.liveBirdUpdate(b, 0.02)
			if b != lead && b.State != lbFly && dist(b.X, b.Y, gx, gy) < 2*TS {
				near[b] = true // down beside where it went
			}
		}
	}
	went := len(near)
	if went < (len(flock)-1)/2 {
		t.Fatalf("one of a flock of %d went down to feed; %d followed", len(flock), went)
	}
}

// The valley isn't crowded (FIXES §61-64, §100): its birds number a few
// hundred in all, not thousands; its land animals are what a valley its
// size holds; and walking about, a screen shows a handful of birds, not
// a cloud of them.
func TestTheValleyIsNotCrowded(t *testing.T) {
	w := newTestWorld(t)
	outdoorsAt(t, w, nearTrees(w, 6))
	w.Step(tick)
	if n := len(w.Birdfolk); n < 150 || n > 900 {
		t.Fatalf("%d birds in the valley", n)
	}
	limit := map[string]int{"rabbit": 260, "deer": 20, "boar": 20, "fox": 20, "hedgehog": 25, "duck": 60}
	for key, most := range limit {
		if n := w.Eco.Living(spIdx(key), true); n > most {
			t.Fatalf("%d %s in the valley (it holds about %d)", n, Species[spIdx(key)].Plural, most)
		}
	}
	p := w.Player
	m := w.Over
	seen, spots := 0, 0
	for ty := 12; ty < m.H-12; ty += 14 {
		for tx := 12; tx < m.W-12; tx += 20 {
			if !m.Walkable(tx, ty) {
				continue
			}
			w.Teleport(p, m, float64(tx*TS), float64(ty*TS))
			for i := 0; i < 60; i++ {
				w.Step(tick)
			}
			for _, b := range w.LiveBirds {
				if w.birdVisible(b) && math.Abs(b.X-p.X) < 10*TS && math.Abs(b.Y-p.Y) < 6*TS {
					seen++
				}
			}
			spots++
		}
	}
	if spots == 0 {
		t.Skip("nowhere to stand")
	}
	if avg := float64(seen) / float64(spots); avg > 10 {
		t.Fatalf("%.1f birds on screen on average", avg)
	}
}

// Perches (FIXES §53): the carved figure of a wayside shrine, headstones,
// a scarecrow, a cairn and the post box are places a bird sits, on top.
func TestBirdsPerchOnShrinesAndStones(t *testing.T) {
	w := newTestWorld(t)
	found := 0
	for _, o := range w.Over.Objects {
		if o.Hidden {
			continue
		}
		switch o.Kind {
		case OShrine, OScarecrow, OGrave, OCairn, OMailbox:
		default:
			continue
		}
		s := w.lbFindSitesAt(o.X, o.Y, 2)
		in := false
		for _, x := range s.posts {
			in = in || x == o
		}
		if !in {
			t.Fatalf("a bird can't sit on the %s", objNames[o.Kind])
		}
		_, _, h := w.lbPerchAt(w.Over, pkPost, o, nil, w.lbRand())
		if h <= w.Over.GroundY(o.X, o.Y) {
			t.Fatalf("a bird on the %s sits on the ground", objNames[o.Kind])
		}
		found++
	}
	if found == 0 {
		t.Skip("no shrine, headstone, scarecrow, cairn or post box in the valley")
	}
}
