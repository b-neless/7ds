package game

import (
	e "github.com/b-neless/7ds/engine"
)

// Equipment slots. Worn items change the wearer's sprite (helmets cover
// hair, armour replaces the tunic, cloaks hang behind, shields sit on the
// arm, the main weapon is carried on the hip or back) and their stats.

type EquipSlot int

const (
	SlotNone EquipSlot = iota
	SlotHead
	SlotBody
	SlotFeet
	SlotCloak
	SlotOff
	SlotNeck
	SlotRing
	NumSlots
)

var SlotNames = [NumSlots]string{"", "Head", "Body", "Feet", "Cloak", "Off hand", "Neck", "Ring"}

func initGear() {
	// the items defined here get gear icons; nothing else does (items from
	// files initialised earlier already have their own)
	var mine []ItemID
	def := func(id ItemID, name string, cat ItemCat, price int, slot EquipSlot, armour float64, desc string, look func(l *Look)) {
		Items[id] = &ItemDef{Name: name, Cat: cat, Price: price, Slot: slot, Armour: armour, Desc: desc, Look: look}
		mine = append(mine, id)
	}
	def(ILeatherCap, "Leather cap", CatMisc, 14, SlotHead, 3, "Worn on the head: a little protection in a fight (armour 3).", func(l *Look) { l.Hat, l.HatC = HatCap, 0x7a5232 })
	def(IIronHelm, "Iron helm", CatMisc, 55, SlotHead, 9, "Worn on the head: real protection in a fight (armour 9).", func(l *Look) { l.Hat, l.HatC = HatHelm, 0xb8c2cc })
	def(IHoodItem, "Wool hood", CatMisc, 10, SlotHead, 1, "Wear it on your head: it keeps the rain off and a little of the cold.", func(l *Look) { l.Hat, l.HatC = HatHood, 0x4a5a3a })
	def(ICirclet, "Silver circlet", CatMisc, 80, SlotHead, 1, "A thin band set with a blue stone. +Arcana while worn.", func(l *Look) { l.Hat, l.HatC = HatCirclet, 0x4a90e0 })
	def(ILeatherJerkin, "Leather jerkin", CatMisc, 30, SlotBody, 6, "Boiled leather over a wool shirt.", func(l *Look) { l.Top, l.C2 = TopJerkin, 0x8a5a32 })
	def(IChainShirt, "Chain shirt", CatMisc, 90, SlotBody, 12, "Rings of iron. Noisy but honest.", func(l *Look) { l.Top = TopArmor })
	def(IPlateArmour, "Plate armour", CatMisc, 220, SlotBody, 20, "Full plate. Slows you a little.", func(l *Look) { l.Top = TopArmor; l.Boots = 0x6a7280 })
	def(ITravelCloak, "Travelling cloak", CatMisc, 18, SlotCloak, 1, "Worn over your clothes: keeps off rain and cold on the road, and a little in a fight.", func(l *Look) { l.Cape, l.CapeC = true, 0x6a4a2e })
	def(IWardenCloak, "Warden's cloak", CatMisc, 0, SlotCloak, 2, "Blue, with the Wardens' thistle. Earned, not bought.", func(l *Look) { l.Cape, l.CapeC = true, 0x2a4a8a })
	def(IWoodShield, "Wooden shield", CatMisc, 20, SlotOff, 4, "Better blocks (less stamina, more reduction).", func(l *Look) { l.Shield, l.ShieldC = true, 0x8a5a32 })
	def(IIronShield, "Iron shield", CatMisc, 70, SlotOff, 8, "Carried in the off hand: blocking takes less stamina and stops more of a blow (armour 8).", func(l *Look) { l.Shield, l.ShieldC = true, 0x8a93a0 })
	def(IBoots, "Riding boots", CatMisc, 22, SlotFeet, 2, "Good leather. +Stamina when running.", func(l *Look) { l.Boots = 0x3a2418 })
	def(IAmulet, "Bone amulet", CatMisc, 40, SlotNeck, 0, "Carved with a ward. +Resolve while worn.", nil)
	def(ISilverRing, "Silver ring", CatMisc, 60, SlotRing, 0, "Silver set with a small stone. Worn on a finger, it deepens your mana while you wear it.", nil)
	Items[IRing].Slot = SlotRing
	d := func(id ItemID, name string, cat ItemCat, price int, desc string) *ItemDef {
		Items[id] = &ItemDef{Name: name, Cat: cat, Price: price, Desc: desc}
		mine = append(mine, id)
		return Items[id]
	}
	d(IWater, "Water flask", CatFood, 2, "Clean water. Refill at any well.").Drink = 45
	Items[IWater].Held = HMug
	d(IRope, "Coil of rope", CatTool, 6, "Ties things, and people. Needed to restrain someone.")
	d(IBandage, "Linen bandage", CatFood, 5, "Stops bleeding and heals a little.").Heal = 20
	d(IBow, "Hunting bow", CatWeapon, 50, "Ranged: fires arrows in the direction you face.").Weapon = &Weapon{Dmg: 11, Reach: 160, Speed: 0.9, Knock: 60, Held: HStaff, Style: "Bow", Ranged: true}
	d(ICrossbow, "Crossbow", CatWeapon, 95, "Slow to load, hits hard at range.").Weapon = &Weapon{Dmg: 19, Reach: 190, Speed: 0.6, Knock: 120, Held: HStaff, Style: "Crossbow", Ranged: true}
	d(IHammerWar, "War hammer", CatWeapon, 110, "Crushes armour. Big knockback.").Weapon = &Weapon{Dmg: 20, Reach: 28, Speed: 0.75, Knock: 280, Held: HHammer, Style: "War hammer"}
	d(IWand, "Willow wand", CatWeapon, 60, "Spells cost much less; weak in melee.").Weapon = &Weapon{Dmg: 5, Reach: 22, Speed: 1.3, Knock: 40, Held: HBook, Style: "Wand"}
	// the seven relics (see the world history for their stories)
	rel := func(id ItemID, name string, slot EquipSlot, armour float64, desc string, look func(l *Look)) *ItemDef {
		Items[id] = &ItemDef{Name: name, Cat: CatQuest, Price: 0, Slot: slot, Armour: armour, Desc: desc, Look: look}
		mine = append(mine, id)
		return Items[id]
	}
	rel(IRelicEmber, "The Emberspindle", SlotNone, 0, "A sword spun from the thread of flame. Relic.", nil).Weapon = &Weapon{Dmg: 38, Reach: 32, Speed: 1.05, Knock: 180, Held: HSword, Style: "Relic blade"}
	Items[IRelicEmber].Cat = CatWeapon
	rel(IRelicLantern, "The Rimelight Lantern", SlotOff, 6, "Blue glass holding a winter night. Lights the dark; stills what it touches. Relic.", func(l *Look) { l.Shield, l.ShieldC = true, 0x80c8f0 })
	rel(IRelicHarp, "The Galeharp", SlotNeck, 2, "Strung with braided air. Your feet are light while you carry it (+20% speed). Relic.", nil)
	rel(IRelicCrown, "The Rootcrown", SlotHead, 15, "Living rock grown in a night. The earth shields you. Relic.", func(l *Look) { l.Hat, l.HatC = HatCirclet, 0x8a7a5a })
	rel(IRelicEye, "The Stormglass Eye", SlotNeck, 0, "Through it you see the true flow of magic: Insight never lies. Relic.", nil)
	rel(IRelicVeil, "The Dawnveil", SlotCloak, 8, "Woven from the first light. Corruption burns away from its hem (half damage from the Hollowing). Relic.", func(l *Look) { l.Cape, l.CapeC = true, 0xfff0c0 })
	rel(IRelicLoom, "The Hollow Loom", SlotRing, 0, "A black shuttle that unpicks threads. Your spells bite deeper, but it hungers (-20 max health). Relic.", nil)
	d(IRelicShard, "Relic shard", CatQuest, 0, "A fragment of something very old, warm to the touch. Three might be made whole at an anvil.")
	for _, k := range []struct {
		id    ItemID
		name  string
		price int
		desc  string
	}{
		{IChairKit, "Chair kit", 12, "A chair in pieces. Use it in your home to set it up."},
		{ITableKit, "Table kit", 18, "A round table, flat-packed. Use it in your home."},
		{IBedKit, "Bed kit", 40, "Frame, straw mattress and a blanket. Use it in your home: you can sleep in your own bed."},
		{IChestKit, "Chest kit", 30, "A lockable chest. Use it in your home to store things."},
		{IRugKit, "Rug kit", 14, "A red wool rug. Use it in your home."},
		{ILampKit, "Lamp kit", 16, "An iron lamp with a candle. Use it in your home."},
		{IShelfKit, "Shelf kit", 12, "A wall shelf. Use it in your home."},
		{IBookcaseKit, "Bookcase kit", 30, "A bookcase with a few books. Use it in your home; you can read from it."},
		{IStoolKit, "Stool kit", 6, "A three-legged stool in a kit. Set it up in your home and sit on it."},
		{IPlantKit, "Potted plant", 8, "A herb in a clay pot, in a kit. Set it out in your home as one of its furnishings."},
	} {
		d(k.id, k.name, CatMisc, k.price, k.desc)
	}
	initArtifacts(d)
	d(IBloomSteel, "Bloom steel", CatMaterial, 120, "A lump of fine old steel from some forgotten smith's bloomery, bright under the rust; found in old caches. A smith can forge a bloomsteel blade from it with two iron ingots and wood.")
	d(IBloomBlade, "Bloomsteel blade", CatWeapon, 400, "Forged from old bloom steel: light and quick, and it keeps its edge four times as long as common iron.").Weapon = &Weapon{Dmg: 28, Reach: 32, Speed: 1.15, Knock: 150, Held: HSword, Style: "Sword"}
	d(IIronArm, "Iron arm", CatMisc, 160, "A forged arm with jointed fingers, strapped at the shoulder. Replaces a lost arm (use it).")
	for _, id := range mine {
		Items[id].Icon = paintGearIcon(id)
		if ov := iconOverride(id); ov != nil {
			Items[id].Icon = ov
		}
	}
}

