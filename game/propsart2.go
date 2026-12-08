package game

import (
	e "github.com/b-neless/7ds/engine"
)

// The last of the halved props, at the one scale (FIXES §29): rubble and
// dressed stone, the cistern, the woodshed, the flood bank, an anthill and
// a beaver dam, a building site's board, a grain sack, a hunter's carcass
// (a hide and a rib or two: nothing more), the animals' homes (warren,
// den, earth, leaf nest, river nest, wallow), a stick, the post box, turned
// earth, the cave mouth, someone's remains (a cloak on the ground, nothing
// more), the barrow's wall torches, the preserving crock and the brewing
// barrel. Native 16-pixel art: flat bands of their own ramps, outlined in
// their own darkest colour, no gradients.

var (
	rubbleRamp = hueRamp(0x8a847a)
	earthRamp  = hueRamp(0x8a6a48)
	turfRamp   = hueRamp(0x5e8a3a)
	clayRamp   = hueRamp(0xb07a4a)
)

// blob: a filled ellipse in one colour, with a lit cap and a shaded foot.
func blob(m *Img, x, y, w, h int, r ramp6) {
	m.FillEllipse(x, y, w, h, r[rBase])
	if w > 3 && h > 2 {
		m.HLine(x+w/4, x+w-w/4-1, y, r[rLight])
		m.HLine(x+w/4, x+w-w/4-1, y+h-1, r[rShade])
	}
}

// paintRubbleN: tumbled stones.
func paintRubbleN() *Img {
	m := e.NewImage(9, 7)
	blob(m, 0, 3, 4, 3, rubbleRamp)
	blob(m, 4, 2, 4, 4, rubbleRamp)
	blob(m, 2, 0, 3, 3, rubbleRamp)
	m.Set(3, 5, rubbleRamp[rDark])
	outlineOpaque(m, rubbleRamp[rOut])
	return m
}

func rubbleArt() *Art { return nativeArt(4, 6, paintRubbleN()) }

// paintCisternN: a stone tank with a boarded lid and a dipping hole.
func paintCisternN() *Img {
	m := e.NewImage(26, 23)
	st := rubbleRamp
	m.FillRect(2, 7, 22, 13, st[rBase])
	m.FillRect(18, 7, 6, 13, st[rShade])
	m.FillRect(1, 5, 24, 3, st[rLight])
	for y := 10; y < 20; y += 3 {
		m.HLine(2, 23, y, st[rDark]) // the courses
	}
	wd := woodPlain
	m.FillRect(3, 2, 20, 4, wd[rBase])
	for x := 5; x < 22; x += 3 {
		m.VLine(x, 2, 5, wd[rDark])
	}
	water := hueRamp(0x4a7ab0)
	m.FillRect(11, 10, 4, 6, e.Hex(0x2a2a34))
	m.FillRect(12, 11, 2, 2, water[rLight])
	m.HLine(1, 24, 20, st[rDark])
	outlineOpaque(m, st[rOut])
	return m
}

func cisternArt() *Art { return nativeArt(13, 21, paintCisternN()) }

// paintWoodshedN: a lean roof over stacked log ends.
func paintWoodshedN() *Img {
	m := e.NewImage(26, 21)
	rf := woodDark
	m.FillRect(1, 1, 24, 3, rf[rBase])
	m.HLine(1, 24, 1, rf[rLight])
	m.HLine(1, 24, 3, rf[rDark])
	post := woodPlain
	m.FillRect(2, 4, 2, 15, post[rShade])
	m.FillRect(22, 4, 2, 15, post[rShade])
	logs := hueRamp(0xa87848)
	for row := 0; row < 5; row++ {
		for c := 0; c < 6; c++ {
			x, y := 4+c*3+(row%2), 6+row*3
			if x+2 > 22 {
				continue
			}
			m.FillRect(x, y, 3, 3, logs[rBase])
			m.Set(x+1, y+1, logs[rDark]) // the rings
			m.Set(x, y, logs[rLight])
		}
	}
	m.HLine(1, 24, 19, rf[rShade])
	outlineOpaque(m, rf[rOut])
	return m
}

