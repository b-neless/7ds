package game

import (
	e "github.com/b-neless/7ds/engine"
)

// Wool to cloth to clothes. A fleece (from shearing at Gil's, or bought)
// spins by hand into yarn on a drop spindle. A loom at home weaves yarn
// into woollen cloth, or straight into a thick blanket. With a needle
// (bone, made by hand from a fang, or bought) cloth is sewn by hand into
// a wool tunic, a wool cloak or a hood. Woollens keep you warm: the tunic
// and the cloak more than the leather and the travelling cloak, and a
// blanket in your bag takes the edge off a night on a bedroll.

const StLoom = StHand + 1

// recipeTool: a tool a recipe needs on hand, though not used up.
var recipeTool = map[ItemID]ItemID{}

func init() {
	setStation(StLoom, "loom", "Throw the shuttle", "weaving")
	Items[IYarn] = &ItemDef{Name: "Wool yarn", Cat: CatMaterial, Price: 5, Desc: "Spun from a fleece by hand. Woven on a loom into cloth or blankets."}
	Items[ICloth] = &ItemDef{Name: "Woollen cloth", Cat: CatMaterial, Price: 14, Desc: "A length of plain woven wool. Sewn by hand (with a needle) into clothes."}
	Items[INeedle] = &ItemDef{Name: "Bone needle", Cat: CatTool, Price: 3, Desc: "For sewing cloth into clothes. Kept, not used up."}
	Items[ILoomKit] = &ItemDef{Name: "Loom", Cat: CatMisc, Price: 40, Desc: "A frame loom for a house of your own. Weaves yarn into woollen cloth and blankets."}
	Items[IWoolBlanket] = &ItemDef{Name: "Wool blanket", Cat: CatTool, Price: 22, Desc: "Thick and warm. Carry it and a night on a bedroll is much less cold."}
	Items[IWoolTunic] = &ItemDef{Name: "Wool tunic", Cat: CatMisc, Price: 26, Slot: SlotBody, Armour: 1, Desc: "Thick homespun wool. Warmer than leather, though it stops nothing sharp.",
		Look: func(l *Look) { l.Top = TopTunic }}
	Items[IWoolCloak] = &ItemDef{Name: "Wool cloak", Cat: CatMisc, Price: 30, Slot: SlotCloak, Armour: 1, Desc: "A heavy cloak of fulled wool, the warmest you can wear.",
		Look: func(l *Look) { l.Cape, l.CapeC = true, 0x6a6458 }}
	finishItems(IYarn, ICloth, INeedle, ILoomKit, IWoolBlanket, IWoolTunic, IWoolCloak)
	furnitureKits = append(furnitureKits, ILoomKit)
	Recipes = append(Recipes,
		Recipe{IYarn, 2, StHand, map[ItemID]int{IFleece: 1}, 3},
		Recipe{INeedle, 2, StHand, map[ItemID]int{IFang: 1}, 2},
		Recipe{ILoomKit, 1, StBench, map[ItemID]int{IWood: 4, IRope: 1}, 2},
		Recipe{ICloth, 1, StLoom, map[ItemID]int{IYarn: 3}, 3},
		Recipe{IWoolBlanket, 1, StLoom, map[ItemID]int{IYarn: 4}, 3},
		Recipe{IWoolTunic, 1, StHand, map[ItemID]int{ICloth: 2}, 3},
		Recipe{IWoolCloak, 1, StHand, map[ItemID]int{ICloth: 3}, 3},
		Recipe{IHoodItem, 1, StHand, map[ItemID]int{ICloth: 1}, 2},
	)
	for _, id := range []ItemID{IWoolTunic, IWoolCloak, IHoodItem} {
		recipeTool[id] = INeedle
	}
}

// woolWarmth: what woollens add to keeping warm.
func (p *PlayerData) woolWarmth() float64 {
	w := 0.0
	if baseItem(p.Equip[SlotBody]) == IWoolTunic {
		w += 1.2
	}
	if baseItem(p.Equip[SlotCloak]) == IWoolCloak {
		w += 0.8 // on top of any cloak's
	}
	return w
}

// blanketNight: a blanket in the bag on a night out.
func blanketNight(a *Actor) bool { return a.Inv.Count(IWoolBlanket) > 0 }

// PaintLoom: an upright frame loom with warp threads and a half-woven
// length of cloth.
func PaintLoom() *Img {
	m := e.NewImage(34, 50)
	wood, dark := e.Hex(0x8a6038), e.Hex(0x5a3c22)
	m.FillRect(2, 2, 4, 47, wood)
	m.FillRect(28, 2, 4, 47, wood)
	m.FillRect(2, 2, 30, 4, wood)
	m.FillRect(2, 30, 30, 3, dark)
	for x := 7; x < 28; x += 2 {
		m.VLine(x, 6, 30, e.Hex(0xd8ccb0))
	}
	m.FillRect(6, 18, 22, 12, e.Hex(0xb8ac90)) // the cloth so far
	for y := 19; y < 30; y += 2 {
		m.HLine(6, 27, y, e.Hex(0xa89c80))
	}
	m.FillRect(6, 34, 22, 3, dark) // the beam
	m.FillRect(4, 44, 26, 3, dark)
	m.Outline(cOutline)
	return m
}

func paintTextileIcon(m *Img, id ItemID) bool {
	switch id {
	case IYarn:
		m.FillEllipse(3, 4, 10, 9, e.Hex(0xd8ccb0))
		for i := 0; i < 3; i++ {
			m.Line(4, 6+i*2, 11, 5+i*2, e.Hex(0xb0a488))
		}
		m.Line(11, 11, 14, 14, e.Hex(0xd8ccb0))
	case ICloth:
		m.FillRect(2, 4, 12, 9, e.Hex(0xc8bca0))
		for y := 5; y < 13; y += 2 {
			m.HLine(2, 13, y, e.Hex(0xb0a488))
		}
		m.FillRect(2, 11, 12, 2, e.Hex(0xa89c80))
	case INeedle:
		m.Line(3, 13, 12, 2, e.Hex(0xe8e0d0))
		m.Set(11, 3, e.Hex(0x3a2a1a))
		m.Line(12, 2, 14, 6, e.Hex(0x8aa060))
	case ILoomKit:
		m.FillRect(2, 2, 2, 12, e.Hex(0x8a6038))
		m.FillRect(12, 2, 2, 12, e.Hex(0x8a6038))
		m.FillRect(2, 2, 12, 2, e.Hex(0x8a6038))
		for x := 5; x < 12; x += 2 {
			m.VLine(x, 4, 11, e.Hex(0xd8ccb0))
		}
	case IWoolBlanket:
		m.FillRect(1, 5, 14, 8, e.Hex(0x8a5a4a))
		m.HLine(1, 14, 7, e.Hex(0xd8ccb0))
		m.HLine(1, 14, 10, e.Hex(0xd8ccb0))
	case IWoolTunic:
		m.FillRect(4, 3, 8, 11, e.Hex(0xc8bca0))
		m.FillRect(1, 3, 3, 6, e.Hex(0xc8bca0))
		m.FillRect(12, 3, 3, 6, e.Hex(0xc8bca0))
		m.FillRect(6, 3, 4, 2, e.Hex(0x8a7a60))
	case IWoolCloak:
		m.FillEllipse(2, 2, 12, 13, e.Hex(0x6a6458))
		m.FillRect(6, 2, 4, 3, e.Hex(0x8a8070))
		m.Set(8, 4, e.Hex(0xd8b850))
	default:
		return false
	}
	return true
}
