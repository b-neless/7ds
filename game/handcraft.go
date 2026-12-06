package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Making things with your hands. Someone with nothing can still get by,
// a step at a time: pick up what the land leaves lying (hazel shoots at
// the woods' edge, willow withies by the water, wild flax in the open
// meadows, loose bark and broad leaves under the trees, dry grass in
// summer, moss in the damp, clay at the riverbank, resin on the old
// trunks, moulted feathers by the ponds, mussel shells on the sand, old
// bones, fallen timber deep in the wood), twist fibre into cord, bind a
// flint or a stone to a straight branch for an axe, a hammer or a pick,
// knap a scraper, and with those carve cups, bowls, toys and flutes,
// weave baskets and pouches, make hooks, line and a rod, bedding and a
// lean-to, a ball for a game of catch, a crown of flowers or a friendship
// bracelet for someone you like. Bigger work still wants a bench, a forge
// or a loom. Nothing here needs a metal tool to start.

func init() {
	def := func(id ItemID, name string, cat ItemCat, price int, desc string) *ItemDef {
		d := &ItemDef{Name: name, Cat: cat, Price: price, Desc: desc}
		Items[id] = d
		return d
	}
	// materials, as the land gives them
	def(IStraightBranch, "Straight branch", CatMaterial, 1, "A straight hazel shoot, cut at the woods' edge. Hafts for axes and hammers, poles for shelters, walking sticks.")
	def(IWithy, "Willow withies", CatMaterial, 1, "Long, bendy willow shoots from beside the water. Woven into balls and feeders; one makes the spring of a fishing rod.")
	def(IPlantFibre, "Plant fibre", CatMaterial, 1, "Wild flax stems from the open meadows, stripped and combed. Twist three into a cord, or two into fishing line.")
	def(IBark, "Bark", CatMaterial, 1, "Loose bark from under the trees. The inner layer twists into cord; dry, it makes fine tinder.")
	def(ILeaves, "Broad leaves", CatMaterial, 1, "Big green leaves from under the trees. Wrap food in them to keep it, or heap them into bedding.")
	def(IDryGrass, "Dry grass", CatMaterial, 1, "Sun-dried grass from the summer meadows. Tinder, straw mats, stuffing, and feed for a horse in winter.")
	def(IMoss, "Moss", CatMaterial, 1, "Soft moss from damp shady places. Packs a pouch, and lights when it's dry.")
	def(IClay, "Clay", CatMaterial, 1, "Sticky grey clay dug from a riverbank. Seals stone for a bird bath.")
	def(IResin, "Resin", CatMaterial, 1, "Sticky pitch from old trunks. Burns hot: dip a branch in it for a torch.")
	def(IFeather, "Feathers", CatMaterial, 1, "Moulted feathers from the pondside. Thread them on a cord for a necklace.")
	def(IShell, "Shells", CatMaterial, 1, "Mussel shells from the sand. Ground into a fish hook, or strung for a necklace.")
	def(IBone, "Bone", CatMaterial, 1, "A clean bone, from the wild or from game you've taken. Carves into fish hooks.")
	def(ICord, "Fibre cord", CatMaterial, 1, "Twisted fibre cord. Binds a head to a haft, ties a lean-to, and three make a rope.")
	// tools
	def(IStoneHammer, "Stone hammer", CatTool, 5, "A stone lashed to a haft. Equip it to knock things about; keep it on you to make a stone pick, a bird bath and other work that needs pounding.").Weapon = &Weapon{Dmg: 10, Reach: 22, Speed: 0.8, Knock: 170, Held: HHammer, Style: "Hammer"}
	def(IStonePick, "Stone pick", CatTool, 6, "Two flints bound to a haft. Equip it and strike a boulder for stone. It won't touch ore, and blunts fast.").Weapon = &Weapon{Dmg: 7, Reach: 24, Speed: 0.8, Knock: 100, Held: HPick, Style: "Pick"}
	def(IScraper, "Flint scraper", CatTool, 3, "A knapped flint edge. Keep it on you to carve cups, bowls, toys, flutes and hooks, and to make a grooming brush.")
	def(IClub, "Wooden club", CatWeapon, 4, "A knotty length of timber. Equip it: slow, short, and better than your fists.").Weapon = &Weapon{Dmg: 8, Reach: 24, Speed: 0.9, Knock: 150, Held: HHammer, Style: "Hammer"}
	def(IWalkStick, "Walking stick", CatTool, 3, "Carried in your pack, it takes some of the strain out of running: you tire more slowly.")
	def(IWoodShovel, "Wooden shovel", CatTool, 8, "A shovel carved from timber. Use it to dig for worms, or dig a pond or a disturbed spot as you would with a spade. It's slower than iron.")
	// fishing
	def(IFishLine, "Fishing line", CatMaterial, 1, "A fine twisted line. With a withy and a hook it makes a fishing rod.")
	// lighting and fire
	def(ITinder, "Dry fuel bundle", CatMaterial, 1, "A twist of dry grass or moss and bark. Lets you get a fire going even in a downpour, and feeds a campfire a little.")
	// bedding
	def(IStrawMat, "Straw sleeping mat", CatTool, 4, "Use it outdoors to lie out and sleep, as on a bedroll; it's colder. Roll it up again in the morning.")
	def(ILeafBed, "Leaf bedding", CatTool, 1, "Use it outdoors to heap up a bed of leaves for one night's sleep. It's cold, and it's crushed flat by morning.")
	// first aid
	def(ISplint, "Temporary splint", CatFood, 2, "Use it on a hurt arm or leg to bind it straight: the injury eases much faster.")
	// containers
	def(ILargeBasket, "Large woven basket", CatTool, 6, "Carried, it holds more of what you gather: two extra of every wild find you pick, where a small basket gives one.")
	def(IPouch, "Fibre pouch", CatTool, 3, "Kept in your pack, with a little moss in it, it keeps live bait damp and mushrooms, ramsons and berries fresh for longer.")
	def(ILeafWrap, "Leaf wrapping", CatMaterial, 1, "Leaves for wrapping food. Each one you carry saves one piece of fish or meat in your pack from going off overnight.")
	def(IWoodCup, "Wooden cup", CatTool, 3, "Carried, you drink deeper from a river or pond: a fuller drink for the same trip to the water.")
	def(IWoodBowl, "Wooden bowl", CatTool, 3, "A carved bowl to mix in. Keep it on you to knead bread into bait paste by hand.")
	// recreation and ornament
	def(IClothBall, "Cloth ball", CatMisc, 3, "A stuffed cloth ball. With it in your pack, ask someone willing to play catch: it cheers them, and children love it.")
	def(IWovenBall, "Woven ball", CatMisc, 2, "A light ball woven from withies. With it in your pack, ask someone willing to play catch.")
	def(IWoodToy, "Wooden toy", CatMisc, 4, "A little carved horse. Give it to a child and you'll have made their day.")
	def(IBracelet, "Friendship bracelet", CatMisc, 2, "Plaited fibre. Give it to a friend and it means a great deal to them; to someone you barely know, it's just a kind thought.")
	def(IFlute, "Simple flute", CatMisc, 6, "A reed flute. Play it on the Kettle's stage as you would a lute.")
	// animal care
	def(IFeedBundle, "Animal feed bundle", CatMaterial, 2, "Dry grass tied in a bundle. A horse will eat it when there's no grazing.")
	def(IBrush, "Crude grooming brush", CatTool, 3, "Carried, it makes brushing your horse better for her: she bonds with you faster.")
	def(ISinew, "Sinew", CatMaterial, 2, "Tough cord from the back of a deer or boar, dried and split. The best bowstring there is, and the strongest binding for a hafted tool.")
	def(IAntler, "Shed antler", CatMaterial, 3, "A roe buck casts his antlers in late winter, and they lie in the deep woods until the mice gnaw them away. Hard as bone: it carves into fish hooks.")
	finishItems(ISinew, IAntler)
	finishItems(IStraightBranch, IWithy, IPlantFibre, IBark, ILeaves, IDryGrass, IMoss, IClay, IResin, IFeather, IShell, IBone, ICord,
		IStoneHammer, IStonePick, IScraper, IClub, IWalkStick, IWoodShovel, IFishLine, ITinder, IStrawMat, ILeafBed, ISplint,
		ILargeBasket, IPouch, ILeafWrap, IWoodCup, IWoodBowl, IClothBall, IWovenBall, IWoodToy, IBracelet, IFlute, IFeedBundle, IBrush)
	// worn things, defined with the rest of the clothing
	Items[IFlowerCrown] = &ItemDef{Name: "Flower crown", Cat: CatMisc, Price: 3, Slot: SlotHead, Desc: "Wildflowers plaited on a fibre band. Wear it on your head, or give it: most people are charmed.", Look: func(l *Look) { l.Hat, l.HatC = HatCirclet, 0xe8a0c8 }}
	Items[INecklace] = &ItemDef{Name: "Simple necklace", Cat: CatMisc, Price: 4, Slot: SlotNeck, Desc: "Shells, a fang or feathers threaded on a cord. Wear it at your neck, or give it as a present."}
	finishItems(IFlowerCrown, INecklace)

	hand := func(out ItemID, n int, in map[ItemID]int, strikes int) {
		Recipes = append(Recipes, Recipe{out, n, StHand, in, strikes})
	}
	// cordage
	hand(ICord, 1, map[ItemID]int{IPlantFibre: 3}, 1)
	hand(ICord, 1, map[ItemID]int{IFibre: 2}, 1)
	hand(ICord, 1, map[ItemID]int{IBark: 2}, 1)
	hand(IRope, 1, map[ItemID]int{ICord: 3}, 2)
	hand(IFishLine, 1, map[ItemID]int{IPlantFibre: 2}, 1)
	// tools
	hand(IStoneHammer, 1, map[ItemID]int{IStone: 1, IStraightBranch: 1, ICord: 1}, 2)
	hand(IScraper, 1, map[ItemID]int{IFlint: 1}, 2)
	hand(IStonePick, 1, map[ItemID]int{IFlint: 2, IStraightBranch: 1, ICord: 1}, 3)
	hand(IWoodShovel, 1, map[ItemID]int{IWood: 1, ICord: 1}, 3)
	hand(IClub, 1, map[ItemID]int{IWood: 1}, 1)
	hand(IWalkStick, 1, map[ItemID]int{IStraightBranch: 1}, 1)
	// fishing
	hand(IHooks, 2, map[ItemID]int{IBone: 1}, 2)
	hand(IHooks, 1, map[ItemID]int{IShell: 1}, 2)
	hand(IHooks, 3, map[ItemID]int{IAntler: 1}, 3)
	hand(IRodHazel, 1, map[ItemID]int{IWithy: 1, IFishLine: 1, IHooks: 1}, 2)
	hand(IBreadPaste, 3, map[ItemID]int{IBread: 1}, 1)
	// containers and food
	hand(ILargeBasket, 1, map[ItemID]int{IReed: 8, ICord: 2}, 3)
	hand(IPouch, 1, map[ItemID]int{IPlantFibre: 4, ICord: 1}, 2)
	hand(IPouch, 1, map[ItemID]int{ICloth: 1, ICord: 1}, 1)
	hand(ILeafWrap, 2, map[ItemID]int{ILeaves: 3}, 1)
	hand(IWoodCup, 1, map[ItemID]int{IWood: 1}, 2)
	hand(IWoodBowl, 1, map[ItemID]int{IWood: 1}, 2)
	// fire and light
	hand(ITinder, 2, map[ItemID]int{IDryGrass: 3}, 1)
	hand(ITinder, 2, map[ItemID]int{IMoss: 2, IBark: 1}, 1)
	hand(ITorch, 2, map[ItemID]int{IStraightBranch: 1, IResin: 1}, 1)
	// bedding and first aid
	hand(IBedroll, 1, map[ItemID]int{ICloth: 2, IDryGrass: 3, ICord: 1}, 2)
	hand(IStrawMat, 1, map[ItemID]int{IDryGrass: 6, ICord: 1}, 2)
	hand(ILeafBed, 1, map[ItemID]int{ILeaves: 8}, 1)
	hand(IBandage, 2, map[ItemID]int{ICloth: 1}, 1)
	hand(ISplint, 1, map[ItemID]int{IStraightBranch: 2, ICloth: 1}, 1)
	// play and ornament
	hand(IClothBall, 1, map[ItemID]int{ICloth: 1, IDryGrass: 2}, 1)
	hand(IWovenBall, 1, map[ItemID]int{IWithy: 3}, 2)
	hand(IWoodToy, 1, map[ItemID]int{IWood: 1}, 3)
	hand(IFlowerCrown, 1, map[ItemID]int{IFlowers: 3, IPlantFibre: 1}, 1)
	hand(IBracelet, 1, map[ItemID]int{IPlantFibre: 3}, 1)
	hand(INecklace, 1, map[ItemID]int{ICord: 1, IShell: 3}, 1)
	hand(INecklace, 1, map[ItemID]int{ICord: 1, IFang: 1}, 1)
	hand(INecklace, 1, map[ItemID]int{ICord: 1, IFeather: 3}, 1)
	hand(IFlute, 1, map[ItemID]int{IReed: 2}, 3)
	// animal care
	hand(IFeedBundle, 2, map[ItemID]int{IDryGrass: 4, ICord: 1}, 1)
	hand(IBrush, 1, map[ItemID]int{IPlantFibre: 3, IStraightBranch: 1}, 2)
	hand(IHangingFeeder, 1, map[ItemID]int{IWithy: 3, ICord: 1}, 2)
	hand(IBirdBath, 1, map[ItemID]int{IStone: 4, IClay: 2}, 2)

	// the land, for what it gives
	wildFinds = append(wildFinds,
		wildFind{IStraightBranch, "Hazel shoots", 6, 2, func(w *World, m *Map, tx, ty int) bool {
			n := treesNear(w, m, tx, ty, 3)
			return m.At(tx, ty) == TGrass && n >= 2 && n <= 5
		}, false},
		wildFind{IWithy, "Willow withies", 5, 2, func(w *World, m *Map, tx, ty int) bool {
			t := m.At(tx, ty)
			return (t == TGrass || t == TSand) && waterNear(m, tx, ty, 1) >= 2 && treesNear(w, m, tx, ty, 3) >= 1
		}, false},
		wildFind{IPlantFibre, "Wild flax", 6, 2, func(w *World, m *Map, tx, ty int) bool {
			return w.Season() != 3 && m.At(tx, ty) == TGrass && treesNear(w, m, tx, ty, 3) == 0 && waterNear(m, tx, ty, 2) == 0
		}, false},
		wildFind{IBark, "Loose bark", 5, 2, func(w *World, m *Map, tx, ty int) bool {
			return m.At(tx, ty) == TGrass && treesNear(w, m, tx, ty, 2) >= 3
		}, false},
		wildFind{ILeaves, "Broad leaves", 6, 3, func(w *World, m *Map, tx, ty int) bool {
			return w.Season() != 3 && m.At(tx, ty) == TGrass && treesNear(w, m, tx, ty, 2) >= 2
		}, false},
		wildFind{IDryGrass, "Dry grass", 6, 3, func(w *World, m *Map, tx, ty int) bool {
			s := w.Season()
			return (s == 1 || s == 2) && m.At(tx, ty) == TGrass && treesNear(w, m, tx, ty, 3) == 0
		}, false},
		wildFind{IMoss, "Moss", 5, 2, func(w *World, m *Map, tx, ty int) bool {
			t := m.At(tx, ty)
			return (t == TGrass || t == TDirt) && treesNear(w, m, tx, ty, 3) >= 3 && (waterNear(m, tx, ty, 2) >= 1 || cliffNear(m, tx, ty))
		}, false},
		wildFind{IClay, "Clay bank", 4, 1, func(w *World, m *Map, tx, ty int) bool {
			t := m.At(tx, ty)
			return (t == TDirt || t == TSand || t == TGrass) && waterNear(m, tx, ty, 1) >= 2
		}, false},
		wildFind{IResin, "Resin on old trunks", 4, 1, func(w *World, m *Map, tx, ty int) bool {
			return m.At(tx, ty) == TGrass && treesNear(w, m, tx, ty, 3) >= 5
		}, false},
		wildFind{IFeather, "Moulted feathers", 4, 1, func(w *World, m *Map, tx, ty int) bool {
			t := m.At(tx, ty)
			return (t == TGrass || t == TSand) && waterNear(m, tx, ty, 2) >= 3
		}, false},
		wildFind{IShell, "Mussel shells", 4, 1, func(w *World, m *Map, tx, ty int) bool {
			return m.At(tx, ty) == TSand && waterNear(m, tx, ty, 1) >= 2
		}, false},
		wildFind{IBone, "Old bones", 2, 1, func(w *World, m *Map, tx, ty int) bool {
			return m.At(tx, ty) == TGrass && treesNear(w, m, tx, ty, 3) >= 4
		}, false},
		wildFind{IWood, "Fallen timber", 3, 1, func(w *World, m *Map, tx, ty int) bool {
			return m.At(tx, ty) == TGrass && treesNear(w, m, tx, ty, 3) >= 6
		}, false},
		// cast antlers lie in the deer's deep woods until the mice have them
		wildFind{IAntler, "Shed antler", 2, 1, func(w *World, m *Map, tx, ty int) bool {
			return m.At(tx, ty) == TGrass && treesNear(w, m, tx, ty, 3) >= 5
		}, false},
	)
	// bones and sinew from game
	for _, k := range []WildKind{WildDeer, WildBoar} {
		wildSpeciesList[k].Loot = append(wildSpeciesList[k].Loot, IBone, ISinew)
	}
}

