package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Medicine. Besides colds, fevers and the flux, people get the troubles
// people get: hay fever in spring, a wound that festers when it isn't
// cleaned, worms from bad food, a toothache, the marsh fever travellers
// bring back from the wet lowlands (and that comes back), aching joints in
// old age that never quite leave, and sickness early in a pregnancy. Most
// are mild; a few are dangerous untreated. Animals sicken too.
//
// The valley's healers know different amounts. Elsie the herbalist knows
// the most, Brother Aldo a good deal, the scholar what's in the books.
// Ask one to look at you and they'll say what it is, if they know; if not
// they'll look it up in the Archive and know next time. Their treatments
// are the game's own: cleaning a wound, a purge for worms, a tooth pulled
// at the forge, herbs for the rest. They get better at it with every
// patient. The village can raise sick beds at the chapel (a village work,
// given in timber, straw, cloth and herbs); the very ill go there, where
// they mend faster. Friends visit the sick and neighbours bring food.
// After a bout of the flux, the elder has the village boil its water for
// a year.

type illnessDef struct {
	Name       string
	Spread     float64    // how readily it passes between people
	Bed        bool       // keeps you in bed when bad
	Deadly     float64    // how dangerous untreated
	Days, Sev  [2]float64 // how long, how bad
	Difficulty float64    // how much a healer must know to name it
	Chronic    bool       // eased, never cured
}

var illnessDefs = []illnessDef{
	{"a cold", 0.22, false, 0, [2]float64{3, 6}, [2]float64{0.15, 0.35}, 0.05, false},
	{"a fever", 0.14, true, 1, [2]float64{4, 8}, [2]float64{0.35, 0.6}, 0.3, false},
	{"the wasting fever", 0.2, true, 1.6, [2]float64{8, 15}, [2]float64{0.55, 0.85}, 0.5, false},
	{"the flux", 0.04, true, 1, [2]float64{2, 4}, [2]float64{0.3, 0.5}, 0.3, false},
	{"hay fever", 0, false, 0, [2]float64{4, 8}, [2]float64{0.1, 0.2}, 0.2, false},
	{"a festering wound", 0, true, 1.2, [2]float64{6, 12}, [2]float64{0.4, 0.7}, 0.45, false},
	{"worms", 0, false, 0, [2]float64{20, 30}, [2]float64{0.2, 0.3}, 0.4, false},
	{"a toothache", 0, false, 0, [2]float64{25, 35}, [2]float64{0.25, 0.35}, 0.1, false},
	{"the marsh fever", 0.02, true, 0.8, [2]float64{6, 10}, [2]float64{0.4, 0.6}, 0.6, false},
	{"aching joints", 0, false, 0, [2]float64{400, 400}, [2]float64{0.2, 0.3}, 0.25, true},
	{"sickness of early pregnancy", 0, false, 0, [2]float64{3, 6}, [2]float64{0.1, 0.2}, 0.1, false},
	{"the frost cough", 0.1, true, 0.6, [2]float64{5, 9}, [2]float64{0.35, 0.55}, 0.45, false},
	{"sun-sickness", 0, true, 0.3, [2]float64{2, 3}, [2]float64{0.3, 0.5}, 0.15, false},
}

const (
	IllHayFever = 4 + iota
	IllWound
	IllWorms
	IllTooth
	IllMarsh
	IllJoints
	IllPregnancy
	IllFrost
	IllSun
)

func init() {
	IllnessNames = IllnessNames[:0]
	for _, d := range illnessDefs {
		IllnessNames = append(IllnessNames, d.Name)
	}
}

func illDef(kind int) illnessDef {
	if kind >= 0 && kind < len(illnessDefs) {
		return illnessDefs[kind]
	}
	return illnessDefs[1]
}

// healerSkill: how much someone knows of healing.
func (w *World) healerSkill(a *Actor) float64 {
	n := a.NPC
	if n == nil {
		return 0
	}
	s := 0.05
	switch n.Role {
	case RoleHerbalist:
		s = 0.75
	case RolePriest:
		s = 0.55
	case RoleScholar:
		s = 0.35
	}
	return math.Min(1, s+0.01*float64(n.Healed))
}

func isHealer(a *Actor) bool {
	return a.NPC != nil && (a.NPC.Role == RoleHerbalist || a.NPC.Role == RolePriest || a.NPC.Role == RoleScholar)
}

