package game

import (
	"fmt"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Bait. Each kind of fish takes some baits better than others: worms for
// most, grubs for the shoal fish and the trout, bread paste for the
// bottom-feeding coarse fish, a hackled fly for the trout and grayling, a
// live minnow or a dead gudgeon for the hunters. Choose what goes on your
// hook in the bag (L on a bait). Nothing appears in your bag by itself:
// worms come up after rain, grubs are picked from the rotten bark of the
// woodpiles, paste is kneaded from bread at a stove, flies are tied at a
// workbench from a fleece, and minnows are scooped from the shallows with a
// net (they're fish out of the river like any other). Live bait keeps in a
// bait tin; loose in a pocket worms and grubs dry out and die, and only a
// handful fit. Paste goes sour in a day or two.

func init() {
	Items[IGrub] = &ItemDef{Name: "Beetle grubs", Cat: CatMaterial, Price: 1, Desc: "Fat white grubs out of rotten bark. Roach, chub and trout take them gladly."}
	Items[IBreadPaste] = &ItemDef{Name: "Bread paste", Cat: CatMaterial, Price: 1, Desc: "Bread kneaded with water into a stiff paste. Bream, carp, tench and roach love it. Goes sour fast."}
	Items[IFly] = &ItemDef{Name: "Hackled flies", Cat: CatMaterial, Price: 2, Desc: "Wool and fleece tied on a hook to look like a drowned insect. For trout, grayling and the running salmon. A fly lasts a few fish."}
	Items[IBaitTin] = &ItemDef{Name: "Bait tin", Cat: CatTool, Price: 12, Desc: "A lidded tin with holes punched in it. Keeps worms and grubs alive and holds plenty of them."}
	finishItems(IGrub, IBreadPaste, IFly, IBaitTin)
	Recipes = append(Recipes,
		Recipe{IBreadPaste, 4, StStove, map[ItemID]int{IBread: 1}, 1},
		Recipe{IFly, 8, StBench, map[ItemID]int{IFleece: 1}, 2},
		Recipe{IBaitTin, 1, StAnvil, map[ItemID]int{IIronIngot: 1}, 2},
	)
	// what each kind takes, besides worms and a bare hook
	more := map[string]map[ItemID]float64{
		"trout":       {IGrub: 0.9, IFly: 1.3, IMinnow: 0.7},
		"perch":       {IGrub: 0.8, IMinnow: 1.5},
		"eel":         {IMinnow: 1, IGudgeon: 1.1, ICrayfish: 0.9},
		"salmon":      {IFly: 1.2, IMinnow: 0.8},
		"pike":        {IMinnow: 1.8, IGudgeon: 1.6, IRoach: 1.6},
		"burbot":      {IMinnow: 1.3, IGudgeon: 1.2},
		"roach":       {IGrub: 1.3, IBreadPaste: 1.3},
		"bream":       {IGrub: 0.8, IBreadPaste: 1.3},
		"tench":       {IGrub: 1, IBreadPaste: 1},
		"carp":        {IBreadPaste: 1.5},
		"chub":        {IGrub: 1.1, IBreadPaste: 0.9, IFly: 0.8, IMinnow: 0.9},
		"gudgeon":     {IGrub: 0.8},
		"minnow":      {IGrub: 0.5, IBreadPaste: 0.5},
		"grayling":    {IGrub: 1.2, IFly: 1.3},
		"sturgeon":    {ICrayfish: 1.1},
		"crayfish":    {IGudgeon: 0.6},
		"char":        {IFly: 0.8, IMinnow: 1},
		"glimmerdace": {IGrub: 1.2, IFly: 0.6},
		"bogjaw":      {ICrayfish: 1.4, IMinnow: 1, IGudgeon: 1},
	}
	for _, f := range Fishes {
		for id, v := range more[f.Key] {
			f.Baits[id] = v
		}
	}
}

func paintBaitIcon(m *Img, id ItemID) bool {
	switch id {
	case IGrub:
		for _, p := range [][2]int{{3, 6}, {8, 9}, {6, 11}} {
			m.FillEllipse(p[0], p[1], 5, 3, e.Hex(0xf0e8c8))
			m.Set(p[0], p[1]+1, e.Hex(0x8a5a2a))
			m.Set(p[0]+2, p[1], e.Hex(0xd8c8a0))
		}
	case IBreadPaste:
		m.FillEllipse(3, 6, 10, 7, e.Hex(0xe8d8b0))
		m.FillEllipse(5, 7, 4, 3, e.Hex(0xf8f0d8))
		m.Set(9, 10, e.Hex(0xc8b088))
	case IFly:
		m.Line(4, 12, 11, 5, e.Hex(0x8a8a90)) // the hook shank
		m.Set(4, 13, e.Hex(0x8a8a90))
		m.Set(5, 13, e.Hex(0x8a8a90))
		m.FillEllipse(7, 6, 5, 4, e.Hex(0x9a7a4a))
		m.Line(8, 5, 13, 2, e.Hex(0xd8c8a0)) // hackle
		m.Line(9, 6, 14, 5, e.Hex(0xd8c8a0))
	case IBaitTin:
		m.FillRect(3, 5, 10, 8, e.Hex(0x8a8a90))
		m.FillRect(2, 4, 12, 2, e.Hex(0xa8a8b0))
		for _, x := range []int{5, 8, 11} {
			m.Set(x, 4, e.Hex(0x3a3a40))
		}
		m.HLine(3, 12, 12, e.Hex(0x5a5a60))
	default:
		return false
	}
	return true
}

// baitKinds: what can go on a hook.
var baitKinds = []ItemID{IWorm, IGrub, IBreadPaste, IFly, IMinnow, IGudgeon, IRoach, ICrayfish, IBerries}

func isBait(id ItemID) bool {
	for _, b := range baitKinds {
		if b == id {
			return true
		}
	}
	return false
}

// liveBait: wriggling things that need a tin to keep and to carry many.
func liveBait(id ItemID) bool { return id == IWorm || id == IGrub }

// baitRoom: how many live bait you can carry: a pocketful, or a tinful.
func baitRoom(a *Actor) int {
	if a.Inv.Count(IBaitTin) > 0 {
		return 60
	}
	return 10
}

// liveBaitCount: worms and grubs carried.
func liveBaitCount(a *Actor) int { return a.Inv.Count(IWorm) + a.Inv.Count(IGrub) }

// SetBait: put this on your hook from now on.
func (w *World) SetBait(a *Actor, id ItemID) string {
	if a.P == nil || !isBait(id) || a.Inv.Count(id) == 0 {
		return ""
	}
	a.P.Bait = id
	return fmt.Sprintf("You'll fish with %s now.", lower(Items[id].Name))
}

// baitOn: what goes on the hook for a cast: your chosen bait while it
// lasts, else a worm, else nothing. A fly isn't used up by every cast.
func (w *World) baitOn(a *Actor) ItemID {
	if a.P != nil && a.P.Bait != INone && a.Inv.Count(a.P.Bait) > 0 {
		id := a.P.Bait
		if id == IFly {
			return IFly // it comes off only with a fish (see spendFly)
		}
		a.Inv.Take(id, 1)
		return id
	}
	if a.Inv.Take(IWorm, 1) {
		return IWorm
	}
	return INone
}

// spendFly: a fly that's taken a fish may be chewed to bits or lost in it.
func (w *World) spendFly(a *Actor, bait ItemID, landed bool) {
	if bait != IFly {
		return
	}
	if !landed || w.Rng.Chance(0.25) {
		a.Inv.Take(IFly, 1)
	}
}

// baitLine: what's on your hook, for the bag.
func (w *World) baitLine(a *Actor, id ItemID) string {
	if !isBait(id) || a.P == nil {
		return ""
	}
	if a.P.Bait == id {
		return "On your hook when you fish."
	}
	return "L to fish with this."
}

// PickGrubs: rotten bark on the woodpiles hides beetle grubs, except in
// the cold.
func (w *World) PickGrubs(a *Actor, o *Object) string {
	if w.Season() == 3 {
		return "The grubs are down deep in the wood for the winter."
	}
	if w.grubbed == nil {
		w.grubbed = map[*Object]int{}
	}
	if d, ok := w.grubbed[o]; ok && w.Day()-d < 2 {
		return "You've picked this pile over already. Give it a day or two."
	}
	if liveBaitCount(a) >= baitRoom(a) {
		return "Your pockets are full of wriggling things: you'd need a bait tin to carry more."
	}
	w.grubbed[o] = w.Day()
	n := 1 + w.Rng.Intn(3)
	n = min(n, baitRoom(a)-liveBaitCount(a))
	a.Inv.Add(IGrub, n)
	logCatch(a, IGrub, n)
	a.PlayAnim(AnFarm, HNone, 0.6)
	return fmt.Sprintf("You peel back the rotten bark: %d fat %s.", n, plural(n, "grub", "grubs"))
}

// NetShallows: a net swept through the shallows brings up minnows and
// little fish from that reach, when there are any.
func (w *World) NetShallows(a *Actor) string {
	tx, ty, ok := w.shallowAhead(a)
	if !ok || w.eco() == nil {
		return ""
	}
	ec := w.eco()
	x, y := tileCenter(tx, ty)
	c := FishCast{Region: w.ecoRegionAt(a.Map, x, y), Pond: w.pondAt(a.Map, tx, ty)}
	a.PlayAnim(AnAttack, HStaff, 0.4)
	w.Emit(a.Map, PSplash, x, y, 0, 3, 0xa0d0ff)
	rg := ec.waterOf(c)
	if rg == nil || len(rg.Fish) != len(Fishes) || rg.Water <= 0 {
		return "Nothing in the net but weed."
	}
	var got []string
	for _, key := range []string{"minnow", "gudgeon", "crayfish"} {
		fi := fishIdx(key)
		dens := rg.Fish[fi].Adult / rg.Water
		n := 0
		for i := 0; i < 3; i++ {
			if w.Rng.Chance(dens * 0.04) {
				n++
			}
		}
		if n = ec.takeFrom(rg, fi, n, c.Pond == nil); n > 0 {
			a.Inv.Add(Fishes[fi].Item, n)
			logCatch(a, Fishes[fi].Item, n)
			got = append(got, fmt.Sprintf("%d %s", n, plural(n, Fishes[fi].Key, Fishes[fi].Plural)))
		}
	}
	if len(got) == 0 {
		return "The net comes up empty. Few little fish in this water."
	}
	return "Out of the shallows: " + strings.Join(got, ", ") + "."
}