func woodshedArt() *Art { return nativeArt(13, 20, paintWoodshedN()) }

// paintFloodBankN: a long turfed bank of earth.
func paintFloodBankN() *Img {
	m := e.NewImage(12, 6)
	m.FillEllipse(0, 1, 12, 5, earthRamp[rShade])
	m.FillEllipse(1, 0, 10, 3, turfRamp[rBase])
	m.HLine(3, 8, 0, turfRamp[rLight])
	outlineOpaque(m, earthRamp[rOut])
	return m
}

func floodBankArt() *Art { return nativeArt(6, 5, paintFloodBankN()) }

// paintAnthillN: a mound of fine earth and needles.
func paintAnthillN() *Img {
	m := e.NewImage(7, 5)
	sand := hueRamp(0xa07c50)
	blob(m, 0, 1, 7, 4, sand)
	m.Set(3, 0, sand[rLight])
	m.Set(2, 2, sand[rDark])
	m.Set(5, 3, sand[rDark])
	outlineOpaque(m, sand[rOut])
	return m
}

func anthillArt() *Art { return nativeArt(3, 4, paintAnthillN()) }

// paintBeaverDamN: a long heap of sticks and mud.
func paintBeaverDamN() *Img {
	m := e.NewImage(12, 6)
	mud := hueRamp(0x5a4630)
	m.FillEllipse(0, 1, 12, 5, mud[rBase])
	sticks := hueRamp(0x8a6a44)
	for i := 0; i < 5; i++ {
		x := 1 + i*2
		m.Set(x, 1+i%2, sticks[rLight])
		m.Set(x+1, 2+i%2, sticks[rBase])
	}
	m.HLine(1, 10, 5, mud[rDark])
	outlineOpaque(m, mud[rOut])
	return m
}

func beaverDamArt() *Art { return nativeArt(6, 5, paintBeaverDamN()) }

// paintSiteBoardN: a building site's board on its post.
func paintSiteBoardN() *Img {
	m := e.NewImage(8, 14)
	wd := woodPlain
	m.VLine(3, 5, 13, wd[rShade])
	m.VLine(4, 5, 13, wd[rDark])
	board := hueRamp(0xc8a868)
	m.FillRect(0, 1, 8, 5, board[rBase])
	m.HLine(0, 7, 1, board[rLight])
	m.HLine(1, 6, 3, wd[rDark]) // writing
	m.HLine(1, 5, 4, wd[rDark])
	outlineOpaque(m, wd[rOut])
	return m
}

func siteBoardArt() *Art { return nativeArt(4, 13, paintSiteBoardN()) }

// paintSackN: a tied sack of grain.
func paintSackN() *Img {
	m := e.NewImage(9, 9)
	sk := hueRamp(0xd8c08a)
	m.FillEllipse(0, 2, 9, 7, sk[rBase])
	m.FillRect(3, 0, 3, 3, sk[rBase])
	m.HLine(3, 5, 2, sk[rDark]) // the tie
	m.VLine(6, 4, 7, sk[rShade])
	m.Set(2, 4, sk[rLight])
	outlineOpaque(m, sk[rOut])
	return m
}

func sackArt() *Art { return nativeArt(4, 8, paintSackN()) }

// paintCarcassN: what's left of a hunter's kill: a hide and a rib or two,
// drawn plainly.
func paintCarcassN(kind WildKind) *Img {
	m := e.NewImage(12, 7)
	bone := hueRamp(0xe8e0d0)
	if kind == WildRabbit {
		fur := hueRamp(0x9a8a78)
		blob(m, 3, 2, 5, 3, fur)
		m.Set(8, 3, bone[rBase])
		outlineOpaque(m, fur[rOut])
		return m
	}
	fur := hueRamp(0x8a6a48)
	blob(m, 0, 1, 4, 4, fur)      // the haunch
	blob(m, 8, 1, 3, 3, fur)      // the head
	m.HLine(3, 8, 3, bone[rBase]) // the spine
	for x := 4; x < 8; x += 2 {
		m.VLine(x, 2, 5, bone[rShade]) // ribs
	}
	m.Set(11, 0, hueRamp(0x6a5038)[rBase]) // an antler
	m.Set(10, 0, hueRamp(0x6a5038)[rBase])
	outlineOpaque(m, fur[rOut])
	return m
}