// ---- categories, tools, know-how and time

var craftCats = []string{"Survival", "Primitive tools", "Containers", "Food preparation", "Fishing", "Clothing", "Animal care", "Recreation", "Temporary construction", "Lighting", "Basic materials"}

var handCat = map[ItemID]string{
	IBedroll: "Survival", IStrawMat: "Survival", ILeafBed: "Survival", IBandage: "Survival", ISplint: "Survival", IWoodCup: "Survival", IWalkStick: "Survival",
	IStoneAxe: "Primitive tools", IStoneHammer: "Primitive tools", IWoodShovel: "Primitive tools", IStonePick: "Primitive tools", IScraper: "Primitive tools", IClub: "Primitive tools",
	IBasket: "Containers", ILargeBasket: "Containers", IPouch: "Containers",
	IWoodBowl: "Food preparation", ILeafWrap: "Food preparation",
	IRodHazel: "Fishing", IFishLine: "Fishing", IHooks: "Fishing", IFishTrap: "Fishing", IBreadPaste: "Fishing",
	IFlowerCrown: "Clothing", IBracelet: "Clothing", INecklace: "Clothing",
	IFeedBundle: "Animal care", IBrush: "Animal care", IHangingFeeder: "Animal care", IBirdBath: "Animal care",
	IClothBall: "Recreation", IWovenBall: "Recreation", IWoodToy: "Recreation", IFlute: "Recreation",
	ILeanTo: "Temporary construction",
	ITorch:  "Lighting", ITinder: "Lighting",
	ICord: "Basic materials", IRope: "Basic materials", IYarn: "Basic materials",
	INeedle: "Primitive tools", IAppleJuice: "Food preparation",
	IWoolTunic: "Clothing", IWoolCloak: "Clothing", IHoodItem: "Clothing",
}

