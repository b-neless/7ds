package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Drinks and brewing. Nothing alcoholic appears from a button: it is
// brewed in a barrel from what grows here, and takes days.
//
// At home: three of wheat make ale in four days, and with a herb from the
// garden it's gruit, the valley's own herb ale; brambles and honey make
// bramble wine in six; honey makes mead and apples cider, as before. A
// barrel must be scrubbed out with water between brews, or the lees sour
// the next one. Ale, gruit and cider are best drunk fresh: left in the
// barrel more than four days past ready they turn to vinegar. Mead and
// bramble wine are the opposite: left to age (eight and ten days past
// ready) they come out fine, smoother and worth far more. A practised
// brewer gets an extra mug a batch.
//
// Without any brewing: press apples by hand into juice (it doesn't keep),
// or brew a herb tea over a fire or on a stove (warming; good for a sore
// head). Water used in a recipe leaves you the empty flask.
//
// The Kettle brews its own ale now. Marta keeps the two casks behind the
// bar: when one's ready she taps it, and when one's empty and the pantry
// has grain she spends a morning at the copper and fills it again; it's
// ready three days later. Gil brings wheat over when the Kettle runs low,
// and the caravan brings a sack of malt with the cabbages. If the grain
// runs out, so in time does the ale. The caravan also brings what doesn't
// grow here: wine from the south and hopped beer from Kingsbridge.

func init() {
	def := func(id ItemID, name string, price int, food, drink float64, desc string) {
		d := &ItemDef{Name: name, Cat: CatFood, Price: price, Desc: desc}
		d.Food, d.Drink = food, drink
		d.Held = HMug
		Items[id] = d
	}
	def(IAppleJuice, "Apple juice", 4, 6, 40, "Pressed from apples by hand, sweet and cloudy. It won't keep more than a day or two.")
	def(IHerbTea, "Herb tea", 3, 2, 35, "Garden herbs steeped in hot water. Warms you through and settles a sore head.")
	def(IGruit, "Thistledown gruit", 9, 8, 30, "The valley's herb ale, brewed with garden herbs instead of hops. Bitter-sweet, a little stronger than plain ale. Best drunk fresh.")
	def(IBrambleWine, "Bramble wine", 16, 6, 30, "Dark wine of wild brambles and honey. Strong. It improves if left in the barrel.")
	def(IFineMead, "Aged mead", 48, 8, 30, "Mead left to age in the barrel: smooth, golden and warming. Worth twice a young mead.")
	def(IFineWine, "Aged bramble wine", 38, 6, 30, "Bramble wine given time: soft and deep. Fetches a good price.")
	def(IWine, "Southern red", 20, 4, 30, "Wine from the vineyards of the south, brought up by the caravan. Grapes don't ripen this far north.")
	def(IBeer, "Kingsbridge beer", 8, 8, 30, "Hopped beer from the Kingsbridge brewhouses, brought by the caravan. Keeps better than ale.")
	finishItems(IAppleJuice, IHerbTea, IGruit, IBrambleWine, IFineMead, IFineWine, IWine, IBeer)
	for id, s := range map[ItemID]float64{IGruit: 1.2, IBrambleWine: 1.5, IFineMead: 1.7, IFineWine: 1.6, IWine: 1.5, IBeer: 1.1} {
		drinkStrength[id] = s
	}
	Recipes = append(Recipes,
		Recipe{IAppleJuice, 2, StHand, map[ItemID]int{IApple: 3}, 1},
		Recipe{IHerbTea, 2, StCampfire, map[ItemID]int{IHerb: 1, IWater: 1}, 1},
		Recipe{IHerbTea, 2, StStove, map[ItemID]int{IHerb: 1, IWater: 1}, 1},
	)
	// the barrel's brews: the two-ingredient ones first, so they're chosen
	// when you carry both
	artisanRules = append([]artisanRule{
		{In: IWheat, N: 3, In2: IHerb, N2: 1, Out: IGruit, OutN: 4, Days: 4, Brew: true, Words: "gruit", Sours: 4},
		{In: IBerries, N: 3, In2: IHoney, N2: 1, Out: IBrambleWine, OutN: 3, Days: 6, Brew: true, Words: "bramble wine", Ages: 10, Fine: IFineWine},
		{In: IWheat, N: 3, Out: IAle, OutN: 4, Days: 4, Brew: true, Words: "ale", Sours: 4},
	}, artisanRules...)
	for i := range artisanRules {
		switch artisanRules[i].Out {
		case IMead:
			artisanRules[i].Ages, artisanRules[i].Fine = 8, IFineMead
		case ICider:
			artisanRules[i].Sours = 4
		}
	}
}