func carcassArt(kind WildKind) *Art { return nativeArt(6, 5, paintCarcassN(kind)) }

// paintAnimalHomeN: a warren's spoil and holes, a den under roots, a fox's
// earth, a heap of leaves, a nest in the reeds, a churned wallow.
func paintAnimalHomeN(k HomeKind) *Img {
	m := e.NewImage(11, 7)
	ea := earthRamp
	hole := e.Hex(0x1e1610)
	bone := e.Hex(0xe8e0d0)
	switch k {
	case HomeWarren:
		blob(m, 0, 2, 11, 5, ea)
		m.FillRect(2, 3, 3, 2, hole)
		m.FillRect(7, 4, 2, 2, hole)
	case HomeDen:
		blob(m, 0, 1, 11, 6, hueRamp(0x5a4430))
		m.FillRect(3, 3, 5, 3, hole)
		m.HLine(1, 4, 1, hueRamp(0x4a3424)[rBase]) // roots over the mouth
		m.HLine(7, 10, 1, hueRamp(0x4a3424)[rBase])
		m.Set(9, 6, bone)
	case HomeEarth:
		blob(m, 0, 2, 11, 5, ea)
		m.FillRect(3, 3, 4, 3, hole)
		m.Set(9, 4, e.Hex(0xc87a3a)) // a tuft of red fur
	case HomeNest:
		lv := hueRamp(0x8a5a2a)
		blob(m, 0, 2, 11, 5, lv)
		for _, p := range [][2]int{{2, 3}, {7, 3}, {5, 4}, {9, 5}} {
			m.Set(p[0], p[1], e.Hex(0xb07a30))
		}
	case HomeRiverNest:
		rd := hueRamp(0xa89a6a)
		blob(m, 1, 2, 9, 5, rd)
		m.FillRect(4, 3, 3, 2, e.Hex(0xf0ecdc)) // down
		m.VLine(0, 0, 4, e.Hex(0x6a8a3a))
		m.VLine(10, 1, 5, e.Hex(0x6a8a3a))
	case HomeWallow:
		mud := hueRamp(0x5a4a3a)
		blob(m, 0, 1, 11, 6, mud)
		m.FillRect(3, 3, 5, 2, mud[rDark])
		m.Set(5, 3, e.Hex(0x6a7a8a)) // a puddle's shine
	default:
		blob(m, 2, 2, 7, 4, ea)
	}
	outlineOpaque(m, ea[rOut])
	return m
}

func animalHomeArt(k HomeKind) *Art { return nativeArt(5, 4, paintAnimalHomeN(k)) }

// paintStickN: a stick on the ground.
func paintStickN() *Img {
	m := e.NewImage(6, 3)
	wd := hueRamp(0x7a5232)
	m.HLine(0, 2, 2, wd[rBase])
	m.HLine(3, 5, 1, wd[rBase])
	m.Set(4, 0, wd[rLight]) // a twig
	outlineOpaque(m, wd[rOut])
	return m
}

func stickArt() *Art { return nativeArt(3, 2, paintStickN()) }

