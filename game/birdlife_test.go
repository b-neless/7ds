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

// The birds you see are the birds that live there: on coming out they're
// already about, in the trees, on the ground and in the air, kinds that
// live there and no others, and as their numbers change so does what you
// see. Each one you see goes in your bird book.
func TestBirdsInSight(t *testing.T) {
	w := newTestWorld(t)
	outdoorsAt(t, w, nearTrees(w, 6))
	runMinutes(w, 2)
	if len(w.LiveBirds) == 0 {
		t.Fatal("no birds in sight on a spring morning among trees")
	}
	p := w.Player
	ri := w.ecoRegionAt(p.Map, p.X, p.Y)
	rg := w.Eco.Regions[ri]
	perched, ground := 0, 0
	for _, b := range w.LiveBirds {
		if rg.Birds[b.Sp].count() < 0.5 {
			t.Fatalf("a %s in sight where none live", Birds[b.Sp].Name)
		}
		g := p.Map.GroundY(b.X, b.Y)
		switch b.State {
		case lbPerch:
			perched++
			if b.H <= g+4 {
				t.Fatalf("a perched %s on the ground", Birds[b.Sp].Name)
			}
		case lbGround:
			ground++
			if math.Abs(b.H-g) > 0.5 {
				t.Fatalf("a %s on the ground floating", Birds[b.Sp].Name)
			}
		}
	}
	if perched == 0 || ground == 0 {
		t.Fatalf("%d perched, %d on the ground", perched, ground)
	}
	// perches are real: a bird on a tree sits on a tree there
	for _, b := range w.LiveBirds {
		if b.State == lbPerch && b.Perch > 0 {
			o := w.Obj(b.Perch)
			if o == nil || dist(o.X, o.Y, b.X, b.Y) > 3*TS {
				t.Fatal("a bird perched on nothing")
			}
		}
	}
	seen := 0
	for _, n := range p.P.BirdLog {
		seen += n.Seen
	}
	if seen == 0 {
		t.Fatal("you saw birds and the book doesn't know it")
	}
	// the blackbirds die out here: no more blackbirds in sight, ever
	bi := birdIdx("blackbird")
	rg.Birds[bi] = BirdStock{}
	runMinutes(w, 4)
	for _, b := range w.LiveBirds {
		if b.Sp == bi && !b.Leaving {
			t.Fatal("a blackbird still about where none live")
		}
	}
	for k := 0; k < 3; k++ {
		w.LiveBirds, w.lbFilled = nil, false
		runMinutes(w, 1)
		for _, b := range w.LiveBirds {
			if b.Sp == bi {
				t.Fatal("a blackbird turned up where none live")
			}
		}
	}
	// and with every bird gone from here, nothing at all
	for i := range rg.Birds {
		rg.Birds[i] = BirdStock{}
	}
	w.LiveBirds, w.lbFilled = nil, false
	runMinutes(w, 2)
	if len(w.LiveBirds) != 0 {
		t.Fatalf("%d birds in sight where none live", len(w.LiveBirds))
	}
}

// Come too close and a bird goes: off to somewhere further from you, or
// away; a flock goes together.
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
	// a bird in flight lands where it was going
	for i := 0; i < 600 && b.State == lbFly && !b.Leaving; i++ {
		w.Step(tick)
	}
	if !b.Leaving && b.State == lbFly {
		t.Fatal("never landed")
	}
}

// The day's birds roost at dark (the owls are about instead, where there
// are owls); in heavy rain fewer are about; indoors there are none.
func TestBirdsKeepHours(t *testing.T) {
	w := newTestWorld(t)
	outdoorsAt(t, w, nearTrees(w, 8))
	p := w.Player
	ri := w.ecoRegionAt(p.Map, p.X, p.Y)
	rg := w.Eco.Regions[ri]
	rg.Birds[birdIdx("tawnyowl")].Adult = 200 // plenty of owls
	w.Clock = float64(int(w.Clock/1440))*1440 + 23*60
	w.LiveBirds, w.lbFilled = nil, false
	runMinutes(w, 2)
	owls := 0
	for _, b := range w.LiveBirds {
		if Birds[b.Sp].Night {
			owls++
		} else if !b.Leaving {
			t.Fatalf("a %s about in the dark", Birds[b.Sp].Name)
		}
	}
	if owls == 0 {
		t.Fatal("no owls in the dark woods")
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 9*60 + 1440
	w.LiveBirds, w.lbFilled = nil, false
	runMinutes(w, 1)
	dry := len(w.LiveBirds)
	w.SetWeather(WRain)
	w.Weather.Rain = 1
	w.LiveBirds, w.lbFilled = nil, false
	runMinutes(w, 1)
	if len(w.LiveBirds) >= dry {
		t.Fatalf("%d birds about in the rain, %d dry", len(w.LiveBirds), dry)
	}
	if up := w.Maps["kettle_up"]; up != nil {
		w.Teleport(p, up, float64(up.W*TS/2), float64(up.H*TS/2))
		w.Step(tick)
		if len(w.LiveBirds) != 0 {
			t.Fatal("birds indoors")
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
	rg := w.Eco.Regions[w.ecoRegionAt(p.Map, p.X, p.Y)]
	rg.Birds[birdIdx("swan")].Adult = 300
	rg.Birds[birdIdx("heron")].Adult = 300
	w.LiveBirds, w.lbFilled = nil, false
	runMinutes(w, 1)
	sw, wd := 0, 0
	for _, b := range w.LiveBirds {
		tx, ty := int(b.X)/TS, int(b.Y)/TS
		switch b.State {
		case lbSwim:
			sw++
			if !p.Map.At(tx, ty).IsWater() {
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
