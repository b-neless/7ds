package game

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Looking after little ones (BIRTH §41-72, §171-180). Every baby and small
// child in the valley, yours or anyone's, villager's child or you, has a
// record of how they are (fed, rested, comfortable, clean) and who has them
// and who's minding them. The same care reaches every one of them: the
// player gets no other parents and no other rules.
//
// Needs fall with the real clock (a newborn wants feeding every few hours
// and sleeps most of the day; a toddler less of both). A baby with a need
// cries: hungry, wet, overtired, or just wanting to be held. Crying is
// heard by those near enough (in the same house, or close by outside);
// whoever's minding them, or failing that whichever of the family hears,
// comes on foot (nobody appears from nowhere), picks the child up and
// tries what they think is wrong: a feed, a change, rocking, settling to
// sleep. Their first guess isn't always right: a carer who's raised
// children before, or knows this one well, guesses better, and everyone
// learns. Feeds are real: a mother nurses (discreetly), anyone else
// spoons milk from the family's own pantry, and when there's none the
// child is taken to the mother or milk is bought. Changes use the family's
// swaddling cloths, which get washed. A sleeping baby is laid in its
// cradle (one the family made, or the parents' bed when there's none).
// Parents go about their own lives: before work they hand the child to
// whoever's home to mind them; a mother rests for a few days after the
// birth. Children too young to walk never wander off on their own.

// InfantCare: how a little one is, and who's looking after them.
type InfantCare struct {
	Hunger, Energy, Comfort, Clean float64 // 100 is well
	Thrive                         float64 // how well fed they've been kept, a running measure (0..1)
	Crying                         bool
	CryWhy                         string  // what's really the matter ("held": wants holding)
	CryT                           float64 // minutes crying this time
	Asked                          float64 // minutes of crying you chose to do
	Carrier                        int     // who has them in their arms (0: put down)
	Minder                         int     // who's responsible just now
	Tried                          []string
	Cradle                         bool // lying in their cradle or bed
	Cloths, Soiled                 int  // the family's swaddling cloths, clean and waiting for the wash
	Feeds                          int  // feeds given, all told
	Tender                         int  // who's coming to see to them now (0: nobody)
	OldLinen                       bool // the household's old linen already cut up for them
	LastSeen                       float64
	HeldAt                         float64 // when they were last picked up
}

// careAge: young enough to need looking after like this.
func (w *World) careAge(a *Actor) bool {
	if a == nil {
		return false
	}
	if a.P != nil {
		return bornInWorld(a) && w.ageYears(a) < 2.5*growScale(a)
	}
	return a.NPC != nil && isChild(a) && w.AgeOf(a) < 2.5*growScale(a)
}

func (w *World) careOf(a *Actor) *InfantCare {
	if w.Care == nil || a == nil {
		return nil
	}
	return w.Care[a.ID]
}

func (w *World) ensureCare(a *Actor) *InfantCare {
	if w.Care == nil {
		w.Care = map[int]*InfantCare{}
	}
	c := w.Care[a.ID]
	if c == nil {
		c = &InfantCare{Hunger: 80, Energy: 70, Comfort: 70, Clean: 90, Thrive: 1}
		w.Care[a.ID] = c
	}
	return c
}

// carersOf: who looks after a child: their parents, the grown-ups of their
// household, and brothers and sisters old enough to.
func (w *World) carersOf(c *Actor) []*Actor {
	var out []*Actor
	seen := map[int]bool{}
	add := func(a *Actor) {
		if a == nil || seen[a.ID] || a == c || a.NPC == nil || a.NPC.Dead || a.Removed || a.NPC.Away != "" || a.NPC.Jailed {
			return
		}
		if w.AgeOf(a) < 11 {
			return
		}
		seen[a.ID] = true
		out = append(out, a)
	}
	var parents [2]int
	var home *Building
	switch {
	case c.P != nil:
		parents = c.P.Parents
		home = w.homeOfChild(c)
		if g := w.actorByID(c.P.Guardian); c.P.Guardian != 0 && g != nil {
			add(g) // whoever took you in
		}
	case c.NPC != nil:
		parents = c.NPC.Parents
		home = c.NPC.Home
	}
	for _, id := range parents {
		add(w.actorByID(id))
	}
	if home != nil {
		for _, r := range home.Residents {
			if r != nil && r.NPC != nil && !isChild(r) {
				add(r)
			}
		}
		for _, r := range home.Residents {
			if r != nil && r.NPC != nil && isChild(r) && w.AgeOf(r) >= 11 {
				add(r) // an older brother or sister
			}
		}
	}
	return out
}

// homeOfChild: where a little one lives.
func (w *World) homeOfChild(c *Actor) *Building {
	if c.NPC != nil {
		return c.NPC.Home
	}
	if c.P != nil {
		if h := w.homeOfParents(c); h != nil {
			return h // a living parent's, or a guardian's
		}
		for _, id := range c.P.Parents {
			if m := w.actorByID(id); m != nil && m.NPC != nil && m.NPC.Home != nil {
				return m.NPC.Home // the house they died in, until someone takes you in
			}
		}
	}
	return nil
}

// careAgeK: how much a little one's needs press, by stage (newborns most).
func (w *World) careAgeK(a *Actor) float64 {
	switch w.stageOf(a) {
	case StageNewborn:
		return 1
	case StageYoungInfant:
		return 0.85
	case StageOlderInfant:
		return 0.7
	}
	return 0.5
}

