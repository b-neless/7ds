package game

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Growing up in Thistledown. Besides arriving as an adult, a life can begin
// as a child of one of the valley's real households, as a youth, as a small
// child whose earliest years are already behind them, or as one of the
// villagers themselves, stepping into their life, family and home.
//
// A child has parents (two real villagers, with their own ways and their
// own hopes) and a bed at home. Their parents feed them from the family
// pantry, set chores of a morning (sweep the floor, fetch water, bring in
// wood, run an errand to the bakery) and give a penny or two for them, and
// come looking if they're out after dark. On working mornings there are
// lessons at the Archive with the other children; skip them and a strict
// parent will hear of it. Other children can be played with. What a child
// spends their time on (fishing, making things, dancing, music, the yard,
// books, the garden) becomes who they are: when they come of age they say
// what they want from life, and their parents take it as their natures
// let them.
//
// Things come with age, gradually: steel weapons at twelve (sooner for a
// strong child); ale, the Bouts, and renting a room at sixteen; owning
// property when grown; courting at eighteen.

const (
	StartChild    = 4
	StartYouth    = 5
	StartBorn     = 6
	StartVillager = 7
)

func init() {
	StartNames = append(StartNames, "Child of a village family", "Village youth", "Newborn in the valley", "One of the villagers")
	StartBlurb = append(StartBlurb,
		"You're about nine, the child of one of the valley's families: parents, a bed at home, chores and lessons.",
		"You're about fourteen, nearly grown, in one of the valley's households, with a few freedoms and many rules.",
		"You're born here, to one of the valley's families. Your first years go by as a few moments you choose (what you reached for, your first word, who found you when you were lost, where you loved to be), and they shape the child you are when you begin to play at about four, small and watched over.",
		"You are one of the villagers already, with their home, family, purse and name.")
}

// childAge: how old a life starting this way is, for the race.
func childAge(r Race, start int) float64 {
	ad := adultAge(r)
	switch start {
	case StartChild:
		return math.Round(ad * 0.56)
	case StartYouth:
		return ad - 2
	case StartBorn:
		return math.Max(4, math.Round(ad*0.25))
	}
	return 0
}

// household: a couple at home together, who could be anyone's parents.
type household struct {
	a, b *Actor
	home *Building
}

func (w *World) households() []household {
	var out []household
	seen := map[int]bool{}
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Removed || n.Dead || n.Away != "" || n.Spouse == 0 || n.Home == nil || seen[a.ID] || isChild(a) {
			continue
		}
		sp := w.actorByID(n.Spouse)
		if sp == nil || sp.NPC == nil || sp.NPC.Dead || sp.Removed || sp.NPC.Home != n.Home {
			continue
		}
		seen[a.ID], seen[sp.ID] = true, true
		out = append(out, household{a, sp, n.Home})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].a.ID < out[j].a.ID })
	return out
}

// bornInto: the player is a child of one of the valley's households.
func (w *World) bornInto(p *Actor, age float64) string {
	h, note, ok := w.householdFor(p, p.P.Birth)
	if !ok {
		return ""
	}
	pd := p.P
	pd.Age = age
	pd.Parents = [2]int{h.a.ID, h.b.ID}
	pd.Look.Child = age < adultAge(pd.Race)
	p.Sheet = NewSheet(pd.Look)
	w.RefreshLook(p)
	if !strings.Contains(p.Name, " ") && h.a.NPC.Surname != "" {
		p.Name = p.Name + " " + h.a.NPC.Surname
	}
	for _, par := range []*Actor{h.a, h.b} {
		n := par.NPC
		n.Children = append(n.Children, p.ID)
		pa := parentingOf(n)
		r := n.R(p.ID)
		r.Family, r.Kin, r.Fam = true, "child", 100
		r.Aff = 60 + 30*pa.Warmth
		r.Trust = 50
		r.Tag = "family"
	}
	// brothers and sisters
	for _, id := range h.a.NPC.Children {
		if s := w.actorByID(id); s != nil && s != p && s.NPC != nil {
			r := s.NPC.R(p.ID)
			r.Family, r.Kin, r.Fam, r.Tag = true, "sibling", 100, "family"
			r.Aff = math.Max(r.Aff, 50)
		}
	}
	p.Coins = 2 + int(age/3)
	pd.RentDays = 0
	// a bed at home, and into it
	var bed *Object
	for _, o := range h.home.Map.Objects {
		if o.Kind == OBed && o.Bld == h.home.ID && (o.Owner == nil || o.Owner == p) {
			bed = o
			break
		}
	}
	if bed != nil {
		bed.Owner = p
	}
	x, y := h.home.Center()
	w.Teleport(p, h.home.Map, x, y)
	mum, dad := h.a, h.b
	if p.P.Birth == 7 && note == "" {
		w.takenIn(p, h)
		w.ChronicleKind(HBirth, 2, fmt.Sprintf("%s, a foundling taken in by %s and %s, of %s.", p.Name, h.a.Name, h.b.Name, h.home.Name), p.ID, h.a.ID, h.b.ID)
		return fmt.Sprintf("You wake at home in %s. You were left at this door as a baby, and %s and %s took you in; this is home, and they're yours. You're %d.%s", h.home.Name, firstName(mum.Name), firstName(dad.Name), int(age), note)
	}
	w.ChronicleKind(HBirth, 2, fmt.Sprintf("%s, child of %s and %s, of %s.", p.Name, h.a.Name, h.b.Name, h.home.Name), p.ID, h.a.ID, h.b.ID)
	return fmt.Sprintf("You wake at home in %s. %s is already up; %s's voice is in the kitchen. You're %d, and the day is full of things you're not allowed to do yet.%s", h.home.Name, firstName(mum.Name), firstName(dad.Name), int(age), note)
}

