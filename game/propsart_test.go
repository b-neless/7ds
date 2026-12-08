package game

import "testing"

// The yard's and the wild's smaller things at the one scale (FIXES §29):
// each native, of a fitting size, drawn (not empty), changing with its
// state: a rack with fish on it, a trap shut, a net with something in it,
// a tub with fish, a bonfire's flames.
func TestSmallPropsNative(t *testing.T) {
	differ := func(a, b *Art) bool {
		x, y := a.Frames[0], b.Frames[0]
		if x.W != y.W || x.H != y.H {
			return true
		}
		for i := range x.Pix {
			if x.Pix[i] != y.Pix[i] {
				return true
			}
		}
		return false
	}
	for name, a := range map[string]*Art{
		"drying rack": dryRackArt(3), "stake": markerStakeArt(), "box trap": boxTrapArt(false), "haye net": hayeNetArt(false),
		"fish tub": fishTubArt(1), "privy": privyArt(), "lean-to": leanToArt(), "bonfire": bonfireArt(),
	} {
		big := 32
		if name == "ring" {
			big = 64 // (the bout's ring is a patch of ground the size of the ring)
		}
		if !a.Native || a.Frames[0].W > big || a.Frames[0].H > big || opaque(a.Frames[0]) == 0 || a.OY >= a.Frames[0].H && name != "trophy" {
			t.Fatalf("the %s isn't native at the one scale", name)
		}
	}
	if !differ(dryRackArt(0), dryRackArt(4)) || !differ(boxTrapArt(false), boxTrapArt(true)) || !differ(hayeNetArt(false), hayeNetArt(true)) || !differ(fishTubArt(0), fishTubArt(2)) {
		t.Fatal("a prop doesn't show its state")
	}
	if b := bonfireArt(); len(b.Frames) != 4 {
		t.Fatal("the bonfire doesn't leap")
	}
}