// careTick, each game minute: needs, sleep, crying, and who comes.
func (w *World) careTick() {
	// every little one has a record
	for _, a := range w.Actors {
		if a.NPC != nil && !a.Removed && !a.NPC.Dead && w.careAge(a) && w.careOf(a) == nil {
			c := w.ensureCare(a)
			if ca := a.CarriedBy; ca != nil {
				c.Carrier = ca.ID
			}
		}
	}
	if p := w.Player; w.careAge(p) && w.careOf(p) == nil {
		w.ensureCare(p)
	}
	ids := make([]int, 0, len(w.Care))
	for id := range w.Care {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		c := w.Care[id]
		a := w.actorByID(id)
		if a == nil || a.NPC != nil && a.NPC.Dead || a.P != nil && a.P.Dead || !w.careAge(a) {
			delete(w.Care, id) // grown out of it, or gone
			continue
		}
		w.careNeeds(a, c)
		w.careCrying(a, c)
	}
}

// careNeeds: a minute of a little one's life.
func (w *World) careNeeds(a *Actor, c *InfantCare) {
	k := w.careAgeK(a)
	carrier := w.actorByID(c.Carrier)
	if a.CarriedBy == nil {
		c.Carrier = 0
		carrier = nil
	} else {
		c.Carrier = a.CarriedBy.ID
		carrier = a.CarriedBy
		c.Cradle = false
	}
	if a.Sleeping {
		c.Hunger = math.Max(0, c.Hunger-0.22*k)
		c.Energy = math.Min(100, c.Energy+0.55)
	} else {
		c.Hunger = math.Max(0, c.Hunger-0.42*k)
		c.Energy = math.Max(0, c.Energy-0.85*k)
	}
	c.Clean = math.Max(0, c.Clean-0.3*k)
	switch {
	case carrier != nil && w.familiarTo(a, carrier) > 0.3:
		c.Comfort = math.Min(100, c.Comfort+1.5)
		w.grewFamiliar(a, carrier, 0.002)
	case carrier != nil:
		c.Comfort = math.Max(0, c.Comfort-0.4) // a stranger's arms
		w.grewFamiliar(a, carrier, 0.001)
	case a.Sleeping:
	default:
		c.Comfort = math.Max(0, c.Comfort-0.35*k)
	}
	c.Thrive = math.Max(0, math.Min(1, c.Thrive+(c.Hunger/100-0.4)*0.0005))
	// sleep comes when tired and held or lying down; worn right out, wherever
	// they are (FIXES §13); they wake hungry or rested
	switch {
	case !a.Sleeping && (c.Energy < 25 && (carrier != nil || c.Cradle) || c.Energy < 8) && c.Hunger > 20 && c.Asked <= 0:
		a.Sleeping = true
		c.Crying = false
	case a.Sleeping && (c.Energy >= 98 || c.Hunger < 18 || c.Clean < 8):
		a.Sleeping = false
	}
	// a little one gone hungry too long weakens (no one is spared that)
	if c.Hunger <= 0 {
		a.HP = math.Max(0, a.HP-0.05)
		if a.HP <= 0 && a.NPC != nil {
			w.KillActor(a, "want of care", nil)
		}
	}
	if a == w.Player {
		pd := a.P
		pd.Needs.Hunger, pd.Needs.Thirst, pd.Needs.Energy, pd.Needs.Hygiene = c.Hunger, c.Hunger, c.Energy, c.Clean
		if a.HP <= 0 {
			w.PlayerDies("want of care")
		}
	}
	if a.NPC != nil {
		a.NPC.Needs[NHunger], a.NPC.Needs[NEnergy], a.NPC.Needs[NComfort] = c.Hunger, c.Energy, c.Comfort
	}
}

// careCrying: what's wrong, if anything, and whether it's heard.
func (w *World) careCrying(a *Actor, c *InfantCare) {
	if c.Asked > 0 {
		c.Asked--
	}
	why := ""
	switch {
	case a.Sleeping:
	case c.Hunger < 30:
		why = "hungry"
	case c.Clean < 22:
		why = "wet"
	case c.Energy < 12:
		why = "tired"
	case c.Comfort < 22:
		why = "held"
	case c.Asked > 0:
		why = "held" // you're crying for someone: being held answers it
	}
	if why == "" {
		if c.Crying {
			c.Crying, c.CryT, c.Tried = false, 0, nil
			if a.NPC != nil && a.BubbleT <= 0 {
				a.Say("*settles*", 1.5)
			}
		}
		return
	}
	c.Crying, c.CryWhy = true, why
	c.CryT++
	if int(c.CryT)%3 == 1 && a.BubbleT <= 0 {
		a.Say(pickAmb(w, "Waaah!", "*wails*", "Waah... waah!", "*sobbing*"), 2)
		w.Sound("cry", a)
	}
	w.answerCrying(a, c)
}

// hears: whether someone would hear this child crying: in the same house,
// or close by out of doors (a little further when it's quiet at night).
func (w *World) hears(x, child *Actor) bool {
	if x.Map != child.Map {
		// a house is its own map: anyone inside it hears; outside, only by
		// the door
		return false
	}
	d := dist(x.X, x.Y, child.X, child.Y)
	if child.Map.Indoor {
		return d < 14*TS
	}
	r := 9.0
	if w.IsNight() {
		r = 12
	}
	return d < r*TS
}