// becomeVillager: you step into the life of one of the villagers.
func (w *World) becomeVillager(p *Actor) string {
	var cands []*Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Removed || n.Dead || n.Away != "" || isChild(a) || n.Home == nil || a.Kind != KNPC {
			continue
		}
		switch n.Role {
		case RoleFarmer, RoleFisher, RoleWoodcutter:
		default:
			continue
		}
		if a.Name == "Wen Lo" || n.Companion {
			continue
		}
		cands = append(cands, a)
	}
	if len(cands) == 0 {
		return ""
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].ID < cands[j].ID })
	v := cands[int(hash01(fmt.Sprintf("villager:%s:%d", p.Name, w.Seed))*float64(len(cands)))%len(cands)]
	n := v.NPC
	pd := p.P
	pd.Race = raceOf(v)
	pd.Look = v.Sheet.Look
	pd.Age = w.AgeOf(v)
	pd.Spouse = n.Spouse
	pd.Children = append([]int(nil), n.Children...)
	pd.Parents = n.Parents
	// their purse, their things, their home and bed
	p.Coins = v.Coins
	for id, c := range v.Inv.Items {
		p.Inv.Add(id, c)
	}
	if n.Home.Owner == v || n.Home.Owner == nil {
		n.Home.Owner = p
	}
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Owner == v {
				o.Owner = p
			}
		}
	}
	if n.Bed != nil {
		n.Bed.Owner = p
	}
	for i, r := range n.Home.Residents {
		if r == v {
			n.Home.Residents = append(n.Home.Residents[:i], n.Home.Residents[i+1:]...)
			break
		}
	}
	for _, a := range w.Actors {
		if a.Pet != nil && a.Pet.Owner == v.ID {
			a.Pet.Owner = v.ID // (the ID is yours now)
		}
	}
	// the player takes their place, and their ID, so everyone's memories of
	// them are memories of you
	for i, a := range w.Actors {
		if a == v {
			w.Actors = append(w.Actors[:i], w.Actors[i+1:]...)
			break
		}
	}
	delete(w.ByName, v.Name)
	p.ID, p.Name = v.ID, v.Name
	p.Map, p.X, p.Y = v.Map, v.X, v.Y
	p.Sheet = NewSheet(pd.Look)
	p.Big = raceBig(pd.Race)
	w.RefreshLook(p)
	pd.RentDays = 0
	if sp := w.actorByID(n.Spouse); sp != nil && sp.NPC != nil {
		sp.NPC.Spouse = p.ID
	}
	w.ChronicleKind(HPlayer, 2, fmt.Sprintf("%s's life went on, as their own.", p.Name), p.ID)
	return fmt.Sprintf("You are %s, %s of Thistledown, %d years old. This is your house, your purse and your family; the village knows you.", p.Name, strings.ToLower(RoleTitles[n.Role]), int(pd.Age))
}

