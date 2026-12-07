package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Magic in the realm (THREADS §10-12, 56-61, 65, 82, 85). Magic isn't spread
// evenly: some kingdoms have a strong tradition, preserved knowledge and
// the wealth to keep it; others have almost none. A rich kingdom with the
// knowledge keeps an academy in its capital, where gifted students and
// teachers gather from far off (so an academy is no measure of how common
// magic is), and an order of magical knights, few and valuable, each with
// a power of their own. Orders look for the gifted and offer them a place:
// wages, training and a roof. People may take it or not. War and collapse
// cost a kingdom its knowledge; an academy closes when the money goes.

// MagicKnight: one of an order's knights.
type MagicKnight struct {
	Name  string
	Power int
	Stage int
	Born  int // the day
	Died  int `json:",omitempty"`
	Fame  int `json:",omitempty"`
}

// Academy: a kingdom's school of the threads.
type Academy struct {
	Town     string
	Founded  int
	Closed   int      `json:",omitempty"`
	Students int      // gathered from all over
	Masters  []string // its teachers, each with their power
	Fee      int      // a season's study
}

// MagicTradition: a kingdom's magic.
type MagicTradition struct {
	Kingdom   string
	Knowledge float64 // 0..1: what's preserved
	Order     string  `json:",omitempty"` // its order of magical knights, if it keeps one
	Knights   []*MagicKnight
	Academy   *Academy `json:",omitempty"`
}

// realmMagic: the kingdoms' magic, laid out once (with its own dice).
func (w *World) realmMagic() []*MagicTradition {
	if w.Threads == nil {
		w.settleThreads()
	}
	ts := w.Threads
	if ts.Realm != nil || w.Realm == nil {
		return ts.Realm
	}
	rng := e.NewRand(w.Seed*41 + 11)
	day := w.dayIndex()
	for _, k := range w.Realm.Kingdoms {
		mt := &MagicTradition{Kingdom: k.Name}
		// most kingdoms keep a little; some a great deal; some none
		r := hash01(fmt.Sprintf("tradition:%d:%s", w.Seed, k.Name))
		switch {
		case r < 0.25:
			mt.Knowledge = 0.05 * r
		case r < 0.8:
			mt.Knowledge = 0.2 + 0.4*r
		default:
			mt.Knowledge = 0.7 + 0.3*(r-0.8)/0.2
		}
		if !k.Fallen && k.Wealth > 45 && mt.Knowledge > 0.35 {
			mt.Order = fmt.Sprintf("the Order of the %s %s", []string{"Silver", "Ashen", "Grey", "Dawn", "Ember", "Iron", "Stone", "Sable"}[rng.Intn(8)], []string{"Lance", "Ward", "Oak", "Gate", "Tower", "Hand", "Star", "Shield"}[rng.Intn(8)])
			n := int(math.Round(mt.Knowledge * k.Wealth / 100 * 7))
			for i := 0; i < n; i++ {
				mt.Knights = append(mt.Knights, w.newKnight(rng, day))
			}
		}
		if academyCan(k, mt) {
			mt.Academy = w.newAcademy(rng, k, day-int(rng.Float()*80)*DaysPerYear)
		}
		ts.Realm = append(ts.Realm, mt)
	}
	return ts.Realm
}

func (w *World) newKnight(rng *e.Rand, day int) *MagicKnight {
	af := Affinity(rng.Intn(int(NumClassicAff)))
	kn := &MagicKnight{Name: "Sir " + w.envoyName(rng), Power: choosePower(af, fmt.Sprint("knight:", w.Seed, rng.Intn(1<<30))), Stage: 2 + rng.Intn(2), Born: day - int((24+rng.Float()*25)*DaysPerYear)}
	if rng.Chance(0.3) {
		kn.Name = "Dame " + strings.TrimPrefix(kn.Name, "Sir ")
	}
	return kn
}

func (w *World) newAcademy(rng *e.Rand, k *Kingdom, founded int) *Academy {
	ac := &Academy{Town: k.Capital, Founded: founded, Students: 20 + rng.Intn(60), Fee: 40 + int(k.Wealth/2)}
	for i := 0; i < 2+rng.Intn(3); i++ {
		af := Affinity(rng.Intn(int(NumClassicAff)))
		pw := powerByID[choosePower(af, fmt.Sprint("master:", w.Seed, rng.Intn(1<<30)))]
		ac.Masters = append(ac.Masters, fmt.Sprintf("Magister %s (%s)", surname(w.envoyName(rng)), pw.Name))
	}
	return ac
}

// academyCan: whether a kingdom has the money and the knowledge to keep an
// academy: both, together.
func academyCan(k *Kingdom, mt *MagicTradition) bool {
	return !k.Fallen && k.Capital != "" && k.Wealth > 50 && mt.Knowledge*k.Wealth >= 26
}