// recipeCategory: which shelf of the menu a recipe sits on.
func recipeCategory(r Recipe) string {
	if r.Station == StHand {
		if c, ok := handCat[r.Out]; ok {
			return c
		}
		return "Survival"
	}
	switch Items[r.Out].Cat {
	case CatWeapon:
		return "Weapons"
	case CatFood:
		return "Food and drink"
	case CatTool:
		return "Tools"
	case CatMaterial:
		return "Materials"
	}
	if Items[r.Out].Slot != SlotNone {
		return "Clothing and armour"
	}
	return "Goods"
}

// handTools: hand recipes that need a tool on you (any one of these; kept).
var handTools = map[ItemID][]ItemID{
	IStonePick:  {IStoneHammer, IHammer},
	IBirdBath:   {IStoneHammer, IHammer},
	IScraper:    {IStone, IStoneHammer, IHammer},
	IWoodCup:    {IScraper, IDagger, IOldKnife},
	IWoodBowl:   {IScraper, IDagger, IOldKnife},
	IWoodToy:    {IScraper, IDagger, IOldKnife},
	IFlute:      {IScraper, IDagger, IOldKnife},
	IBrush:      {IScraper, IDagger, IOldKnife},
	IHooks:      {IScraper, IDagger, IOldKnife},
	IWoodShovel: {IStoneAxe, IAxe},
	IClub:       {IStoneAxe, IAxe},
	IBreadPaste: {IWoodBowl, ICookingPot},
}