// knowsIllness: the healer can name it (by skill, or having looked it up).
func (w *World) knowsIllness(h *Actor, kind int) bool {
	return w.healerSkill(h) >= illDef(kind).Difficulty || h.NPC.LookedUp[kind]
}

// Examine: a healer looks you over and says what it is, if they can.
func (w *World) Examine(h *Actor) string {
	p := w.Player
	s := p.P.Sick
	inj := p.P.Injury
	var parts []string
	if s == nil && inj.Bleed <= 0 && inj.Arm <= 0 && inj.Leg <= 0 && inj.Head <= 0 {
		return "They look you over, feel your brow and look at your tongue. \"You're well. Go on with you.\""
	}
	if s != nil {
		if w.knowsIllness(h, s.Kind) {
			parts = append(parts, fmt.Sprintf("\"It's %s.\" %s", s.Name(), treatmentWords(s.Kind)))
		} else if w.healerSkill(h)+0.3 >= illDef(s.Kind).Difficulty {
			// what they don't know, they look up, and know from then on
			if h.NPC.LookedUp == nil {
				h.NPC.LookedUp = map[int]bool{}
			}
			h.NPC.LookedUp[s.Kind] = true
			parts = append(parts, "\"I don't know this one.\" They leaf through their "+bookOfRemedies(h)+" until they find it. \"Here. It's "+s.Name()+". "+treatmentWords(s.Kind)+"\"")
		} else {
			parts = append(parts, "\"I don't know what it is, and it's not in my "+bookOfRemedies(h)+". Rest, and keep warm. Elsie might know.\"")
		}
	}
	if inj.Bleed > 0 {
		parts = append(parts, "\"That wound wants cleaning and binding, or it'll fester.\"")
	}
	if inj.Arm > 0 || inj.Leg > 0 || inj.Head > 0 {
		parts = append(parts, "\"That's bruised deep. It'll mend with time; rest it.\"")
	}
	return strings.Join(parts, " ")
}

func bookOfRemedies(h *Actor) string {
	switch h.NPC.Role {
	case RoleHerbalist:
		return "herbal"
	case RolePriest:
		return "infirmarer's book"
	}
	return "physic books"
}

func treatmentWords(kind int) string {
	switch kind {
	case IllWound:
		return "It must be cleaned out and dressed with herbs, and soon."
	case IllWorms:
		return "A wormwood purge will see them off."
	case IllTooth:
		return "That tooth wants pulling. The smith has the pincers for it."
	case IllJoints:
		return "Nobody cures that. Warmth and willow bark ease it."
	case IllHayFever:
		return "It's the flowers. Herbs ease it, and it passes with the spring."
	case IllMarsh:
		return "It comes back, that one. Bark and rest, and more when it returns."
	case IllPregnancy:
		return "It's nothing wrong. It passes. Small meals, and rest."
	case IllFrost:
		return "Warmth, steam from a kettle of herbs, and keep out of the wind."
	case IllSun:
		return "Shade, cool cloths and plenty to drink. It'll pass in a day or two."
	case 0:
		return "Rest and something warm."
	}
	return "Herbs and rest, and someone to watch over you."
}

// HealerTreat: what a healer does for you, for what it costs.
func (w *World) HealerTreat(h *Actor) string {
	p := w.Player
	s := p.P.Sick
	inj := &p.P.Injury
	sk := w.healerSkill(h)
	fee := 0
	if h.NPC.Role == RoleHerbalist {
		fee = 4
	}
	if p.Coins < fee {
		return fmt.Sprintf("\"Herbs cost me, love. %d coins.\"", fee)
	}
	done := []string{}
	if inj.Bleed > 0 {
		inj.Bleed = 0
		done = append(done, "they clean and bind your wound")
	}
	if s != nil {
		switch {
		case !w.knowsIllness(h, s.Kind):
			done = append(done, "they give you something for it, not sure it'll help")
			w.Treat(p, 0.1)
		case s.Kind == IllTooth:
			done = append(done, "they give you clove to chew for the pain, and send you to the smith to have it out")
			s.Sev = math.Max(0.1, s.Sev-0.1)
		case s.Kind == IllWorms:
			w.Cure(p)
			done = append(done, "a bitter wormwood purge; by evening you're rid of them")
		case s.Kind == IllJoints:
			s.Sev = math.Max(0.05, s.Sev-0.1)
			done = append(done, "a willow-bark tea and warm cloths; it eases")
		case s.Kind == IllWound:
			w.Treat(p, 0.3+0.4*sk)
			done = append(done, "they cut the wound clean and dress it")
		default:
			w.Treat(p, 0.15+0.35*sk)
			done = append(done, "herbs and a draught, and orders to rest")
		}
	}
	if len(done) == 0 {
		return "\"There's nothing I need to do for you.\""
	}
	p.Coins -= fee
	h.Coins += fee
	if h.Inv.Count(IHerb) > 0 {
		h.Inv.Take(IHerb, 1) // from their own stores
	}
	h.NPC.Healed++
	h.NPC.R(p.ID).Aff = math.Min(100, h.NPC.R(p.ID).Aff+2)
	return capFirst(strings.Join(done, "; ")) + "."
}

