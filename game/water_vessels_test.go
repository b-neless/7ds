package game

import (
	"strings"
	"testing"
)

// Water vessels and rain water (WORLD §147-148): buckets and clay jars
// filled at a well (clean) or the river (not), heavy full; carried water
// fills a trough far from any; a rain butt fills from the rain, dries a
// little in summer, gives a drink and fills flasks and buckets, and waters
// a trough beside it; its water is kept through a save.
func TestWaterVessels(t *testing.T) {
	made := map[ItemID]bool{}
	for _, r := range Recipes {
		made[r.Out] = true
	}
	if !made[IBucket] || !made[IWaterJar] || !made[IWaterButt] {
		t.Fatal("buckets, jars or butts can't be made")
	}
	g := newTestGame(t)
	w := g.W
	p := w.Player
	p.Inv.Add(IBucket, 1)
	p.Inv.Add(IWaterJar, 1)
	if waterLoad(p) != 1 {
		t.Fatal("empty vessels weigh you down")
	}
	if msg := w.FillFlasks(p, true); !strings.Contains(msg, "clean") || p.Inv.Count(IBucketWater) != 1 || p.Inv.Count(IJarWater) != 1 {
		t.Fatalf("at the well: %q", msg)
	}
	if waterLoad(p) >= 1 || waterLoad(p) < 0.55 {
		t.Fatalf("full, they weigh %.2f", waterLoad(p))
	}
	p.Inv.Take(IBucketWater, 1)
	p.Inv.Add(IBucket, 1)
	w.FillFlasks(p, false)
	if p.Inv.Count(IBucketRiver) != 1 {
		t.Fatal("river water in the bucket counted clean")
	}
	// a trough out of reach of any water
	m := w.Over
	var trough *Object
	for y := 2; y < m.H-2 && trough == nil; y += 3 {
		for x := 2; x < m.W-2 && trough == nil; x += 3 {
			if m.At(x, y) == TGrass && m.Walkable(x, y) && m.BldAt(x, y) < 0 && w.objAtTile(m, x, y) == nil && !nearWater(m, x, y) && w.buttNear(m, x, y, 1) == nil {
				trough = w.makePenPiece(m, ITrough, x, y)
			}
		}
	}
	if trough == nil {
		t.Skip("nowhere dry")
	}
	p.Inv.Take(IBucketRiver, 1)
	p.Inv.Take(IJarWater, 1)
	p.St = p.MaxSt
	if msg := w.FillTrough(p, trough); trough.Stage != 0 || !strings.Contains(msg, "No well") {
		t.Fatalf("a trough filled from nothing: %q", msg)
	}
	p.Inv.Add(IBucketRiver, 1)
	w.FillTrough(p, trough)
	if trough.Stage != 8 || p.Inv.Count(IBucketRiver) != 0 || p.Inv.Count(IBucket) == 0 {
		t.Fatalf("carried water didn't fill the trough (stage %d)", trough.Stage)
	}
	// a rain butt beside it
	butt := w.makePenPiece(m, IWaterButt, trough.TX+2, trough.TY)
	if butt == nil {
		butt = w.makePenPiece(m, IWaterButt, trough.TX, trough.TY+2)
	}
	if butt == nil {
		t.Skip("no room for a butt")
	}
	w.Weather.Rain = 0
	w.rainButtsHour()
	if butt.Stage != 0 {
		t.Fatal("filled with no rain")
	}
	w.Weather.Rain = 0.8
	for i := 0; i < 20; i++ {
		w.rainButtsHour()
	}
	if butt.Stage != buttHolds {
		t.Fatalf("twenty hours of rain and %d in the butt", butt.Stage)
	}
	w.Weather.Rain = 0
	p.Inv.Take(IBucket, p.Inv.Count(IBucket))
	p.Inv.Take(IWaterJar, p.Inv.Count(IWaterJar))
	p.Inv.Take(IEmptyFlask, p.Inv.Count(IEmptyFlask))
	p.P.Needs.Thirst = 20
	if msg := w.useButt(p, butt); !strings.Contains(msg, "Rain water") || p.P.Needs.Thirst <= 20 {
		t.Fatalf("drinking from the butt: %q", msg)
	}
	p.Inv.Add(IEmptyFlask, 2)
	p.Inv.Add(IBucket, 1)
	clean := p.Inv.Count(IWater)
	before := butt.Stage
	w.useButt(p, butt)
	if p.Inv.Count(IWater) != clean+2 || p.Inv.Count(IBucketWater) != 1 || butt.Stage != before-2-bucketHolds {
		t.Fatalf("filling from the butt: %d clean flasks (had %d), %d buckets, %d left (had %d)", p.Inv.Count(IWater), clean, p.Inv.Count(IBucketWater), butt.Stage, before)
	}
	trough.Stage = 0
	p.Inv.Take(IBucketWater, 1)
	before = butt.Stage
	w.FillTrough(p, trough)
	if trough.Stage != 8 || butt.Stage != before-8 {
		t.Fatalf("the butt didn't water the trough beside it (%d, butt %d of %d)", trough.Stage, butt.Stage, before)
	}
	// it's kept
	found := false
	for _, f := range w.saveFurniture() {
		found = found || f.Kit == IWaterButt && f.Stage == butt.Stage
	}
	if !found {
		t.Fatal("the butt's water isn't saved")
	}
	// a dry summer afternoon takes a little
	for w.Season() != 1 {
		w.DayOffset++
	}
	day := float64(int(w.Clock/1440)) * 1440
	w.Clock = day + 14*60 + 5
	before = butt.Stage
	w.rainButtsHour()
	if butt.Stage != before-1 {
		t.Fatal("no drying on a summer afternoon")
	}
}