// ArmourValue sums worn armour.
func (p *PlayerData) ArmourValue() float64 {
	t := naturalArmour(p.Race)
	for _, id := range p.Equip {
		if id != INone && Items[id] != nil {
			t += Items[id].Armour
		}
	}
	return t
}

// EffectiveLook is the base appearance with equipment applied.
func (p *PlayerData) EffectiveLook() Look {
	l := p.Look
	l.Race = p.Race
	for _, id := range p.Equip {
		if id != INone && Items[id] != nil && Items[id].Look != nil {
			Items[id].Look(&l)
		}
	}
	if p.Weapon != INone && Items[p.Weapon] != nil && Items[p.Weapon].Weapon != nil {
		wp := Items[p.Weapon].Weapon
		l.Weapon = wp.Held
		l.BigWeapon = wp.Style == "Greatsword" || wp.Style == "War hammer"
	} else {
		l.Weapon = HNone
	}
	l.Bandage = p.Injury.Head > 0
	l.NoArmL = p.Injury.LostArmL && !p.Prosthetic
	l.NoArmR = p.Injury.LostArmR && !p.Prosthetic
	l.IronArmL = p.Injury.LostArmL && p.Prosthetic
	l.IronArmR = p.Injury.LostArmR && p.Prosthetic
	return l
}