// handToolOK: whether you have a tool a hand recipe needs (true if none).
func handToolOK(r Recipe, a *Actor) bool {
	if r.Station != StHand {
		return true
	}
	ts, ok := handTools[r.Out]
	if !ok {
		return true
	}
	for _, t := range ts {
		if a.Inv.Count(t) > 0 {
			return true
		}
	}
	return false
}

// handToolWords: the tools, as words, or "".
func handToolWords(r Recipe) string {
	ts, ok := handTools[r.Out]
	if !ok || r.Station != StHand {
		return ""
	}
	var names []string
	for _, t := range ts {
		names = append(names, lower(Items[t].Name))
	}
	if len(names) > 1 {
		return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
	}
	return strings.Join(names, "")
}

// craftSkillNeed: how much skill a recipe asks before you can attempt it.
var craftSkillNeed = map[ItemID]float64{
	IStonePick: 4, IWoodShovel: 4, ILargeBasket: 3, IRodHazel: 5, IFlute: 8, IBirdBath: 6, ISplint: 6, IWoodToy: 5,
}

func skillOK(r Recipe, a *Actor) bool {
	need, ok := craftSkillNeed[r.Out]
	if !ok || a.P == nil || r.Station != StHand {
		return true
	}
	return a.P.Skill(stationSkill[r.Station]) >= need
}