// homeOfParents: where a child player lives.
func (w *World) homeOfParents(p *Actor) *Building {
	if p.P == nil {
		return nil
	}
	for _, id := range p.P.Parents {
		if a := w.actorByID(id); a != nil && a.NPC != nil && a.NPC.Home != nil && !a.NPC.Dead {
			return a.NPC.Home
		}
	}
	if g := w.actorByID(p.P.Guardian); p.P.Guardian != 0 && g != nil && g.NPC != nil && !g.NPC.Dead && g.NPC.Home != nil {
		return g.NPC.Home // taken in (family_care.go)
	}
	return nil
}

// playerParents: a child player's living parents.
func (w *World) playerParents() []*Actor {
	var out []*Actor
	p := w.Player
	if p == nil || p.P == nil {
		return nil
	}
	for _, id := range p.P.Parents {
		if a := w.actorByID(id); a != nil && a.NPC != nil && !a.NPC.Dead && !a.Removed {
			out = append(out, a)
		}
	}
	if len(out) == 0 && p.P.Guardian != 0 {
		// no parent left: whoever took you in stands in their place
		if g := w.actorByID(p.P.Guardian); g != nil && g.NPC != nil && !g.NPC.Dead && !g.Removed {
			out = append(out, g)
		}
	}
	return out
}

// isMinor: the player hasn't come of age.
func (w *World) isMinor(p *Actor) bool {
	return p != nil && p.P != nil && p.P.Age < adultAge(p.P.Race)
}

// ageCan: "" if the player's old (or strong) enough, else why not.
func (w *World) ageCan(p *Actor, what string) string {
	if p == nil || p.P == nil {
		return ""
	}
	age := p.P.Age
	switch what {
	case "steel":
		if age < 12 && !(age >= 10 && p.P.Vigor >= 20) {
			return "It's too heavy for you yet. A wooden sword, maybe, when you're a bit bigger."
		}
	case "ale":
		if age < 16 {
			return "Not till you're sixteen, young one. There's milk, or cider for the grown-ups."
		}
	case "room":
		if age < 16 {
			return "A room? At your age? Your mum and dad would have my hide. Off home with you."
		}
	case "property":
		if w.isMinor(p) {
			return "Property's for grown folk. Come back when you're of age."
		}
	case "wardens":
		if age < 16 {
			return "The Wardens take no one under sixteen. Train, and come back then."
		}
	}
	return ""
}

// ---------------------------------------------------------------------------
// Days at home: chores, meals, curfew, lessons

var choreWords = map[string]string{
	"sweep": "sweep the floor (there's a broom by the door)", "water": "fetch water from the well",
	"firewood": "bring in two armfuls of wood", "bread": "run to Hettie's for a loaf",
}

// childMorning: a parent sets the day's chore.
func (w *World) childMorning() {
	p := w.Player
	if p == nil || p.P == nil || !w.isMinor(p) || p.P.Age < 6 {
		return
	}
	pars := w.playerParents()
	if len(pars) == 0 {
		return
	}
	pd := p.P
	home := w.homeOfParents(p)
	kinds := []string{"water", "firewood", "bread"}
	if w.familyPlace(p) != nil {
		kinds = []string{"water"} // out in the realm: the town's well (its own woodpile and baker aren't walked)
	}
	if home != nil && home.Dirt >= 0.05 {
		kinds = append(kinds, "sweep")
	}
	k := kinds[int(hash01(fmt.Sprintf("chore:%d", w.dayIndex()))*float64(len(kinds)))%len(kinds)]
	par := pars[w.dayIndex()%len(pars)]
	helpP := helpChance(par, w.Season())
	if bornInWorld(p) && !w.IsRestDay() && par.NPC.Work != nil && par.NPC.Work != home && tradeHelp[par.NPC.Role] != "" && hash01(fmt.Sprintf("help:%d:%d", p.ID, w.dayIndex())) < helpP {
		// come and help at the work (family_time.go)
		k = "help"
		pd.HelpMins = 0
	} else if bornInWorld(p) && !w.IsRestDay() && par.NPC.Region != "" && par.NPC.Work == nil && regionHelp[par.NPC.Occupation][0] != "" && hash01(fmt.Sprintf("help:%d:%d", p.ID, w.dayIndex())) < helpP {
		// out in the realm: come and help at the trade, as the place has it
		k = "help"
		pd.HelpMins = 0
	}
	pd.Chore, pd.ChoreDay, pd.ChoreDone = k, w.dayIndex()+1, false
	pd.ChoreBy = par.ID
	switch k {
	case "sweep":
		if p.Inv.Count(IBroom) == 0 {
			p.Inv.Add(IBroom, 1)
		}
	case "bread":
		give := min(4, par.Coins)
		par.Coins -= give
		p.Coins += give
	}
	words := choreWords[k]
	if k == "help" && helpP > 0.4 && w.Season() == 2 {
		words = "it's the harvest, and every hand's wanted in the fields: you're coming with me today" // (BIRTH §146)
	} else if k == "help" && helpP > 0.4 {
		words = "it's planting time: come and help me get the seed in today"
	} else if k == "help" && par.NPC.Work != nil {
		words = fmt.Sprintf("come and give me a hand at %s today; %s", par.NPC.Work.Display(), tradeHelp[par.NPC.Role])
	} else if k == "help" {
		h := regionHelp[par.NPC.Occupation]
		words = fmt.Sprintf("come and give me a hand %s today; %s", h[0], h[1])
	}
	w.Message("This morning", fmt.Sprintf("%s: \"Before you run off, %s, %s. Thank you.\"", firstName(par.Name), firstName(p.Name), words))
}

