package game

import (
	e "github.com/b-neless/7ds/engine"
)

// The fish of the wider waters as things in a bag, and what a fire does
// to them.

func init() {
	def := func(id ItemID, name string, price, food int, desc string) {
		Items[id] = &ItemDef{Name: name, Cat: CatFood, Price: price, Food: float64(food), Held: HFish, Desc: desc}
	}
	def(IRoach, "Silver roach", 4, 10, "A red-eyed silver fish of the slow water. Bony, but sweet fried.")
	def(IBream, "Bronze bream", 9, 22, "Deep-bodied and slimy. Wants a good scrub and a hot pan.")
	def(ITench, "Tench", 9, 22, "Olive-green, red-eyed and slippery. The old wives say its slime heals.")
	def(ICarp, "Fen carp", 16, 34, "A heavy golden fish of the warm fens. A feast-day dish.")
	def(IChub, "Chub", 7, 18, "Thick-shouldered and full of bones. Better smoked or in a pie.")
	def(IGudgeon, "Gudgeon", 2, 4, "A little whiskered fish of the gravel. Fried by the dozen, or kept for pike bait.")
	def(IMinnow, "Minnows", 1, 2, "A palmful of tiny fish. Best on a hook for something bigger.")
	def(IGrayling, "Grayling", 9, 20, "A sail-finned fish that smells, they say, of wild thyme. Eat it fresh.")
	def(ISturgeon, "Wend sturgeon", 120, 160, "An armoured giant of the river, bony plates down its back. Enough for a whole household.")
	def(ICrayfish, "Crayfish", 2, 4, "A little river lobster. Boil a handful for their tails.")
	def(IChar, "Fell char", 10, 20, "A red-bellied fish from a cold fell tarn. Delicate and rich.")
	def(IGlimmerdace, "Glimmerdace", 5, 6, "A slim little fish whose flanks still glow faintly green. Apothecaries pay for them.")
	def(IBogjaw, "Fen bogjaw", 30, 60, "An armoured fen fish with a jaw like a trap. Tough meat, but plenty of it.")
	Items[IFriedFish] = &ItemDef{Name: "Fried fish", Cat: CatFood, Price: 9, Food: 32, Desc: "Fresh fish fried crisp over the fire."}
	Items[ICrayfishTails] = &ItemDef{Name: "Crayfish tails", Cat: CatFood, Price: 10, Food: 26, Desc: "A pile of pink tails boiled over the fire. Pick them out with your fingers."}
	finishItems(IRoach, IBream, ITench, ICarp, IChub, IGudgeon, IMinnow, IGrayling, ISturgeon, ICrayfish, IChar, IGlimmerdace, IBogjaw, IFriedFish, ICrayfishTails)
	for _, id := range []ItemID{IPerch, IRoach, IBream, ITench, ICarp, IChub, IGrayling, IChar, IGlimmerdace, IBurbot, IBogjaw} {
		Recipes = append(Recipes, Recipe{IFriedFish, 1, StCampfire, map[ItemID]int{id: 1}, 1})
	}
	Recipes = append(Recipes,
		Recipe{IFriedFish, 2, StCampfire, map[ItemID]int{IPike: 1}, 1},
		Recipe{IFriedFish, 1, StCampfire, map[ItemID]int{IGudgeon: 3}, 1},
		Recipe{IFriedFish, 1, StCampfire, map[ItemID]int{IMinnow: 6}, 1},
		Recipe{IFriedFish, 8, StCampfire, map[ItemID]int{ISturgeon: 1}, 2},
		Recipe{ICrayfishTails, 1, StCampfire, map[ItemID]int{ICrayfish: 4}, 1},
	)
}

