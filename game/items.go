package game

import (
	"math"
	"sort"

	e "github.com/b-neless/7ds/engine"
)

type ItemID int

const (
	INone ItemID = iota
	IBread
	IStew
	IAle
	IFish
	IApple
	ICarrot
	ICabbage
	IWheat
	IFlour
	IHerb
	IPotion
	IFirewood
	IWood
	IStone
	ICopperOre
	IIronOre
	IIronIngot
	ICrystal
	ISword
	IAxe
	IPickaxe
	IHammer
	IStaff
	ISpear
	IBook
	ILute
	ISeeds
	ITorch
	IPelt
	IFang
	IShard
	IFlowers
	ILetter
	IPie
	IMilk
	IHoney
	IRing
	IGreatsword
	IDagger
	ILeatherCap
	IIronHelm
	IHoodItem
	ICirclet
	ILeatherJerkin
	IChainShirt
	IPlateArmour
	ITravelCloak
	IWardenCloak
	IWoodShield
	IIronShield
	IBoots
	IAmulet
	ISilverRing
	IWater
	IRope
	IBandage
	IBow
	ICrossbow
	IHammerWar
	IWand
	IRelicEmber
	IRelicLantern
	IRelicHarp
	IRelicCrown
	IRelicEye
	IRelicVeil
	IRelicLoom
	IIronArm
	IRelicShard
	IChairKit
	ITableKit
	IBedKit
	IChestKit
	IRugKit
	ILampKit
	IShelfKit
	IBookcaseKit
	IStoolKit
	IPlantKit
	IBloomSteel
	IBloomBlade
	IDominionCoin
	IPotsherd
	IOldBones
	IBurntScroll
	IWatchBadge
	ISealRing
	IDominionMask
	IPerch
	IPike
	IEel
	ISalmon
	IMushroom
	IBerries
	IRamsons
	IHazelnuts
	IForagerStew
	ISalmonPie
	IHazelCake
	IEgg
	IOmelette
	IRabbitMeat
	IVenison
	IDeerHide
	IRabbitStew
	IRoastVenison
	ISweetPlait
	IHerbBread
	ISmokedEel
	IPottage
	IHarvestBake
	IBramblePudding
	IChowder
	IWardrobeKit
	IBoarMeat
	ITusk
	IRoastBoar
	ILockpick
	IBugNet
	IBugCabbageWhite
	IBugRedAdmiral
	IBugBumblebee
	IBugLadybird
	IBugDamselfly
	IBugStagBeetle
	IBugMoth
	IBugGlowWorm
	ISnare
	IBeehiveKit
	ISeedPumpkin
	ISeedStrawberry
	ISeedBean
	IPumpkin
	IStrawberry
	IBeans
	IPumpkinPie
	IStrawberryTart
	IBeanBroth
	IStoveKit
	ITreasureMap
	IStrawberryJam
	IBrambleJam
	IAppleButter
	IPickledBeans
	IPumpkinChutney
	IMead
	ICider
	ICrockKit
	IBrewBarrelKit
	ILostRing
	ILegendPike
	IBedroll
	ICheese
	IScarecrow
	IGrilledFish
	IRoastRabbit
	IFishTrap
	IWashstandKit
	IBathtubKit
	IBurbot
	ISpoiled
	IFleece
	IWorm
	IRoach
	IBream
	ITench
	ICarp
	IChub
	IGudgeon
	IMinnow
	IGrayling
	ISturgeon
	ICrayfish
	IChar
	IGlimmerdace
	IBogjaw
	IFriedFish
	ICrayfishTails
	IGrub
	IBreadPaste
	IFly
	IBaitTin
	IHooks
	IRodHazel
	IRodAsh
	ILandingNet
	IKeepnet
	ISpade
	IPondStakes
	IFishTubKit
	IHorseshoe
	IOldKnife
	IHurdle
	IPalisade
	IGateKit
	ITrough
	IHutch
	ILiveTrap
	IFullTrap
	IParkSign
	IHayeNet
	ILedAnimal
	IFeedBin
	ITrainingPost
	IEmberTreatise
	IRailFence
	IPlankFence
	IPicketFence
	IStoneWall
	IIronRailing
	INestBox
	IBirdSeed
	IBirdTable
	IHangingFeeder
	IBirdBath
	ISaddle
	IBridle
	ISaddlebags
	IPackSaddle
	IEmptyFlask
	IRiverWater
	IReed
	IFibre
	IFlint
	IStoneAxe
	ILeanTo
	IAppleJuice
	IHerbTea
	IGruit
	IBrambleWine
	IFineMead
	IFineWine
	IWine
	IBeer
	IYarn
	ICloth
	INeedle
	ILoomKit
	IWoolBlanket
	IWoolTunic
	IWoolCloak
	IBenchKit
	IDeskKit
	ICrateKit
	ICookingPot
	IBasket
	IGauntlet
	IMewsKit
	IStraightBranch
	IWithy
	IPlantFibre
	IBark
	ILeaves
	IDryGrass
	IMoss
	IClay
	IResin
	IFeather
	IShell
	IBone
	ICord
	IStoneHammer
	IStonePick
	IScraper
	IClub
	IWalkStick
	IFishLine
	ITinder
	IStrawMat
	ILeafBed
	IClothBall
	IWovenBall
	IWoodToy
	IFlowerCrown
	IBracelet
	INecklace
	IFlute
	IFeedBundle
	IBrush
	IWoodCup
	IWoodBowl
	ILeafWrap
	ILargeBasket
	IPouch
	ISplint
	IWoodShovel
	IWorkbenchKit
	IFireRingKit
	ITentKit
	IRainCoverKit
	ISpit
	IDryRackKit
	IReedMat
	ISignKit
	ICairnKit
	IRaftKit
	IBundle
	IBarkBox
	IDriedFish
	IJerky
	IBroom
	IManure
	IKeepsake
	IGoldCoin
	IJournal
	IPracticeSword
	IArrow
	ISalt
	ISpice
	IIronmongery
	ISinew        // (handcraft.go)
	IAntler       // a shed antler
	ICarving      // a little wooden animal (prefs_more.go)
	IQuarterstaff // for the staff bout (tourney_more.go)
	IHoe          // weeds.go
	IShears       // shears.go
	ITiltLance    // tilt.go
	ICradleKit    // cradle.go
	IRagDoll      // family_time.go: toys
	ISpinTop
	IToyBall
	IToyCart
	IFlatbread // staples.go: each country's everyday food
	IOatcakes
	ISmokedFish
	IEelStew
	IPlantainCake
	IRootBake
	IBirdCage // a wicker cage for a songbird (birdcage.go)
	IAviary
	IBucket // a wooden bucket (water_vessels.go)
	IBucketWater
	IBucketRiver
	IWaterJar
	IJarWater
	IJarRiver
	IWaterButt
	NumItems
)