// PullTooth: at the forge, with the pincers.
func (w *World) PullTooth(smith *Actor) string {
	p := w.Player
	if p.P.Sick == nil || p.P.Sick.Kind != IllTooth {
		return "\"Your teeth look fine from here. Off you go.\""
	}
	if p.Coins < 3 {
		return "\"Three coins, and I'll have it out.\""
	}
	p.Coins -= 3
	smith.Coins += 3
	w.Cure(p)
	smith.NPC.R(p.ID).Fam += 1
	return firstName(smith.Name) + " sits you on the block by the anvil, takes the pincers, and... it's out. The relief is enormous."
}

// medicineDay: the other troubles, coming and going, and the village's
// care for its sick.
func (w *World) medicineDay() {
	today := w.dayIndex()
	spring := w.Season() == 0
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || n.Away != "" || n.Region != "" || a == w.Caravan {
			continue
		}
		hk := fmt.Sprintf("%d:%d", a.ID, today)
		age := w.AgeOf(a)
		switch {
		case spring && hash01("hay:"+itoa(a.ID)) < 0.12 && hash01("hayd:"+hk) < 0.08:
			w.Sicken(a, IllHayFever, "the spring flowers")
		case n.Injured && n.InjuredDays >= 2 && hash01("fester:"+hk) < 0.2:
			w.Sicken(a, IllWound, "a wound left uncleaned")
		case !isChild(a) && hash01("tooth:"+hk) < 0.002:
			w.Sicken(a, IllTooth, "a bad tooth")
		case age > 60 && hash01("joints:"+hk) < 0.004:
			w.Sicken(a, IllJoints, "the years")
		case hash01("worms:"+hk) < 0.0004:
			w.Sicken(a, IllWorms, "something they ate")
		case w.Season() == 1 && hash01("flux:"+hk) < w.fluxRisk():
			w.Sicken(a, 3, "bad water")
		}
		if n.Injured {
			n.InjuredDays++
		} else {
			n.InjuredDays = 0
		}
		// a relapse of the marsh fever
		if n.Sick == nil && n.MarshRelapse > 0 && today >= n.MarshRelapse {
			n.MarshRelapse = 0
			w.Sicken(a, IllMarsh, "the marsh fever, back again")
		}
	}
	// the sick are visited, and fed
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || n.Sick == nil || !n.Sick.bedridden() {
			continue
		}
		ids := make([]int, 0, len(n.Rel))
		for id := range n.Rel {
			ids = append(ids, id)
		}
		sort.Ints(ids)
		for _, id := range ids {
			r := n.Rel[id]
			if r.Aff < 40 || hash01(fmt.Sprintf("visit:%d:%d:%d", a.ID, id, today)) > 0.3 {
				continue
			}
			b := w.actorByID(id)
			if b == nil || b.NPC == nil || b.NPC.Dead || b.Removed || b.NPC.Sick != nil {
				continue
			}
			n.Remember(w, MemHelped, b.ID, 0.3, "visited me when I was ill")
			n.Emo.Happy = math.Min(1, n.Emo.Happy+0.15)
			if home := n.Home; home != nil {
				if pan := w.pantryOf(home); pan != nil && b.NPC.Home != nil {
					if bp := w.pantryOf(b.NPC.Home); bp != nil {
						if f := foodIn(bp.Items); f != INone && bp.Items[f] > 1 {
							bp.Items[f]--
							pan.Items[f]++ // a pie on the doorstep
						}
					}
				}
			}
			break
		}
		// the infirmary mends faster
		if a.Seat != nil && a.Seat.Name == "Healing cot" {
			n.Sick.Days -= 0.5
			n.Sick.Treated = true
		}
	}
	// the player's own troubles
	p := w.Player
	if p != nil && p.P != nil && p.P.Away == "" {
		pd := p.P
		hk := fmt.Sprintf("p:%d", today)
		switch {
		case pd.Sick == nil && pd.MarshRelapse > 0 && today >= pd.MarshRelapse:
			pd.MarshRelapse = 0
			w.Sicken(p, IllMarsh, "the marsh fever, back again")
		case pd.Sick == nil && pd.Injury.Bleed > 0 && hash01("pfester:"+hk) < 0.25:
			w.Sicken(p, IllWound, "a wound left open")
		case pd.Sick == nil && spring && hash01("hay:p:"+p.Name) < 0.12 && hash01("phay:"+hk) < 0.06:
			w.Sicken(p, IllHayFever, "the spring flowers")
		case pd.Sick == nil && hash01("ptooth:"+hk) < 0.002 && pd.Age >= 8:
			w.Sicken(p, IllTooth, "a bad tooth")
		}
	}
	w.playerAwaySickness()
	w.lookInOnPlayer()
	w.standInsDay()
	// a village that's had the flux learns to boil its water
	w.fluxLesson()
}