// answerCrying: someone who hears comes.
func (w *World) answerCrying(a *Actor, c *InfantCare) {
	if t := w.actorByID(c.Tender); t != nil && t.NPC != nil && t.NPC.Act != nil && t.NPC.Act.Target == a && !t.NPC.Act.Done && !t.NPC.Act.Failed {
		return // someone's already coming, or seeing to it
	}
	c.Tender = 0
	var who *Actor
	carers := w.carersOf(a)
	// someone seeing to another little one finishes that first (two babies
	// crying at once pulled one mother back and forth between them, each
	// call undoing the other, and neither was ever fed)
	busy := func(x *Actor) bool {
		act := x.NPC.Act
		if act == nil || act.Kind != ActRespond || act.Target == nil || act.Target == a || act.Done || act.Failed {
			return false
		}
		// a younger one crying with hunger comes before an older one's
		// fretting (and never the other way, so they don't pull back and forth)
		if c.CryWhy == "hungry" && w.ageYears(a) < w.ageYears(act.Target) {
			if oc := w.careOf(act.Target); oc == nil || oc.CryWhy != "hungry" {
				return false
			}
		}
		return true
	}
	if cr := a.CarriedBy; cr != nil && cr.NPC != nil && !busy(cr) {
		who = cr // in someone's arms: they see to it
	}
	stuck := func(x *Actor) bool {
		// someone whose plans keep failing (somewhere they can't get out
		// of) can't come: someone else must
		return x.NPC.failLabel != "" || x.NPC.Act != nil && x.NPC.Act.Failed
	}
	if who == nil {
		for _, x := range carers {
			if x.ID == c.Minder && w.hears(x, a) && !busy(x) && !stuck(x) {
				who = x
			}
		}
	}
	if who == nil {
		best := math.Inf(1)
		for _, x := range carers {
			if !w.hears(x, a) || busy(x) || stuck(x) || x.NPC.Act != nil && !x.NPC.Act.Interruptible && x.NPC.Act.Kind != ActSleep {
				continue
			}
			if x.Sleeping && !w.wakesToCrying(x, a, c) {
				continue
			}
			if d := dist(x.X, x.Y, a.X, a.Y); d < best {
				who, best = x, d
			}
		}
	}
	if who == nil {
		return // nobody hears: the crying goes on until someone comes by
	}
	if who.Seat != nil || who.Sleeping {
		w.StandUp(who)
		who.Sleeping = false
	}
	c.Tender = who.ID
	w.SetActivity(who, w.planTend(who, a))
}

// wakesToCrying: a parent sleeps lightly for a crying baby, the longer it
// goes the surer.
func (w *World) wakesToCrying(x, a *Actor, c *InfantCare) bool {
	ch := 0.15 + 0.03*c.CryT
	if w.isParentOf(x, a) {
		ch += 0.25
	}
	return hash01(fmt.Sprintf("wake%d:%d:%.0f", x.ID, a.ID, w.Clock)) < ch
}

func (w *World) isParentOf(x, a *Actor) bool {
	var ps [2]int
	if a.P != nil {
		ps = a.P.Parents
	} else if a.NPC != nil {
		ps = a.NPC.Parents
	}
	return ps[0] == x.ID || ps[1] == x.ID
}

// careXP: how practised a carer is (children of their own raised, and
// crying seen to since).
func (w *World) careXP(x *Actor) float64 {
	v := 0.0
	if x.NPC != nil {
		v += 0.25 * float64(len(x.NPC.Children))
	}
	if w.CareXP != nil {
		v += w.CareXP[x.ID]
	}
	return math.Min(1, v)
}

// guessOrder: what a carer tries, in order. The real cause comes first
// more often for the practised, the patient and those who know the child.
func (w *World) guessOrder(x, a *Actor, c *InfantCare) []string {
	all := []string{"feed", "change", "rock", "settle"}
	right := map[string]string{"hungry": "feed", "wet": "change", "held": "rock", "tired": "settle"}[c.CryWhy]
	skill := 0.35 + 0.4*w.careXP(x) + 0.25*w.familiarTo(a, x)
	if x.NPC != nil {
		skill += 0.1 * (parentingOf(x.NPC).Patience - 0.5)
	}
	h := hash01(fmt.Sprintf("guess%d:%d:%.0f", x.ID, a.ID, w.Clock))
	var out []string
	if h < skill {
		out = append(out, right)
	}
	// then the rest, in the carer's own habit
	start := int(hash01(fmt.Sprintf("habit%d", x.ID)) * 4)
	for i := 0; i < 4; i++ {
		r := all[(start+i)%4]
		if !hasStr(out, r) {
			out = append(out, r)
		}
	}
	// what's been tried and didn't work this time goes last
	sort.SliceStable(out, func(i, j int) bool { return !hasStr(c.Tried, out[i]) && hasStr(c.Tried, out[j]) })
	return out
}

// planTend: going to the child, picking them up, and trying what might be
// the matter, one thing after another until it stops.
func (w *World) planTend(x, a *Actor) *Activity {
	c := w.ensureCare(a)
	steps := []*Step{}
	if o := x.CarryingActor; o != nil && o != a && w.careAge(o) {
		// arms full with another little one: set them down first (nobody
		// picks up a second baby with the first still in their arms)
		steps = append(steps, fxS(func(w *World, x *Actor) bool {
			w.putDownOther(x, o)
			return true
		}))
	}
	if cr := w.cradleOf(a); a.CarriedBy != x && c.Cradle && cr != nil && cr.Map == a.Map {
		// to the side of the cradle, and reach in
		steps = append(steps, goTo(cr.Map, cr.X, cr.Y+14))
		steps = append(steps, fxS(func(w *World, x *Actor) bool {
			w.takeChild(x, a)
			return true
		}))
	} else if a.CarriedBy != x {
		steps = append(steps, &Step{Kind: SFollow, Who: a, Dur: 30, Fx: func(w *World, x *Actor) bool {
			return dist(x.X, x.Y, a.X, a.Y) < 1.2*TS
		}})
		steps = append(steps, fxS(func(w *World, x *Actor) bool {
			w.takeChild(x, a)
			return true
		}))
	}
	for _, r := range w.guessOrder(x, a, c) {
		r := r
		steps = append(steps, w.remedyStep(x, a, r))
	}
	act := newAct(ActRespond, "seeing to "+littleName(a), steps...)
	act.Target = a
	act.Interruptible = false
	act.Until = w.Clock + 45
	return act
}