// paintFishKindIcon: the fish of the wider waters.
func paintFishKindIcon(m *Img, id ItemID) bool {
	fish := func(x0, w, h int, body, belly, fin uint32) {
		y0 := 8 - h/2
		m.FillEllipse(x0, y0, w, h, e.Hex(body))
		m.FillEllipse(x0+1, y0+h/2, w-2, (h+1)/2, e.Hex(belly))
		m.FillRect(x0+w-1, y0, 3, h, e.Hex(fin))
		m.Set(x0+w+2, y0, e.Hex(fin))
		m.Set(x0+w+2, y0+h-1, e.Hex(fin))
		m.Set(x0+2, y0+h/2-1, cOutline)
	}
	switch id {
	case IRoach:
		fish(2, 10, 6, 0xb8c0c8, 0xe8ecf0, 0xc85a3a)
		m.Set(4, 7, e.Hex(0xd03a2a)) // the red eye
	case IBream:
		fish(2, 10, 9, 0x9a7a3a, 0xc8a860, 0x5a4a2a)
	case ITench:
		fish(1, 11, 7, 0x4a6a2a, 0x8a9a4a, 0x3a5a22)
		m.Set(3, 7, e.Hex(0xc03a2a))
	case ICarp:
		fish(1, 11, 8, 0xc89a3a, 0xe8c870, 0x9a6a2a)
		for x := 4; x < 11; x += 2 {
			m.Set(x, 6, e.Hex(0x9a6a2a))
			m.Set(x+1, 8, e.Hex(0x9a6a2a))
		}
		m.Set(1, 9, e.Hex(0x6a4a1a)) // barbel
	case IChub:
		fish(1, 11, 7, 0x6a7a6a, 0xd8d8c0, 0x4a4a3a)
	case IGudgeon:
		fish(4, 7, 4, 0x8a8a6a, 0xd8d0b0, 0x6a6a4a)
		for x := 6; x < 11; x += 2 {
			m.Set(x, 7, e.Hex(0x4a4a3a))
		}
		m.Set(4, 9, e.Hex(0x4a4a3a))
	case IMinnow:
		for i, p := range [][2]int{{2, 4}, {8, 7}, {3, 11}} {
			c := e.Hex(0x7a9a6a)
			if i == 1 {
				c = e.Hex(0x8aaa7a)
			}
			m.FillRect(p[0], p[1], 5, 2, c)
			m.Set(p[0]+5, p[1]-1, c)
			m.Set(p[0]+5, p[1]+2, c)
			m.Set(p[0], p[1]+1, e.Hex(0xd8d8c0))
		}
	case IGrayling:
		fish(2, 10, 6, 0x8a8a9a, 0xd8d8e0, 0x6a5a7a)
		m.FillRect(5, 2, 5, 3, e.Hex(0x8a5a8a)) // the sail fin
		m.Set(6, 2, e.Hex(0xc07ab0))
	case ISturgeon:
		m.FillEllipse(0, 6, 14, 5, e.Hex(0x6a7072))
		m.FillEllipse(1, 9, 12, 2, e.Hex(0xc8c8b8))
		for x := 2; x < 13; x += 2 {
			m.Set(x, 6, e.Hex(0xd8d0b0)) // the bony plates
		}
		m.FillRect(13, 5, 3, 3, e.Hex(0x5a6062))
		m.Set(15, 9, e.Hex(0x5a6062))
		m.Set(1, 10, cOutline)
		m.Set(2, 7, cOutline)
	case ICrayfish:
		m.FillEllipse(4, 6, 8, 4, e.Hex(0x7a4a2a))
		m.FillRect(11, 7, 4, 2, e.Hex(0x6a3a22))
		m.FillCircle(3, 5, 2, e.Hex(0x8a5a32)) // claws
		m.FillCircle(3, 10, 2, e.Hex(0x8a5a32))
		m.Line(5, 7, 1, 2, e.Hex(0x5a3018))
		m.Set(6, 7, cOutline)
	case IChar:
		fish(2, 10, 6, 0x5a6a5a, 0xd85a3a, 0xe08a5a)
		for x := 5; x < 11; x += 2 {
			m.Set(x, 6, e.Hex(0xe8c8a0))
		}
	case IGlimmerdace:
		fish(3, 9, 4, 0x8ac8a0, 0xd8f8e0, 0x6aa080)
		m.Line(4, 8, 11, 8, e.Hex(0xb8ffd0)) // the glowing line
	case IBogjaw:
		m.FillEllipse(1, 5, 12, 7, e.Hex(0x4a4a32))
		m.FillEllipse(2, 9, 10, 3, e.Hex(0x7a7a4a))
		m.FillRect(12, 6, 3, 5, e.Hex(0x3a3a28))
		for x := 3; x < 12; x += 3 {
			m.Set(x, 6, e.Hex(0x8a8a5a))
		}
		m.HLine(1, 4, 9, e.Hex(0xe0d8b0)) // teeth
		m.Set(3, 7, e.Hex(0xc8a020))
	case IFriedFish:
		m.FillEllipse(1, 9, 14, 5, e.Hex(0xd8d0c0)) // the plate
		m.FillEllipse(3, 6, 10, 6, e.Hex(0xc8883a))
		m.FillEllipse(4, 7, 6, 3, e.Hex(0xe0a858))
		m.Set(4, 8, e.Hex(0x3a2418))
	case ICrayfishTails:
		m.FillEllipse(1, 9, 14, 5, e.Hex(0xd8d0c0))
		for _, p := range [][2]int{{3, 7}, {7, 6}, {10, 8}, {6, 9}} {
			m.FillEllipse(p[0], p[1], 4, 3, e.Hex(0xe07050))
			m.Set(p[0]+1, p[1]+1, e.Hex(0xf0a080))
		}
	default:
		return false
	}
	return true
}