// fluxRisk: a villager's daily chance of bad water in summer: worse when
// someone's fouled the river, far less once the village boils its water.
func (w *World) fluxRisk() float64 {
	r := 0.0015
	if len(w.fouledWater) > 0 {
		r *= 3
	}
	if w.boiling() {
		r *= 0.2
	}
	return r
}

// fluxLesson: after an outbreak of the flux, the elder has the village
// boil its water for a year.
func (w *World) fluxLesson() {
	n := 0
	keep := w.FluxCases[:0]
	for _, d := range w.FluxCases {
		if d > w.dayIndex()-DaysPerSeason {
			keep = append(keep, d)
			n++
		}
	}
	w.FluxCases = keep
	if n >= 3 && !w.boiling() {
		w.BoilUntil = w.dayIndex() + DaysPerYear
		w.PostNotice(fmt.Sprintf("Day %d: By the elder's word: after the flux, boil all water from the river and the wells before you drink it, until next year.", w.Day()))
		w.ChronicleKind(HGeneral, 1, "After an outbreak of the flux, Thistledown took to boiling its water.")
	}
}

// boiling: the village is boiling its water just now.
func (w *World) boiling() bool { return w.BoilUntil > w.dayIndex() }

// planSickbed: the very ill go to a cot at the infirmary, if there's room.
func (w *World) planSickbed(a *Actor) *Activity {
	s := a.NPC.Sick
	if s == nil || s.Sev < 0.5 {
		return nil
	}
	ch := w.BuildingByKind(BChapel)
	if ch == nil {
		return nil
	}
	for _, o := range ch.Map.Objects {
		if o.Kind == OBed && o.Name == "Healing cot" && o.Infirmary && o.FreeSpot(SpSleep, a) >= 0 {
			act := newAct(ActHeal, "in the infirmary", goObj(o, SpSleep), useTick(AnIdle, HNone, 240, func(w *World, a *Actor, dm float64) {
				a.Sleeping = true
			}, func(w *World, a *Actor) bool {
				w.StandUp(a)
				a.Sleeping = false
				return true
			}))
			return act
		}
	}
	return nil
}

// infirmaryBuild: a sick bed at the chapel (the "infirmary" village work).
func infirmaryBuild(w *World, m *Map, tx, ty int) *Object {
	cot := w.bed(m, tx, ty, false, 0xf0f0f0)
	cot.Name = "Healing cot"
	cot.Infirmary = true
	return cot
}

// floorClear: both squares a bed needs are open floor.
func (w *World) floorClear(m *Map, tx, ty int) bool {
	for _, y := range []int{ty, ty + 1} {
		if !m.Walkable(tx, y) || w.objAtTile(m, tx, y) != nil || m.PortalAt(tx, y) != nil {
			return false
		}
	}
	return true
}