// remedyStep: one thing to try.
func (w *World) remedyStep(x, a *Actor, r string) *Step {
	label := map[string]Anim{"feed": AnSit, "change": AnWork, "rock": AnIdle, "settle": AnIdle}[r]
	dur := map[string]float64{"feed": 12, "change": 5, "rock": 6, "settle": 8}[r]
	return useTick(label, HNone, dur, nil, func(w *World, x *Actor) bool {
		c := w.careOf(a)
		if c == nil || !c.Crying && r != "settle" {
			return true // it's stopped: nothing more to do
		}
		if a.CarriedBy != x {
			return true
		}
		c.Tried = append(c.Tried, r)
		switch r {
		case "feed":
			w.feedChild(x, a, c)
		case "change":
			w.changeChild(x, a, c)
		case "rock":
			c.Comfort = math.Min(100, c.Comfort+45)
			if c.Asked > 0 {
				c.Asked = 0 // held, and that's all you wanted
			}
		case "settle":
			c.Comfort = math.Min(100, c.Comfort+20)
			if c.Energy < 60 {
				a.Sleeping = true // asleep in their arms; laid down when the carer takes them to the cradle
				c.Crying = false
			}
		}
		if !c.Crying || w.needSettled(c) {
			c.Crying, c.CryT, c.Tried = false, 0, nil
			if w.CareXP == nil {
				w.CareXP = map[int]float64{}
			}
			w.CareXP[x.ID] = math.Min(1, w.CareXP[x.ID]+0.01)
			w.grewFamiliar(a, x, 0.02)
		}
		return true
	})
}

// needSettled: nothing's the matter any more.
func (w *World) needSettled(c *InfantCare) bool {
	return c.Hunger >= 30 && c.Clean >= 22 && c.Energy >= 12 && c.Comfort >= 22 && c.Asked <= 0
}

// takeChild: into someone's arms (from wherever they are: the cradle, the
// floor, or another's arms, handed over), by someone within arm's reach of
// them (FIXES §16): nobody is lifted from across a room.
func (w *World) takeChild(x, a *Actor) bool {
	if x.CarryingActor != nil && x.CarryingActor != a || x.Hauling != nil {
		return false
	}
	if a.CarriedBy != x && !w.inArmsReach(x, a) {
		return false
	}

	if from := a.CarriedBy; from != nil && from != x {
		from.CarryingActor = nil // handed over
	}
	if a.Seat != nil {
		w.StandUp(a)
	}
	x.CarryingActor = a
	a.CarriedBy = x
	a.Cuddled = true
	if a.NPC != nil {
		a.NPC.Act = nil
	}
	c := w.ensureCare(a)
	c.Carrier, c.Cradle = x.ID, false
	c.HeldAt = w.Clock
	return true
}

// feedChild: a feed, from what there really is.
func (w *World) feedChild(x, a *Actor, c *InfantCare) {
	mother := w.actorByID(w.motherID(a))
	young := w.stageOf(a) <= StageOlderInfant
	switch {
	case x == mother && young:
		// nursing (discreetly): the mother's own strength goes into it
		c.Hunger = 100
		if x.NPC != nil {
			x.NPC.Needs[NHunger] = math.Max(0, x.NPC.Needs[NHunger]-4)
		}
	case w.takeFromHome(x, a, IMilk):
		c.Hunger = math.Min(100, c.Hunger+75) // spooned, a little at a time
	case !young && w.takeFromHome(x, a, IBread, IApple, IStew, IFlatbread, IOatcakes, IEelStew, IPlantainCake, IRootBake):
		c.Hunger = math.Min(100, c.Hunger+65) // mashed soft
	case mother != nil && mother != x && w.livingFree(mother) && young:
		// no milk in the house: to the mother (woken, if it's the night feed)
		if mother.Sleeping && (mother.Map == x.Map && dist(mother.X, mother.Y, x.X, x.Y) < 12*TS || mother.Map != x.Map && w.portalRoute(x.Map, mother.Map) != nil) {
			// asleep nearby, or up the stairs: someone goes and wakes her (a
			// mother asleep on the floor above was once never woken, and the
			// baby went hungry till morning)
			w.StandUp(mother)
			mother.Sleeping = false
			mother.Say(pickAmb(w, "Mm... give them here.", "Is it time again already?", "All right, all right."), 2)
		}
		if w.handTo(x, a, mother) {
			w.feedChild(mother, a, c) // she feeds them
		}
		return
	case w.buyMilk(x):
		c.Hunger = math.Min(100, c.Hunger+75)
	default:
		return // nothing to give: the hunger goes on
	}
	c.Feeds++
	if a == w.Player {
		w.devOf(a) // fed and held: the face grows familiar
	}
}

// motherID: a child's mother.
func (w *World) motherID(a *Actor) int {
	if a.P != nil {
		return a.P.Parents[0]
	}
	if a.NPC != nil {
		return a.NPC.Parents[0]
	}
	return 0
}

// takeFromHome: one of these from the family's pantry (or the carer's own
// pocket).
func (w *World) takeFromHome(x, a *Actor, ids ...ItemID) bool {
	for _, id := range ids {
		if x.Inv != nil && x.Inv.Take(id, 1) {
			return true
		}
	}
	if pan := w.pantryOf(w.homeOfChild(a)); pan != nil && pan.Items != nil {
		for _, id := range ids {
			if pan.Items[id] > 0 {
				pan.Items[id]--
				return true
			}
		}
	}
	return false
}

// buyMilk: a carer with a coin buys milk at the store (if it has any).
func (w *World) buyMilk(x *Actor) bool {
	if lp := w.livePlace(regionOf(x)); lp != nil {
		// out in the realm: from whoever keeps a cow or goats in the place
		price := max(1, Items[IMilk].Price)
		if x.Coins < price {
			return false
		}
		x.Coins -= price
		return true
	}
	b := w.BuildingByKind(BStore)
	if b == nil || b.Stock[IMilk] <= 0 {
		return false
	}
	price := max(1, Items[IMilk].Price)
	if x.Coins < price {
		return false
	}
	x.Coins -= price
	b.Stock[IMilk]--
	if b.Owner != nil {
		b.Owner.Coins += price
	}
	return true
}