// paintMailboxN: the post box on its post, its flag up or down.
func paintMailboxN(flag bool) *Img {
	m := e.NewImage(8, 14)
	wd := woodPlain
	m.VLine(3, 6, 13, wd[rBase])
	box := hueRamp(0x6a7a5a)
	m.FillRect(0, 1, 6, 5, box[rBase])
	m.HLine(0, 5, 1, box[rLight])
	m.FillRect(1, 3, 3, 1, box[rOut]) // the slot
	red := hueRamp(0xd04838)
	if flag {
		m.VLine(6, 0, 4, wd[rDark])
		m.FillRect(7, 0, 1, 2, red[rBase])
	} else {
		m.VLine(6, 4, 6, wd[rDark])
		m.Set(7, 6, red[rShade])
	}
	outlineOpaque(m, wd[rOut])
	return m
}

// paintTurnedEarthN: a patch dug over.
func paintTurnedEarthN() *Img {
	m := e.NewImage(10, 5)
	dirt := hueRamp(0x6a5a3a)
	blob(m, 0, 0, 10, 5, dirt)
	m.HLine(2, 7, 2, dirt[rLight])
	m.Set(4, 3, dirt[rDark])
	outlineOpaque(m, dirt[rOut])
	return m
}

func turnedEarthArt() *Art { return nativeArt(5, 4, paintTurnedEarthN()) }

// paintCaveEntranceN: a rock face with a timbered mouth into the dark.
func paintCaveEntranceN() *Img {
	m := e.NewImage(32, 30)
	rc := hueRamp(0x7a6e62)
	m.FillEllipse(1, 2, 30, 34, rc[rBase])
	for y := 0; y < 30; y++ {
		for x := 0; x < 32; x++ {
			if m.At(x, y)>>24 != 0 && (x/3+y/2)%5 == 0 && (x+y)%3 == 0 {
				m.Set(x, y, rc[rShade]) // the rock's faces
			}
		}
	}
	m.HLine(6, 25, 2, rc[rLight])
	m.FillEllipse(7, 8, 18, 28, e.Hex(0x0e0a10))
	m.FillEllipse(9, 11, 14, 24, e.Hex(0x050408))
	wd := woodPlain
	m.FillRect(7, 11, 2, 19, wd[rShade]) // the timber frame
	m.FillRect(23, 11, 2, 19, wd[rShade])
	m.FillRect(6, 10, 20, 2, wd[rBase])
	m.HLine(6, 25, 10, wd[rLight])
	outlineOpaque(m, rc[rOut])
	return m
}

func caveEntranceArt() *Art { return nativeArt(16, 29, paintCaveEntranceN()) }

// paintRemainsN: someone who died where they fell: a cloak on the ground
// and the boots below it. Nothing more is shown.
func paintRemainsN(cloak uint32) *Img {
	m := e.NewImage(16, 7)
	cl := hueRamp(cloak)
	m.FillEllipse(1, 1, 13, 5, cl[rBase])
	m.HLine(3, 10, 1, cl[rLight])
	m.HLine(3, 10, 5, cl[rShade])
	boot := hueRamp(0x3a2a1e)
	m.FillRect(13, 2, 2, 2, boot[rBase])
	m.FillRect(13, 4, 2, 2, boot[rBase])
	outlineOpaque(m, cl[rOut])
	return m
}

func remainsArt(a *Actor) *Art {
	cloak := uint32(0x5a4a3a)
	if a != nil && a.Sheet != nil && a.Sheet.Look.C2 != 0 {
		cloak = e.Mix(e.Hex(a.Sheet.Look.C2), e.Hex(0x4a4038), 0.5) & 0xffffff
	}
	return nativeArt(8, 4, paintRemainsN(cloak))
}

// paintWallTorchN: a torch in its iron bracket on a wall.
func paintWallTorchN() *Img {
	m := e.NewImage(6, 15)
	iron := hueRamp(0x4a4a52)
	m.HLine(1, 4, 11, iron[rBase]) // the bracket
	m.VLine(2, 11, 13, iron[rShade])
	wd := woodPlain
	m.VLine(2, 5, 10, wd[rBase])
	m.VLine(3, 5, 10, wd[rShade])
	fire := hueRamp(0xff9a30)
	m.FillRect(1, 1, 4, 4, fire[rBase])
	m.FillRect(2, 0, 2, 2, fire[rLight])
	m.Set(2, 2, fire[rHi])
	outlineOpaque(m, iron[rOut])
	return m
}

