package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Tackle. Without a rod you fish a hand line wound on a stick: it won't
// cast far, it gives a big fish nothing to work against and it parts
// easily. A hazel rod, made at a workbench from a length of wood, a line
// of cord and one of the smith's hooks (or bought at the store), casts
// further and takes the strain. A jointed ash rod, a craftsman's piece with
// iron rings, casts furthest, reels fastest and holds the heaviest fish.
// Rods wear with every fish played and wear faster when a line parts; a
// worn rod gives way sooner, and one worn right through cracks under a
// big fish. The smith mends a rod like any tool. A landing net stops a big
// fish flapping off the hook at the last moment, and a keepnet keeps your
// catch alive in the water long enough to choose what to let go.

func init() {
	Items[IHooks] = &ItemDef{Name: "Fish hooks", Cat: CatMaterial, Price: 2, Desc: "A twist of small iron hooks from the forge. A rod needs one."}
	Items[IRodHazel] = &ItemDef{Name: "Hazel rod", Cat: CatTool, Price: 10, Held: HRod, Desc: "A straight hazel pole with a cord line and a hook. Casts out into the river and bends with a fish."}
	Items[IRodAsh] = &ItemDef{Name: "Ash rod", Cat: CatTool, Price: 45, Held: HRod, Desc: "A jointed ash rod with iron rings for the line, made by someone who fishes. Casts far, reels fast, and holds a big fish."}
	Items[ILandingNet] = &ItemDef{Name: "Landing net", Cat: CatTool, Price: 8, Desc: "A cord net on a hoop and a handle, to lift a big fish out at the bank instead of hauling it up by the line."}
	Items[IKeepnet] = &ItemDef{Name: "Keepnet", Cat: CatTool, Price: 6, Desc: "A long net staked in the shallows to keep your catch alive while you fish, so you can let go what you don't want."}
	finishItems(IHooks, IRodHazel, IRodAsh, ILandingNet, IKeepnet)
	Recipes = append(Recipes,
		Recipe{IHooks, 6, StAnvil, map[ItemID]int{IIronIngot: 1}, 2},
		Recipe{IRodHazel, 1, StBench, map[ItemID]int{IWood: 1, IRope: 1, IHooks: 1}, 1},
		Recipe{IRodAsh, 1, StBench, map[ItemID]int{IWood: 2, IRope: 2, IHooks: 1, IIronIngot: 1}, 3},
		Recipe{ILandingNet, 1, StBench, map[ItemID]int{IWood: 1, IRope: 2}, 1},
		Recipe{IKeepnet, 1, StBench, map[ItemID]int{IRope: 2}, 1},
	)
}

func paintTackleIcon(m *Img, id ItemID) bool {
	switch id {
	case IHooks:
		for i, x := range []int{3, 7, 11} {
			c := e.Hex(0x8a8a94)
			m.VLine(x, 3+i, 10, c)
			m.Set(x+1, 10+i/2, c)
			m.Set(x+2, 9+i/2, c)
			m.Set(x+2, 8+i/2, c)
		}
	case IRodHazel, IRodAsh:
		wood := e.Hex(0x8a6a3a)
		if id == IRodAsh {
			wood = e.Hex(0xc8a870)
		}
		m.Line(1, 14, 13, 2, wood)
		m.Line(2, 14, 14, 2, wood)
		m.Line(13, 2, 15, 12, e.Hex(0xd8d8d0)) // the line
		m.Set(15, 13, e.Hex(0x8a8a94))
		if id == IRodAsh {
			for _, p := range [][2]int{{5, 10}, {9, 6}} {
				m.Set(p[0], p[1], e.Hex(0x5a5a62)) // the rings
			}
		}
	case ILandingNet:
		m.Line(1, 14, 7, 8, e.Hex(0x8a6a3a))
		m.FillEllipse(6, 2, 9, 8, e.Hex(0xc8c0a8))
		m.FillEllipse(7, 3, 7, 6, e.Hex(0x3a4a5a))
		for x := 7; x < 14; x += 2 {
			m.VLine(x, 3, 8, e.Hex(0xc8c0a8))
		}
	case IKeepnet:
		for i := 0; i < 4; i++ {
			m.FillEllipse(2+i*3, 4+i, 5, 8-i, e.Hex(0xb8b098))
			m.FillEllipse(3+i*3, 5+i, 3, 6-i, e.Hex(0x4a5a6a))
		}
	default:
		return false
	}
	return true
}

// Tackle: what a rod does.
type Tackle struct {
	Item   ItemID
	Name   string
	Reach  int     // tiles the cast goes out, before practice
	Snap   float64 // the tension the line takes before it parts
	Reel   float64 // how fast it brings a fish in
	Land   float64 // the odds of landing, for simple fishing
	Wearer bool    // it wears with use
}

var tackles = []Tackle{
	{INone, "hand line", 1, 0.8, 0.75, 0.85, false},
	{IRodHazel, "hazel rod", 2, 1, 1, 1, true},
	{IRodAsh, "ash rod", 3, 1.25, 1.2, 1.08, true},
}

// tackleOf: the best rod a has with them (a hand line if none).
func tackleOf(a *Actor) Tackle {
	best := tackles[0]
	if a == nil || a.Inv == nil {
		return best
	}
	for _, t := range tackles[1:] {
		if a.Inv.Count(t.Item) > 0 {
			best = t
		}
	}
	if a.NPC != nil {
		return tackles[1] // villagers fish with their own rods
	}
	return best
}

// snapAt: the tension the line takes, less as the rod wears.
func snapAt(a *Actor, t Tackle) float64 {
	s := t.Snap
	if t.Wearer && a.P != nil {
		if wr := a.P.wearOf(t.Item); wr > 0.5 {
			s *= 1 - 0.25*math.Min(1, (wr-0.5)/0.5)
		}
	}
	return s
}

// wearRod: a fish played; more if the line parted. A rod worn right
// through cracks.
func (w *World) wearRod(a *Actor, snapped bool) {
	t := tackleOf(a)
	if !t.Wearer || a.P == nil {
		return
	}
	if a.P.Wear == nil {
		a.P.Wear = map[ItemID]float64{}
	}
	before := a.P.Wear[t.Item]
	d := 0.012
	if snapped {
		d = 0.05
	}
	a.P.Wear[t.Item] = math.Min(1, before+d)
	switch {
	case snapped && before >= 0.9:
		a.Inv.Take(t.Item, 1)
		delete(a.P.Wear, t.Item)
		w.Toast("Your "+t.Name+" cracks right through. It's done for.", 0xff9a7a)
	case before < 0.6 && a.P.Wear[t.Item] >= 0.6:
		w.Toast("Your "+t.Name+" is getting tired: the line parts sooner. A smith can mend it.", 0xe0c0a0)
	}
}

// keepnetTime: how long a fish stays alive out of the river.
func keepnetTime(a *Actor) float64 {
	if a.Inv != nil && a.Inv.Count(IKeepnet) > 0 {
		return keepnetMinutes
	}
	return 15 // in a bucket of water at best
}