// The last of the halved props (FIXES §29): rubble, the cistern, the
// woodshed, the flood bank, an anthill, a beaver dam, a site's board, a
// sack, a carcass, every animal home, a stick, the post box, turned earth,
// the cave mouth, remains, wall torches, the crock and the brewing barrel:
// native, at the one scale, showing their state; and the places that make
// them use them.
func TestLastPropsNative(t *testing.T) {
	differ := func(a, b *Art) bool {
		x, y := a.Frames[0], b.Frames[0]
		if x.W != y.W || x.H != y.H {
			return true
		}
		for i := range x.Pix {
			if x.Pix[i] != y.Pix[i] {
				return true
			}
		}
		return false
	}
	arts := map[string]*Art{
		"rubble": rubbleArt(), "cistern": cisternArt(), "woodshed": woodshedArt(), "flood bank": floodBankArt(),
		"anthill": anthillArt(), "beaver dam": beaverDamArt(), "site board": siteBoardArt(), "sack": sackArt(),
		"carcass": carcassArt(WildDeer), "rabbit carcass": carcassArt(WildRabbit), "stick": stickArt(),
		"post box": nativeArt(3, 13, paintMailboxN(true)), "turned earth": turnedEarthArt(), "cave mouth": caveEntranceArt(),
		"remains": remainsArt(nil), "wall torch": wallTorchArt(), "crock": nativeArt(4, 10, paintCrockN(false)),
		"brewing barrel": nativeArt(6, 14, paintBrewBarrelN(false)),
		"haycock":        haycockArt(3), "straw bed": nativeArt(7, 5, paintBeddingN(IStrawMat)), "leaf bed": nativeArt(7, 5, paintBeddingN(ILeafBed)),
		"snare": snareImg(false), "full snare": snareImg(true), "hive": hiveImg(false), "fire ring": nativeArt(7, 5, paintFireRingN()),
		"raft": nativeArt(7, 4, paintRaftN()), "bell post": nativeArt(6, 25, paintBellPostN()),
		"branch": branchArt(1), "fish trap": fishTrapImg(true), "snowman": nativeArt(5, 16, paintSnowmanN(2)),
		"muck": nativeArt(5, 5, paintMuckN(2)), "pond stakes": nativeArt(2, 6, paintPondStakesN(1)), "leaf mound": nativeArt(8, 4, paintLeafMoundN()),
		"rain cover": nativeArt(12, 17, paintRainCoverN()), "reed mat": nativeArt(8, 4, paintReedMatN()), "bark box": nativeArt(4, 6, paintBarkBoxN()),
		"bundle": nativeArt(4, 6, paintBundleN()), "ring": ringArt(), "ring stake": stakeArt(), "tilt barrier": tiltBarrierArt(true),
		"archery butt": nativeArt(7, 17, paintArcheryButtN()), "derby table": derbyTableArt(), "trophy": nativeArt(8, 6, paintTrophyN()),
		"bush": bushArt(1, false), "berry bush": bushArt(2, true), "charcoal heap": nativeArt(8, 11, paintCharcoalHeapN()),
		"roll of champions": championsBoardArt(), "ward stone": wardStoneArt(), "judging table": judgingTableArt(),
		"bathtub": nativeArt(12, 12, paintBathtubN()), "drain": nativeArt(3, 2, paintDrainGrateN()), "hurdle screen": fenceKindArt(fenceHurdle),
	}
	for _, id := range []ItemID{IStraightBranch, IWithy, IPlantFibre, IBark, ILeaves, IDryGrass, IMoss, IClay, IResin, IFeather, IShell, IBone, IAntler, IWood} {
		forageArt = map[ItemID]*Art{}
		arts["wild find "+Items[id].Name] = forageSprite(id)
	}
	for _, f := range []string{"threads", "fires", "quiet", "ember"} {
		arts["shrine of the "+f] = faithHouseArt(f)
	}
	for _, id := range []ItemID{IEgg, IRamsons, IFlowers, IBerries, IMushroom, IHazelnuts, IReed, IFibre, IFlint, IStone} {
		forageArt = map[ItemID]*Art{}
		arts["forage "+Items[id].Name] = forageSprite(id)
	}
	for k := HomeKind(0); k <= HomeRiverNest; k++ {
		arts["home "+string(rune('a'+int(k)))] = animalHomeArt(k)
	}
	for name, a := range arts {
		big := 32
		if name == "ring" {
			big = 64 // (the bout's ring is a patch of ground the size of the ring)
		}
		if !a.Native || a.Frames[0].W > big || a.Frames[0].H > big || opaque(a.Frames[0]) == 0 || a.OY >= a.Frames[0].H && name != "trophy" {
			t.Fatalf("the %s isn't native at the one scale", name)
		}
	}
	if cat := nativeArt(3, 30, paintCatUpN()); !cat.Native || opaque(cat.Frames[0]) == 0 {
		t.Fatal("the cat up the tree isn't native")
	}
	if !differ(snareImg(false), snareImg(true)) || !differ(hiveImg(false), hiveImg(true)) {
		t.Fatal("a snare or a hive doesn't show its catch")
	}
	if !differ(nativeArt(3, 13, paintMailboxN(false)), nativeArt(3, 13, paintMailboxN(true))) || !differ(nativeArt(4, 10, paintCrockN(false)), nativeArt(4, 10, paintCrockN(true))) || !differ(animalHomeArt(HomeWarren), animalHomeArt(HomeDen)) || !differ(carcassArt(WildDeer), carcassArt(WildRabbit)) {
		t.Fatal("a prop doesn't show its state or kind")
	}
	for _, full := range []bool{false, true} {
		if a := washingArtN(full, 3); !a.Native || a.Frames[0].H > 32 || opaque(a.Frames[0]) == 0 {
			t.Fatal("the washing line isn't native")
		}
	}
	if !differ(washingArtN(false, 3), washingArtN(true, 3)) {
		t.Fatal("a line with washing on it looks bare")
	}
	// the world's own pieces use them: nothing in the world is drawn from a
	// double-size painting that loses detail when it's halved (art doubled
	// up from a small template halves back exactly, so that's allowed)
	blocky := func(m *Img) bool {
		for y := 0; y+1 < m.H; y += 2 {
			for x := 0; x+1 < m.W; x += 2 {
				c := m.Pix[y*m.W+x]
				if m.Pix[y*m.W+x+1] != c || m.Pix[(y+1)*m.W+x] != c || m.Pix[(y+1)*m.W+x+1] != c {
					return false
				}
			}
		}
		return true
	}
	w := newTestWorld(t)
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Art == nil || o.Hidden || o.Kind == OBed || o.Kind == OCradle {
				continue // (beds and cradles are drawn in layers: beds.go)
			}
			art := o.Art
			if ov := objOverride(o); ov != nil {
				art = ov
			} else if fa, _ := w.furnLook(o); fa != nil {
				art = fa
			}
			if !art.Native && !blocky(art.Frames[0]) {
				t.Fatalf("the %s (%s) on %s is still drawn halved", o.Name, objNames[o.Kind], m.ID)
			}
		}
	}
}