// choreDone: something the player did that might be the chore.
func (w *World) choreDone(k string) {
	p := w.Player
	pd := p.P
	if pd == nil || pd.Chore != k || pd.ChoreDay != w.dayIndex()+1 || pd.ChoreDone {
		return
	}
	pd.ChoreDone = true
	w.childGrowth(p, k) // the work's own strength (growth_env.go)
	par := w.actorByID(pd.ChoreBy)
	if par == nil || par.NPC == nil {
		return
	}
	pa := parentingOf(par.NPC)
	r := par.NPC.R(p.ID)
	r.Aff = math.Min(100, r.Aff+2+3*pa.Warmth)
	pay := 0
	if pa.Warmth > 0.4 && par.Coins > 2 {
		pay = 1 + int(pa.Warmth*2)
		par.Coins -= pay
		p.Coins += pay
	}
	msg := fmt.Sprintf("%s: \"That's a help, %s. Thank you.\"", firstName(par.Name), firstName(p.Name))
	if pay > 0 {
		msg += fmt.Sprintf(" (%d pennies for your trouble)", pay)
	}
	w.Toast(msg, 0xe0e0c0)
}

// childTick: each game minute, the household's care.
func (w *World) childTick() {
	p := w.Player
	if p == nil || p.P == nil {
		return
	}
	pd := p.P
	if pd.Look.Child && pd.Age >= adultAge(pd.Race) {
		w.playerComeOfAge()
		return
	}
	if !w.isMinor(p) || pd.Away != "" {
		return
	}
	home := w.homeOfParents(p)
	pars := w.playerParents()
	if home == nil || len(pars) == 0 {
		return
	}
	h := w.Hour()
	atHome := w.BuildingAt(p.Map, p.X, p.Y) == home
	today := w.dayIndex() + 1
	// meals at home: breakfast and supper from the family pantry
	meal := (h >= 7 && h < 8.5 && pd.FedMorning != today) || (h >= 18 && h < 19.5 && pd.FedEvening != today)
	if meal && atHome && pd.Needs.Hunger < 85 {
		if h < 12 {
			pd.FedMorning = today
		} else {
			pd.FedEvening = today
		}
		par := pars[0]
		if pan := w.pantryOf(home); pan != nil {
			if f := foodIn(pan.Items); f != INone {
				pan.Items[f]--
				pd.Needs.Hunger = math.Min(100, pd.Needs.Hunger+55)
				pd.Needs.Thirst = math.Min(100, pd.Needs.Thirst+30)
				w.Toast(fmt.Sprintf("%s puts %s in front of you. \"Eat up.\"", firstName(par.Name), strings.ToLower(article(Items[f].Name))), 0xe0e0c0)
				return
			}
		}
		// nothing in: whoever has the coin sends out for something
		if lp := w.familyPlace(p); lp != nil {
			// out in the realm: the country's own food from the market or the
			// inn, paid for
			staple := w.stapleOf(lp)
			price := w.stapleprice(lp, staple)
			for _, x := range pars {
				if x.Coins >= price {
					x.Coins -= price
					pd.Needs.Hunger = math.Min(100, pd.Needs.Hunger+45)
					where := "the inn"
					if m := w.liveMap(lp); m != nil && w.foodStall(m) != nil {
						where = "the market"
					}
					w.Toast(fmt.Sprintf("The pantry's bare, so %s fetches %s from %s. \"Here. Eat.\"", firstName(x.Name), strings.ToLower(Items[staple].Name), where), 0xe0c0a0)
					return
				}
			}
			w.Toast(firstName(par.Name)+": \"The pantry's bare and the purse is empty, love. We'll manage.\"", 0xe0c0a0)
			return
		}
		for _, x := range pars {
			if bak := w.BuildingByKind(BBakery); bak != nil && x.Coins >= 4 && bak.Stock[IBread] > 0 {
				x.Coins -= 4
				bak.Till += 4
				bak.Stock[IBread]--
				pd.Needs.Hunger = math.Min(100, pd.Needs.Hunger+45)
				w.Toast(fmt.Sprintf("The pantry's bare, so %s fetches a loaf from Hettie's. \"Here. Eat.\"", firstName(x.Name)), 0xe0c0a0)
				return
			}
		}
		w.Toast(firstName(par.Name)+": \"The pantry's bare and the purse is empty, love. We'll manage.\"", 0xe0c0a0)
	}
	// out after dark: a parent comes looking
	if pd.Age < 13 && (h >= 20.5 || h < 5) && !atHome && pd.CurfewDay != today && !p.Sleeping && p.CarriedBy == nil && w.can(p, CapWalk) && w.ageYears(p) >= 4*growScale(p) {
		pd.CurfewDay = today
		par := pars[0]
		for _, x := range pars {
			if parentingOf(x.NPC).Protect > parentingOf(par.NPC).Protect {
				par = x
			}
		}
		if !par.Sleeping && par.NPC.Act != nil || par.NPC.Act == nil {
			w.SetActivity(par, w.planFetchChild(par, p))
		}
	}
	// lessons: a strict parent hears if they were skipped (where there are
	// lessons to skip: the valley's, or a town school out in the realm)
	school, teacher := w.schoolFor(p)
	if school && !w.IsRestDay() && pd.Age >= 6 && pd.Age < 13 && h >= 11 && h < 11.1 && pd.SchoolDay != today && pd.TruantDay != today {
		pd.TruantDay = today
		for _, par := range pars {
			pa := parentingOf(par.NPC)
			if pa.Strict > 0.5 {
				par.NPC.R(p.ID).Aff -= 2 * pa.Strict
				par.NPC.Remember(w, MemBrokenPromise, p.ID, 0.2, "skipped lessons")
				w.Message("Lessons", fmt.Sprintf("%s sent word you weren't at lessons this morning. %s is not pleased.", capFirst(teacher), firstName(par.Name)))
				break
			}
		}
	}
}

