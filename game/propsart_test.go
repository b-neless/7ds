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
		if !a.Native || a.Frames[0].W > 32 || a.Frames[0].H > 32 || opaque(a.Frames[0]) == 0 || a.OY >= a.Frames[0].H {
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
	}
	for k := HomeKind(0); k <= HomeRiverNest; k++ {
		arts["home "+string(rune('a'+int(k)))] = animalHomeArt(k)
	}
	for name, a := range arts {
		if !a.Native || a.Frames[0].W > 32 || a.Frames[0].H > 32 || opaque(a.Frames[0]) == 0 || a.OY >= a.Frames[0].H {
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
	// the world's own pieces use them
	w := newTestWorld(t)
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Art == nil || o.Hidden {
				continue
			}
			switch o.Kind {
			case OCave, OAnimalHome, OMailbox, ORubble:
				if !o.Art.Native {
					t.Fatalf("a %s on %s is still drawn halved", objNames[o.Kind], m.ID)
				}
			}
		}
	}
}