type ItemCat int

const (
	CatFood ItemCat = iota
	CatMaterial
	CatWeapon
	CatTool
	CatMisc
	CatQuest
)

var CatNames = []string{"Food", "Materials", "Weapons", "Tools", "Misc", "Quest"}

type Weapon struct {
	Dmg, Reach, Speed, Knock float64
	Held                     Held
	Style                    string
	Ranged                   bool
}

type ItemDef struct {
	Name   string
	Cat    ItemCat
	Price  int
	Food   float64
	Heal   float64
	Mana   float64
	Drink  float64 // restores thirst
	Slot   EquipSlot
	Armour float64
	Look   func(l *Look) // how the item changes the wearer's sprite
	Custom bool
	Held   Held
	Desc   string
	Weapon *Weapon
	Icon   *Img
}

// Items: the built-in items, then (from InvSlot0) the slots that people's
// own inventions take (inventions.go). The slots sit far past the built-in
// items so adding items to the list never moves them.
var Items = make([]*ItemDef, InvSlot0+InvSlots)

const (
	InvSlot0 ItemID = 2000
	InvSlots        = 96
)

// itemOK: a real item id.
func itemOK(id ItemID) bool { return id > INone && int(id) < len(Items) && Items[id] != nil }

func init() {
	def := func(id ItemID, name string, cat ItemCat, price int, desc string) *ItemDef {
		d := &ItemDef{Name: name, Cat: cat, Price: price, Desc: desc}
		Items[id] = d
		return d
	}
	def(IBread, "Bread loaf", CatFood, 4, "Hettie's crusty loaf. Restores hunger.").Food = 35
	Items[IBread].Held = HBread
	def(IStew, "Hearty stew", CatFood, 9, "Thick stew from the Kettle's kitchen.").Food = 60
	Items[IStew].Held = HBowl
	Items[IStew].Heal = 15
	Items[IStew].Drink = 15
	def(IAle, "Mug of ale", CatFood, 5, "Foamy and dark. Lifts the mood.").Food = 8
	Items[IAle].Held = HMug
	Items[IAle].Drink = 30
	def(IFish, "River trout", CatFood, 6, "Fresh from the Wend. Better cooked.").Food = 15
	Items[IFish].Held = HFish
	def(IApple, "Apple", CatFood, 2, "Crisp, from the orchard. Eat it for a little hunger and a little thirst; bake it into pies, or feed it to a horse to win her over.").Food = 12
	Items[IApple].Drink = 6
	def(ICarrot, "Carrot", CatFood, 2, "From the fields or your own garden. A small meal raw; better in a stew at the stove.").Food = 10
	def(ICabbage, "Cabbage", CatFood, 3, "A whole head. Fills you a little raw; goes into stews and soups at the stove.").Food = 14
	def(IWheat, "Wheat sheaf", CatMaterial, 3, "Cut and bound. Twist it into rope and bandages at the workbench, feed it to a horse, or sell it.")
	def(IFlour, "Sack of flour", CatMaterial, 5, "Ground wheat. Bake it into bread and pies at an oven; nothing to eat on its own.")
	def(IHerb, "Silverleaf herb", CatMaterial, 4, "A medicinal herb. Heals a little when eaten.").Heal = 10
	def(IPotion, "Healing draught", CatFood, 18, "Restores a good deal of health.").Heal = 60
	def(IFirewood, "Firewood", CatMaterial, 2, "Split logs for hearths and forges.")
	def(IWood, "Timber", CatMaterial, 3, "Raw timber from a felled tree.")
	def(IStone, "Stone", CatMaterial, 1, "Rough-cut stone. Goes into building work and hand tools like the stone hammer.")
	def(ICopperOre, "Copper ore", CatMaterial, 5, "Greenish ore from the mine's copper seams. Worked into rings at the workbench; with a glimmer crystal, a silver ring.")
	def(IIronOre, "Iron ore", CatMaterial, 8, "Heavy, rust-flecked ore from the mine. Smelt two with firewood at the furnace for an iron ingot.")
	def(IIronIngot, "Iron ingot", CatMaterial, 16, "Smelted iron, ready for the anvil.")
	def(ICrystal, "Glimmer crystal", CatMaterial, 30, "Hums faintly with stored magic. Restores mana.").Mana = 40
	def(ISword, "Arming sword", CatWeapon, 60, "Balanced and quick. Three-hit combo.").Weapon = &Weapon{Dmg: 14, Reach: 30, Speed: 1, Knock: 120, Held: HSword, Style: "Sword"}
	def(IAxe, "Woodsman's axe", CatTool, 35, "Fells trees. Heavy, slow swings.").Weapon = &Weapon{Dmg: 17, Reach: 26, Speed: 0.8, Knock: 160, Held: HAxe, Style: "Axe"}
	def(IPickaxe, "Pickaxe", CatTool, 35, "Breaks rock and ore: mine seams in the mine, clear boulders, dig. A heavy, slow weapon in a pinch.").Weapon = &Weapon{Dmg: 12, Reach: 26, Speed: 0.85, Knock: 120, Held: HPick, Style: "Pick"}
	def(IHammer, "Smith's hammer", CatTool, 30, "For building work on a site and for mending buildings with timber; made at the anvil. Hits hard and slowly if you must fight with it.").Weapon = &Weapon{Dmg: 15, Reach: 24, Speed: 0.85, Knock: 200, Held: HHammer, Style: "Hammer"}
	def(IStaff, "Ashwood staff", CatWeapon, 45, "Focuses innate magic: spells cost less.").Weapon = &Weapon{Dmg: 9, Reach: 30, Speed: 1.05, Knock: 100, Held: HStaff, Style: "Staff"}
	def(ISpear, "Warden's spear", CatWeapon, 55, "The Wardens' weapon: long reach, strong thrusts that keep an enemy at bay. Too long for close work.").Weapon = &Weapon{Dmg: 13, Reach: 40, Speed: 0.95, Knock: 140, Held: HSpear, Style: "Spear"}
	def(IGreatsword, "Greatsword", CatWeapon, 120, "Huge and slow: each swing takes time and stamina, but lands like a falling tree and knocks people back.").Weapon = &Weapon{Dmg: 24, Reach: 36, Speed: 0.7, Knock: 240, Held: HSword, Style: "Greatsword"}
	def(IDagger, "Dagger", CatWeapon, 25, "Very fast and short: quick cuts close in. Little use against a spear's reach.").Weapon = &Weapon{Dmg: 8, Reach: 20, Speed: 1.5, Knock: 60, Held: HSword, Style: "Dagger"}
	def(IBook, "Old book", CatMisc, 12, "Worn pages. Reading it teaches a little.")
	def(ILute, "Lute", CatMisc, 40, "A travelling bard's companion.")
	def(ISeeds, "Vegetable seeds", CatMisc, 2, "Sow on the village allotment or in your own garden (use from the hotbar facing the soil). Grows carrots or cabbages.")
	def(ITorch, "Torch", CatTool, 3, "Carried, it lights the dark around you underground, in the mine and the barrows. Use it to hold it up.")
	def(IPelt, "Wolf pelt", CatMaterial, 10, "Thick grey fur from a wolf. Makes leather caps, jerkins, boots and cloaks at the workbench; town markets buy furs.")
	def(IFang, "Wolf fang", CatMaterial, 6, "Sharp, and some say lucky. Threads onto a necklace; a hunter's trophy, worth a little at the market.")
	def(IShard, "Hollow shard", CatQuest, 0, "A splinter of violet crystal, cold and wrong.")
	def(IFlowers, "Wildflowers", CatMisc, 2, "A small bouquet. Many people like these.")
	def(ILetter, "Sealed letter", CatQuest, 0, "A letter of introduction to the Wardens.")
	def(IPie, "Berry pie", CatFood, 12, "Berries baked in a crust. A good meal that fills you well, and a gift most people are glad of.").Food = 45
	def(IMilk, "Milk", CatFood, 3, "From the goats. Drink it for thirst and a little hunger; it turns sour within days, so don't keep it.").Food = 10
	Items[IMilk].Drink = 35
	def(IHoney, "Honey jar", CatFood, 8, "From the hives. Goes into pies, hazel cakes and bramble wine, and is a gift most people love.").Food = 20
	def(IRing, "Copper ring", CatMisc, 25, "A simple band. Wear it, or give it: a ring means a great deal between people who care for each other.")
	for id := ItemID(1); id < NumItems; id++ {
		if Items[id] != nil {
			Items[id].Icon = paintIcon(id)
			if ov := iconOverride(id); ov != nil {
				Items[id].Icon = ov
			}
		}
	}
	initGear()
}