// recipeMinutes: how long a batch takes, in game minutes.
func recipeMinutes(r Recipe) int {
	switch r.Out {
	case ILeanTo:
		return 60
	case ILargeBasket, IBedroll, IStrawMat:
		return 40
	}
	if r.Station == StHand {
		return 8 * max(1, r.Strikes)
	}
	return 15 * max(1, r.Strikes)
}

// knowledgeLine: what you need to know to make it, as a line for the menu.
func (w *World) knowledgeLine(r Recipe, a *Actor) (string, bool) {
	if _, fam := familyRecipes[r.Out]; fam {
		return "A family recipe, taught you in a friend's letter.", true
	}
	if need, ok := craftSkillNeed[r.Out]; ok && r.Station == StHand {
		have := 0.0
		if a.P != nil {
			have = a.P.Skill(stationSkill[r.Station])
		}
		return fmt.Sprintf("Needs %s %.0f (you have %.0f).", stationSkill[r.Station], need, have), have >= need
	}
	return "Common knowledge: anyone can try it.", true
}

// ---- what the things do

// stickEase: a walking stick takes some of the strain out of running.
func stickEase(a *Actor) float64 {
	if a.Inv != nil && a.Inv.Count(IWalkStick) > 0 {
		return 0.85
	}
	return 1
}

// cupBonus: a cup gets you a fuller drink.
func cupBonus(a *Actor) float64 {
	if a.Inv != nil && a.Inv.Count(IWoodCup) > 0 {
		return 20
	}
	return 0
}

// hasDigger: a spade or a shovel.
func hasDigger(a *Actor) bool {
	return a.Inv.Count(ISpade) > 0 || a.Inv.Count(IWoodShovel) > 0
}

// leafSave: leaf wrappings save fish and meat from going off.
func leafSave(a *Actor, id ItemID, n int) int {
	if n <= 0 || !perishableMeat(id) {
		return n
	}
	for n > 0 && a.Inv.Take(ILeafWrap, 1) {
		n--
	}
	return n
}

func perishableMeat(id ItemID) bool {
	for _, f := range fishItems() {
		if f == id {
			return true
		}
	}
	switch id {
	case IRabbitMeat, IVenison, IBoarMeat, IGrilledFish, IRoastRabbit, IRoastVenison, IRoastBoar, IFriedFish:
		return true
	}
	return false
}

// Splint: bind a hurt arm or leg straight.
func (w *World) Splint(a *Actor) string {
	inj := &a.P.Injury
	if inj.Arm <= 0 && inj.Leg <= 0 {
		return ""
	}
	which := "leg"
	if inj.Arm > inj.Leg {
		which = "arm"
		inj.Arm = max(0, inj.Arm-12)
	} else {
		inj.Leg = max(0, inj.Leg-12)
	}
	w.RefreshLook(a)
	return "You bind your " + which + " straight between the sticks. It aches less already."
}

// PlayCatch: a game of catch with someone willing.
func (w *World) PlayCatch(npc *Actor) string {
	n := npc.NPC
	p := w.Player
	r := n.R(p.ID)
	if n.CatchDay == w.Day()+1 {
		return "Again? My arms are tired. Tomorrow!"
	}
	child := n.Role == RoleChild || w.AgeOf(npc) < 14
	if !child && (n.Tr.Social < 0.35 || r.Aff < 5) {
		return pickAmb(w, "Catch? No, thank you.", "I'm a bit old for that, aren't I?")
	}
	if n.Act != nil && n.Act.Kind == ActWork {
		return "Not while I'm working."
	}
	n.CatchDay = w.Day() + 1
	n.Needs[NFun] = 100
	n.Needs[NSocial] = min(100, n.Needs[NSocial]+20)
	gain := 3.0
	if child {
		gain = 6
	}
	r.Aff = min(100, r.Aff+w.warmth(npc, gain))
	npc.PlayAnim(AnWave, HNone, 0.6)
	p.PlayAnim(AnWave, HNone, 0.6)
	if n.Low > 0 {
		n.Low = max(0, n.Low-0.03)
	}
	if child {
		return pickAmb(w, "*catches it, drops it, catches it* Again! Again!", "Throw it higher! ...Got it!")
	}
	return pickAmb(w, "*you toss it back and forth a while* Ha! Haven't done that in years.", "*catches it one-handed* Still got it!")
}