// changeChild: a clean cloth, if the family has one; the soiled ones are
// washed when the clean run out.
func (w *World) changeChild(x, a *Actor, c *InfantCare) {
	if c.Cloths <= 0 {
		w.clothsFor(x, a, c)
	}
	if c.Cloths <= 0 && c.Soiled > 0 {
		c.Cloths, c.Soiled = c.Soiled, 0 // rinsed out in the wash-water
	}
	if c.Cloths <= 0 && !c.OldLinen {
		c.OldLinen = true
		c.Cloths = 3 // an old shirt of the household's, torn into cloths
	}
	if c.Cloths <= 0 {
		return // nothing clean to put on
	}
	c.Cloths--
	c.Soiled++
	c.Clean = 100
}

// clothsFor: the family's swaddling: a length of cloth from the house cut
// up, or bought at the store.
func (w *World) clothsFor(x, a *Actor, c *InfantCare) {
	if w.takeFromHome(x, a, ICloth) || w.takeFromHomeChest(a, ICloth) {
		c.Cloths += 4
		return
	}
	b := w.BuildingByKind(BStore)
	if b != nil && b.Stock[ICloth] > 0 && x.Coins >= Items[ICloth].Price {
		x.Coins -= Items[ICloth].Price
		b.Stock[ICloth]--
		c.Cloths += 4
	}
}

// takeFromHomeChest: from a chest in the child's home.
func (w *World) takeFromHomeChest(a *Actor, id ItemID) bool {
	home := w.homeOfChild(a)
	if home == nil {
		return false
	}
	for _, o := range home.Map.Objects {
		if o.Kind == OChest && o.Bld == home.ID && o.Items != nil && o.Items[id] > 0 {
			o.Items[id]--
			return true
		}
	}
	return false
}

// handTo: a child passed from one to another (both have to be willing:
// the other takes them only if their arms are free).
func (w *World) handTo(from, a, to *Actor) bool {
	if to == nil || to.Hauling != nil || to.Sleeping {
		return false
	}
	if o := to.CarryingActor; o != nil && o != a {
		if !w.careAge(o) || to.Map != from.Map || dist(to.X, to.Y, from.X, from.Y) > armsReach {
			if !w.careAge(o) {
				return false
			}
			// arms full with another little one: they'll set them down when
			// they come over (below)
		} else if !w.putDownOther(to, o) {
			return false
		}
	}
	if to.Map != from.Map && w.portalRoute(from.Map, to.Map) == nil {
		return false
	}
	if to.Map != from.Map || dist(to.X, to.Y, from.X, from.Y) > armsReach {
		// they come over for them: down the stairs, across the room (once, a
		// carer took a hungry baby upstairs to a mother resting after the
		// birth, couldn't reach her bed, and the baby went unfed for hours;
		// the one being fetched knows the way from where they are)
		w.SetActivity(to, newAct(ActRespond, "coming for "+littleName(a),
			fxS(func(w *World, x *Actor) bool {
				if o := x.CarryingActor; o != nil && o != a {
					w.putDownOther(x, o) // the other little one set down first
				}
				return true
			}),
			&Step{Kind: SFollow, Who: from, Dur: 30, Fx: func(w *World, x *Actor) bool { return dist(x.X, x.Y, from.X, from.Y) < 1.5*TS }},
			fxS(func(w *World, x *Actor) bool {
				if a.CarriedBy == from && w.handTo(from, a, x) {
					// handed over for a feed: she feeds them there and then
					if c := w.careOf(a); c != nil && c.Hunger < 60 && x.ID == w.motherID(a) {
						w.feedChild(x, a, c)
					}
				}
				return true
			})))
		return false
	}
	if from.CarryingActor == a {
		from.CarryingActor = nil
	}
	w.takeChild(to, a)
	c := w.ensureCare(a)
	c.Minder = to.ID
	if to.NPC != nil {
		to.Say(pickAmb(w, "Give them here.", "Come to me, little one.", "There we are."), 2)
	}
	return true
}

// cradleOf: where a little one sleeps: their cradle, or the parents' bed.
func (w *World) cradleOf(a *Actor) *Object {
	home := w.homeOfChild(a)
	if home == nil {
		return nil
	}
	for _, o := range home.Map.Objects {
		if o.Kind == OCradle && o.Bld == home.ID && !o.Hidden {
			return o
		}
	}
	if m := w.actorByID(w.motherID(a)); m != nil && m.NPC != nil && m.NPC.Bed != nil {
		return m.NPC.Bed
	}
	return nil
}

// layDown: a child from the carer's arms into the cradle, by a carer
// standing at its side (FIXES §10-12). A carer anywhere else has to walk
// there first: nobody is put to bed from across the room.
func (w *World) layDown(x, a *Actor) bool {
	cr := w.cradleOf(a)
	if cr == nil || cr.Map != x.Map || dist(cr.X, cr.Y, x.X, x.Y) > layDownReach {
		return false
	}
	if a.CarriedBy != nil && a.CarriedBy != x {
		return false // in someone else's arms
	}
	if x.CarryingActor == a {
		x.CarryingActor = nil
	}
	a.CarriedBy, a.Cuddled = nil, false
	a.Map = cr.Map
	a.X, a.Y = cr.X, cr.Y-4
	if len(cr.Spots) > 0 {
		a.X, a.Y = cr.SpotPos(0)
	}
	c := w.ensureCare(a)
	c.Carrier, c.Cradle = 0, true
	return true
}

// layDownReach: how near the cradle a carer must stand to lay a child in
// it (arm's length, and the bed's own size).
const layDownReach = 2.2 * TS

// armsReach: how near someone must be to take a child into their arms.
const armsReach = 1.7 * TS