// RefreshLook repaints the player's sprite sheet if their equipment or
// condition changed how they look.
func (w *World) RefreshLook(a *Actor) {
	if a.P == nil {
		return
	}
	l := a.P.EffectiveLook()
	if a.Sheet == nil || a.Sheet.Look != l {
		a.Sheet = NewSheet(l)
	}
}

// Equip wears an item in its slot (or takes it off if it's already worn).
func (w *World) Equip(a *Actor, id ItemID) string {
	it := Items[id]
	if it == nil || it.Slot == SlotNone || a.Inv.Count(id) == 0 {
		return ""
	}
	p := a.P
	if p.Equip[it.Slot] == id {
		p.Equip[it.Slot] = INone
		w.RefreshLook(a)
		return "Took off " + it.Name
	}
	p.Equip[it.Slot] = id
	w.RefreshLook(a)
	w.Sound("pickup", a)
	return "Wearing " + it.Name
}

func paintGearIcon(id ItemID) *Img {
	m := e.NewImage(16, 16)
	steel := e.Hex(0xb8c2cc)
	leather := e.Hex(0x8a5a32)
	switch id {
	case ILeatherCap:
		m.FillEllipse(3, 4, 10, 9, leather)
		m.FillRect(2, 10, 12, 2, e.Shade(leather, 0.8))
	case IIronHelm:
		m.FillEllipse(3, 2, 10, 11, steel)
		m.FillRect(3, 8, 10, 5, steel)
		m.FillRect(5, 8, 6, 2, e.Hex(0x2a2a34))
		m.FillRect(7, 8, 2, 5, e.Shade(steel, 0.7))
	case IHoodItem:
		m.FillEllipse(2, 2, 12, 13, e.Hex(0x4a5a3a))
		m.FillEllipse(5, 6, 6, 7, e.Hex(0x1a1a14))
	case ICirclet:
		m.FillEllipse(2, 5, 12, 6, e.Hex(0xd8d8e0))
		m.FillEllipse(4, 6, 8, 4, 0)
		m.FillRect(7, 4, 2, 2, e.Hex(0x4a90e0))
	case ILeatherJerkin, IChainShirt, IPlateArmour:
		c := leather
		if id != ILeatherJerkin {
			c = steel
		}
		m.FillRect(4, 3, 8, 11, c)
		m.FillRect(1, 3, 3, 6, c)
		m.FillRect(12, 3, 3, 6, c)
		m.FillRect(6, 3, 4, 2, e.Hex(0x2a2018))
		if id == IChainShirt {
			for y := 5; y < 14; y += 2 {
				for x := 4; x < 12; x += 2 {
					m.Set(x, y, e.Shade(c, 0.7))
				}
			}
		}
		if id == IPlateArmour {
			m.VLine(8, 5, 13, e.Lighten(c, 0.3))
		}
	case ITravelCloak, IWardenCloak:
		c := e.Hex(0x6a4a2e)
		if id == IWardenCloak {
			c = e.Hex(0x2a4a8a)
		}
		for y := 2; y < 15; y++ {
			w := 6 + y/2
			m.FillRect(8-w/2, y, w, 1, c)
		}
		m.FillRect(6, 2, 4, 2, e.Hex(0xe8c848))
	case IWoodShield, IIronShield:
		c := leather
		if id == IIronShield {
			c = steel
		}
		m.FillRect(3, 2, 10, 8, c)
		m.FillEllipse(3, 6, 10, 9, c)
		m.FillRect(7, 3, 2, 9, e.Hex(0xe8c848))
	case IBoots:
		m.FillRect(3, 4, 4, 9, e.Hex(0x3a2418))
		m.FillRect(3, 11, 6, 3, e.Hex(0x3a2418))
		m.FillRect(9, 4, 4, 9, e.Hex(0x4a3020))
		m.FillRect(9, 11, 6, 3, e.Hex(0x4a3020))
	case IAmulet:
		m.Line(3, 2, 8, 9, e.Hex(0x8a7a6a))
		m.Line(13, 2, 8, 9, e.Hex(0x8a7a6a))
		m.FillEllipse(5, 8, 6, 7, e.Hex(0xe8e0d0))
	case ISilverRing:
		m.FillEllipse(3, 4, 10, 10, e.Hex(0xd8d8e0))
		m.FillEllipse(5, 6, 6, 6, 0)
		m.FillRect(6, 2, 4, 3, e.Hex(0x80d0ff))
	case IWater:
		m.FillEllipse(3, 5, 10, 10, e.Hex(0x9a7048))
		m.FillRect(6, 2, 4, 4, e.Hex(0x6a4428))
		m.FillEllipse(5, 8, 6, 5, e.Hex(0x6ab0e8))
	case IRope:
		for i := 0; i < 3; i++ {
			m.FillEllipse(2+i, 3+i*2, 12-i*2, 9-i, e.Hex(0xc8a060))
			m.FillEllipse(4+i, 5+i*2, 8-i*2, 5-i, 0)
		}
	case IBandage:
		m.FillRect(2, 5, 12, 6, e.Hex(0xf0ece0))
		m.FillRect(6, 5, 4, 6, e.Hex(0xd04040))
	case ICradleKit:
		paintCradleKitIcon(m)
	case IChairKit, ITableKit, IBedKit, IChestKit, IRugKit, ILampKit, IShelfKit, IBookcaseKit, IStoolKit, IPlantKit:
		wood := e.Hex(0xb07a44)
		m.FillRect(2, 5, 12, 9, wood)
		m.FillRect(2, 5, 12, 1, e.Lighten(wood, 0.25))
		m.FillRect(2, 9, 12, 1, e.Shade(wood, 0.7))
		m.FillRect(7, 3, 2, 3, e.Hex(0xd8c8a0))
		tag := map[ItemID]uint32{IChairKit: 0x8a5a36, ITableKit: 0xc89464, IBedKit: 0x7a5aa8, IChestKit: 0x6a4a2a, IRugKit: 0xa83c3c, ILampKit: 0xffc070, IShelfKit: 0x9a7a5a, IBookcaseKit: 0x3c6eb8, IStoolKit: 0xb08a5a, IPlantKit: 0x4aa84a}[id]
		m.FillRect(10, 10, 3, 3, e.Hex(tag))
	case IDominionCoin, IPotsherd, IOldBones, IBurntScroll, IWatchBadge, ISealRing, IDominionMask:
		paintArtifactIcon(id, m)
	case IBloomSteel:
		// a rough lump, rust-brown, the steel showing bright where it's broken
		m.FillEllipse(3, 5, 10, 7, e.Hex(0x6a4a3a))
		m.FillEllipse(4, 5, 7, 5, e.Hex(0x8a6a52))
		m.FillEllipse(6, 6, 4, 3, e.Hex(0xb8c0c8))
		m.Set(7, 7, e.Hex(0xf0f4f8))
	case IBloomBlade:
		m.Line(3, 13, 12, 3, e.Hex(0xe0e4e8))
		m.Line(4, 13, 13, 3, e.Hex(0x9aa4ae))
		m.FillRect(2, 12, 4, 2, e.Hex(0x6a4a2a))
	case IRelicShard:
		m.FillRect(5, 3, 6, 10, e.Hex(0xe8c060))
		m.FillRect(6, 4, 3, 7, e.Hex(0xfff0a0))
		m.Set(10, 2, e.Hex(0xfff0a0))
		m.Set(4, 13, e.Hex(0xa07830))
	case IIronArm:
		m.ThickLine(3, 3, 9, 10, 3, e.Hex(0x8a929c))
		m.FillRect(9, 9, 4, 4, e.Hex(0xb8c2cc))
		m.FillRect(12, 12, 2, 2, e.Hex(0x6a7078))
		m.FillRect(2, 2, 3, 3, e.Hex(0x7a5232))
	case IBow, ICrossbow:
		m.Line(4, 2, 12, 14, e.Hex(0xe0e0e0))
		for i := 0; i < 12; i++ {
			x := 4 + i*8/12 - 3 + abs(6-i)/2
			m.Set(x, 2+i, e.Hex(0x8a5a32))
			m.Set(x+1, 2+i, e.Hex(0x8a5a32))
		}
		if id == ICrossbow {
			m.FillRect(2, 7, 12, 2, e.Hex(0x6a4428))
		}
	case IHammerWar:
		m.Line(4, 14, 10, 4, e.Hex(0x8a5a32))
		m.FillRect(7, 1, 7, 5, steel)
	case IWand:
		m.Line(3, 14, 12, 3, e.Hex(0xb08860))
		m.FillRect(11, 1, 3, 3, e.Hex(0xa0f0c0))
	case IRelicEmber:
		m.Line(3, 13, 12, 2, e.Hex(0xff9a30))
		m.Line(4, 13, 13, 3, e.Hex(0xffe060))
		m.FillRect(2, 11, 4, 4, e.Hex(0xd8b048))
	case IRelicLantern:
		m.FillRect(5, 4, 6, 9, e.Hex(0x80c8f0))
		m.FillRect(4, 3, 8, 1, e.Hex(0x3a3a44))
		m.FillRect(4, 13, 8, 1, e.Hex(0x3a3a44))
		m.FillRect(7, 6, 2, 4, e.Hex(0xe0f8ff))
	case IRelicHarp:
		m.Line(4, 13, 4, 3, e.Hex(0xd8b048))
		m.Line(4, 3, 12, 8, e.Hex(0xd8b048))
		for x := 5; x < 12; x += 2 {
			m.VLine(x, 4+(x-4)/2, 13, e.Hex(0xc0f0ff))
		}
	case IRelicCrown:
		m.FillRect(2, 8, 12, 5, e.Hex(0x8a7a5a))
		for x := 2; x < 14; x += 4 {
			m.FillRect(x, 4, 2, 4, e.Hex(0x8a7a5a))
		}
		m.Set(7, 10, e.Hex(0x6ad06a))
	case IRelicEye:
		m.FillCircle(8, 8, 6, e.Hex(0x7a8aa8))
		m.FillCircle(8, 8, 4, e.Hex(0xc0e0ff))
		m.FillCircle(8, 8, 2, e.Hex(0x3050c0))
		m.Set(6, 6, e.Hex(0xffffff))
	case IRelicVeil:
		for y := 2; y < 15; y++ {
			m.FillRect(8-(3+y/3), y, 2*(3+y/3), 1, e.Hex(0xfff0c0))
		}
		m.FillRect(6, 2, 4, 2, e.Hex(0xf0c848))
	case IRelicLoom:
		m.FillEllipse(3, 6, 10, 5, e.Hex(0x1a1420))
		m.Line(2, 8, 14, 8, e.Hex(0xa060ff))
	}
	m.Outline(cOutline)
	return m
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// StarterKit gives a new character their background's clothes and a flask.
func (w *World) StarterKit(a *Actor) {
	pd := a.P
	if pd.Background == 1 {
		a.Inv.Add(ILeatherJerkin, 1)
		a.Inv.Add(IWoodShield, 1)
		pd.Equip[SlotBody] = ILeatherJerkin
		pd.Equip[SlotOff] = IWoodShield
	}
	a.Inv.Add(IWater, 1)
	a.Inv.Add(IRope, 1)
	pd.Hotbar[3] = IWater
	w.RefreshLook(a)
}
