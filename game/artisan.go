package game

import (
	"fmt"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Preserves and brewing. Two pieces of furniture for a house of your own
// turn a glut into something better. A preserving crock (workbench) takes
// three of a fruit or vegetable and in two days gives jars of jam or
// pickle that keep, sell well and make welcome gifts. A brewing barrel
// (workbench) turns honey into mead and apples into cider in three days;
// they're stronger than the Kettle's ale.

type artisanRule struct {
	In    ItemID
	N     int
	In2   ItemID // a second ingredient, if any
	N2    int
	Out   ItemID
	OutN  int
	Days  int
	Brew  bool // barrel (true) or crock (false)
	Words string
	Sours int    // days past ready before it turns (0: never)
	Ages  int    // days past ready before it's fine (0: never)
	Fine  ItemID // what it becomes then
}

var artisanRules = []artisanRule{
	{In: IStrawberry, N: 3, Out: IStrawberryJam, OutN: 2, Days: 2, Brew: false, Words: "strawberry jam"},
	{In: IBerries, N: 3, Out: IBrambleJam, OutN: 2, Days: 2, Brew: false, Words: "bramble jam"},
	{In: IApple, N: 3, Out: IAppleButter, OutN: 2, Days: 2, Brew: false, Words: "apple butter"},
	{In: IBeans, N: 3, Out: IPickledBeans, OutN: 2, Days: 2, Brew: false, Words: "pickled beans"},
	{In: IPumpkin, N: 1, Out: IPumpkinChutney, OutN: 2, Days: 2, Brew: false, Words: "pumpkin chutney"},
	{In: IHoney, N: 2, Out: IMead, OutN: 3, Days: 3, Brew: true, Words: "mead"},
	{In: IApple, N: 4, Out: ICider, OutN: 3, Days: 3, Brew: true, Words: "cider"},
}

// strength: how strong a drink is, in mugs of ale.
var drinkStrength = map[ItemID]float64{IAle: 1, IMead: 1.6, ICider: 1.3}

func init() {
	def := func(id ItemID, name string, price int, food, drink float64, desc string) {
		d := &ItemDef{Name: name, Cat: CatFood, Price: price, Desc: desc}
		d.Food, d.Drink = food, drink
		Items[id] = d
	}
	def(IStrawberryJam, "Strawberry jam", 16, 20, 0, "A jar of summer. Keeps all year.")
	def(IBrambleJam, "Bramble jam", 14, 20, 0, "Dark and tart, from wild berries.")
	def(IAppleButter, "Apple butter", 14, 22, 0, "Apples cooked down slow with honey and spice.")
	def(IPickledBeans, "Pickled beans", 10, 16, 0, "Beans in brine. A taste of summer in the depths of winter.")
	def(IPumpkinChutney, "Pumpkin chutney", 18, 20, 0, "Sweet and sharp. Good with anything.")
	def(IMead, "Mead", 22, 8, 30, "Honey wine, golden and strong. Stronger than ale.")
	def(ICider, "Cider", 14, 6, 35, "Sharp apple cider. Goes down easy, then goes to your head.")
	Items[IMead].Held = HMug
	Items[ICider].Held = HMug
	Items[ICrockKit] = &ItemDef{Name: "Preserving crock", Cat: CatMisc, Price: 18, Desc: "An earthenware crock. Set it up at home; fill it with three of a fruit or vegetable for jam or pickle in two days."}
	Items[IBrewBarrelKit] = &ItemDef{Name: "Brewing barrel", Cat: CatMisc, Price: 36, Desc: "An oak barrel with a tap. Set it up at home; honey becomes mead and apples cider in three days."}
	finishItems(IStrawberryJam, IBrambleJam, IAppleButter, IPickledBeans, IPumpkinChutney, IMead, ICider, ICrockKit, IBrewBarrelKit)
	furnitureKits = append(furnitureKits, ICrockKit, IBrewBarrelKit)
	Recipes = append(Recipes,
		Recipe{ICrockKit, 1, StBench, map[ItemID]int{IStone: 2, IWood: 1}, 1},
		Recipe{IBrewBarrelKit, 1, StBench, map[ItemID]int{IWood: 4, IIronIngot: 1}, 2},
	)
}

func paintArtisanIcon(m *Img, id ItemID) bool {
	jar := func(c uint32) {
		m.FillRect(4, 4, 8, 10, e.Hex(c))
		m.FillRect(5, 5, 2, 7, e.Lighten(e.Hex(c), 0.3))
		m.FillRect(3, 2, 10, 3, e.Hex(0xe8dcc0))
		m.FillRect(3, 4, 10, 1, e.Hex(0xb83c3c))
	}
	bottle := func(c uint32) {
		m.FillRect(5, 6, 6, 8, e.Hex(c))
		m.FillRect(7, 2, 2, 4, e.Hex(c))
		m.FillRect(7, 1, 2, 1, e.Hex(0x8a5a32))
		m.FillRect(6, 7, 1, 5, e.Lighten(e.Hex(c), 0.4))
	}
	switch id {
	case IStrawberryJam:
		jar(0xc83040)
	case IBrambleJam:
		jar(0x4a1a3a)
	case IAppleButter:
		jar(0x9a5a2a)
	case IPickledBeans:
		jar(0x7aa040)
	case IPumpkinChutney:
		jar(0xd87a2a)
	case IMead:
		bottle(0xe0a830)
	case ICider:
		bottle(0xd8b858)
	case ICrockKit:
		m.FillEllipse(3, 3, 10, 11, e.Hex(0xb07a4a))
		m.FillRect(4, 2, 8, 2, e.Hex(0x8a5a32))
	case IBrewBarrelKit:
		m.FillEllipse(2, 2, 12, 12, e.Hex(0x9a6a3a))
		m.HLine(3, 12, 5, e.Hex(0x4a4a54))
		m.HLine(3, 12, 10, e.Hex(0x4a4a54))
		m.FillRect(7, 7, 2, 2, e.Hex(0x3a2418))
	default:
		return false
	}
	return true
}

func paintCrock(full bool) *Img {
	m := e.NewImage(18, 22)
	clay := e.Hex(0xb07a4a)
	m.FillEllipse(1, 4, 16, 17, clay)
	m.FillEllipse(3, 6, 5, 11, e.Lighten(clay, 0.2))
	m.FillRect(3, 2, 12, 4, e.Hex(0x8a5a32))
	m.FillRect(4, 1, 10, 2, e.Hex(0xe8dcc0))
	if full {
		m.FillRect(5, 0, 8, 1, e.Hex(0xb83c3c))
	}
	m.Outline(cOutline)
	return m
}

func paintBrewBarrel(full bool) *Img {
	m := e.NewImage(24, 30)
	wood := e.Hex(0x9a6a3a)
	m.FillEllipse(1, 2, 22, 26, wood)
	m.FillEllipse(4, 4, 6, 22, e.Lighten(wood, 0.15))
	for _, y := range []int{7, 21} {
		m.HLine(1, 22, y, e.Hex(0x4a4a54))
	}
	m.FillRect(10, 16, 4, 3, e.Hex(0x6a6a74))
	if full {
		m.FillRect(11, 19, 2, 2, e.Hex(0xe0a830))
	}
	m.Outline(cOutline)
	return m
}

// artisanRuleFor: what this vessel would make from what you're carrying.
func artisanRuleFor(o *Object, inv *Inventory) *artisanRule {
	brew := o.Kind == OBrewBarrel
	for i := range artisanRules {
		r := &artisanRules[i]
		if r.Brew == brew && inv.Count(r.In) >= r.N && (r.In2 == INone || inv.Count(r.In2) >= r.N2) {
			return r
		}
	}
	return nil
}

// vesselState: what's in it. Items holds the product while it works
// (and after); Stage counts the days left.
func vesselOut(o *Object) (ItemID, int) {
	for id, n := range o.Items {
		if n > 0 {
			return id, n
		}
	}
	return INone, 0
}

func (w *World) vesselAction(a *Actor, o *Object) string {
	if o.Owner != a {
		return ""
	}
	id, _ := vesselOut(o)
	switch {
	case id == ISpoiled:
		return "Empty out the soured brew"
	case id != INone && o.Stage <= 0:
		return "Take the " + strings.ToLower(Items[id].Name) + barrelShort(o)
	case id != INone:
		return "Look at the " + map[bool]string{true: "barrel", false: "crock"}[o.Kind == OBrewBarrel]
	case o.Foul:
		return "Scrub out the barrel"
	case artisanRuleFor(o, a.Inv) != nil:
		r := artisanRuleFor(o, a.Inv)
		return fmt.Sprintf("Make %s (%s)", r.Words, r.inputs())
	}
	return "Fill the " + map[bool]string{true: "barrel", false: "crock"}[o.Kind == OBrewBarrel]
}

// UseVessel fills, checks or empties a crock or barrel.
func (w *World) UseVessel(a *Actor, o *Object) string {
	if o.Owner != a {
		return ""
	}
	if o.Items == nil {
		o.Items = map[ItemID]int{}
	}
	id, n := vesselOut(o)
	if id != INone {
		if o.Stage > 0 {
			return fmt.Sprintf("The %s needs %d more day%s.", strings.ToLower(Items[id].Name), o.Stage, map[bool]string{true: "", false: "s"}[o.Stage == 1])
		}
		delete(o.Items, id)
		a.Inv.Add(id, n)
		o.Art = vesselArt(o.Kind, false)
		o.Stage = 0
		if o.Kind == OBrewBarrel {
			o.Foul = true // the lees, to scrub out
		}
		w.Sound("pickup", a)
		if id == ISpoiled {
			return "You tip out the soured brew. Vinegar, near enough: the compost heap will have it."
		}
		a.P.GrowSkill("cooking", 0.5)
		return fmt.Sprintf("You take out %s.", itemCount(id, n))
	}
	if o.Foul {
		return w.ScrubBarrel(a, o)
	}
	r := artisanRuleFor(o, a.Inv)
	if r == nil {
		if o.Kind == OBrewBarrel {
			return "The barrel wants three of wheat (ale; with a herb, gruit), three brambles and a honey (bramble wine), two honey (mead) or four apples (cider)."
		}
		return "The crock wants three strawberries, berries, apples or beans, or a pumpkin."
	}
	a.Inv.Take(r.In, r.N)
	if r.In2 != INone {
		a.Inv.Take(r.In2, r.N2)
	}
	o.Items[r.Out] = r.OutN
	if r.Brew && a.P != nil && a.P.Skill("cooking") >= 40 {
		o.Items[r.Out]++ // a practised brewer gets more from the same
	}
	o.Stage = r.Days
	o.Art = vesselArt(o.Kind, true)
	a.PlayAnim(AnFarm, HNone, 1)
	return fmt.Sprintf("You set the %s going. It'll be ready in %d days.", r.Words, r.Days)
}

func vesselArt(k ObjKind, full bool) *Art {
	if k == OBrewBarrel {
		return nativeArt(6, 14, paintBrewBarrelN(full))
	}
	return nativeArt(4, 10, paintCrockN(full))
}

// vesselsDay: everything working gets a day closer.
func (w *World) vesselsDay() {
	w.kegsDay()
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			switch {
			case o.Kind == OCrock && o.Stage > 0:
				o.Stage--
			case o.Kind == OBrewBarrel:
				if id, _ := vesselOut(o); id != INone {
					o.Stage-- // counting on past ready: it ages or turns
					if o.Stage <= 0 {
						w.barrelAging(o)
					}
				}
			}
		}
	}
}