// freeCot: a sick bed at the chapel with room for someone.
func (w *World) freeCot(a *Actor) *Object {
	ch := w.BuildingByKind(BChapel)
	if ch == nil {
		return nil
	}
	for _, o := range ch.Map.Objects {
		if o.Kind == OBed && o.Name == "Healing cot" && o.Bld == ch.ID && (a.Seat == o || o.FreeSpot(SpSleep, a) >= 0) {
			return o
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Monitoring: a healer who's looked at you looks in on you after.

func (w *World) lookInOnPlayer() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Sick == nil || p.P.Patient == 0 || p.P.Away != "" {
		return
	}
	h := w.actorByID(p.P.Patient)
	if h == nil || h.NPC == nil || h.NPC.Dead || h.Removed || h.NPC.Sick.bedridden() {
		return
	}
	s := p.P.Sick
	if illDef(s.Kind).Chronic && w.dayIndex()%7 != 0 {
		return // for the joints, once a week
	}
	w.Treat(p, 0.04+0.06*w.healerSkill(h))
	if p.P.Sick == nil {
		w.Toast(firstName(h.Name)+" looks in on you, and pronounces you mended.", 0xa0ffa0)
		p.P.Patient = 0
		return
	}
	var how string
	switch {
	case s.Sev > 0.7:
		how = "doesn't like the look of you. \"Stay in bed. I mean it.\""
	case s.Sev > 0.4:
		how = "looks in on you. \"No better, no worse. Keep drinking.\""
	default:
		how = "looks in on you. \"On the mend. Another few days.\""
	}
	w.Toast(firstName(h.Name)+" "+how, 0xd0e0ff)
}

// ---------------------------------------------------------------------------
// Stand-ins: when a shopkeeper's too ill to stand, someone minds the
// counter.

func (w *World) standInsDay() {
	today := w.dayIndex()
	for _, b := range w.Buildings {
		if len(b.StockTarget) == 0 {
			continue
		}
		var workers []*Actor
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Work == b && !a.NPC.Dead && !a.Removed {
				workers = append(workers, a)
			}
		}
		if len(workers) == 0 {
			continue
		}
		up := false
		var keeper *Actor
		for _, a := range workers {
			if !a.NPC.Sick.bedridden() && !a.NPC.Injured && a.NPC.Away == "" {
				up = true
			} else if keeper == nil {
				keeper = a
			}
		}
		if up || keeper == nil {
			continue
		}
		if c := w.standInFor(keeper, b); c != nil {
			c.NPC.CoverFor, c.NPC.CoverDay = b.ID+1, today
			if c.NPC.Home != keeper.NPC.Home && keeper.Coins >= 3 {
				keeper.Coins -= 3 // a day's wage
				c.Coins += 3
			}
			if hash01(fmt.Sprintf("cover:%d:%d", b.ID, today)) < 0.5 || c.NPC.CoverDay-1 != c.NPC.CoverSince {
				w.PostNotice(fmt.Sprintf("Day %d: %s is ill. %s is minding %s until %s is up again.", w.Day(), firstName(keeper.Name), c.Name, b.Name, keeper.NPC.prn()))
			}
			c.NPC.CoverSince = today
		}
	}
}

// standInFor: someone of the household first, else a friend, else whoever
// has the time; none with a shop of their own to mind. Anyone not of the
// household is paid for the day out of the till.
func (w *World) standInFor(keeper *Actor, b *Building) *Actor {
	var best *Actor
	bv := -1.0
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a == keeper || n.Dead || a.Removed || n.Away != "" || n.Companion || isChild(a) || n.Role == RoleChild || isHealer(a) ||
			n.Sick.bedridden() || n.Injured || (n.Work != nil && len(n.Work.StockTarget) > 0) || a.Kind != KNPC {
			continue
		}
		v := keeper.NPC.R(a.ID).Aff
		if n.Home != nil && n.Home == keeper.NPC.Home {
			v += 100
		}
		if n.Work == nil {
			v += 30 // someone with time on their hands
		}
		if v > bv {
			best, bv = a, v
		}
	}
	return best
}

// planStandIn: minding someone else's counter in their opening hours.
func (w *World) planStandIn(a *Actor) *Activity {
	n := a.NPC
	if n.CoverDay != w.dayIndex() || n.CoverFor == 0 {
		return nil
	}
	var b *Building
	for _, x := range w.Buildings {
		if x.ID == n.CoverFor-1 {
			b = x
		}
	}
	if b == nil || !b.IsOpen(w.Hour()) || w.IsRestDay() {
		return nil
	}
	steps := w.keeperSteps(b)
	if steps == nil {
		return nil
	}
	return &Activity{Kind: ActWork, Label: "minding the counter", Loop: func(w *World, a *Actor) []*Step { return w.keeperSteps(b) },
		Until: math.Min(w.Clock+120, float64(w.dayIndex())*1440+b.OpenTo*60), Interruptible: true, Bld: b}
}

// coverDue: a stand-in whose shop is open and who isn't at it yet.
func (w *World) coverDue(a *Actor) bool {
	n := a.NPC
	if n.CoverDay != w.dayIndex() || n.CoverFor == 0 || w.IsRestDay() {
		return false
	}
	for _, b := range w.Buildings {
		if b.ID == n.CoverFor-1 {
			return b.IsOpen(w.Hour())
		}
	}
	return false
}

