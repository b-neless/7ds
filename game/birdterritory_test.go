package game

import "testing"

// Territorial disputes (FIXES §65): a robin come down too close to its
// neighbour on the neighbour's ground is driven off; the owner flies at it
// and lands where it was; a while passes before they squabble again; a
// pair sharing a patch, and sparrows, don't; a chaffinch keeps its patch
// only in spring and summer.
func TestBirdsSquabbleOverPatches(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	robin, sparrow, chaff := birdIdx("robin"), birdIdx("sparrow"), birdIdx("chaffinch")
	mk := func(sp int, id int32, x, y, hx, hy float64) *LiveBird {
		return &LiveBird{Sp: sp, ID: id, X: x, Y: y, H: w.Over.GroundY(x, y), State: lbGround, HomeX: hx, HomeY: hy, Region: w.ecoRegionAt(w.Over, x, y)}
	}
	x, y := p.X, p.Y
	day := float64(int(w.Clock/1440)) * 1440
	w.Clock = day + 6*60 // early morning, when they're at it most
	try := func(n int) {
		for i := 0; i < n; i++ {
			w.Clock += 0.05
			w.disputeT = 0
			w.birdDisputes(1)
		}
	}
	owner := mk(robin, 9001, x, y, x, y)
	in := mk(robin, 9002, x+TS*1.5, y, x+8*TS, y)
	w.LiveBirds = []*LiveBird{owner, in}
	for i := 0; i < 60 && w.Disputes == 0; i++ {
		try(1)
	}
	if w.Disputes != 1 || in.State != lbFly || owner.State != lbFly || owner.TX != x+TS*1.5 {
		t.Fatalf("no squabble: disputes %d, intruder state %d, owner state %d to %.0f", w.Disputes, in.State, owner.State, owner.TX)
	}
	// settled again at once: no squabble till a while has passed
	owner.State, in.State = lbGround, lbGround
	owner.X, in.X = x, x+TS
	owner.Y, in.Y = y, y
	try(40)
	if w.Disputes != 1 {
		t.Fatal("squabbling again at once")
	}
	w.Clock += 100
	for i := 0; i < 60 && w.Disputes == 1; i++ {
		try(1)
	}
	if w.Disputes != 2 {
		t.Fatal("never again")
	}
	// a pair sharing a patch; sparrows
	w.Clock += 100
	a, b := mk(robin, 9003, x, y, x, y), mk(robin, 9004, x+TS, y, x+TS, y)
	c, d := mk(sparrow, 9005, x, y, x, y), mk(sparrow, 9006, x+TS, y, x+8*TS, y)
	w.LiveBirds = []*LiveBird{a, b, c, d}
	try(60)
	if w.Disputes != 2 {
		t.Fatal("a pair, or sparrows, squabbled over a patch")
	}
	// a chaffinch only in spring and summer
	for w.Season() != 3 {
		w.DayOffset++
	}
	e, f := mk(chaff, 9007, x, y, x, y), mk(chaff, 9008, x+TS, y, x+8*TS, y)
	w.LiveBirds = []*LiveBird{e, f}
	try(60)
	if w.Disputes != 2 {
		t.Fatal("chaffinches squabbling in winter")
	}
}