func wallTorchArt() *Art { return nativeArt(3, 14, paintWallTorchN()) }

// paintCrockN: a glazed preserving crock with its cloth tied on (sealed red
// when it's working).
func paintCrockN(full bool) *Img {
	m := e.NewImage(9, 11)
	cl := clayRamp
	m.FillEllipse(0, 2, 9, 9, cl[rBase])
	m.VLine(1, 4, 8, cl[rLight])
	m.VLine(7, 4, 8, cl[rShade])
	m.FillRect(2, 1, 5, 2, cl[rDark])
	m.HLine(2, 6, 0, e.Hex(0xe8dcc0)) // the cloth
	if full {
		m.HLine(3, 5, 0, e.Hex(0xb83c3c)) // the seal
	}
	outlineOpaque(m, cl[rOut])
	return m
}

// paintBrewBarrelN: a hooped barrel with its tap (amber at the tap when
// there's something in it).
func paintBrewBarrelN(full bool) *Img {
	m := e.NewImage(12, 15)
	wd := hueRamp(0x9a6a3a)
	m.FillEllipse(0, 0, 12, 15, wd[rBase])
	m.VLine(2, 2, 12, wd[rLight])
	m.VLine(9, 2, 12, wd[rShade])
	for _, y := range []int{3, 11} {
		m.HLine(0, 11, y, e.Hex(0x4a4a54)) // the hoops
	}
	m.FillRect(5, 8, 2, 2, e.Hex(0x6a6a74)) // the tap
	if full {
		m.Set(5, 10, e.Hex(0xe0a830))
	}
	outlineOpaque(m, wd[rOut])
	return m
}

// paintHaycockN: a rounded cock of hay, raked up and combed down.
func paintHaycockN(seed int) *Img {
	m := e.NewImage(20, 19)
	hay := hueRamp(0xd8b85a)
	m.FillEllipse(1, 3, 18, 16, hay[rShade])
	m.FillEllipse(2, 2, 16, 15, hay[rBase])
	m.FillEllipse(5, 3, 8, 5, hay[rLight])
	r := e.NewRand(uint64(seed)*31 + 7)
	for i := 0; i < 10; i++ {
		x, y := 3+r.Intn(14), 5+r.Intn(11)
		m.VLine(x, y, y+1, hay[rDark]) // the combed-down stalks
	}
	m.HLine(3, 16, 17, hay[rDark])
	outlineOpaque(m, hay[rOut])
	return m
}

// paintBeddingN: a straw mat, or a heap of leaves, on the ground.
func paintBeddingN(id ItemID) *Img {
	m := e.NewImage(14, 7)
	if id == ILeafBed {
		lv := hueRamp(0x6a8a3a)
		blob(m, 0, 1, 14, 6, lv)
		for _, p := range [][3]int{{2, 2, 0xa87a32}, {6, 3, 0x8a6a2a}, {10, 2, 0x9a8a32}, {4, 4, 0x5a7a2a}} {
			m.FillRect(p[0], p[1], 2, 1, e.Hex(uint32(p[2])))
		}
		outlineOpaque(m, lv[rOut])
		return m
	}
	st := hueRamp(0xd8c070)
	m.FillRect(0, 1, 14, 5, st[rBase])
	m.HLine(0, 13, 1, st[rLight])
	for x := 2; x < 14; x += 2 {
		m.VLine(x, 2, 5, st[rDark]) // the straw's lie
	}
	outlineOpaque(m, st[rOut])
	return m
}