// standInShop: the counter a stand-in is minding just now.
func (w *World) standInShop(a *Actor) *Building {
	n := a.NPC
	if n == nil || n.CoverDay != w.dayIndex() || n.Act == nil || n.Act.Kind != ActWork || n.Act.Bld == nil || n.Act.Bld.ID != n.CoverFor-1 {
		return nil
	}
	return n.Act.Bld
}

// ---------------------------------------------------------------------------
// Livestock illness: foot-rot and the scour in the flock and the goats,
// the pip in the hens. A hungry beast sickens more; it spreads through a
// herd; a sick animal gives nothing (no milk, no eggs, no breeding) and,
// left untreated, can die. A dose of herbs sees most of them right.

var stockIlls = map[PetKind][]string{PetHen: {"the pip", "scaly leg"}, PetGoat: {"foot-rot", "the scour"}, PetSheep: {"foot-rot", "the scour"}}

func (p *Pet) ill(w *World) bool { return p.Ill != 0 && w.dayIndex() < p.Ill-1 }

func (p *Pet) illName() string {
	if l := stockIlls[p.Kind]; len(l) > int(p.IllK) {
		return l[p.IllK]
	}
	return "a sickness"
}

func (w *World) stockIllnessDay(stock map[PetKind][]*Actor) {
	day := w.dayIndex()
	for kind, herd := range stock {
		sickIn := 0
		for _, a := range herd {
			if !a.Removed && a.Pet.ill(w) {
				sickIn++
			}
		}
		for _, a := range herd {
			p := a.Pet
			if a.Removed {
				continue
			}
			k := fmt.Sprintf("%d:%d", p.LID, day)
			if p.Ill != 0 {
				if day >= p.Ill-1 {
					p.Ill, p.IllTreated = 0, false
					if w.Player != nil && p.Owner == w.Player.ID {
						w.Toast(p.PetName+" is over "+p.illName()+".", 0xa0ffa0)
					}
					continue
				}
				// Gil doses his own the second day
				if p.Owner == 0 || w.Player == nil || p.Owner != w.Player.ID {
					if !p.IllTreated && hash01("gildose:"+k) < 0.6 {
						p.IllTreated = true
						p.Ill = min(p.Ill, day+3)
					}
				}
				hungry := p.FedDay > 0 && w.Day()-p.FedDay > 2
				if !p.IllTreated && (hungry || !w.grownStock(p)) && hash01("stockdie:"+k) < 0.03 {
					w.stockDies(a, "died of "+p.illName())
				}
				continue
			}
			risk := 0.0012
			if p.FedDay > 0 && w.Day()-p.FedDay > 1 {
				risk *= 3
			}
			if w.Season() == 3 {
				risk *= 1.5 // a wet winter yard
			}
			if sickIn > 0 {
				risk += 0.04
			}
			if hash01("stockill:"+k) < risk {
				ills := stockIlls[kind]
				p.IllK = uint8(hash01("stockillk:"+k) * float64(len(ills)))
				p.Ill = day + 6 + int(hash01("stockilld:"+k)*6) + 1
				p.IllTreated = false
				if w.Player != nil && p.Owner == w.Player.ID {
					w.Toast(fmt.Sprintf("%s is off %s feed: %s. A dose of herbs would help.", p.PetName, map[bool]string{true: "his", false: "her"}[p.Sex == 1], p.illName()), 0xffc080)
				}
			}
		}
	}
}

// DoseAnimal: herbs for a sick animal.
func (w *World) DoseAnimal(pl, a *Actor) string {
	p := a.Pet
	if !p.ill(w) {
		return p.PetName + " is well."
	}
	if p.IllTreated {
		return "You've dosed " + p.PetName + " already. Give it time."
	}
	if pl.Inv.Count(IHerb) < 1 {
		return "You've no herbs to dose " + p.PetName + " with."
	}
	pl.Inv.Take(IHerb, 1)
	p.IllTreated = true
	p.Ill = min(p.Ill, w.dayIndex()+3)
	if pl.P != nil {
		pl.P.GrowSkill("healing", 1)
	}
	return fmt.Sprintf("You dose %s with herbs for %s. %s'll mend in a day or two.", p.PetName, p.illName(), capFirst(map[bool]string{true: "he", false: "she"}[p.Sex == 1]))
}

// ---------------------------------------------------------------------------
// The player as healer, and the player as patient.