// inArmsReach: near enough to pick a child up: beside them, or beside the
// one holding them (a handing over).
func (w *World) inArmsReach(x, a *Actor) bool {
	if x.Map != a.Map {
		return false
	}
	if c := a.CarriedBy; c != nil {
		return c.Map == x.Map && dist(x.X, x.Y, c.X, c.Y) <= armsReach
	}
	if d := dist(x.X, x.Y, a.X, a.Y); d <= armsReach {
		return true
	}
	// lying in a cradle or a bed: reached across it from its side
	if cc := w.careOf(a); cc != nil && cc.Cradle {
		if cr := w.cradleOf(a); cr != nil && cr.Map == x.Map {
			return dist(x.X, x.Y, cr.X, cr.Y) <= armsReach+float64(max(cr.TW, cr.TH))*TS/2 && dist(x.X, x.Y, a.X, a.Y) <= 3*TS
		}
	}
	return false
}

// familiarTo: how well a little one knows someone (faces and voices learnt
// by being with them).
func (w *World) familiarTo(a, x *Actor) float64 {
	if a.P != nil {
		return w.devOf(a).Familiar[x.ID]
	}
	if a.NPC != nil {
		return math.Min(1, a.NPC.R(x.ID).Fam/100)
	}
	return 0
}

func (w *World) grewFamiliar(a, x *Actor, amt float64) {
	if a.P != nil {
		d := w.devOf(a)
		before := d.Familiar[x.ID]
		d.Familiar[x.ID] = math.Min(1, before+amt)
		if before < 0.25 && d.Familiar[x.ID] >= 0.25 && x.NPC != nil && !w.isParentOf(x, a) {
			// someone new comes to be a face they know (BIRTH §98): kept,
			// with the day, as first sights are
			w.firstSight(a, fmt.Sprintf("met:%d", x.ID), "to "+firstName(x.Name))
			w.rememberChildhood(a, x.ID, "came to know")
		}
		return
	}
	if a.NPC != nil {
		r := a.NPC.R(x.ID)
		r.Fam = math.Min(100, r.Fam+amt*100)
	}
}

// ---------------------------------------------------------------------------
// The family's day around a little one.

// carePlan: what comes before anything else in a day: a baby's own day (they
// don't go anywhere by themselves), a mother lying in, and a carer handing
// the child on before work.
func (w *World) carePlan(a *Actor, blk ActKind) *Activity {
	n := a.NPC
	if n == nil {
		return nil
	}
	if w.careAge(a) && !w.can(a, CapWalk) {
		// a baby: wherever they've been put, awake or asleep
		act := newAct(ActIdle, "being looked after", use(AnIdle, HNone, 30, nil))
		if a.Sleeping {
			act.Label = "asleep"
		}
		return act
	}
	// carrying a little one: off to work or to bed, hand them on first
	if c := a.CarryingActor; c != nil && w.careAge(c) {
		if blk == ActWork && !w.lyingIn(a) || blk == ActSleep || n.Needs[NEnergy] < 6 {
			if act := w.planHandOn(a, c, blk); act != nil {
				return act
			}
		}
		// asleep in your arms at home: carried to the cradle and laid down
		if act := w.planPutDown(a, c); act != nil {
			return act
		}
		// awake, content and held a good while: set down to play
		if act := w.planSetDown(a, c, blk); act != nil {
			return act
		}
	}
	if d, ok := w.LyingIn[a.ID]; ok {
		if w.dayIndex() > d {
			delete(w.LyingIn, a.ID)
		} else if eat := w.lyingInMeal(a, blk); eat != nil {
			return eat // up for something to eat (she has to eat to feed the baby)
		} else if home := n.Home; home != nil {
			// lying in after the birth: resting at home, the baby with her
			x, y := home.Center()
			if n.Bed != nil {
				if blk == ActSleep && a.CarryingActor == nil {
					return newAct(ActSleep, "resting after the birth", goObj(n.Bed, SpSleep), use(AnSleep, HNone, 60, nil))
				}
				return newAct(ActRelax, "resting after the birth", goObj(n.Bed, SpSleep), fxS(func(w *World, a *Actor) bool {
					a.Sleeping = false // sitting up in bed
					return true
				}), use(AnIdle, HNone, 40, nil))
			}
			return newAct(ActRelax, "resting after the birth", goTo(home.Map, x, y), use(AnIdle, HNone, 40, nil))
		}
	}
	return nil
}

// lyingInMeal: a mother lying in still eats: what's in the house.
func (w *World) lyingInMeal(a *Actor, blk ActKind) *Activity {
	n := a.NPC
	if n.Needs[NHunger] >= 35 || blk == ActSleep {
		return nil
	}
	if n.Region != "" {
		if lp := w.livePlace(n.Region); lp != nil {
			return w.regionEat(a, lp)
		}
		return nil
	}
	return w.planEat(a)
}

// planPutDown: a baby who's fallen asleep in a carer's arms, at home, is
// carried to their cradle and laid in it: walked there, put down, tucked in.
// Away from home (out, at work, travelling) they stay in the carer's arms.
func (w *World) planPutDown(x, c *Actor) *Activity {
	if !c.Sleeping {
		return nil
	}
	cr := w.cradleOf(c)
	if cr == nil || cr.Map != x.Map || dist(cr.X, cr.Y, x.X, x.Y) > 14*TS {
		return nil
	}
	if home := w.homeOfChild(c); home == nil || w.BuildingAt(x.Map, x.X, x.Y) != home {
		return nil
	}
	return newAct(ActRespond, "putting "+littleName(c)+" down to sleep",
		goTo(cr.Map, cr.X, cr.Y+14),
		fxS(func(w *World, x *Actor) bool {
			if w.layDown(x, c) {
				x.Say(w.bedtimeWords(x, c), 4)
			}
			return true
		}))
}

