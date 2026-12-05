package game

import (
	e "github.com/b-neless/7ds/engine"
)

// Fence kinds and what each is good for. Every kind is a real thing you
// make and set a tile at a time, joins its neighbours into one fence, and
// keeps animals in (or doesn't) by its own nature: a rabbit digs under
// wattle and paling and slips between rails and railings; a deer clears a
// low fence more readily than a high one; a boar shoulders through wattle
// and paling but not stone; wood rots, iron barely rusts, a dry-stone wall
// lasts for ever.

const (
	fenceRail   = 3 // post and rail
	fencePlank  = 4 // boarded
	fencePicket = 5 // low garden paling
	fenceStone  = 6 // dry-stone wall
	fenceIron   = 7 // wrought-iron railing
)

type fenceKindDef struct {
	Var        int
	Item       ItemID
	Name       string
	Rot        float64 // HP lost a day (0: never)
	Dig        bool    // rabbits dig under it
	Gaps       bool    // rabbits and hedgehogs slip through it
	DeerJump   float64 // a deer's daily chance of clearing it, unsettled
	BoarBreaks bool    // a kept boar shoulders through it
	Mend       ItemID
	Place      string
	MendText   string
}

var fenceKinds = []fenceKindDef{
	{fenceWorld, INone, "Fence", 0, false, true, 0.25, false, IWood, "", ""},
	{fenceHurdle, IHurdle, "Wattle hurdle", 0.6, true, false, 0.2, true, IWood, "You drive the hurdle's stakes in.", "You knock in new stakes and weave the gaps. Sound again."},
	{fencePalisade, IPalisade, "Palisade", 0.4, false, false, 0, false, IWood, "You sink the stakes and lash them.", "You cut out the rotten stake and sink a new one."},
	{fenceRail, IRailFence, "Rail fence", 0.5, false, true, 0.25, false, IWood, "You set the post and peg the rails.", "You replace the split rail and reset the post."},
	{fencePlank, IPlankFence, "Plank fence", 0.5, true, false, 0.05, false, IWood, "You set the posts and nail the boards up.", "You prise off the rotten boards and nail on new."},
	{fencePicket, IPicketFence, "Garden paling", 0.6, true, false, 0.5, true, IWood, "You drive in the pales.", "You knock in new pales."},
	{fenceStone, IStoneWall, "Dry-stone wall", 0, false, false, 0.15, false, IStone, "You lay the stones course on course, the throughs across, the coping on top.", "You rebuild the tumbled stretch."},
	{fenceIron, IIronRailing, "Iron railing", 0.05, false, true, 0.02, false, IIronIngot, "You set the railing's feet in the ground.", "You knock off the rust and straighten the bars."},
}

func fenceKindOf(v int) *fenceKindDef {
	for i := range fenceKinds {
		if fenceKinds[i].Var == v {
			return &fenceKinds[i]
		}
	}
	return &fenceKinds[0]
}

func fenceKindFor(id ItemID) *fenceKindDef {
	for i := range fenceKinds {
		if fenceKinds[i].Item == id && id != INone {
			return &fenceKinds[i]
		}
	}
	return nil
}

func init() {
	Items[IRailFence] = &ItemDef{Name: "Rail fence", Cat: CatMaterial, Price: 4, Desc: "A post and two split rails. Holds sheep, goats and boar; a deer jumps it and small animals slip between the rails."}
	Items[IPlankFence] = &ItemDef{Name: "Plank fence", Cat: CatMaterial, Price: 6, Desc: "Posts and nailed boards, shoulder high. Nothing sees through it or slips between; a rabbit can still dig under."}
	Items[IPicketFence] = &ItemDef{Name: "Garden paling", Cat: CatMaterial, Price: 2, Desc: "A low fence of pointed pales for a garden. Keeps hens off the beds; a deer steps over it."}
	Items[IStoneWall] = &ItemDef{Name: "Dry-stone wall", Cat: CatMaterial, Price: 6, Desc: "Stones laid without mortar, course on course. Never rots; nothing digs under or breaks it, though a deer may clear it."}
	Items[IIronRailing] = &ItemDef{Name: "Iron railing", Cat: CatMaterial, Price: 14, Desc: "Wrought bars between rails, from the anvil. Tall and all but everlasting; small animals get between the bars."}
	finishItems(IRailFence, IPlankFence, IPicketFence, IStoneWall, IIronRailing)
	outdoorKits = append(outdoorKits, IRailFence, IPlankFence, IPicketFence, IStoneWall, IIronRailing)
	Recipes = append(Recipes,
		Recipe{IRailFence, 2, StBench, map[ItemID]int{IWood: 2}, 1},
		Recipe{IPlankFence, 1, StBench, map[ItemID]int{IWood: 3}, 1},
		Recipe{IPicketFence, 2, StBench, map[ItemID]int{IWood: 1}, 1},
		Recipe{IStoneWall, 1, StBench, map[ItemID]int{IStone: 4}, 1},
		Recipe{IIronRailing, 1, StAnvil, map[ItemID]int{IIronIngot: 2}, 2},
	)
}