// planFetchChild: a parent comes looking for a child out after dark.
func (w *World) planFetchChild(par, p *Actor) *Activity {
	act := newAct(ActConfront, "looking for "+firstName(p.Name), &Step{Kind: SFollow, Who: p, Run: true, Dur: 90, Fx: func(w *World, a *Actor) bool {
		pa := parentingOf(a.NPC)
		if pa.Strict > 0.6 {
			a.Say(fmt.Sprintf("%s! Do you know what time it is? Home. Now.", firstName(p.Name)), 4)
			a.NPC.R(p.ID).Aff -= 2
		} else {
			a.Say(fmt.Sprintf("There you are, %s! I was worried sick. Come on home.", firstName(p.Name)), 4)
		}
		w.Toast("Your parent has come to take you home.", 0xffd080)
		return true
	}})
	act.Interruptible = false
	return act
}

// SitLessons: a morning at lessons with the other children.
func (g *Game) SitLessons() string {
	w := g.W
	p := w.Player
	h := w.Hour()
	if w.IsRestDay() || h < 8 || h >= 11 {
		return "Lessons are on working mornings, from eight till eleven."
	}
	if p.P.Age >= adultAge(p.P.Race) {
		return "You're a bit old to sit with the children."
	}
	if bornInWorld(p) && w.ageYears(p) < 5*growScale(p) {
		return "Lessons are for children of five and up."
	}
	p.P.SchoolDay = w.dayIndex() + 1
	end := math.Floor(w.Clock/1440)*1440 + 11*60
	start := w.Clock
	_, teacher := w.schoolFor(p)
	g.PassTime(end, "Letters, sums and "+teacher+"'s patience...", func() {
		hours := (w.Clock - start) / 60
		if l := w.studyTongueWith(w.lessonTeacher(p)); l != "" {
			w.learnTongue(p, l, 0.01*hours)
		}
		w.Grow(p, "arcana", 0.1*hours, 0)
		w.learnLetters(p, hours)
		w.lessonFriends(p)
		w.hobby("books", hours)
		w.Toast("Lessons are over. The others spill out into the sun.", 0xe0e0c0)
	})
	return "#close"
}