// ballInPack: a ball to play with.
func ballInPack(a *Actor) bool {
	return a.Inv.Count(IClothBall) > 0 || a.Inv.Count(IWovenBall) > 0
}

// ---- icons

func paintHandIcon(m *Img, id ItemID) bool {
	wood, woodD := e.Hex(0x8a6038), e.Hex(0x5a3c22)
	fibre := e.Hex(0xc8b878)
	stone := e.Hex(0x8a8a82)
	switch id {
	case IShears: // two iron blades on a sprung bow
		iron := e.Hex(0x9a9aa6)
		m.Line(3, 2, 9, 12, iron)
		m.Line(6, 2, 10, 12, iron)
		m.ThickLine(9, 12, 12, 14, 2, e.Hex(0x6a6a76))
		m.Line(3, 2, 6, 2, iron)
	case IHoe: // a flint blade bound across a haft
		m.Line(4, 15, 11, 3, wood)
		m.FillRect(8, 2, 7, 3, stone)
		m.Set(11, 4, fibre)
		m.Set(10, 5, fibre)
	case ITiltLance: // a long ash lance with a crown of three points
		m.ThickLine(1, 15, 13, 3, 2, wood)
		m.Line(2, 15, 14, 3, woodD)
		m.FillRect(12, 0, 4, 4, e.Hex(0x9a9aa6))
		m.FillRect(2, 11, 4, 3, e.Hex(0xb03a3a)) // the vamplate
	case IQuarterstaff: // a length of ash, shod at both ends
		m.ThickLine(2, 14, 13, 1, 2, wood)
		m.Line(3, 14, 14, 2, woodD)
		m.FillRect(1, 13, 3, 3, stone)
		m.FillRect(12, 0, 3, 3, stone)
	case IStraightBranch:
		m.Line(2, 14, 13, 2, wood)
		m.Line(3, 14, 14, 2, woodD)
		m.Set(7, 8, e.Hex(0x5a8a3a))
	case IWithy:
		for i := 0; i < 3; i++ {
			m.Line(2+i, 14, 9+i*2, 1+i, e.Hex(0x9a8a4a))
		}
		m.Set(12, 2, e.Hex(0x7aa04a))
	case IPlantFibre:
		for i := 0; i < 4; i++ {
			m.Line(3+i*2, 14, 6+i*2, 2, e.Hex(0xb8b070))
		}
		m.HLine(3, 12, 9, e.Hex(0x8a8048))
	case IBark:
		m.FillRect(3, 3, 10, 10, e.Hex(0x6a4a32))
		for y := 4; y < 13; y += 3 {
			m.HLine(4, 11, y, e.Hex(0x4a3020))
		}
		m.VLine(12, 3, 12, e.Hex(0xc8a878))
	case ILeaves:
		m.FillEllipse(1, 4, 9, 6, e.Hex(0x4a8a3a))
		m.FillEllipse(6, 7, 9, 6, e.Hex(0x5a9a42))
		m.Line(2, 7, 9, 7, e.Hex(0x2a5a22))
		m.Line(7, 10, 14, 10, e.Hex(0x2a5a22))
	case IDryGrass:
		for i := 0; i < 6; i++ {
			m.Line(2+i*2, 14, 4+i, 3, e.Hex(0xd8c070))
		}
		m.HLine(3, 12, 11, e.Hex(0xa88a40))
	case IMoss:
		m.FillEllipse(2, 6, 12, 8, e.Hex(0x4a7a32))
		for _, p := range [][2]int{{4, 8}, {8, 7}, {11, 9}, {6, 11}} {
			m.Set(p[0], p[1], e.Hex(0x7aaa52))
		}
	case IClay:
		m.FillEllipse(2, 5, 12, 9, e.Hex(0x9a9a92))
		m.FillEllipse(4, 6, 6, 3, e.Hex(0xb8b8b0))
	case IResin:
		m.FillEllipse(4, 4, 8, 10, e.Hex(0xc88a28))
		m.FillEllipse(6, 5, 3, 4, e.Hex(0xf0c060))
	case IFeather:
		m.Line(3, 14, 12, 2, e.Hex(0x6a6a72))
		for i := 0; i < 8; i++ {
			m.Line(4+i, 13-i, 7+i, 14-i, e.Hex(0xd8d8e0))
		}
	case IShell:
		m.FillEllipse(2, 4, 12, 9, e.Hex(0x3a3a5a))
		m.FillEllipse(3, 5, 10, 5, e.Hex(0x6a6a8a))
		m.Line(4, 9, 12, 6, e.Hex(0xb0b0c8))
	case IBone:
		m.Line(3, 12, 12, 3, e.Hex(0xe8e0c8))
		m.Line(4, 12, 13, 3, e.Hex(0xd0c8b0))
		m.FillEllipse(1, 10, 4, 4, e.Hex(0xe8e0c8))
		m.FillEllipse(11, 1, 4, 4, e.Hex(0xe8e0c8))
	case ISinew:
		for i := 0; i < 12; i++ {
			y := 4 + i
			x := 4 + int(2*math.Sin(float64(i)*0.9))
			m.Set(x, y, e.Hex(0xd8c8a0))
			m.Set(x+3, y, e.Hex(0xb8a478))
			m.Set(x+6, y, e.Hex(0xd8c8a0))
		}
	case IAntler:
		m.Line(4, 14, 8, 4, e.Hex(0xb89a6a))
		m.Line(5, 14, 9, 4, e.Hex(0x9a7a4a))
		m.Line(7, 9, 12, 6, e.Hex(0xb89a6a))
		m.Line(8, 5, 12, 2, e.Hex(0xb89a6a))
		m.Line(6, 11, 3, 7, e.Hex(0xb89a6a))
	case ICord:
		for i := 0; i < 4; i++ {
			m.FillEllipse(3, 3+i*3, 10, 3, fibre)
			m.HLine(4, 11, 4+i*3, e.Hex(0x8a7a48))
		}
	case IStoneHammer:
		m.Line(4, 14, 10, 5, wood)
		m.FillEllipse(6, 1, 9, 6, stone)
		m.HLine(8, 11, 6, fibre)
	case IStonePick:
		m.Line(7, 14, 8, 4, wood)
		m.Line(2, 4, 8, 2, e.Hex(0xa8a090))
		m.Line(8, 2, 14, 4, e.Hex(0xa8a090))
		m.HLine(6, 9, 4, fibre)
	case IScraper:
		m.FillEllipse(3, 4, 10, 8, e.Hex(0xb0a898))
		m.Line(3, 8, 12, 5, e.Hex(0xf0f0f0))
		m.FillEllipse(5, 6, 4, 3, e.Hex(0x3a3a44))
	case IClub:
		m.Line(4, 14, 10, 4, wood)
		m.FillEllipse(8, 1, 6, 6, wood)
		m.Set(10, 3, woodD)
	case IWalkStick:
		m.Line(6, 15, 9, 1, wood)
		m.Line(9, 1, 12, 2, wood)
	case IWoodShovel:
		m.Line(4, 1, 8, 9, wood)
		m.FillEllipse(7, 8, 6, 7, e.Hex(0xa87848))
	case IFishLine:
		m.FillEllipse(3, 3, 10, 10, e.Hex(0xe0e0d8))
		m.FillEllipse(6, 6, 4, 4, e.Hex(0x8a6038))
	case ITinder:
		m.FillEllipse(2, 5, 12, 8, e.Hex(0xc8a858))
		m.HLine(3, 12, 9, e.Hex(0x6a4a32))
		m.Set(6, 7, e.Hex(0x7a9a52))
	case IStrawMat:
		m.FillRect(1, 5, 14, 7, e.Hex(0xd8c070))
		for x := 2; x < 15; x += 3 {
			m.VLine(x, 5, 11, e.Hex(0xa88a40))
		}
	case ILeafBed:
		m.FillEllipse(1, 6, 14, 7, e.Hex(0x6a8a3a))
		m.FillEllipse(3, 7, 5, 3, e.Hex(0xa87a32))
		m.FillEllipse(9, 8, 4, 3, e.Hex(0x8a6a2a))
	case ISplint:
		m.VLine(5, 1, 14, wood)
		m.VLine(10, 1, 14, wood)
		for y := 3; y < 14; y += 4 {
			m.HLine(4, 11, y, e.Hex(0xe8e0d0))
		}
	case ILargeBasket:
		m.FillRect(1, 5, 14, 10, e.Hex(0xb8a058))
		for x := 2; x < 15; x += 2 {
			m.VLine(x, 6, 14, e.Hex(0x8a7a3a))
		}
		m.Line(2, 5, 8, 0, e.Hex(0x9a8a48))
		m.Line(14, 5, 8, 0, e.Hex(0x9a8a48))
	case IPouch:
		m.FillEllipse(3, 5, 10, 10, e.Hex(0xb0a068))
		m.HLine(5, 10, 6, e.Hex(0x6a5a32))
		m.Line(5, 5, 8, 2, fibre)
		m.Line(10, 5, 8, 2, fibre)
	case ILeafWrap:
		m.FillEllipse(2, 4, 12, 9, e.Hex(0x4a8a3a))
		m.Line(3, 8, 13, 8, e.Hex(0x2a5a22))
		m.VLine(8, 4, 12, fibre)
	case IWoodCup:
		m.FillRect(4, 4, 8, 10, wood)
		m.FillRect(5, 4, 6, 2, woodD)
		m.Line(12, 6, 14, 9, wood)
	case IWoodBowl:
		m.FillEllipse(1, 6, 14, 8, wood)
		m.FillEllipse(3, 6, 10, 3, woodD)
	case IClothBall:
		m.FillEllipse(3, 3, 10, 10, e.Hex(0xc8a088))
		m.Line(4, 8, 12, 8, e.Hex(0x8a6a5a))
		m.Line(8, 4, 8, 12, e.Hex(0x8a6a5a))
	case IWovenBall:
		m.FillEllipse(3, 3, 10, 10, e.Hex(0xb8a058))
		m.Line(4, 5, 12, 11, e.Hex(0x7a6a32))
		m.Line(4, 11, 12, 5, e.Hex(0x7a6a32))
	case IWoodToy:
		m.FillRect(4, 6, 8, 4, wood)
		m.FillRect(10, 3, 3, 4, wood)
		for _, x := range []int{4, 10} {
			m.VLine(x, 10, 14, woodD)
		}
		m.Set(12, 4, e.Hex(0x2a1a10))
	case IFlowerCrown:
		m.FillEllipse(2, 6, 12, 6, e.Hex(0x6a9a3a))
		m.FillEllipse(4, 8, 8, 2, e.Hex(0x000000))
		for _, p := range [][3]int{{3, 6, 0xe8a0c8}, {7, 5, 0xf0e060}, {11, 6, 0xc8a0f0}} {
			m.FillEllipse(p[0], p[1], 3, 3, e.Hex(uint32(p[2])))
		}
	case IBracelet:
		m.FillEllipse(3, 4, 10, 9, e.Hex(0xc85a5a))
		m.FillEllipse(5, 6, 6, 5, e.Hex(0x000000))
		for _, p := range [][2]int{{4, 6}, {11, 8}, {7, 12}} {
			m.Set(p[0], p[1], e.Hex(0x5a8ac8))
		}
	case INecklace:
		m.Line(2, 2, 8, 10, e.Hex(0xc8b878))
		m.Line(14, 2, 8, 10, e.Hex(0xc8b878))
		m.FillEllipse(6, 9, 5, 5, e.Hex(0xe0d8f0))
	case IFlute:
		m.Line(2, 13, 13, 2, e.Hex(0xb8a058))
		m.Line(3, 13, 14, 2, e.Hex(0x9a8a48))
		for i := 0; i < 3; i++ {
			m.Set(6+i*2, 9-i*2, e.Hex(0x3a2a1a))
		}
	case IFeedBundle:
		m.FillEllipse(2, 3, 12, 11, e.Hex(0xd8c070))
		m.HLine(2, 13, 8, fibre)
		m.HLine(2, 13, 9, e.Hex(0x8a7a48))
	case IBrush:
		m.FillRect(3, 4, 10, 4, wood)
		for x := 4; x < 13; x += 2 {
			m.VLine(x, 8, 12, e.Hex(0xc8b878))
		}
	default:
		return false
	}
	return true
}