// traditionOf: a kingdom's magic.
func (w *World) traditionOf(kingdom string) *MagicTradition {
	for _, mt := range w.realmMagic() {
		if mt.Kingdom == kingdom {
			return mt
		}
	}
	return nil
}

// academyIn: the academy in a town, if one's open there.
func (w *World) academyIn(town string) (*Academy, *MagicTradition) {
	for _, mt := range w.realmMagic() {
		if mt.Academy != nil && mt.Academy.Closed == 0 && mt.Academy.Town == town {
			return mt.Academy, mt
		}
	}
	return nil, nil
}

// realmMagicDay: the kingdoms' magic, a day at a time.
func (w *World) realmMagicDay(day int) {
	if w.Realm == nil {
		return
	}
	for _, mt := range w.realmMagic() {
		k := w.Realm.K(mt.Kingdom)
		if k == nil {
			continue
		}
		key := fmt.Sprintf("rm:%s:%d", mt.Kingdom, day)
		// war and collapse cost knowledge; peace and wealth keep it
		switch {
		case k.Fallen:
			mt.Knowledge = math.Max(0, mt.Knowledge-0.002)
		case w.Realm.InWar(k.Name) != nil:
			mt.Knowledge = math.Max(0, mt.Knowledge-0.0004)
		case k.Wealth > 55 && mt.Academy != nil && mt.Academy.Closed == 0:
			mt.Knowledge = math.Min(1, mt.Knowledge+0.0001)
		}
		// knights grow old and die; a knight lost in a war
		for _, kn := range mt.Knights {
			if kn.Died != 0 {
				continue
			}
			age := float64(day-kn.Born) / DaysPerYear
			risk := math.Max(0, age-50) * 0.0006 / DaysPerYear * 10
			if w.Realm.InWar(k.Name) != nil {
				risk += 0.02 / DaysPerYear
			}
			if hash01(key+":die:"+kn.Name) < risk {
				kn.Died = day
				if kn.Fame >= 2 {
					w.realmNews(day, w.Realm.S(k.Capital), 0.6, HDeath, fmt.Sprintf("%s of %s has died: %s, %s's knight.", kn.Name, mt.Order, powerByID[kn.Power].Name, k.Name))
				}
			}
			// a deed that gets about
			if hash01(key+":deed:"+kn.Name) < 0.3/float64(DaysPerYear) {
				kn.Fame++
				if kn.Fame == 2 {
					w.realmNews(day, w.Realm.S(k.Capital), 0.5, HDiscovery, fmt.Sprintf("Songs in %s of %s of %s, whose %s turned a fight.", k.Capital, kn.Name, mt.Order, powerByID[kn.Power].Name))
				}
			}
		}
		// the order takes on a new knight now and then, if it can pay
		if mt.Order != "" && !k.Fallen && k.Wealth > 45 && hash01(key+":recruit") < 0.8/float64(DaysPerYear) {
			alive := 0
			for _, kn := range mt.Knights {
				if kn.Died == 0 {
					alive++
				}
			}
			if alive < int(math.Round(mt.Knowledge*k.Wealth/100*7))+1 {
				mt.Knights = append(mt.Knights, w.newKnight(e.NewRand(uint64(hash01(key)*1e9)+1), day))
			}
		}
		// an academy closes when the money and the knowledge go; one opens
		// where both are, slowly
		if ac := mt.Academy; ac != nil && ac.Closed == 0 && (k.Fallen || k.Wealth < 30 || mt.Knowledge < 0.25) {
			ac.Closed = day
			w.realmNews(day, w.Realm.S(ac.Town), 0.6, HDisaster, fmt.Sprintf("The academy at %s has shut its doors: %s.", ac.Town, map[bool]string{true: "the kingdom is gone", false: "there's no money to keep it"}[k.Fallen]))
		} else if (mt.Academy == nil || mt.Academy.Closed != 0) && academyCan(k, mt) && k.Wealth > 55 && hash01(key+":found") < 0.05/float64(DaysPerYear) {
			mt.Academy = w.newAcademy(e.NewRand(uint64(hash01(key+"a")*1e9)+1), k, day)
			w.realmNews(day, w.Realm.S(k.Capital), 0.6, HDiscovery, fmt.Sprintf("An academy of the threads has opened in %s.", k.Capital))
		}
	}
	if w.dayIndex() == day {
		w.recruitDay(day)
	}
}

