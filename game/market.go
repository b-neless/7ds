package game

// The market: stalls round the plaza are staffed by the people who produce
// what's on them. The farmer brings vegetables in the morning, the fisher
// sells the day's catch, the herbalist cries her remedies, the woodcutter
// sells kindling. A keeper sells from their own pack, so a stall runs dry
// when they do; passers-by with coin buy now and then, and so can you while
// someone is behind the counter.

type stallDef struct {
	items []ItemID
	from  int // hour the keeper sets up
	to    int // hour they pack up
	lines []string
}

var stallDefs = map[string]stallDef{
	"Produce stall":  {[]ItemID{ICarrot, ICabbage, IEgg}, 8, 12, []string{"Carrots! Cabbages! Pulled this morning!", "Fresh from the field, fresh to your pot!", "Best greens in the valley."}},
	"Fish stall":     {[]ItemID{IFish}, 9, 13, []string{"Trout from the Wend, still cold!", "Fish! Fresh fish!", "Caught at dawn, gone by noon!"}},
	"Herb stall":     {[]ItemID{IHerb}, 10, 16, []string{"Silverleaf! Good for cuts and colds!", "Remedies, fresh this morning!", "Feeling poorly? I can help."}},
	"Woodware stall": {[]ItemID{IFirewood}, 10, 13, []string{"Dry kindling, split this week!", "Firewood! Keep the chill out!", "Seasoned logs, cheap as you like."}},
}

// Market day. Every Starday the square fills: the stallholders stay at
// their counters from eight till three, folk with time on their hands go
// down to browse (and buy, from the stallholders and from you), and a
// stall of your own does better business than any other day.

const marketWeekDay = 5 // Starday

func (w *World) marketDay() bool { return w.WeekDay() == marketWeekDay && !w.Festival }

// marketHours: when a stall is staffed today.
func (w *World) marketHours(d stallDef) (int, int) {
	if w.marketDay() {
		return min(d.from, 8), max(d.to, 15)
	}
	return d.from, d.to
}

// planMarket: a turn round the stalls.
func (w *World) planMarket(a *Actor) *Activity {
	var stalls []*Object
	for _, o := range w.Over.Objects {
		if o.Kind == OStall && len(o.Spots) > 1 {
			stalls = append(stalls, o)
		}
	}
	if len(stalls) == 0 {
		return nil
	}
	var st []*Step
	for i := 0; i < 3; i++ {
		o := stalls[w.amb().Intn(len(stalls))]
		spot := 1 + w.amb().Intn(len(o.Spots)-1)
		st = append(st, goObjSpot(o, spot), useTick(AnIdle, HNone, 3+w.amb().Float()*4, func(w *World, a *Actor, dm float64) {
			if a.BubbleT <= 0 && w.amb().Chance(dm*0.05) {
				a.Say(pickAmb(w, "Mm, what's good today?", "How much for that?", "Busy one this week.", "I'll come back for that."), 2.5)
			}
		}, nil))
	}
	act := newAct(ActShop, "browsing the market", st...)
	act.Until = w.Clock + 60
	return act
}

// marketMorning: the word goes round at eight.
func (w *World) marketMorning() {
	p := w.Player
	if !w.marketDay() || p == nil || p.Map != w.Over {
		return
	}
	w.Toast("It's market day: the square will be busy till three.", 0xf0e0a0)
}

func (w *World) stallNamed(name string) *Object {
	if w.Over == nil {
		return nil
	}
	for _, o := range w.Over.Objects {
		if o.Kind == OStall && o.Name == name {
			return o
		}
	}
	return nil
}

func stallStock(a *Actor, d stallDef) ItemID {
	for _, id := range d.items {
		if a.Inv.Count(id) > 0 {
			return id
		}
	}
	return INone
}

// hawkSteps sends a producer to their stall if it's market hours and they
// have something to sell; nil otherwise.
func (w *World) hawkSteps(a *Actor, name string, min int) []*Step {
	d, ok := stallDefs[name]
	st := w.stallNamed(name)
	if !ok || st == nil || len(st.Spots) == 0 {
		return nil
	}
	h := int(w.Hour())
	n := 0
	for _, id := range d.items {
		n += a.Inv.Count(id)
	}
	from, to := w.marketHours(d)
	if h < from || h >= to || n < min {
		return nil
	}
	return []*Step{goObjSpot(st, 0), useTick(AnIdle, HNone, 45, func(w *World, a *Actor, dm float64) {
		if a.BubbleT <= 0 && w.Rng.Chance(dm*0.05) {
			a.Say(pickStr(w, d.lines...), 3)
		}
		if w.Rng.Chance(dm * 0.025) {
			w.passerBuys(st, a, d)
		}
	}, nil)}
}

// passerBuys: someone walking past the stall with coin buys one thing.
func (w *World) passerBuys(st *Object, keeper *Actor, d stallDef) {
	id := stallStock(keeper, d)
	if id == INone {
		return
	}
	price := w.Price(nil, id, true)
	for _, b := range w.Actors {
		if b == keeper || b == w.Player || b.NPC == nil || b.Map != st.Map || !b.Alive() || b.Sleeping || b.Coins < price {
			continue
		}
		if dist(b.X, b.Y, st.X, st.Y) > 3*TS {
			continue
		}
		b.Coins -= price
		keeper.Coins += price
		keeper.Inv.Take(id, 1)
		b.Inv.Add(id, 1)
		if b.BubbleT <= 0 {
			b.Say(pickStr(w, "I'll take one of those.", "One, please.", "Go on then."), 2.5)
		}
		return
	}
}

// stallKeeper is whoever is standing behind the stall right now.
func (w *World) stallKeeper(st *Object) *Actor {
	if st == nil || len(st.Spots) == 0 {
		return nil
	}
	k := st.Spots[0].Res
	if k == nil || !k.Alive() || k.Map != st.Map {
		return nil
	}
	sx, sy := st.SpotPos(0)
	if dist(k.X, k.Y, sx, sy) > TS {
		return nil
	}
	return k
}

// stallAction is the interaction label for a stall: what you can buy, from
// whom, at what price, or why you can't.
func (w *World) stallAction(a *Actor, st *Object) string {
	d, ok := stallDefs[st.Name]
	if !ok {
		return ""
	}
	k := w.stallKeeper(st)
	if k == nil {
		return ""
	}
	id := stallStock(k, d)
	if id == INone {
		return ""
	}
	return "Buy " + Items[id].Name + " (" + itoa(w.PlayerPrice(nil, k, id, true)) + "g)"
}

func (w *World) buyAtStall(a *Actor, st *Object) (string, bool) {
	d, ok := stallDefs[st.Name]
	if !ok {
		return "", false
	}
	k := w.stallKeeper(st)
	if k == nil {
		return "Nobody's minding the stall.", true
	}
	id := stallStock(k, d)
	if id == INone {
		return k.Name + " has sold out.", true
	}
	if msg := w.RefusesService(k); msg != "" {
		k.Say(msg, 3)
		return "", true
	}
	price := w.PlayerPrice(nil, k, id, true)
	if w.Admin.On(CheatInfGold) {
		price = 0
	}
	if a.Coins < price {
		return "You can't afford that.", true
	}
	a.Coins -= price
	k.Coins += price
	k.Inv.Take(id, 1)
	a.Inv.Add(id, 1)
	w.Sound("coin", a)
	if k.NPC != nil {
		k.NPC.R(a.ID).Fam += 1
	}
	k.Say(pickStr(w, "Thank you kindly!", "Enjoy it!", "Come again!"), 2.5)
	return "Bought " + Items[id].Name + " for " + itoa(price) + " gold.", true
}