// PlayWith: a game with another child.
func (g *Game) PlayWith(c *Actor) string {
	w := g.W
	p := w.Player
	games := []string{"tag", "hide-and-seek", "hopscotch", "knights and dragons", "stick races in the Wend"}
	game := games[int(hash01(fmt.Sprintf("play:%d:%d", c.ID, w.dayIndex()))*float64(len(games)))%len(games)]
	r := c.NPC.R(p.ID)
	r.Aff = math.Min(100, r.Aff+5)
	r.Fam = math.Min(100, r.Fam+8)
	c.NPC.Needs[NFun] = math.Min(100, c.NPC.Needs[NFun]+30)
	w.hobby("play", 0.5)
	w.childGrowth(p, "play")                             // (growth_env.go)
	w.rememberChildhood(p, c.ID, "played "+game+" with") // kept, for meeting again grown (family_time.go)
	g.PassTime(w.Clock+30, fmt.Sprintf("Playing %s with %s...", game, firstName(c.Name)), nil)
	return fmt.Sprintf("You play %s with %s until you're both out of breath.", game, firstName(c.Name))
}

// hobby: something a child spends time on; it grows into who they are.
func (w *World) hobby(k string, amt float64) {
	p := w.Player
	if p == nil || p.P == nil || !w.isMinor(p) {
		return
	}
	if p.P.Hobbies == nil {
		p.P.Hobbies = map[string]float64{}
	}
	p.P.Hobbies[k] += amt
}

var hobbyHope = map[string]string{
	"fishing": "fisher", "crafting": "craftsperson", "dancing": "artist", "music": "artist", "fighting": "knight",
	"books": "scholar", "garden": "farmer", "play": "happy", "magic": "mage", "trading": "merchant", "animals": "animals",
}

// playerComeOfAge: grown; what they want, and how their parents take it.
func (w *World) playerComeOfAge() {
	p := w.Player
	pd := p.P
	w.childhoodFriends(p) // the friends you grew up with stay so (childfriends.go)
	if msg := w.apprenticeComesOfAge(p); msg != "" {
		w.Message("Coming of age", msg) // (apprentice_player.go)
	}
	pd.Look.Child = false
	p.Sheet = NewSheet(pd.Look)
	w.RefreshLook(p)
	best, bv := "", 0.0
	for k, v := range pd.Hobbies {
		if k != "play" && (v > bv || v == bv && k < best) {
			best, bv = k, v
		}
	}
	want := hobbyHope[best]
	if want == "" {
		want = "happy"
	}
	pd.Ambition = want
	spent := "of " + best
	if best == "animals" {
		spent = "with the animals"
	}
	lines := []string{fmt.Sprintf("You've come of age. All those hours %s: you know now you want to be %s.", spent, strings.TrimSuffix(hopeWords[want], ", whatever they do"))}
	if best == "" {
		lines[0] = "You've come of age, and you're still not sure what you want from life. There's time."
	}
	for _, par := range w.playerParents() {
		pn := par.NPC
		hope := w.hopesOf(par)
		pa := parentingOf(pn)
		r := pn.R(p.ID)
		switch {
		case hope == want || hope == "happy":
			pn.Remember(w, MemQuestDone, p.ID, 0.6, fmt.Sprintf("watched %s grow up", firstName(p.Name)))
			lines = append(lines, fmt.Sprintf("%s hugs you. \"That's all I ever hoped for.\"", firstName(par.Name)))
		case pa.Patience+pa.Freedom > 1.0:
			pn.Hopes = want
			lines = append(lines, fmt.Sprintf("%s had hoped you'd be %s, but says: \"It's your life. Go and make something of it.\"", firstName(par.Name), hopeWords[hope]))
		default:
			r.Resent = math.Min(100, r.Resent+10)
			r.Aff -= 5
			pn.Remember(w, MemBrokenPromise, p.ID, 0.4, fmt.Sprintf("didn't become %s as I'd hoped", hopeWords[hope]))
			lines = append(lines, fmt.Sprintf("%s goes quiet. They'd hoped you'd be %s. It'll take time.", firstName(par.Name), hopeWords[hope]))
		}
	}
	if pd.Savings > 0 {
		p.Coins += pd.Savings
		lines = append(lines, fmt.Sprintf("Your parents have put by %d coins for your start in life.", pd.Savings))
		pd.Savings = 0
	}
	w.ChronicleKind(HPlayer, 2, fmt.Sprintf("%s came of age.", p.Name), p.ID)
	w.Message("Coming of age", strings.Join(lines, "\n"))
	if w.quest("main") == nil {
		w.StartMainQuest()
	}
}