// planHandOn: before going off, the child goes to someone who'll mind
// them at home, or into the cradle asleep; if nobody's there, they come too.
func (w *World) planHandOn(x, c *Actor, blk ActKind) *Activity {
	cc := w.ensureCare(c)
	minder := w.handOnMinder(x, c)
	if c.Sleeping || blk == ActSleep {
		// bedtime: into the cradle, not into another pair of tired arms
		if cr := w.cradleOf(c); cr != nil {
			return newAct(ActRespond, "putting "+littleName(c)+" down",
				goTo(cr.Map, cr.X, cr.Y+14),
				fxS(func(w *World, x *Actor) bool {
					w.layDown(x, c)
					x.Say(w.bedtimeWords(x, c), 4) // each household its own way (family_time.go)
					if c == w.Player {
						w.hearLine(c, x, "Goodnight, little one. Sleep now.", 1)
					}
					return true
				}))
		}
	}
	if minder != nil && blk != ActSleep && minder.NPC.BlockAt(w.Hour()) != ActSleep {
		return newAct(ActRespond, "handing "+littleName(c)+" to "+firstName(minder.Name),
			&Step{Kind: SFollow, Who: minder, Dur: 20, Fx: func(w *World, x *Actor) bool { return dist(x.X, x.Y, minder.X, minder.Y) < 1.5*TS }},
			fxS(func(w *World, x *Actor) bool {
				w.handTo(x, c, minder)
				return true
			}))
	}
	cc.Minder = x.ID // nobody else: the child comes along
	return nil
}

// handOnMinder: someone at home who could take a little one from x (nil if
// nobody: then the child goes along with them).
func (w *World) handOnMinder(x, c *Actor) *Actor {
	home := w.homeOfChild(c)
	for _, o := range w.carersOf(c) {
		if o == x || o.Sleeping || o.CarryingActor != nil {
			continue
		}
		ob := o.NPC.BlockAt(w.Hour())
		if ob == ActWork && o.NPC.Work != nil && o.NPC.Work != home {
			continue // they're off to their own work
		}
		if ob == ActWork && o.NPC.Region != "" && o.NPC.Occupation != "" && o.NPC.Occupation != "none" && !w.lyingIn(o) && !w.IsRestDay() {
			continue // out in the realm, off to their trade
		}
		if home != nil && o.Map == home.Map || home == nil && o.Map == x.Map && dist(o.X, o.Y, x.X, x.Y) < 12*TS {
			return o
		}
	}
	return nil
}

// putDownOther: a little one set down out of someone's arms to free them
// (into the cradle if it's free and they're asleep; on the floor by them
// to play otherwise).
func (w *World) putDownOther(x, o *Actor) bool {
	if x.CarryingActor != o {
		return true
	}
	if o.Sleeping && w.layDown(x, o) {
		return true
	}
	if w.setDownToPlay(x, o) {
		return true
	}
	x.CarryingActor, o.CarriedBy, o.Cuddled = nil, nil, false
	o.Map, o.X, o.Y = x.Map, x.X, x.Y+10
	w.Unstick(o)
	if oc := w.careOf(o); oc != nil {
		oc.Carrier = 0
	}
	return true
}

// lyingIn: a mother resting after a birth.
func (w *World) lyingIn(a *Actor) bool {
	d, ok := w.LyingIn[a.ID]
	return ok && w.dayIndex() <= d
}

// minderCheck, every half hour or so: whoever's minding a child they
// haven't got with them goes to look in on them.
func (w *World) minderCheck() {
	for id, c := range w.Care {
		a := w.actorByID(id)
		if a == nil || a.CarriedBy != nil || c.Crying {
			continue
		}
		m := w.actorByID(c.Minder)
		if m == nil || m.NPC == nil || !w.livingFree(m) || m.Sleeping {
			// no minder: one of the family takes it on
			for _, x := range w.carersOf(a) {
				if !x.Sleeping && w.livingFree(x) {
					c.Minder = x.ID
					break
				}
			}
			continue
		}
		if m.Map == a.Map && dist(m.X, m.Y, a.X, a.Y) < 8*TS {
			c.LastSeen = w.Clock
			continue
		}
		if w.Clock-c.LastSeen < 50 || m.NPC.Act != nil && !m.NPC.Act.Interruptible {
			continue
		}
		c.LastSeen = w.Clock
		if !a.Sleeping {
			// a look at them: content and somewhere safe, they're left to
			// it (a baby isn't carried about all day); only if they've got
			// somewhere they shouldn't be are they picked up
			w.SetActivity(m, newAct(ActRespond, "looking in on "+littleName(a),
				&Step{Kind: SFollow, Who: a, Dur: 30, Fx: func(w *World, x *Actor) bool { return dist(x.X, x.Y, a.X, a.Y) < 1.5*TS }},
				fxS(func(w *World, x *Actor) bool {
					if a.CarriedBy == nil && !a.Sleeping {
						if !w.safeForBaby(a) || w.ensureCare(a).Crying {
							w.takeChild(x, a)
						} else if x.BubbleT <= 0 && w.amb().Chance(0.5) {
							x.Say(pickAmb(w, "There you are. Busy, are we?", "Good, you're happy there.", "What've you found?"), 3)
						}
					}
					return true
				})))
		}
	}
}

// refreshBabyLook: a little one drawn as they are: swaddled, a sitting
// baby, a toddler, then a child.
func (w *World) refreshBabyLook(a *Actor) {
	if a.Sheet == nil && a.P == nil {
		return
	}
	var l Look
	if a.P != nil {
		l = a.P.Look
	} else {
		l = a.Sheet.Look
	}
	st := w.stageOf(a)
	baby := 0
	switch {
	case st <= StageYoungInfant:
		baby = 1
	case st == StageOlderInfant:
		baby = 2
	case st == StageToddler && w.ageYears(a) < 2*growScale(a):
		baby = 3
	}
	l.Baby = baby
	l.Child = st < StageAdult
	if l.Child {
		l.Grow = childGrowth(w.ageYears(a), adultAge(raceOf(a)))
	}
	if a.P != nil {
		a.P.Look = l
		if a.Sheet == nil || a.Sheet.Look != l {
			a.Sheet = NewSheet(l)
		}
		w.RefreshLook(a)
		return
	}
	if a.Sheet.Look != l {
		a.Sheet = NewSheet(l)
	}
}