// ruleMaking: the rule a barrel's contents came from.
func ruleMaking(id ItemID) *artisanRule {
	for i := range artisanRules {
		if artisanRules[i].Out == id && artisanRules[i].Brew {
			return &artisanRules[i]
		}
	}
	return nil
}

// barrelAging: what time past ready does to what's in a barrel. Called
// each day for a barrel holding a brew that's ready (Stage <= 0).
func (w *World) barrelAging(o *Object) {
	id, n := vesselOut(o)
	r := ruleMaking(id)
	if r == nil {
		return
	}
	past := -o.Stage
	switch {
	case r.Sours > 0 && past > r.Sours:
		delete(o.Items, id)
		o.Items[ISpoiled] = n
		o.Foul = true
	case r.Ages > 0 && past >= r.Ages:
		delete(o.Items, id)
		o.Items[r.Fine] = n
	}
}

// barrelLine: how the brew in a barrel is coming on, to look at.
func barrelLine(o *Object) string {
	id, _ := vesselOut(o)
	if id == ISpoiled {
		return "It's turned to vinegar. Empty it and scrub the barrel."
	}
	r := ruleMaking(id)
	if r == nil || o.Stage > 0 {
		return ""
	}
	past := -o.Stage
	switch {
	case r.Sours > 0:
		if left := r.Sours - past; left > 0 {
			return fmt.Sprintf("Ready, and best drunk soon: it'll turn in %d day%s.", left, map[bool]string{true: "", false: "s"}[left == 1])
		}
		return "Ready, and on the turn. Draw it today."
	case r.Ages > 0:
		return fmt.Sprintf("Ready, and aging nicely: in %d more days it'll be fine.", r.Ages-past)
	}
	return "Ready."
}

// ScrubBarrel: wash out the lees with a flask of water.
func (w *World) ScrubBarrel(a *Actor, o *Object) string {
	if !o.Foul {
		return "It's clean."
	}
	id := IWater
	if a.Inv.Count(IWater) == 0 {
		id = IRiverWater
	}
	if !a.Inv.Take(id, 1) {
		return "The lees want scrubbing out before the next brew, and you've no water to do it with."
	}
	a.Inv.Add(IEmptyFlask, 1)
	o.Foul = false
	a.PlayAnim(AnSweep, HNone, 1.2)
	w.Sound("splash", a)
	return "You scrub the lees out of the barrel and rinse it. Clean, ready for the next brew."
}

// waterLeavesFlask: a recipe that used water gives you the flask back.
func waterLeavesFlask(a *Actor, r Recipe) {
	if r.Out == IWater || r.Out == IRiverWater {
		return
	}
	if n := r.In[IWater] + r.In[IRiverWater]; n > 0 {
		a.Inv.Add(IEmptyFlask, n)
	}
}

// drinkEffects: the particular good of a drink, past slaking thirst.
func (w *World) drinkEffects(a *Actor, id ItemID) string {
	pd := a.P
	if pd == nil {
		return ""
	}
	switch id {
	case IHerbTea:
		pd.Needs.Warmth = math.Min(100, pd.Needs.Warmth+15)
		pd.Hangover = math.Max(0, pd.Hangover-90)
		a.HP = math.Min(a.MaxHP, a.HP+5)
		return "The tea warms you through."
	case IFineMead, IFineWine:
		pd.Needs.Warmth = math.Min(100, pd.Needs.Warmth+6)
		return "Smooth as silk, and warm all the way down."
	case IGruit:
		return "Bitter-sweet, with the garden in it."
	}
	return ""
}