// paintSnareN: a peg and its wire noose, and what's in it.
func paintSnareN(caught bool) *Img {
	m := e.NewImage(7, 5)
	wd := woodPlain
	m.VLine(3, 1, 4, wd[rBase])
	wire := e.Hex(0xb8c0c8)
	for _, p := range [][2]int{{1, 3}, {2, 2}, {4, 2}, {5, 3}, {2, 4}, {4, 4}} {
		m.Set(p[0], p[1], wire)
	}
	if caught {
		fur := hueRamp(0x8a7258)
		blob(m, 1, 1, 5, 3, fur)
		m.Set(5, 0, fur[rBase]) // an ear
	}
	outlineOpaque(m, wd[rOut])
	return m
}

// paintHiveN: a straw skep on its stand, honey showing when it's full.
func paintHiveN(full bool) *Img {
	m := e.NewImage(11, 15)
	wd := woodPlain
	m.FillRect(1, 11, 9, 1, wd[rBase])
	m.VLine(2, 12, 14, wd[rShade])
	m.VLine(8, 12, 14, wd[rShade])
	straw := hueRamp(0xd8b060)
	m.FillEllipse(1, 1, 9, 11, straw[rBase])
	for y := 3; y < 11; y += 2 {
		m.HLine(2, 8, y, straw[rDark]) // the coils
	}
	m.HLine(3, 6, 1, straw[rLight])
	m.FillRect(4, 8, 2, 2, e.Hex(0x2a2018)) // the way in
	if full {
		m.FillRect(7, 7, 2, 2, e.Hex(0xf0c040))
	}
	outlineOpaque(m, straw[rOut])
	return m
}

// paintCatUpN: a cat up a tree, clinging to a branch.
func paintCatUpN() *Img {
	m := e.NewImage(7, 6)
	fur := hueRamp(0xd88a3a)
	blob(m, 1, 2, 5, 4, fur)
	m.Set(1, 1, fur[rBase]) // ears
	m.Set(5, 1, fur[rBase])
	m.Set(2, 3, e.Hex(0x1c1626))
	m.Set(4, 3, e.Hex(0x1c1626))
	m.Set(6, 4, fur[rDark]) // the tail
	outlineOpaque(m, fur[rOut])
	return m
}

// paintFireRingN: a ring of stones round old ash.
func paintFireRingN() *Img {
	m := e.NewImage(14, 8)
	m.FillEllipse(2, 2, 10, 5, e.Hex(0x3a2a22))
	st := rubbleRamp
	for _, p := range [][2]int{{1, 3}, {3, 1}, {6, 0}, {9, 1}, {11, 3}, {10, 5}, {7, 6}, {4, 6}, {1, 5}} {
		m.FillRect(p[0], p[1], 2, 2, st[rBase])
		m.Set(p[0], p[1], st[rLight])
	}
	outlineOpaque(m, st[rOut])
	return m
}

// paintRaftN: lashed logs, two cross-poles.
func paintRaftN() *Img {
	m := e.NewImage(15, 7)
	lg := hueRamp(0x8a6038)
	for i := 0; i < 3; i++ {
		y := i * 2
		m.FillRect(0, y, 15, 2, lg[rBase])
		m.HLine(0, 14, y, lg[rLight])
		m.Set(14, y+1, hueRamp(0xc8a070)[rBase]) // the cut ends
	}
	for _, x := range []int{3, 12} {
		m.VLine(x, 0, 6, hueRamp(0xc8b878)[rBase])
	}
	outlineOpaque(m, lg[rOut])
	return m
}

// paintBellPostN: a post and arm with a bell hung from it, to call the
// ferryman.
func paintBellPostN() *Img {
	m := e.NewImage(15, 26)
	wd := woodDark
	m.FillRect(5, 3, 2, 23, wd[rBase])
	m.FillRect(5, 2, 9, 2, wd[rBase])
	m.HLine(5, 13, 2, wd[rLight])
	bell := hueRamp(0xc8a040)
	m.FillRect(10, 5, 4, 4, bell[rBase])
	m.HLine(9, 14, 9, bell[rShade])
	m.VLine(11, 5, 8, bell[rLight])
	m.VLine(12, 4, 4, wd[rDark]) // the rope
	outlineOpaque(m, wd[rOut])
	return m
}
