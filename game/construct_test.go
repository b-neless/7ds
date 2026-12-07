package game

import (
	"strings"
	"testing"
)

// sitePatch: somewhere a plan can go, with the player beside it.
func sitePatch(t *testing.T, w *World, d *prefabDef) (int, int) {
	t.Helper()
	m := w.Over
	p := w.Player
	// the common needs the council's leave (politics.go): these tests are
	// about building, so the player has it
	w.pol().Leave[p.ID] = true
	for y := 20; y < m.H-d.H-3; y++ {
		for x := 10; x < m.W-d.W-3; x++ {
			if m.At(x, y) != TGrass {
				continue
			}
			p.X, p.Y = float64((x+d.W/2)*TS+TS/2), float64((y+d.H+1)*TS+TS/2)
			p.Map = m
			if ok, _ := w.planCheck(p, d, m, x, y); ok {
				w.Teleport(p, m, p.X, p.Y)
				return x, y
			}
		}
	}
	t.Skip("nowhere to build")
	return 0, 0
}

// A building plan: marked out free; nothing goes up without its materials
// and its hours; the work uses the materials as it goes and the site shows
// its stage; a hired builder comes in the morning, works a shift and is
// paid from the site or your purse, and stops coming after three unpaid
// days; finished, it's a real building of yours with a bed in it, there
// again after a load; given up, what was brought and not used comes back.
func TestBuildingPlans(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	d := prefabByKey("cottage")
	x, y := sitePatch(t, w, d)
	// not on the road
	for _, b := range w.Buildings {
		if b.Kind == BTavern {
			if ok, _ := w.planCheck(p, d, w.Over, b.X, b.Y); ok {
				t.Fatal("a plan on top of the tavern")
			}
		}
	}
	msg := w.MarkOut(p, d, x, y)
	if len(w.Projects) != 1 || !strings.Contains(msg, "stakes") {
		t.Fatalf("marking out: %q", msg)
	}
	pj := w.Projects[0]
	if pj.site == nil || pj.site.Kind != OSite || pj.stage() != 0 {
		t.Fatal("no site board")
	}
	if ok, why := w.planCheck(p, d, w.Over, x, y); ok || !strings.Contains(why, "site") && !strings.Contains(why, "way") {
		t.Fatalf("a second plan on the first: %q", why)
	}
	// no materials, no building
	p.Inv.Add(IHammer, 1)
	w.Clock = float64(5*1440 + 10*60)
	if got := w.work(pj, 2, "test"); got != 0 {
		t.Fatal("work done with nothing to build with")
	}
	if s := g.WorkOnSite(pj); !strings.Contains(s, "nothing to build with") {
		t.Fatalf("working on an empty site: %q", s)
	}
	p.Inv.Add(IWood, 10)
	p.Inv.Add(IStone, 4)
	w.Deliver(p, pj)
	if pj.Have[IWood] != 10 || pj.Have[IStone] != 4 || p.Inv.Count(IWood) != 0 {
		t.Fatal("delivery didn't move the materials")
	}
	if w.work(pj, 4, "test") != 0 {
		t.Fatal("work done without any thatch")
	}
	p.Inv.Add(IWheat, 3)
	w.Deliver(p, pj)
	got := w.work(pj, 20, "test")
	if got <= 0 || got >= 20 {
		t.Fatalf("worked %.2f hours with a third of the materials", got)
	}
	if pj.stage() < 1 || pj.Used[IWood] > 10.0001 {
		t.Fatalf("stage %d, %.1f timber used of 10", pj.stage(), pj.Used[IWood])
	}
	// a builder
	pj.Have[IWood], pj.Have[IStone], pj.Have[IWheat] = 30, 16, 12
	if s := w.HireBuilder(pj); pj.Builder == nil {
		t.Fatalf("no builder: %q", s)
	}
	b := w.actorByID(pj.Builder.Who)
	for w.IsRestDay() || w.Hour() < 8 || w.Hour() > 12 {
		w.Clock += 60
	}
	b.NPC.Sick, b.NPC.Injured = nil, false
	act := w.planBuilderShift(b)
	if act == nil || act.Interruptible {
		t.Fatal("the builder has no shift to work")
	}
	before := pj.Hours
	last := act.Steps[len(act.Steps)-1]
	last.Fx(w, b)
	if pj.Hours < before+3.9 {
		t.Fatalf("a shift did %.1f hours", pj.Hours-before)
	}
	if w.planBuilderShift(b) != nil {
		t.Fatal("two shifts in a day")
	}
	coins := b.Coins
	pj.Purse = 4
	w.buildersDay()
	if b.Coins != coins+builderWage || pj.Purse != 0 {
		t.Fatal("the builder wasn't paid from the site")
	}
	p.Coins = 0
	for i := 0; i < 3; i++ {
		w.buildersDay()
	}
	if pj.Builder != nil {
		t.Fatal("an unpaid builder kept coming")
	}
	// finished: a real building of yours
	nb := len(w.Buildings)
	w.work(pj, 100, "test")
	if !pj.Done || len(w.Buildings) != nb+1 {
		t.Fatal("the finished cottage isn't a building")
	}
	bl := w.Buildings[nb]
	if bl.Owner != p || bl.X != x || bl.Y != y || w.Over.BldAt(x+2, y+3) != bl.ID {
		t.Fatal("the cottage isn't where it was planned, or isn't yours")
	}
	hasBed := false
	for _, o := range w.Over.Objects {
		hasBed = hasBed || o.Kind == OBed && w.Over.BldAt(o.TX, o.TY) == bl.ID
	}
	if !hasBed {
		t.Fatal("no bed in the cottage")
	}
	// a half-built shed, then a load
	sd := prefabByKey("shed")
	sx, sy := sitePatch(t, w, sd)
	w.MarkOut(p, sd, sx, sy)
	sh := w.Projects[len(w.Projects)-1]
	p.Inv.Add(IWood, 9)
	w.Deliver(p, sh)
	w.work(sh, 3, "test")
	used := sh.Used[IWood]
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	p = w.Player
	found := false
	for _, b := range w.Buildings {
		if b.X == x && b.Y == y && b.Owner == p {
			found = true
		}
	}
	if !found {
		t.Fatal("the cottage didn't survive a load")
	}
	var sh2 *Project
	for _, x := range w.Projects {
		if x.Key == "shed" && !x.Done {
			sh2 = x
		}
	}
	if sh2 == nil || sh2.site == nil || sh2.Used[IWood] != used {
		t.Fatal("the half-built shed didn't survive a load")
	}
	// given up: what wasn't used comes back
	p.Inv.Take(IWood, p.Inv.Count(IWood))
	w.CancelPlan(p, sh2)
	if p.Inv.Count(IWood) != 9-int(used+0.999) {
		t.Fatalf("given up: %d timber back of 9 brought, %.2f used", p.Inv.Count(IWood), used)
	}
}

// A market stall you build is your own stall: no rent, and it's where you
// lay out your goods.
func TestOwnMarketStall(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	d := prefabByKey("stall")
	x, y := sitePatch(t, w, d)
	w.MarkOut(p, d, x, y)
	pj := w.Projects[0]
	pj.Have = map[ItemID]int{IWood: 8, IFleece: 2}
	w.work(pj, 10, "test")
	if !pj.Done {
		t.Fatal("the stall wasn't finished")
	}
	o := w.commonStallObj()
	if o == nil || !w.ownStall(o) || o.TX != x || o.TY != y {
		t.Fatal("selling isn't from your own stall")
	}
	if !w.stallLet() {
		t.Fatal("rent wanted for your own stall")
	}
	if lbl := w.objectAction(p, o); !strings.Contains(lbl, "stall") && !strings.Contains(lbl, "goods") {
		t.Fatalf("your stall offers %q", lbl)
	}
	if w.UseObject(p, o) != "stall" {
		t.Fatal("your stall doesn't open")
	}
}
