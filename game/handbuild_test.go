package game

import (
	"strings"
	"testing"
)

// The camp pieces you make by hand each do their work, and stay put
// across a save: a workbench you can craft at, a fire ring, a tent warmer
// than a lean-to, a rain shelter that falls apart, a drying rack, a spit,
// a reed mat, a lettered sign, a cairn on the map, a bundle that carries a
// cache, a bark box and a raft.
func TestCampPieces(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	tx, ty := w.openMeadow(70, 40, 12, 8)
	stand := func(x, y int) {
		px, py := tileCenter(x, y)
		w.Teleport(p, w.Over, px, py)
		p.Dir = DirRight
	}
	put := func(id ItemID, x, y int) *Object {
		stand(x, y)
		p.Inv.Add(id, 1)
		if msg := w.PlacePenPiece(p, id); msg == "" || strings.Contains(msg, "Face") || strings.Contains(msg, "outdoors") {
			t.Fatalf("couldn't set up %s: %q", Items[id].Name, msg)
		}
		for _, o := range w.Over.Objects {
			if o.Kit == id && o.TX == x+1 && o.TY == y && !o.Hidden {
				return o
			}
		}
		t.Fatalf("%s isn't there", Items[id].Name)
		return nil
	}
	// a workbench of your own is a workbench
	bench := put(IWorkbenchKit, tx, ty)
	if st, ok := stationOf(bench.Kind); !ok || st != StBench {
		t.Fatal("the rough workbench isn't a workbench")
	}
	if fee, _, refuse := w.stationAccess(p, bench); fee != 0 || refuse != "" {
		t.Fatal("charged to use your own bench")
	}
	// a fire ring: lit, burns longer, and stays when the fire's out
	ring := put(IFireRingKit, tx, ty+2)
	p.Inv.Add(IFirewood, 1)
	if msg := w.LightRing(p, ring); !w.ringLit(ring) {
		t.Fatalf("the ring didn't light: %q", msg)
	}
	var fire *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OCampfire && o.TX == ring.TX && o.TY == ring.TY && !o.Hidden {
			fire = o
		}
	}
	if fire == nil || fire.Life < campfireHours*60*1.4 {
		t.Fatal("a ringed fire burns no longer")
	}
	w.updateCampfires(fire.Life + 1)
	if w.ringLit(ring) || ring.Hidden {
		t.Fatal("the ring went with the fire, or the fire never went out")
	}
	// a tent is warmer than a lean-to, which beats nothing
	stand(tx+6, ty)
	bare := w.campShelterWarmth(p)
	lean := put(ILeanTo, tx+4, ty+4)
	stand(lean.TX, lean.TY)
	underLean := w.campShelterWarmth(p)
	tent := put(ITentKit, tx+7, ty+4)
	stand(tent.TX, tent.TY)
	if inTent := w.campShelterWarmth(p); !(inTent > underLean && underLean > bare) {
		t.Fatalf("tent %.1f, lean-to %.1f, open %.1f", inTent, underLean, bare)
	}
	// a rain shelter keeps rain off, then falls apart
	cover := put(IRainCoverKit, tx+9, ty+2)
	w.SetWeather(WRain)
	w.Weather.Rain = 1
	stand(cover.TX, cover.TY)
	if w.campShelterWarmth(p) <= 0 {
		t.Fatal("no shelter under the rain cover")
	}
	w.Clock += 3 * 1440
	w.rainCoversDay()
	if !cover.Hidden && w.shelterAt(w.Over, cover.X, cover.Y) == ORainCover {
		t.Fatal("the rain shelter lasted for ever")
	}
	w.SetWeather(WClear)
	w.Weather.Rain = 0
	// a drying rack turns fish into dried fish
	rack := put(IDryRackKit, tx, ty+5)
	p.Inv.Add(IFish, 3)
	w.UseDryRack(p, rack)
	if rawOn(rack) != 3 || p.Inv.Count(IFish) != 0 {
		t.Fatal("the fish didn't go on the rack")
	}
	w.dryRacksDay()
	w.UseDryRack(p, rack)
	if p.Inv.Count(IDriedFish) != 3 || perishRate(IDriedFish) != 0 {
		t.Fatal("the rack didn't dry the fish, or dried fish goes off")
	}
	// a spit gives an extra portion of roast
	var roast Recipe
	for _, r := range Recipes {
		if r.Station == StCampfire && r.Out == IRoastRabbit {
			roast = r
		}
	}
	p.Inv.Add(ISpit, 1)
	before := p.Inv.Count(IRoastRabbit)
	w.FinishCraft(p, roast, 0)
	if p.Inv.Count(IRoastRabbit)-before < 2 {
		t.Fatal("the spit made no difference")
	}
	// a reed mat to sit on
	mat := put(IReedMat, tx+2, ty+6)
	stand(mat.TX, mat.TY+1)
	w.campUse(p, mat)
	if p.Seat != mat {
		t.Fatal("couldn't sit on the reed mat")
	}
	w.StandUp(p)
	// a sign, lettered
	sign := put(ISignKit, tx+4, ty+6)
	if w.pendingSign != sign {
		t.Fatal("no lettering for the new sign")
	}
	m := &SignMenu{Obj: sign, text: "Rowan's camp"}
	sign.Name = strings.TrimSpace(m.text)
	w.pendingSign = nil
	// a cairn goes on the map
	cairn := put(ICairnKit, tx+6, ty+6)
	found := false
	for _, mk := range p.P.Marks {
		if mk.TX == cairn.TX && mk.TY == cairn.TY {
			found = true
		}
	}
	if !found {
		t.Fatal("the cairn isn't on the map")
	}
	// a bundle carries a cache
	stand(tx+8, ty+6)
	p.Inv.Add(IBundle, 1)
	b, msg := w.SetDownBundle(p)
	if b == nil {
		t.Fatalf("no bundle: %q", msg)
	}
	p.Inv.Add(IApple, 5)
	w.PutInto(p, b, IApple)
	if b.Items[IApple] == 0 {
		t.Fatal("couldn't pack the bundle")
	}
	// a bark box at camp
	box := put(IBarkBox, tx+10, ty+6)
	if l, _ := w.campUse(p, box); l != "container" {
		t.Fatal("the bark box won't open")
	}
	p.Inv.Add(IFlint, 2)
	w.PutInto(p, box, IFlint)
	// all of it survives a save
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	p = w.Player
	have := map[ObjKind]*Object{}
	for _, o := range w.Over.Objects {
		if o.Placed && !o.Hidden {
			have[o.Kind] = o
		}
	}
	for _, k := range []ObjKind{OWorkbench, OFireRing, OTent, ODryRack, OReedMat, OSign, OCairn, OBundle, OBarkBox} {
		if have[k] == nil {
			t.Fatalf("a %s didn't survive the save", objNames[k])
		}
	}
	if have[OSign].Name != "Rowan's camp" {
		t.Fatalf("the sign says %q", have[OSign].Name)
	}
	if have[OBarkBox].Items[IFlint] == 0 || have[OBundle].Items[IApple] == 0 {
		t.Fatal("what was left in the box or the bundle didn't keep")
	}
	// shouldering the bundle brings it all back
	apples := p.Inv.Count(IApple)
	w.ShoulderBundle(p, have[OBundle])
	if p.Inv.Count(IApple) <= apples || p.Inv.Count(IBundle) == 0 {
		t.Fatal("shouldering the bundle lost its contents")
	}
	// a raft, launched at the water's edge, floats and is slow
	x, y, d, ok := shoreSpot(w.Over, false)
	if !ok {
		t.Skip("no shore")
	}
	w.Teleport(p, w.Over, x, y)
	p.Dir = d
	p.Inv.Add(IRaftKit, 1)
	if msg := w.LaunchRaft(p); !strings.Contains(msg, "raft") {
		t.Fatalf("no raft: %q", msg)
	}
	var raft *Actor
	for _, a := range w.Actors {
		if a.Boat != nil && a.Boat.Raft {
			raft = a
		}
	}
	if raft == nil {
		t.Fatal("the raft isn't on the water")
	}
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	rafts := 0
	for _, a := range g.W.Actors {
		if a.Boat != nil && a.Boat.Raft {
			rafts++
		}
	}
	if rafts != 1 {
		t.Fatalf("%d rafts after a save", rafts)
	}
}