// finishItems paints icons for items defined in files whose init runs
// after this one's (Go runs init functions file by file, in name order).
func finishItems(ids ...ItemID) {
	for _, id := range ids {
		if Items[id] != nil && Items[id].Icon == nil {
			Items[id].Icon = paintIcon(id)
			if ov := iconOverride(id); ov != nil {
				Items[id].Icon = ov
			}
		}
	}
}

func paintIcon(id ItemID) *Img {
	m := e.NewImage(16, 16)
	switch id {
	case ICradleKit:
		paintCradleKitIcon(m) // cradle.go
	case IBucket, IBucketWater, IBucketRiver, IWaterJar, IJarWater, IJarRiver, IWaterButt:
		paintWaterVesselIcon(m, id) // water_vessels.go
	case IBirdCage, IAviary:
		paintCageIcon(m, id) // birdcage.go
	case IRagDoll, ISpinTop, IToyBall, IToyCart:
		paintToyIcon(m, id) // family_time.go
	case IFlatbread, IOatcakes, ISmokedFish, IEelStew, IPlantainCake, IRootBake:
		paintStapleIcon(m, id) // staples.go
	case IBread:
		m.FillEllipse(1, 5, 14, 9, e.Hex(0xc8883a))
		m.FillEllipse(3, 5, 10, 4, e.Hex(0xe0a858))
		m.Line(5, 7, 6, 9, e.Hex(0x9a6a2a))
		m.Line(9, 7, 10, 9, e.Hex(0x9a6a2a))
	case IPie:
		m.FillEllipse(1, 6, 14, 8, e.Hex(0xc8883a))
		m.FillEllipse(3, 6, 10, 5, e.Hex(0x7a3a8a))
	case IStew:
		m.FillEllipse(1, 7, 14, 8, e.Hex(0x8a6a4a))
		m.FillEllipse(2, 5, 12, 5, e.Hex(0xc0703a))
		m.Set(5, 6, e.Hex(0xe0a040))
		m.Set(9, 7, e.Hex(0x6ab04a))
	case IAle:
		m.FillRect(4, 4, 8, 11, e.Hex(0x9a7048))
		m.FillRect(4, 2, 8, 3, e.Hex(0xfff8e0))
		m.FillRect(12, 6, 2, 6, e.Hex(0x9a7048))
	case IMilk:
		m.FillRect(5, 4, 6, 11, e.Hex(0xf4f4f0))
		m.FillRect(6, 2, 4, 2, e.Hex(0xb08a5a))
	case IHoney:
		m.FillRect(4, 5, 8, 10, e.Hex(0xe8a820))
		m.FillRect(4, 3, 8, 2, e.Hex(0xc8a070))
	case IFish:
		m.FillEllipse(1, 5, 11, 6, e.Hex(0x8aa8c8))
		m.FillRect(11, 5, 4, 6, e.Hex(0x6a88a8))
		m.Set(3, 7, cOutline)
	case IApple:
		m.FillCircle(8, 9, 5, e.Hex(0xd8342a))
		m.Set(6, 7, e.Hex(0xff9a8a))
		m.Line(8, 3, 9, 5, e.Hex(0x6a4428))
		m.Set(10, 3, e.Hex(0x5ab04a))
	case ICarrot:
		m.Line(4, 12, 11, 5, e.Hex(0xe87a2a))
		m.Line(5, 12, 12, 5, e.Hex(0xe87a2a))
		m.Line(4, 11, 10, 5, e.Hex(0xe87a2a))
		m.Line(12, 4, 14, 1, e.Hex(0x5ab04a))
		m.Line(12, 4, 11, 1, e.Hex(0x5ab04a))
	case ICabbage:
		blobShade(m, 8, 9, 6, 5, [4]uint32{e.Hex(0x3a7a3a), e.Hex(0x5aa04a), e.Hex(0x8ac86a), e.Hex(0xb0e090)}, 3)
	case IWheat, ISeeds:
		for i := 0; i < 4; i++ {
			m.Line(5+i*2, 14, 6+i*2, 3, e.Hex(0xc8a848))
			m.FillRect(5+i*2, 2, 2, 4, e.Hex(0xe8c858))
		}
		if id == ISeeds {
			m.Clear(0)
			m.FillEllipse(3, 4, 10, 11, e.Hex(0xd8c08a))
			for i := 0; i < 5; i++ {
				m.Set(5+i*1, 8+i%2*2, e.Hex(0x6a4428))
			}
		}
	case IFlour:
		m.FillEllipse(2, 4, 12, 11, e.Hex(0xf0ece0))
		m.FillRect(5, 2, 6, 4, e.Hex(0xe0dcd0))
	case IHerb:
		m.Line(8, 15, 8, 6, e.Hex(0x3a8a3a))
		m.FillEllipse(3, 4, 6, 4, e.Hex(0x9ad0b0))
		m.FillEllipse(8, 2, 6, 4, e.Hex(0xb0e0c8))
		m.FillEllipse(4, 8, 5, 3, e.Hex(0x9ad0b0))
	case IPotion:
		m.FillCircle(8, 10, 5, e.Hex(0xd04a6a))
		m.FillRect(6, 2, 4, 4, e.Hex(0xa8d0e0))
		m.FillRect(6, 1, 4, 2, e.Hex(0x8a5a32))
		m.Set(6, 8, e.Hex(0xffb0c0))
	case IFirewood, IWood:
		for i := 0; i < 3; i++ {
			y := 4 + i*4
			m.FillRect(2, y, 12, 3, e.Hex(0x8a5a32))
			m.FillRect(12, y, 2, 3, e.Hex(0xd8b080))
		}
	case IStone:
		blobShade(m, 8, 9, 6, 5, [4]uint32{e.Hex(0x6a6460), e.Hex(0x8a847c), e.Hex(0xa49c94), e.Hex(0xc8c0b8)}, 2)
	case ICopperOre, IIronOre, ICrystal:
		blobShade(m, 8, 9, 6, 5, [4]uint32{e.Hex(0x5a544e), e.Hex(0x7a746c), e.Hex(0x948c84), e.Hex(0xb0a8a0)}, 4)
		oc := map[ItemID]uint32{ICopperOre: 0x4ab08a, IIronOre: 0xc07a4a, ICrystal: 0x8ad0ff}[id]
		if id == ICrystal {
			m.Clear(0)
			m.FillRect(6, 2, 4, 12, e.Hex(oc))
			m.FillRect(3, 6, 3, 8, e.Hex(0x6ab0e8))
			m.FillRect(10, 5, 3, 9, e.Hex(0x6ab0e8))
			m.VLine(7, 3, 12, cWhite)
		} else {
			for _, p := range [][2]int{{5, 7}, {9, 9}, {7, 11}, {10, 6}} {
				m.Set(p[0], p[1], e.Hex(oc))
				m.Set(p[0]+1, p[1], e.Lighten(e.Hex(oc), 0.4))
			}
		}
	case IIronIngot:
		m.FillRect(2, 7, 12, 6, e.Hex(0x8a93a0))
		m.FillRect(4, 5, 8, 3, e.Hex(0xb8c0cc))
	case ISword, IGreatsword, IDagger:
		l := 14.0
		if id == IDagger {
			l = 9
		}
		drawLong(m, HSword, 4, 12, -math.Pi/4)
		_ = l
	case IAxe:
		drawLong(m, HAxe, 4, 13, -math.Pi/4)
	case IPickaxe:
		drawLong(m, HPick, 4, 13, -math.Pi/4)
	case IHammer:
		drawLong(m, HHammer, 4, 13, -math.Pi/4)
	case IStaff:
		drawLong(m, HStaff, 6, 12, -math.Pi/3)
	case ISpear:
		drawLong(m, HSpear, 5, 12, -math.Pi/4)
	case IBook:
		m.FillRect(3, 2, 10, 12, e.Hex(0x7a2a2a))
		m.FillRect(4, 3, 8, 10, e.Hex(0x9a3a3a))
		m.FillRect(12, 3, 1, 10, e.Hex(0xf2ead2))
		m.FillRect(6, 5, 4, 2, e.Hex(0xe0c060))
	case ILute:
		m.FillEllipse(2, 6, 9, 9, e.Hex(0xb07a40))
		m.FillCircle(6, 10, 1, e.Hex(0x3a2418))
		m.Line(9, 7, 14, 2, e.Hex(0x6a4428))
	case ITorch:
		m.Line(5, 14, 9, 6, e.Hex(0x8a5a32))
		m.FillCircle(10, 4, 3, e.Hex(0xffb030))
		m.Set(10, 3, e.Hex(0xfff0a0))
	case IPelt:
		m.FillEllipse(2, 3, 12, 11, e.Hex(0x8a8a92))
		m.FillRect(1, 5, 3, 3, e.Hex(0x8a8a92))
		m.FillRect(12, 5, 3, 3, e.Hex(0x8a8a92))
	case IFang:
		m.Line(5, 3, 10, 13, e.Hex(0xf0ece0))
		m.Line(6, 3, 11, 12, e.Hex(0xf0ece0))
		m.Line(7, 3, 11, 11, e.Hex(0xd0ccc0))
	case IShard:
		m.FillRect(7, 1, 3, 14, e.Hex(0x9a4ad0))
		m.Line(4, 6, 7, 2, e.Hex(0xc08af0))
		m.Line(12, 7, 9, 2, e.Hex(0x7a2ab0))
		m.VLine(8, 2, 12, e.Hex(0xe0c0ff))
	case IFlowers:
		m.Line(8, 15, 8, 7, e.Hex(0x3a8a3a))
		m.Line(8, 15, 5, 8, e.Hex(0x3a8a3a))
		m.Line(8, 15, 11, 8, e.Hex(0x3a8a3a))
		m.FillCircle(8, 6, 2, e.Hex(0xe86a9a))
		m.FillCircle(5, 7, 2, e.Hex(0xf0d040))
		m.FillCircle(11, 7, 2, e.Hex(0xa070e0))
	case ILetter:
		m.FillRect(2, 4, 12, 9, e.Hex(0xf4f0e4))
		m.Line(2, 4, 8, 9, e.Hex(0xb0a890))
		m.Line(13, 4, 8, 9, e.Hex(0xb0a890))
		m.FillCircle(8, 9, 1, e.Hex(0xb83c3c))
	case IRing:
		m.FillCircle(8, 9, 5, e.Hex(0xd07a3a))
		m.FillCircle(8, 9, 3, 0)
		m.FillCircle(8, 4, 2, e.Hex(0x4ab0d0))
	default:
		paintExtraIcon(m, id)
	}
	m.Outline(cOutline)
	return m
}

