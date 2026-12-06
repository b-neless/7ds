package game

import (
	e "github.com/b-neless/7ds/engine"
)

// Household things that do something. A bench seats two. A writing desk
// at home is where you write your letters (the carrier takes them when
// he passes). A crate is cheap storage. A cooking pot (iron, from the
// anvil, or Oswin's) is needed to boil anything over a campfire: water,
// herb tea; a kitchen stove has its own pots. A rush basket on your arm
// means you bring home a little more of whatever you gather in the wild.

func init() {
	Items[IBenchKit] = &ItemDef{Name: "Bench", Cat: CatMisc, Price: 10, Desc: "A plank bench that seats two. Set it up at home."}
	Items[IDeskKit] = &ItemDef{Name: "Writing desk", Cat: CatMisc, Price: 28, Desc: "A sloped desk with a pot of ink. At home, write your letters at it."}
	Items[ICrateKit] = &ItemDef{Name: "Storage crate", Cat: CatMisc, Price: 6, Desc: "A plain wooden crate with a lid, for keeping things at home."}
	Items[ICookingPot] = &ItemDef{Name: "Cooking pot", Cat: CatTool, Price: 16, Desc: "An iron pot with a bail handle. Needed to boil water or brew tea over a campfire. Kept, not used up."}
	Items[IBasket] = &ItemDef{Name: "Rush basket", Cat: CatTool, Price: 6, Desc: "Woven from reeds. Carry it and you bring home a little more of whatever you gather in the wild."}
	finishItems(IBenchKit, IDeskKit, ICrateKit, ICookingPot, IBasket)
	furnitureKits = append(furnitureKits, IBenchKit, IDeskKit, ICrateKit)
	Recipes = append(Recipes,
		Recipe{IBenchKit, 1, StBench, map[ItemID]int{IWood: 2}, 1},
		Recipe{IDeskKit, 1, StBench, map[ItemID]int{IWood: 3}, 2},
		Recipe{ICrateKit, 1, StBench, map[ItemID]int{IWood: 1}, 1},
		Recipe{ICookingPot, 1, StAnvil, map[ItemID]int{IIronIngot: 1}, 3},
		Recipe{IBasket, 1, StHand, map[ItemID]int{IReed: 4}, 2},
	)
}

// stationTool: a tool a recipe needs at one station only (the stove has
// its own pots; a campfire doesn't).
func stationTool(r Recipe) ItemID {
	if r.Station == StCampfire && (r.Out == IWater || r.Out == IHerbTea) {
		return ICookingPot
	}
	return INone
}

// basketBonus: one more of a wild gathering, with a basket on your arm.
func basketBonus(a *Actor) int {
	if a.Inv.Count(ILargeBasket) > 0 {
		return 2
	}
	if a.Inv.Count(IBasket) > 0 {
		return 1
	}
	return 0
}

func paintHouseholdIcon(m *Img, id ItemID) bool {
	wood := e.Hex(0x8a6038)
	switch id {
	case IBenchKit:
		m.FillRect(1, 6, 14, 3, wood)
		m.FillRect(2, 9, 2, 5, wood)
		m.FillRect(12, 9, 2, 5, wood)
	case IDeskKit:
		m.FillRect(2, 5, 12, 3, wood)
		m.FillRect(3, 8, 2, 6, wood)
		m.FillRect(11, 8, 2, 6, wood)
		m.FillRect(10, 2, 2, 3, e.Hex(0x2a2a3a))
		m.Set(11, 1, e.Hex(0xe8e0d0))
	case ICrateKit:
		m.FillRect(2, 3, 12, 11, wood)
		m.Line(2, 3, 13, 13, e.Hex(0x5a3c22))
		m.RectLine(2, 3, 12, 11, e.Hex(0x5a3c22))
	case ICookingPot:
		m.FillEllipse(2, 6, 12, 8, e.Hex(0x4a4a54))
		m.FillRect(3, 5, 10, 2, e.Hex(0x6a6a74))
		m.Line(3, 5, 8, 1, e.Hex(0x8a8a94))
		m.Line(12, 5, 8, 1, e.Hex(0x8a8a94))
	case IBasket:
		m.FillEllipse(2, 6, 12, 8, e.Hex(0xb8a058))
		for x := 3; x < 14; x += 2 {
			m.VLine(x, 7, 12, e.Hex(0x8a7a3a))
		}
		m.Line(3, 7, 8, 2, e.Hex(0x9a8a48))
		m.Line(13, 7, 8, 2, e.Hex(0x9a8a48))
	default:
		return false
	}
	return true
}
