package game

import (
	"strings"
	"testing"
)

// Your plot let to a villager who pays each season from their own purse
// and keeps a garden you can see; a tenant who can't pay gives it up; a
// neighbour disputes your bounds: settle it for a few coins, or have it
// judged, and a ruling against you moves the stakes.
func TestLettingAndBoundaries(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	vp := w.pol()
	var pl *Plot
	for _, x := range vp.Plots {
		if x.Owner == 0 {
			pl = x
			break
		}
	}
	if pl == nil {
		t.Skip("no plot")
	}
	pl.Owner = p.ID
	for _, a := range w.householdHeads() {
		a.NPC.R(p.ID).Aff = 30
		a.Coins = 60
	}
	coins := p.Coins
	s := w.LetPlot(pl)
	if pl.Tenant == 0 || p.Coins != coins+pl.TRent {
		t.Fatalf("not let: %s", s)
	}
	garden := 0
	for _, o := range w.Over.Objects {
		if o.Name == "A tenant's garden" {
			garden++
		}
	}
	if garden == 0 {
		t.Fatal("no garden to see on the let plot")
	}
	tenant := w.actorByID(pl.Tenant)
	// the season's rent, from their purse
	tc, pc := tenant.Coins, p.Coins
	w.Clock = float64(pl.TDue-w.DayOffset)*1440 + 9*60
	w.landDay()
	if tenant.Coins != tc-pl.TRent || p.Coins != pc+pl.TRent {
		t.Fatal("the season's rent wasn't paid")
	}
	// a tenant who can't pay gives it up
	tenant.Coins = 0
	w.Clock = float64(pl.TDue-w.DayOffset)*1440 + 9*60
	w.landDay()
	if pl.Tenant != 0 {
		t.Fatal("a tenant who can't pay kept the plot")
	}
	// a boundary quarrel, settled privately
	d := w.boundaryQuarrel(pl)
	if d == nil {
		t.Skip("no neighbour near the plot")
	}
	nb := w.actorByID(d.A)
	p.Coins = 20
	if s := w.SettleBoundary(nb); !d.Settled || !strings.Contains(s, "shake") {
		t.Fatalf("couldn't settle it: %s", s)
	}
	// another, judged against you: the stakes move
	d = w.boundaryQuarrel(pl)
	wide := pl.W
	judge := vp.Elder
	if judge == p.ID && len(vp.Council) > 0 {
		judge = vp.Council[0]
	}
	w.settle(d, d.A, judge)
	if pl.W != wide-1 {
		t.Fatal("a ruling against you moved nothing")
	}
}