// recruitDay: an order's eye falls on someone gifted in the valley.
func (w *World) recruitDay(day int) {
	home := w.Realm.Home()
	if home == nil {
		return
	}
	mt := w.traditionOf(home.Kingdom)
	if mt == nil || mt.Order == "" {
		return
	}
	k := w.Realm.K(mt.Kingdom)
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || !n.Magic.Awake || a.Name == "Mira Venn" || w.ageYears(a) < adultAge(raceOf(a)) || n.Magic.Recruited {
			continue
		}
		if hash01(fmt.Sprintf("offer:%d:%d", a.ID, day)) > 0.5/float64(DaysPerYear) {
			continue
		}
		n.Magic.Recruited = true
		// they may take it, or not: courage, ambition and what holds them
		ties := 0.0
		if n.Spouse != 0 {
			ties += 0.3
		}
		ties += 0.1 * float64(len(n.Children))
		yes := hash01(fmt.Sprintf("accept:%d", a.ID)) < 0.25+0.4*n.Tr.Brave+0.2*n.Tr.Diligent-ties
		if !yes {
			n.Remember(w, MemMet, 0, 0.4, fmt.Sprintf("turned down a place in %s", mt.Order))
			continue
		}
		// gone to the capital: a knight-in-training; you can call on them there
		w.MoveAway(a, k.Capital)
		w.Travellers = append(w.Travellers, a.ID)
		mt.Knights = append(mt.Knights, &MagicKnight{Name: a.Name, Power: n.Magic.Power, Stage: n.Magic.Stage, Born: n.Born})
		w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s left Thistledown to join %s in %s.", a.Name, mt.Order, k.Capital), a.ID)
		w.PostNotice(fmt.Sprintf("%s has gone to %s, to %s. Their %s will serve the crown now.", a.Name, k.Capital, mt.Order, powerByID[n.Magic.Power].Name))
	}
	// you, if your gift is woken and you've some mastery
	p := w.Player
	if p != nil && p.P != nil && p.P.awake() && p.P.Gift != giftNone && !w.isMinor(p) && p.P.Order == "" && p.P.OrderOffer == "" && masteryLevel(p.P.Mastery) >= 2 && hash01(fmt.Sprintf("offer:p:%d", day)) < 4/float64(DaysPerYear) {
		p.P.OrderOffer = mt.Kingdom
		w.sendLetter(Mail{From: mt.Order, Sign: "The Marshal", Subject: "A place in " + mt.Order, Day: day + 1,
			Body: fmt.Sprintf("Word of your gift has reached us. %s offers you a place: a knight's wage of %d a season, training with the order, and a bed in %s. Come to %s if you'll take it. You are under no obligation.", strings.ToUpper(mt.Order[:1])+mt.Order[1:], orderWage, k.Capital, k.Capital)})
	}
}

const orderWage = 30

// orderOptions: at an order's capital, or an academy's town.
func (w *World) realmMagicOptions(g *Game, town string, add func(string, func(*Game) bool), m *JourneyMenu) {
	p := w.Player
	pd := p.P
	s := w.Realm.S(town)
	if s == nil {
		return
	}
	k := w.Realm.K(s.Kingdom)
	mt := w.traditionOf(s.Kingdom)
	season := w.dayIndex() / DaysPerSeason
	if mt != nil && k != nil && k.Capital == town && mt.Order != "" {
		switch {
		case pd.OrderOffer == mt.Kingdom && pd.Order == "":
			add("Take up "+mt.Order+"'s offer", func(g *Game) bool {
				pd.Order, pd.OrderOffer = mt.Kingdom, ""
				mt.Knights = append(mt.Knights, &MagicKnight{Name: p.Name, Power: pd.Power, Stage: w.moveStage(p), Born: w.dayIndex()})
				w.magicLog(p, "You joined "+mt.Order+" in "+town+".")
				m.msg = fmt.Sprintf("The Marshal takes your hand. \"Welcome to %s.\" A knight's wage is %d a season; train with us when you're in %s.", mt.Order, orderWage, town)
				return false
			})
		case pd.Order == mt.Kingdom:
			add("Train with "+mt.Order+" (once a season)", func(g *Game) bool {
				if pd.Codex[fmt.Sprintf("ordertrain:%d", season)] {
					m.msg = "You've trained with the order this season."
					return false
				}
				pd.Codex[fmt.Sprintf("ordertrain:%d", season)] = true
				w.Grow(p, "mastery", 8, 0)
				w.Grow(p, "vigor", 2, 0)
				g.PassTimeAway(w.Clock + 2*1440)
				m.msg = "Two days in the order's yard: magic and steel together, until they're one way of fighting. (+mastery, +vigor)"
				return false
			})
			add(fmt.Sprintf("Draw your wage (%d, once a season)", orderWage), func(g *Game) bool {
				if pd.Codex[fmt.Sprintf("orderwage:%d", season)] {
					m.msg = "You've had this season's wage."
					return false
				}
				pd.Codex[fmt.Sprintf("orderwage:%d", season)] = true
				p.Coins += orderWage
				m.msg = fmt.Sprintf("The order's clerk counts out %d coins.", orderWage)
				return false
			})
		}
	}
	ac, _ := w.academyIn(town)
	if ac == nil {
		return
	}
	add(fmt.Sprintf("The academy of the threads (%d students, from all over)", ac.Students), func(g *Game) bool {
		m.msg = fmt.Sprintf("The academy at %s, founded %s. Its masters: %s. A season's study is %d coins.", town, dateOfDay(ac.Founded), strings.Join(ac.Masters, ", "), ac.Fee)
		return false
	})
	add(fmt.Sprintf("Study at the academy for a season (%d coins)", ac.Fee), func(g *Game) bool {
		m.msg = w.studyAtAcademy(g, ac)
		return false
	})
	add("See the academy's healer (40 coins)", func(g *Game) bool {
		if p.Coins < 40 {
			m.msg = "Forty coins. You haven't got it."
			return false
		}
		p.Coins -= 40
		p.HP = p.MaxHP
		pd.Injury.Bleed, pd.Injury.Leg, pd.Injury.Arm, pd.Injury.Head, pd.Injury.Burn = 0, 0, 0, 0, 0
		m.msg = "A master of Healing Star lays a hand on you, and every hurt you brought here closes. (Healed)"
		return false
	})
}