// investInPlayer: a parent's seasonal outlay for a child player.
func (w *World) investInPlayer(par *Actor) bool {
	p := w.Player
	pd := p.P
	switch w.hopesOf(par) {
	case "scholar", "priest":
		store := w.BuildingByKind(BStore)
		price := Items[IBook].Price
		if store == nil || store.Stock[IBook] <= 0 || par.Coins < price+10 {
			return false
		}
		store.Stock[IBook]--
		par.Coins -= price
		store.Till += price
		p.Inv.Add(IBook, 1)
		w.Message("A present", fmt.Sprintf("%s has bought you a book from Oswin's. \"Read it properly, mind.\"", firstName(par.Name)))
		return true
	case "knight":
		if par.Coins < 15 {
			return false
		}
		par.Coins -= 10
		if ts := w.teachersOf("stoneroot"); len(ts) > 0 {
			ts[0].Coins += 10
			w.practise(p, "stoneroot", 2)
			w.Message("Lessons", fmt.Sprintf("%s has paid %s to teach you the sword. You spend the afternoon at the yard.", firstName(par.Name), firstName(ts[0].Name)))
			return true
		}
		par.Coins += 10
		return false
	case "mage":
		mira := w.ByName["Mira Venn"]
		if mira == nil || par.Coins < 12 {
			return false
		}
		par.Coins -= 8
		mira.Coins += 8
		w.Grow(p, "arcana", 1.5, 0)
		w.Message("Lessons", fmt.Sprintf("%s takes you to Mira Venn, who shows you how to hold your breath and feel the magic in you.", firstName(par.Name)))
		return true
	default:
		if par.Coins < 30 {
			return false
		}
		par.Coins -= 5
		pd.Savings += 5
		return true
	}
}

// choreGift: wood or bread handed to the parent who asked for it.
func (w *World) choreGift(npc *Actor, id ItemID) string {
	p := w.Player
	pd := p.P
	if pd == nil || npc.ID != pd.ChoreBy || pd.ChoreDay != w.dayIndex()+1 || pd.ChoreDone {
		return ""
	}
	switch {
	case pd.Chore == "firewood" && id == IWood:
		pd.ChoreN++
		if home := w.homeOfParents(p); home != nil {
			if pan := w.pantryOf(home); pan != nil {
				pan.Items[IWood]++ // by the hearth
			}
		}
		if pd.ChoreN < 2 {
			return "\"One more armful and that'll do.\""
		}
		w.choreDone("firewood")
		return "\"That'll keep the fire in. Thank you.\""
	case pd.Chore == "bread" && id == IBread:
		if home := w.homeOfParents(p); home != nil {
			if pan := w.pantryOf(home); pan != nil {
				pan.Items[IBread]++
			}
		}
		w.choreDone("bread")
		return "\"Still warm! Good.\""
	}
	return ""
}

// hopesForYou: a parent tells their child what they hope for them.
func (w *World) hopesForYou(par *Actor) string {
	hope := w.hopesOf(par)
	pa := parentingOf(par.NPC)
	s := fmt.Sprintf("Me? I'd like to see you grow up to be %s.", hopeWords[hope])
	switch {
	case hope == "happy":
		s = "All I want is for you to be happy. Truly. Whatever you choose."
	case pa.Freedom > 0.6:
		s += " But you'll find your own way, and that's as it should be."
	case pa.Strict > 0.6:
		s += " So mind your lessons and do as you're told."
	}
	return s
}

// helpChance: how likely a parent is to want a child's hand at their work
// on a working morning: the farm's own seasons of childhood (BIRTH §146),
// planting in spring and the harvest in autumn, want every hand.
func helpChance(par *Actor, season int) float64 {
	if par.NPC != nil && (par.NPC.Role == RoleFarmer && par.NPC.Region == "" || par.NPC.Occupation == "farmer") && (season == 0 || season == 2) {
		return 0.8
	}
	return 0.4
}