// LookOver: the player tries to tell what ails a sick villager.
func (w *World) LookOver(npc *Actor) string {
	p := w.Player
	s := npc.NPC.Sick
	if s == nil {
		return "\"I'm well, thank you. What are you looking at?\""
	}
	sk := p.P.Skill("healing") / 100
	p.P.GrowSkill("healing", 0.5)
	if sk >= illDef(s.Kind).Difficulty {
		return fmt.Sprintf("You feel their brow and look them over: it's %s. %s", s.Name(), treatmentWords(s.Kind))
	}
	return "You look them over. Fever, or something like it; you can't say what. Elsie or Brother Aldo would know."
}

// rawFoodRisk: worms from raw meat or fish.
func (w *World) rawFoodRisk(a *Actor, id ItemID) {
	switch id {
	case IFish, IPerch, IRoach, IRabbitMeat, IVenison, IBoarMeat:
	default:
		return
	}
	if a.P == nil {
		return
	}
	a.P.RawEaten++
	if hash01(fmt.Sprintf("raw:%d:%d", a.P.RawEaten, w.dayIndex())) < 0.15 {
		w.Sicken(a, IllWorms, "raw "+strings.ToLower(Items[id].Name))
	}
}

// playerAwaySickness: what you might catch in a town on your travels.
func (w *World) playerAwaySickness() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Away == "" || p.P.Sick != nil || w.Realm == nil {
		return
	}
	s := w.Realm.S(p.P.Away)
	if s == nil {
		return
	}
	k := fmt.Sprintf("%s:%d", s.Name, w.dayIndex())
	switch {
	case s.Plague > 0 && hash01("awayplague:"+k) < 0.08*careEase(s):
		w.Sicken(p, 2, s.Name)
	case (s.Biome == int(RBMarsh) || s.Biome == int(RBJungle)) && hash01("marsh:"+k) < 0.1:
		w.Sicken(p, IllMarsh, "the "+RBiomeNames[s.Biome]+" round "+s.Name)
	case (s.Biome == int(RBSnow) || s.Biome == int(RBTundra) || s.Biome == int(RBMountain)) && w.Season() == 3 && hash01("frost:"+k) < 0.08:
		w.Sicken(p, IllFrost, "the cold of "+s.Name)
	case (s.Biome == int(RBDesert) || s.Biome == int(RBSavanna)) && w.Season() == 1 && hash01("sun:"+k) < 0.1:
		w.Sicken(p, IllSun, "the sun of "+s.Name)
	}
}

// ---------------------------------------------------------------------------
// Healthcare across the realm. Each town keeps what care it can: a
// herb-wife (0), a herbalist's practice (1), an infirmary (2), a hospital
// (3), and in a few great cities a school of physicians. Each needs real
// healers to staff it, the knowledge to run it (a hospital wants a
// physicians' school in the kingdom), the prosperity to keep it, and the
// crown's money to build it. A town that has had the sickness builds
// sooner. Good care eases the sickness when it comes.

var careNames = []string{"herb-wife", "herbalist's practice", "infirmary", "hospital"}
var careStaff = []int{0, 1, 3, 8}
var careProsper = []float64{0, 35, 45, 55}
var careCost = []float64{0, 0.3, 0.8, 2}

func careEase(s *Settlement) float64 {
	return []float64{1, 0.85, 0.65, 0.5}[min(max(s.Care, 0), 3)]
}

func careWant(s *Settlement) int {
	switch s.Kind {
	case "city":
		return 3
	case "town":
		return 2
	case "village":
		return 1
	}
	return 0
}

func (r *Realm) initCare() {
	if r.CareSet {
		return
	}
	r.CareSet = true
	for _, s := range r.Settlements {
		s.Care = careWant(s)
		if s.Prosper < careProsper[s.Care] {
			s.Care = max(0, s.Care-1)
		}
		s.Healers = max(careStaff[s.Care], s.Pop/400)
	}
	for _, k := range r.Kingdoms {
		if s := r.S(k.Capital); s != nil && s.Care == 3 && hash01("medschool:"+k.Name) < 0.6 {
			s.MedSchool = true
		}
	}
}

func (r *Realm) schoolIn(kingdom string) bool {
	for _, s := range r.Settlements {
		if s.MedSchool && s.Kingdom == kingdom && !s.Abandoned {
			return true
		}
	}
	return false
}