// ---- the Kettle's casks

const (
	kegHolds    = 24 // mugs in a cask
	kegDays     = 3  // fermenting
	kegGrain    = 4  // wheat a brew
	kegTapBelow = 12
)

// kettleKegs: the casks behind the Kettle's bar.
func (w *World) kettleKegs(b *Building) []*Object {
	var out []*Object
	if b == nil {
		return nil
	}
	for _, o := range b.Map.Objects {
		if o.Kind == OKeg && o.Bld == b.ID && !o.Hidden {
			out = append(out, o)
		}
	}
	return out
}

// brewsOwnAle: a tavern with casks of its own makes its ale; its shelves
// aren't refilled from nowhere.
func (w *World) brewsOwnAle(b *Building) bool {
	return b != nil && b.Kind == BTavern && len(w.kettleKegs(b)) > 0
}

// seedKegs: the casks' state at the start (or in an older save, the ale
// that used to come up from the back room, now in a cask).
func (w *World) seedKegs(b *Building, fresh bool) {
	kegs := w.kettleKegs(b)
	for _, k := range kegs {
		if k.Items != nil {
			return // already brewing
		}
	}
	for i, k := range kegs {
		k.Items = map[ItemID]int{}
		if i == 0 {
			k.Items[IAle] = kegHolds
		} else if fresh {
			k.Items[IAle] = kegHolds
			k.Stage = 2
		}
	}
	if p := w.pantryOf(b); p != nil && fresh {
		if p.Items == nil {
			p.Items = map[ItemID]int{}
		}
		p.Items[IWheat] += 12
	}
}

// kegSteps: Marta's brewing: tap a ready cask, or brew into an empty one.
func (w *World) kegSteps(a *Actor, b *Building) []*Step {
	if !w.brewsOwnAle(b) {
		return nil
	}
	kegs := w.kettleKegs(b)
	// tap a ready cask when the bar's running low
	if b.Stock[IAle] < kegTapBelow {
		for _, k := range kegs {
			if k.Stage <= 0 && k.Items[IAle] > 0 {
				k := k
				return []*Step{goObj(k, SpUse), use(AnWork, HNone, 3, func(w *World, a *Actor) bool {
					n := min(k.Items[IAle], 30-b.Stock[IAle])
					if n <= 0 {
						return true
					}
					k.Items[IAle] -= n
					b.Stock[IAle] += n
					if k.Items[IAle] == 0 {
						a.Say("That's the last of this cask.", 2.5)
					}
					return true
				})}
			}
		}
	}
	// brew into an empty cask, mornings, with grain in the pantry
	h := w.Hour()
	pantry := w.pantryOf(b)
	stove := w.objIn(b, OStove)
	if h < 6 || h > 14 || pantry == nil || stove == nil {
		return nil
	}
	for _, k := range kegs {
		if k.Items[IAle] > 0 || k.Stage > 0 {
			continue
		}
		if pantry.Items[IWheat] < kegGrain {
			if pantry.Items[IWheat] == 0 && k == kegs[0] && b.Stock[IAle] < 6 && a.BubbleT <= 0 {
				a.Say("No grain for the brewing. Ale's going to run dry.", 3)
			}
			return nil
		}
		k := k
		return []*Step{
			goObj(stove, SpUse), useTick(AnWork, HNone, 40, func(w *World, a *Actor, dm float64) {
				if w.amb().Chance(dm * 0.5) {
					w.EmitAmb(stove.Map, PSteam, stove.X, stove.Y-34, 10, 1, 0xffffff)
				}
			}, func(w *World, a *Actor) bool {
				if pantry.Items[IWheat] < kegGrain {
					return false
				}
				pantry.Items[IWheat] -= kegGrain
				return true
			}),
			goObj(k, SpUse), use(AnWork, HNone, 5, func(w *World, a *Actor) bool {
				if k.Items == nil {
					k.Items = map[ItemID]int{}
				}
				k.Items[IAle] = kegHolds
				k.Stage = kegDays
				a.Say("There. Three days and it'll be fit to drink.", 3)
				return true
			}),
		}
	}
	return nil
}