// milestoneWitnessed: who sees it remembers it (first steps, first words):
// years later they can tell it, because they were there.
func (w *World) milestoneWitnessed(a *Actor, c Cap) {
	what := map[Cap]string{CapSit: "sat up by themselves", CapCrawl: "crawled for the first time", CapStand: "pulled themselves up to stand",
		CapWalk: "took their first steps", CapWords: "said their first word", CapSentences: "put their first words together"}[c]
	if what == "" {
		return
	}
	for _, x := range w.Actors {
		if x.NPC == nil || x.Sleeping || x.Map != a.Map || dist(x.X, x.Y, a.X, a.Y) > 8*TS {
			continue
		}
		x.NPC.Remember(w, MemChild, a.ID, 0.8, fmt.Sprintf("saw %s %s, on %s", firstName(a.Name), what, w.DateString()))
		if w.isParentOf(x, a) {
			x.Say(pickAmb(w, "Look! Oh, look at that!", "Did you see? Did you see that?", "Clever thing!"), 3)
			x.NPC.Bright, x.NPC.BrightWhy = 0.9, firstName(a.Name)+" "+what
			// and they'll tell everyone they talk to (BIRTH §69): it goes
			// round as news does
			ev := w.NewEvent(EvChild, a, x, "", 0.45, false)
			ev.Text = what
			x.NPC.Knows[ev.ID] = true
		}
	}
}

// careLine: what a parent says about their little one, from what's true.
func (w *World) careLine(x, a *Actor) string {
	c := w.careOf(a)
	if c == nil {
		return ""
	}
	name := firstName(a.Name)
	switch {
	case c.Feeds > 0 && a.Sleeping:
		return name + "'s asleep at last. Don't you dare wake them."
	case c.CryT > 10:
		return "I've tried everything and " + name + " won't settle."
	case c.Hunger < 40:
		return name + "'ll want feeding again soon. Always hungry, this one."
	}
	return strings.TrimSpace(name + " is a good little thing, mostly.")
}

// planSetDown: a baby awake, content and held a good while is put down, at
// home, to look about and kick and (when they can) roll, scoot and crawl:
// on the floor once they're past the first weeks, in the cradle before
// that. Babies aren't carried all day.
func (w *World) planSetDown(x, c *Actor, blk ActKind) *Activity {
	cc := w.careOf(c)
	if cc == nil || c.Sleeping || cc.Crying || !w.needSettled(cc) || blk == ActWork || blk == ActSleep {
		return nil
	}
	held := 25.0 + 20*hash01(fmtInt("held", c.ID+int(cc.HeldAt)))
	if w.Clock-cc.HeldAt < held {
		return nil
	}
	home := w.homeOfChild(c)
	if home == nil || w.BuildingAt(x.Map, x.X, x.Y) != home {
		return nil
	}
	if w.ageYears(c) < 0.12*growScale(c) && !w.can(c, CapSit) {
		// still very small: into the cradle, awake
		cr := w.cradleOf(c)
		if cr == nil || cr.Map != x.Map {
			return nil
		}
		return newAct(ActRespond, "putting "+littleName(c)+" down",
			goTo(cr.Map, cr.X, cr.Y+14),
			fxS(func(w *World, x *Actor) bool {
				w.layDown(x, c)
				return true
			}))
	}
	return newAct(ActRespond, "putting "+littleName(c)+" down to play",
		fxS(func(w *World, x *Actor) bool {
			w.setDownToPlay(x, c)
			if x.BubbleT <= 0 {
				x.Say(pickAmb(w, "Down you go. Have a wriggle.", "There. Play a while.", "Off you go, then."), 3)
			}
			return true
		}))
}

// setDownToPlay: on the floor beside the carer, somewhere safe.
func (w *World) setDownToPlay(x, c *Actor) bool {
	if x.CarryingActor != c {
		return false
	}
	m := x.Map
	tx, ty := int(x.X)/TS, int(x.Y)/TS
	bx, by, ok := 0.0, 0.0, false
	for r := 0; r <= 2 && !ok; r++ {
		for dy := -r; dy <= r && !ok; dy++ {
			for dx := -r; dx <= r && !ok; dx++ {
				if m.Walkable(tx+dx, ty+dy) {
					px, py := tileCenter(tx+dx, ty+dy)
					probe := &Actor{Map: m, X: px, Y: py, Wild: nil}
					if w.safeSpot(probe) {
						bx, by, ok = px, py, true
					}
				}
			}
		}
	}
	if !ok {
		return false
	}
	x.CarryingActor = nil
	c.CarriedBy, c.Cuddled = nil, false
	c.Map, c.X, c.Y = m, bx, by
	cc := w.ensureCare(c)
	cc.Carrier, cc.Cradle = 0, false
	return true
}

// safeForBaby: a little one where they may be left: at home, clear of the
// fire and of water.
func (w *World) safeForBaby(a *Actor) bool {
	if home := w.homeOfChild(a); home != nil && w.BuildingAt(a.Map, a.X, a.Y) != home && !(home.Upstairs != nil && a.Map == home.Upstairs) {
		return false
	}
	return w.safeSpot(a)
}

// safeSpot: not by a fire, a stove or water.
func (w *World) safeSpot(a *Actor) bool {
	m := a.Map
	if m == nil {
		return false
	}
	tx, ty := int(a.X)/TS, int(a.Y)/TS
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if m.At(tx+dx, ty+dy).IsWater() {
				return false
			}
		}
	}
	for _, o := range m.Objects {
		switch o.Kind {
		case OHearth, OStove, OOven, OCampfire, OFurnace, OFireRing:
			if !o.Hidden && dist(o.X, o.Y, a.X, a.Y) < 1.8*TS {
				return false
			}
		}
	}
	return true
}