// studyAtAcademy: a season of real study: it wakes a sleeping gift (unless
// it lies too deep) and deepens a woken one.
func (w *World) studyAtAcademy(g *Game, ac *Academy) string {
	p := w.Player
	pd := p.P
	season := w.dayIndex() / DaysPerSeason
	switch {
	case pd.Gift == giftNone:
		return "The masters test you, kindly, and find nothing to teach. They don't take your coin."
	case bornInWorld(p) && !pd.MagicKnown:
		pd.MagicKnown = true
		w.magicLog(p, "The academy's masters found the "+AffNames[pd.Aff]+" in you.")
	case pd.Codex[fmt.Sprintf("academy:%d", season)]:
		return "You've studied here this season."
	case p.Coins < ac.Fee:
		return fmt.Sprintf("A season is %d coins.", ac.Fee)
	}
	p.Coins -= ac.Fee
	pd.Codex[fmt.Sprintf("academy:%d", season)] = true
	g.PassTimeAway(w.Clock + 6*1440)
	if !pd.awake() {
		if deepGift(p) {
			pd.Codex["deep-gift"] = true
			return "Six days of the masters' best, and they shake their heads: it lies too deep for any teaching. Only the Awakening could reach it, they say."
		}
		pd.WakeLessons = lessonsToWake(pd.Gift)
		w.ensurePower(p)
		w.magicLog(p, "The "+AffNames[pd.Aff]+" woke in you at the academy in "+ac.Town+".")
		return fmt.Sprintf("Six days, and on the last, something gives way. The %s is awake in you: %s.", AffNames[pd.Aff], powerByID[pd.Power].Name)
	}
	w.Grow(p, "mastery", 18, 0)
	w.Grow(p, "arcana", 6, 0)
	w.magicLog(p, "A season's study at the academy in "+ac.Town+".")
	return "Six days with the masters: your power answers more surely, and you understand more of why. (+mastery, +arcana)"
}

// realmMagicText: the keeper's view of the kingdoms' magic.
func (w *World) realmMagicText() string {
	var b strings.Builder
	for _, mt := range w.realmMagic() {
		alive := []string{}
		for _, kn := range mt.Knights {
			if kn.Died == 0 {
				alive = append(alive, fmt.Sprintf("%s (%s)", kn.Name, powerByID[kn.Power].Name))
			}
		}
		sort.Strings(alive)
		order := "no order of magical knights"
		if mt.Order != "" {
			order = fmt.Sprintf("%s, %d knights", mt.Order, len(alive))
		}
		ac := "no academy"
		if mt.Academy != nil {
			ac = fmt.Sprintf("an academy at %s (%d students)", mt.Academy.Town, mt.Academy.Students)
			if mt.Academy.Closed != 0 {
				ac = fmt.Sprintf("an academy at %s, closed %s", mt.Academy.Town, dateOfDay(mt.Academy.Closed))
			}
		}
		fmt.Fprintf(&b, "%s: knowledge %.2f; %s; %s.\n", mt.Kingdom, mt.Knowledge, order, ac)
		if len(alive) > 0 {
			fmt.Fprintf(&b, "  %s\n", strings.Join(alive, "; "))
		}
	}
	return strings.TrimRight(b.String(), "\n")
}