// Inventory is a simple stacking item bag.
type Inventory struct {
	Items map[ItemID]int
}

func NewInv() *Inventory { return &Inventory{Items: map[ItemID]int{}} }

func (v *Inventory) Add(id ItemID, n int) {
	if id == INone || n == 0 {
		return
	}
	v.Items[id] += n
	if v.Items[id] <= 0 {
		delete(v.Items, id)
	}
}

func (v *Inventory) Has(id ItemID, n int) bool { return v.Count(id) >= n }

func (v *Inventory) Take(id ItemID, n int) bool {
	if v.Items[id] < n {
		// a tool of someone's own design does a tool's work (inventions.go)
		if v.Count(id) < n {
			return false
		}
		n -= v.Items[id]
		v.Add(id, -v.Items[id])
		for _, s := range toolVariants[id] {
			k := min(n, v.Items[s])
			v.Add(s, -k)
			n -= k
		}
		return true
	}
	v.Add(id, -n)
	return true
}

func (v *Inventory) Count(id ItemID) int {
	n := v.Items[id]
	for _, s := range toolVariants[id] {
		n += v.Items[s]
	}
	return n
}

// Sorted lists items by category then name.
func (v *Inventory) Sorted(cat int) []ItemID {
	var ids []ItemID
	for id, n := range v.Items {
		if n > 0 && (cat < 0 || int(Items[id].Cat) == cat) {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool {
		a, b := Items[ids[i]], Items[ids[j]]
		if a.Cat != b.Cat {
			return a.Cat < b.Cat
		}
		return a.Name < b.Name
	})
	return ids
}

// FirstFood returns the best food item in the bag.
func (v *Inventory) FirstFood() ItemID {
	best, bv := INone, 0.0
	for id, n := range v.Items {
		if n > 0 && (Items[id].Food > bv || Items[id].Food == bv && bv > 0 && id < best) && id != IAle {
			best, bv = id, Items[id].Food // ties to the lower number: the map's order never decides
		}
	}
	return best
}