// careDay: healers trained, care built up in good years and lost in bad.
// Its own dice, so the realm's other fortunes fall as they would have.
func (w *World) careDay(day, i int, s *Settlement) {
	r := w.Realm
	r.initCare()
	if s.Abandoned {
		s.Care, s.Healers, s.MedSchool = 0, 0, false
		return
	}
	k := r.K(s.Kingdom)
	school := r.schoolIn(s.Kingdom)
	// healers come from the people, faster where there's a school
	want := s.Pop / 400
	if school {
		want = s.Pop / 250
	}
	roll := e.Rnd01(day, i, 993)
	switch {
	case s.Healers < want && roll < 0.01:
		s.Healers++
	case s.Healers > want+1 && roll > 0.995:
		s.Healers--
	}
	learned := s.HadPlague && day-s.PlagueSeen < 3*DaysPerYear // a town that's had the sickness builds sooner
	roll = e.Rnd01(day, i, 994)
	next := s.Care + 1
	odds := 0.005 // about one year in five, when it can
	if learned {
		odds = 0.015
	}
	switch {
	case next <= 3 && next <= careWant(s)+map[bool]int{true: 1, false: 0}[learned && s.Kind == "town"] &&
		s.Healers >= careStaff[next] && s.Prosper >= careProsper[next] && (next < 3 || school) &&
		k != nil && k.Wealth >= careCost[next]+15 && r.InWar(k.Name) == nil && roll < odds:
		s.Care = next
		k.Wealth -= careCost[next]
		w.realmNews(day, s, 0.35, HDiscovery, fmt.Sprintf("%s opened %s, paid for by the crown of %s.", s.Name, aOrAn(careNames[next]), k.Name))
	case s.Care > 0 && (s.Prosper < careProsper[s.Care]-15 || s.Healers < careStaff[s.Care]/2) && roll > 0.996:
		w.realmNews(day, s, 0.3, HGeneral, fmt.Sprintf("%s could no longer keep its %s.", s.Name, careNames[s.Care]))
		s.Care--
	}
	// a physicians' school, in a great city with a hospital
	if !s.MedSchool && s.Care == 3 && s.Kind == "city" && s.Prosper > 60 && !school && e.Rnd01(day, i, 995) < 0.002 {
		s.MedSchool = true
		w.realmNews(day, s, 0.45, HDiscovery, fmt.Sprintf("A school of physicians was founded in %s.", s.Name))
	}
}

func careLine(s *Settlement) string {
	line := "care: " + careNames[min(max(s.Care, 0), 3)]
	if s.MedSchool {
		line += ", physicians' school"
	}
	return line
}

// TownPhysician: what a town's healers do for you.
func (w *World) TownPhysician(s *Settlement) string {
	p := w.Player
	fee := []int{2, 3, 6, 10}[min(max(s.Care, 0), 3)]
	if p.P.Sick == nil && p.P.Injury.Bleed <= 0 {
		return "The " + careNames[s.Care] + " looks you over and finds nothing wrong."
	}
	if p.Coins < fee {
		return fmt.Sprintf("The %s wants %d coins.", careNames[s.Care], fee)
	}
	p.Coins -= fee
	p.P.Injury.Bleed = 0
	if sk := p.P.Sick; sk != nil {
		know := []float64{0.3, 0.6, 0.8, 1}[min(max(s.Care, 0), 3)]
		if know < illDef(sk.Kind).Difficulty {
			w.Treat(p, 0.1)
			return fmt.Sprintf("The %s can't say what it is, but gives you something for it (%d coins).", careNames[s.Care], fee)
		}
		name := sk.Name()
		if sk.Kind == IllTooth || sk.Kind == IllWorms {
			w.Cure(p)
		} else {
			w.Treat(p, 0.2+0.3*know)
		}
		return fmt.Sprintf("The %s's physician names it at once: %s. %s (%d coins)", careNames[s.Care], name, treatmentWords(sk.Kind), fee)
	}
	return fmt.Sprintf("They clean and bind your wound (%d coins).", fee)
}

// StudyMedicine: a week of lectures at a physicians' school.
func (w *World) StudyMedicine(g *Game, s *Settlement) string {
	p := w.Player
	if !s.MedSchool {
		return ""
	}
	if p.Coins < 20 {
		return "The lectures cost 20 coins a week."
	}
	p.Coins -= 20
	p.P.GrowSkill("healing", 12)
	g.PassTimeAway(w.Clock + 7*1440)
	return fmt.Sprintf("A week of lectures and the wards at %s's school of physicians. You come away knowing a great deal more of healing.", s.Name)
}