// paintHandFind: the new finds on the ground.
func paintHandFind(m *Img, id ItemID) bool {
	switch id {
	case IStraightBranch, IWithy:
		c := e.Hex(0x7a5634)
		if id == IWithy {
			c = e.Hex(0x9a8a4a)
		}
		for i := 0; i < 4; i++ {
			m.Line(3+i*5, 21, 6+i*5, 4+i%2*3, c)
		}
		m.FillEllipse(5, 3, 4, 3, e.Hex(0x5a9a42))
		m.FillEllipse(17, 5, 4, 3, e.Hex(0x5a9a42))
	case IPlantFibre:
		for i := 0; i < 6; i++ {
			x := 3 + i*4
			m.VLine(x, 6+(i%3)*2, 21, e.Hex(0x7a9a52))
			m.FillEllipse(x-1, 4+(i%3)*2, 3, 3, e.Hex(0x7a9ae0)) // flax flowers
		}
	case IBark:
		for _, p := range [][2]int{{3, 14}, {12, 16}, {18, 13}} {
			m.FillRect(p[0], p[1], 7, 4, e.Hex(0x6a4a32))
			m.HLine(p[0], p[0]+6, p[1], e.Hex(0xc8a878))
		}
	case ILeaves:
		for _, p := range [][3]int{{3, 13, 0x5a9a42}, {10, 15, 0x4a8a3a}, {17, 12, 0x6aa04a}} {
			m.FillEllipse(p[0], p[1], 8, 5, e.Hex(uint32(p[2])))
		}
	case IDryGrass:
		for i := 0; i < 8; i++ {
			m.Line(2+i*3, 21, 4+i*3, 9+(i%3)*2, e.Hex(0xd8c070))
		}
	case IMoss:
		m.FillEllipse(2, 13, 24, 8, e.Hex(0x4a7a32))
		m.FillEllipse(6, 14, 8, 3, e.Hex(0x6a9a42))
	case IClay:
		m.FillEllipse(3, 12, 22, 9, e.Hex(0x8a8a82))
		m.FillEllipse(8, 13, 9, 3, e.Hex(0xa8a8a0))
	case IResin:
		m.FillRect(10, 2, 8, 20, e.Hex(0x5a3c22)) // a stump of trunk
		m.FillEllipse(11, 8, 4, 6, e.Hex(0xd89a30))
	case IFeather:
		for _, p := range [][2]int{{4, 16}, {12, 18}, {19, 14}} {
			m.Line(p[0], p[1], p[0]+5, p[1]-3, e.Hex(0xe0e0e8))
		}
	case IShell:
		for _, p := range [][2]int{{4, 15}, {12, 17}, {19, 14}} {
			m.FillEllipse(p[0], p[1], 5, 3, e.Hex(0x3a3a5a))
		}
	case IBone:
		m.Line(4, 18, 22, 13, e.Hex(0xe8e0c8))
		m.FillEllipse(2, 16, 4, 4, e.Hex(0xe8e0c8))
		m.FillEllipse(20, 11, 4, 4, e.Hex(0xe8e0c8))
	case IAntler:
		m.Line(6, 19, 14, 9, e.Hex(0xb89a6a))
		m.Line(7, 19, 15, 9, e.Hex(0x9a7a4a))
		m.Line(11, 13, 19, 11, e.Hex(0xb89a6a))
		m.Line(14, 9, 18, 4, e.Hex(0xb89a6a))
		m.Line(9, 15, 5, 11, e.Hex(0xb89a6a))
	case IWood:
		m.FillRect(1, 13, 26, 6, e.Hex(0x6a4a2a))
		m.HLine(1, 26, 13, e.Hex(0x8a6a3a))
		m.FillEllipse(22, 12, 5, 7, e.Hex(0xc8a070))
	default:
		return false
	}
	return true
}