func paintFenceIcon(m *Img, id ItemID) bool {
	switch id {
	case IRailFence:
		m.FillRect(2, 3, 2, 12, e.Hex(0x7e5530))
		m.FillRect(12, 3, 2, 12, e.Hex(0x7e5530))
		m.FillRect(1, 6, 14, 2, e.Hex(0xb07a44))
		m.FillRect(1, 10, 14, 2, e.Hex(0xb07a44))
	case IPlankFence:
		for x := 1; x < 15; x += 3 {
			m.FillRect(x, 3, 2, 11, e.Hex(0xa8784a))
		}
		m.HLine(1, 14, 5, e.Hex(0x6a4a2a))
		m.HLine(1, 14, 11, e.Hex(0x6a4a2a))
	case IPicketFence:
		for x := 1; x < 15; x += 3 {
			m.FillRect(x, 7, 2, 7, e.Hex(0xe0d4b8))
			m.Set(x, 6, e.Hex(0xe0d4b8))
		}
		m.HLine(1, 14, 10, e.Hex(0xb0a488))
	case IStoneWall:
		for y := 6; y < 14; y += 3 {
			for x := (y / 3 % 2) * 2; x < 15; x += 4 {
				m.FillRect(x, y, 3, 2, e.Hex(0x9a8e80))
			}
		}
		m.HLine(0, 15, 5, e.Hex(0x6a6258))
	case IIronRailing:
		for x := 2; x < 15; x += 3 {
			m.VLine(x, 3, 14, e.Hex(0x3a3a44))
			m.Set(x, 2, e.Hex(0x5a5a66))
		}
		m.HLine(1, 14, 5, e.Hex(0x2a2a34))
		m.HLine(1, 14, 12, e.Hex(0x2a2a34))
	default:
		return false
	}
	return true
}

// PaintFenceKind: the flat look of a fence kind, for the classic 2D view
// and for the bag.
func PaintFenceKind(v int) *Img {
	switch v {
	case fenceRail:
		return PaintFenceH()
	case fencePlank:
		m := e.NewImage(32, 28)
		for x := 0; x < 32; x += 4 {
			shadedRect(m, x, 3+(x/4)%2, 4, 24-(x/4)%2, e.Hex(0xa8784a))
		}
		m.HLine(0, 31, 8, e.Hex(0x6a4a2a))
		m.HLine(0, 31, 20, e.Hex(0x6a4a2a))
		m.Outline(cOutline)
		return m
	case fencePicket:
		m := e.NewImage(32, 16)
		for x := 1; x < 32; x += 4 {
			shadedRect(m, x, 3, 3, 12, e.Hex(0xe0d4b8))
			m.Set(x+1, 2, e.Hex(0xe0d4b8))
		}
		m.HLine(0, 31, 9, e.Hex(0xb0a488))
		m.Outline(cOutline)
		return m
	case fenceStone:
		m := e.NewImage(32, 20)
		for y := 4; y < 19; y += 4 {
			for x := -(y / 4 % 2) * 4; x < 32; x += 8 {
				shadedRect(m, max(0, x), y, min(7, 32-max(0, x)), 4, e.Hex(0x9a8e80))
			}
		}
		m.FillRect(0, 2, 32, 3, e.Hex(0x7a7068))
		m.Outline(cOutline)
		return m
	case fenceIron:
		m := e.NewImage(32, 30)
		for x := 1; x < 32; x += 4 {
			m.FillRect(x, 4, 2, 25, e.Hex(0x3a3a44))
			m.Set(x, 3, e.Hex(0x5a5a66))
		}
		m.FillRect(0, 7, 32, 2, e.Hex(0x2a2a34))
		m.FillRect(0, 25, 32, 2, e.Hex(0x2a2a34))
		m.Outline(cOutline)
		return m
	case fenceHurdle:
		return PaintHurdle()
	case fencePalisade:
		return PaintPalisade()
	}
	return PaintFenceH()
}

// penWeak: what an enclosure's fences let through.
type penWeak struct {
	dig, gaps, boar bool
	jump            float64
	rotten          int
}

func (pw penWeak) words() []string {
	var out []string
	if pw.dig {
		out = append(out, "fencing a rabbit could dig under")
	}
	if pw.gaps {
		out = append(out, "rails or bars a rabbit or hedgehog could slip between")
	}
	if pw.jump >= 0.2 {
		out = append(out, "fencing low enough for a deer to jump")
	}
	return out
}