// kegsDay: the casks ferment.
func (w *World) kegsDay() {
	b := w.BuildingByKind(BTavern)
	for _, k := range w.kettleKegs(b) {
		if k.Stage > 0 {
			k.Stage--
		}
	}
}

// kegLine: what you can see of a cask.
func kegLine(o *Object) string {
	switch {
	case o.Items == nil:
		return ""
	case o.Stage > 0:
		return fmt.Sprintf("Working: %d more day%s before it's fit to drink.", o.Stage, map[bool]string{true: "", false: "s"}[o.Stage == 1])
	case o.Items[IAle] > 0:
		return fmt.Sprintf("Tapped, about %d mugs left in it.", o.Items[IAle])
	}
	return "Empty, waiting for the next brew."
}

func paintBrewIcon(m *Img, id ItemID) bool {
	bottle := func(c uint32) {
		m.FillRect(5, 6, 6, 8, e.Hex(c))
		m.FillRect(7, 2, 2, 4, e.Hex(c))
		m.FillRect(7, 1, 2, 1, e.Hex(0x8a5a32))
		m.FillRect(6, 7, 1, 5, e.Lighten(e.Hex(c), 0.4))
	}
	cup := func(c uint32) {
		m.FillRect(4, 6, 8, 8, e.Hex(0xd8d0c0))
		m.FillRect(5, 6, 6, 2, e.Hex(c))
		m.FillRect(12, 8, 2, 3, e.Hex(0xd8d0c0))
	}
	mug := func(c uint32) {
		m.FillRect(4, 5, 8, 9, e.Hex(0x8a5a32))
		m.FillRect(5, 4, 6, 2, e.Hex(c))
		m.FillRect(12, 7, 2, 4, e.Hex(0x6a4428))
	}
	switch id {
	case IAppleJuice:
		cup(0xe0c050)
	case IHerbTea:
		cup(0x8aa050)
		m.Set(7, 3, e.Hex(0xe0e0e0))
		m.Set(9, 2, e.Hex(0xe0e0e0))
	case IGruit:
		mug(0xc8b070)
	case IBeer:
		mug(0xf0e0a0)
	case IBrambleWine:
		bottle(0x4a1a3a)
	case IFineWine:
		bottle(0x3a0a2a)
		m.HLine(5, 10, 10, e.Hex(0xe8dcc0))
	case IFineMead:
		bottle(0xd09820)
		m.HLine(5, 10, 10, e.Hex(0xe8dcc0))
	case IWine:
		bottle(0x7a1a2a)
	default:
		return false
	}
	return true
}

// brewLabel: the words for what a rule takes, for the action label.
func (r *artisanRule) inputs() string {
	s := fmt.Sprintf("%d %s", r.N, strings.ToLower(Items[r.In].Name))
	if r.In2 != INone {
		s += fmt.Sprintf(", %d %s", r.N2, strings.ToLower(Items[r.In2].Name))
	}
	return s
}

// barrelShort: a few words on a ready brew, for the action label.
func barrelShort(o *Object) string {
	id, _ := vesselOut(o)
	r := ruleMaking(id)
	if r == nil || o.Stage > 0 {
		return ""
	}
	past := -o.Stage
	switch {
	case r.Sours > 0:
		return fmt.Sprintf(" (turns in %d days)", max(0, r.Sours-past)+1)
	case r.Ages > 0:
		return fmt.Sprintf(" (fine in %d days)", r.Ages-past)
	}
	return ""
}
