package game

import (
	"fmt"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// The Wend Derby. On the eighth day of autumn Wen Lo holds the fishing
// derby on the Wend. From seven bells the banks by the bridge fill with
// rods: the villagers who fancy their chances, and a few who just like a
// day out by the water. Pay Wen five pennies and every fish you land is
// weighed; keep your best in your bag. At two bells everyone gathers at
// his table by the water for the weigh-in, and the heaviest fish takes
// the purse (the entry pennies and a bit from the village). You have to
// be there with your fish, or it doesn't count. The village remembers
// who won.

const (
	derbySeason = 2
	derbyDay    = 8
	derbyFrom   = 7.0
	derbyTo     = 14.0 // the weigh-in
	derbyFee    = 5
	derbyPurse  = 25 // the village's share of the prize
	derbyMaxNPC = 6
)

// derbyState: today's derby, rebuilt from the date if a save is loaded
// partway through (only your own entry and best fish are saved).
type derbyState struct {
	day      int // today1 of the derby
	table    *Object
	spots    []pt
	entrants []*Actor
	best     map[*Actor]int // ounces
	fish     map[*Actor]ItemID
	called   map[*Actor]bool // fetched from what they were doing
	judged   bool
	warned   bool
}

// derbyToday: is today derby day?
func (w *World) derbyToday() bool {
	return w.Season() == derbySeason && w.SeasonDay() == derbyDay
}

// derbyOn: rods out, before the weigh-in.
func (w *World) derbyOn() bool {
	h := w.Hour()
	return w.derbyToday() && h >= derbyFrom && h < derbyTo
}

// derbyHost: Wen Lo, or another fisher, or whoever judges the festivals.
func (w *World) derbyHost() *Actor {
	ok := func(a *Actor) bool {
		return a != nil && a.NPC != nil && !a.Removed && !a.NPC.Dead && !a.NPC.Jailed && a.NPC.Away == ""
	}
	if a := w.ByName["Wen Lo"]; ok(a) {
		return a
	}
	for _, a := range w.Actors {
		if ok(a) && a.NPC.Role == RoleFisher {
			return a
		}
	}
	return w.festJudge()
}

// fishWeight: how heavy a fish of this kind comes out of the water, in
// ounces. Most are middling; a few are monsters.
func (w *World) fishWeight(id ItemID) int {
	lo, hi := 4.0, 20.0
	switch id {
	case IPerch:
		lo, hi = 6, 36
	case IEel:
		lo, hi = 12, 60
	case ISalmon:
		lo, hi = 64, 240
	case IPike:
		lo, hi = 48, 250
	case IBurbot:
		lo, hi = 16, 70
	case ILegendPike:
		lo, hi = 560, 660
	}
	u := w.Rng.Float()
	return int(lo + (hi-lo)*u*u)
}

// weightStr: "3 lb 4 oz".
func weightStr(oz int) string {
	if oz < 16 {
		return fmt.Sprintf("%d oz", oz)
	}
	if oz%16 == 0 {
		return fmt.Sprintf("%d lb", oz/16)
	}
	return fmt.Sprintf("%d lb %d oz", oz/16, oz%16)
}

// fishShort: what anglers call it.
func fishShort(id ItemID) string {
	switch id {
	case IFish:
		return "trout"
	case IPerch:
		return "perch"
	case IEel:
		return "eel"
	case ISalmon:
		return "salmon"
	case IPike:
		return "pike"
	case IBurbot:
		return "burbot"
	}
	return "fish"
}

// fishDesc: "a salmon of 9 lb 3 oz".
func fishDesc(id ItemID, oz int) string {
	if id == ILegendPike {
		return "the Old King of the Wend, all " + weightStr(oz) + " of him"
	}
	name := fishShort(id)
	return fmt.Sprintf("%s %s of %s", article(name), name, weightStr(oz))
}

func article(s string) string {
	if s != "" && (s[0] == 'a' || s[0] == 'e' || s[0] == 'i' || s[0] == 'o' || s[0] == 'u') {
		return "an"
	}
	return "a"
}

// derbyTableArt: a trestle table with a cloth, a slate of names and the
// steelyard on its post.
func derbyTableArt() *Art {
	m := e.NewImage(60, 56)
	wood, dark := e.Hex(0x8a5a32), e.Hex(0x5a3a1e)
	// legs and top
	m.FillRect(8, 36, 4, 18, dark)
	m.FillRect(46, 36, 4, 18, dark)
	m.FillRect(4, 30, 50, 8, wood)
	m.HLine(4, 53, 30, e.Hex(0xa87a48))
	m.FillRect(4, 36, 50, 6, e.Hex(0x3c6eb8)) // the cloth's hem
	m.HLine(4, 53, 41, e.Hex(0x2a4a80))
	// a slate with names chalked on it
	m.FillRect(8, 18, 18, 13, e.Hex(0x3a3e44))
	for y := 21; y < 30; y += 3 {
		m.HLine(10, 10+(y*7)%12+4, y, e.Hex(0xd8d8d0))
	}
	// the steelyard: a post, a beam, a hook and a fish on it
	m.FillRect(40, 2, 3, 29, dark)
	m.FillRect(30, 4, 24, 2, e.Hex(0x9aa0a8))
	m.FillCircle(52, 8, 2, e.Hex(0x6a7078)) // the weight
	m.VLine(33, 6, 12, e.Hex(0x6a7078))
	m.FillEllipse(29, 12, 8, 14, e.Hex(0x9ab0b8)) // the fish, head down
	m.FillRect(30, 25, 6, 3, e.Hex(0x7a90a0))
	m.Set(31, 15, e.Hex(0x202020))
	// a creel on the ground
	m.FillEllipse(14, 46, 14, 9, e.Hex(0xb08040))
	m.HLine(15, 26, 48, e.Hex(0x7a5428))
	m.Outline(cOutline)
	return single(m, 30, 53)
}

// derbyEntrants: who takes a rod down to the Wend today. It comes from
// the date, so the same folk come if you load a save.
func (w *World) derbyEntrants(host *Actor) []*Actor {
	r := e.NewRand(w.Seed ^ uint64(w.dayIndex()+31)*2654435761)
	var pool []*Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a == host || a.Removed || n.Dead || n.Jailed || n.Companion || n.Away != "" || a.Kind != KNPC || isChild(a) {
			continue
		}
		switch n.Role {
		case RoleInnkeeper, RoleCook, RoleWarden, RolePriest, RoleTraveller:
			continue // somebody's got to mind things
		}
		pool = append(pool, a)
	}
	sort.Slice(pool, func(i, j int) bool { return pool[i].ID < pool[j].ID })
	var out []*Actor
	for _, a := range pool {
		tr := a.NPC.Tr
		if r.Chance(0.12+0.25*tr.Brave+0.15*tr.Social) && len(out) < derbyMaxNPC {
			out = append(out, a)
		}
	}
	return out
}

// derbySetup: Wen's table goes up by the bridge, and the pegs are set
// along the bank.
func (w *World) derbySetup() *derbyState {
	d := &derbyState{day: w.today1(), best: map[*Actor]int{}, fish: map[*Actor]ItemID{}, called: map[*Actor]bool{}}
	w.derby = d
	host := w.derbyHost()
	if host != nil {
		d.entrants = w.derbyEntrants(host)
	}
	m := w.Over
	banks := w.paddleBanks()
	sqx, sqy := 58, 45
	sort.SliceStable(banks, func(i, j int) bool {
		return abs(banks[i].bx-sqx)+abs(banks[i].by-sqy) < abs(banks[j].bx-sqx)+abs(banks[j].by-sqy)
	})
	var used []pt
	apart := func(x, y int) bool {
		for _, u := range used {
			if abs(u.X-x)+abs(u.Y-y) < 3 {
				return false
			}
		}
		return true
	}
	for _, b := range banks {
		if m.At(b.wx, b.wy) != TWater || !m.Walkable(b.bx, b.by) || w.objAt(m, b.bx, b.by) || !apart(b.bx, b.by) {
			continue
		}
		if d.table == nil {
			// the table on dry ground a step back from the water
			tx, ty := b.bx-(b.wx-b.bx), b.by-(b.wy-b.by)
			if !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 || w.objAt(m, tx, ty) {
				continue
			}
			d.table = w.put(m, OProp, tx, ty, 0, 0, derbyTableArt())
			d.table.Name = "Weighing table"
			used = append(used, pt{tx, ty})
			continue
		}
		d.spots = append(d.spots, pt{b.bx, b.by})
		used = append(used, pt{b.bx, b.by})
		if len(d.spots) >= derbyMaxNPC+2 {
			break
		}
	}
	return d
}

// derbyTick runs each game minute on derby day: the table goes up, the
// weigh-in is called, and it all comes down again.
func (w *World) derbyTick() {
	if !w.derbyToday() {
		if w.derby != nil {
			w.derbyClear()
		}
		return
	}
	h := w.Hour()
	d := w.derby
	if d == nil || d.day != w.today1() {
		if h < derbyFrom-0.5 || h >= derbyTo+1 {
			return
		}
		d = w.derbySetup()
	}
	p := w.Player
	entered := p != nil && p.P != nil && p.P.DerbyDay == w.today1()
	if entered && !d.warned && h >= derbyTo-0.25 && h < derbyTo {
		d.warned = true
		w.Toast("The derby weigh-in's at two bells, at Wen's table by the water. Bring your best fish!", 0xa0d0ff)
	}
	if !d.judged && h >= derbyTo {
		w.derbyWeighIn()
	}
	if h >= derbyTo+1 {
		w.derbyClear()
	}
}

// derbyClear: the table comes down.
func (w *World) derbyClear() {
	if d := w.derby; d != nil && d.table != nil {
		w.RemoveObject(d.table)
		d.table = nil
	}
	if d := w.derby; d != nil && !w.derbyToday() {
		w.derby = nil
	}
}

// EnterDerby: five pennies to Wen and your name on the slate.
func (w *World) EnterDerby(host *Actor) string {
	p := w.Player
	if !w.derbyToday() || w.Hour() >= derbyTo {
		return "The derby's done for this year. Eighth day of autumn, next year!"
	}
	if p.P.DerbyDay == w.today1() {
		return "You're on the slate already. Get fishing!"
	}
	if p.Coins < derbyFee {
		return fmt.Sprintf("It's %d pennies to enter. Come back when you've got them.", derbyFee)
	}
	p.Coins -= derbyFee
	p.P.DerbyDay = w.today1()
	p.P.DerbyBest, p.P.DerbyFish = 0, INone
	if w.derby == nil || w.derby.day != w.today1() {
		w.derbySetup()
	}
	return fmt.Sprintf("Wen chalks your name on the slate. \"Every fish you land before two bells, I'll hear about. Keep your best one in your bag, mind, and be at my table at two for the weigh-in. %s's leading so far.\"", w.derbyLeaderLine())
}

// derbyLeaderLine: who's ahead, as Wen tells it.
func (w *World) derbyLeaderLine() string {
	a, id, oz := w.derbyLeader()
	if a == nil {
		return "Nobody"
	}
	return fmt.Sprintf("%s, with %s,", firstName(a.Name), fishDesc(id, oz))
}

// derbyLeader: the villagers' best fish so far.
func (w *World) derbyLeader() (*Actor, ItemID, int) {
	d := w.derby
	if d == nil {
		return nil, INone, 0
	}
	var best *Actor
	for _, a := range d.entrants {
		if d.best[a] > 0 && (best == nil || d.best[a] > d.best[best]) {
			best = a
		}
	}
	if best == nil {
		return nil, INone, 0
	}
	return best, d.fish[best], d.best[best]
}

// DerbyStanding: how it's going, from Wen.
func (w *World) DerbyStanding() string {
	p := w.Player
	mine := "You've not landed anything yet."
	if p.P.DerbyBest > 0 {
		mine = fmt.Sprintf("Your best is %s.", fishDesc(p.P.DerbyFish, p.P.DerbyBest))
	}
	a, id, oz := w.derbyLeader()
	if a == nil {
		return "\"Nobody's had a bite worth weighing.\" " + mine
	}
	return fmt.Sprintf("\"%s's leading with %s.\" %s Weigh-in at two bells.", firstName(a.Name), fishDesc(id, oz), mine)
}

// derbyCatch: the player lands a fish during the derby. It's weighed,
// and noted if it's the best yet.
func (w *World) derbyCatch(a *Actor, id ItemID) {
	if a != w.Player || a.P == nil || a.P.DerbyDay != w.today1() || !w.derbyOn() || a.Map != w.Over {
		return
	}
	oz := w.fishWeight(id)
	w.Float(a.Map, a.X, a.Y-50, weightStr(oz), 0xffe080)
	if oz > a.P.DerbyBest {
		a.P.DerbyBest, a.P.DerbyFish = oz, id
		w.Toast(fmt.Sprintf("%s! Your best of the derby so far. Keep it in your bag for the weigh-in.", capFirst(fishDesc(id, oz))), 0xffe080)
	}
}

// planDerby: Wen minds his table; the entrants take their pegs on the bank.
func (w *World) planDerby(a *Actor) *Activity {
	d := w.derby
	if d == nil || d.day != w.today1() || a.Map != w.Over {
		return nil
	}
	until := float64(int(w.Clock/1440))*1440 + derbyTo*60
	if a == w.derbyHost() {
		if d.table == nil {
			return nil
		}
		x, y := d.table.X-TS, d.table.Y+8
		act := newAct(ActWork, "running the derby", goTo(w.Over, x, y), &Step{Kind: SFace, X: d.table.X, Y: d.table.Y},
			useTick(AnIdle, HNone, 600, func(w *World, a *Actor, dm float64) {
				if a.BubbleT <= 0 && w.amb().Chance(dm*0.03) {
					a.Say(pickAmb(w, "Five pennies to enter! Weigh-in at two!", "Who's got a big one for me?", "Keep 'em in your creels!", "There's a salmon in that pool, I'd swear it."), 2.5)
				}
			}, nil))
		act.Until = until + 40 // he stays for the weigh-in
		act.Interruptible = false
		return act
	}
	i := -1
	for k, x := range d.entrants {
		if x == a {
			i = k
		}
	}
	if i < 0 || i >= len(d.spots) {
		return nil
	}
	s := d.spots[i]
	sx, sy := a.TileXY()
	if w.FindPath(a, w.Over, sx, sy, s.X, s.Y, nil) == nil {
		return nil
	}
	// face the water from the peg
	fx, fy := tileCenter(s.X, s.Y)
	m := w.Over
	for _, dd := range [][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
		if m.At(s.X+dd[0], s.Y+dd[1]) == TWater || m.At(s.X+dd[0], s.Y+dd[1]) == TDeep {
			fx, fy = tileCenter(s.X+dd[0], s.Y+dd[1])
			break
		}
	}
	x, y := tileCenter(s.X, s.Y)
	act := newAct(ActRelax, "fishing in the derby", goTo(w.Over, x, y), &Step{Kind: SFace, X: fx, Y: fy},
		useTick(AnFish, HRod, 600, func(w *World, a *Actor, dm float64) {
			if !w.derbyOn() || !w.Rng.Chance(dm*0.012) {
				return
			}
			id := w.derbyNPCBite()
			oz := w.fishWeight(id)
			w.Emit(a.Map, PSplash, (a.X+fx)/2, (a.Y+fy)/2, 0, 4, 0xa0d0ff)
			if oz > d.best[a] {
				d.best[a], d.fish[a] = oz, id
				a.Say(pickAmb(w, "Got one! A beauty!", "Look at the size of it!", "That'll take some beating!")+" "+capFirst(weightStr(oz))+"!", 2.5)
			} else if a.BubbleT <= 0 {
				a.Say(pickAmb(w, "Tiddler. Back you go.", "Not big enough.", "Hm. Small."), 2)
			}
		}, nil))
	act.Until = until
	return act
}

// derbyNPCBite: what takes a villager's bait from the bank in autumn.
func (w *World) derbyNPCBite() ItemID {
	r := w.Rng.Float() * 11
	switch {
	case r < 5:
		return IFish
	case r < 8:
		return IPerch
	case r < 10.5:
		return ISalmon
	}
	return IPike
}

// derbyWeighIn: at two bells, the fish on the steelyard and the purse
// to the heaviest.
func (w *World) derbyWeighIn() {
	d := w.derby
	d.judged = true
	host := w.derbyHost()
	type entry struct {
		who *Actor
		id  ItemID
		oz  int
	}
	var all []entry
	for _, a := range d.entrants {
		if d.best[a] > 0 && !a.Removed && !a.NPC.Dead {
			all = append(all, entry{a, d.fish[a], d.best[a]})
		}
	}
	p := w.Player
	entered := p != nil && p.P != nil && p.P.DerbyDay == w.today1()
	note := ""
	if entered {
		pd := p.P
		switch {
		case pd.DerbyBest == 0:
			note = "You landed nothing worth weighing this year."
		case d.table == nil || p.Map != w.Over || dist(p.X, p.Y, d.table.X, d.table.Y) > 8*TS:
			note = "You weren't at the table for the weigh-in, so your fish doesn't count."
		case p.Inv.Count(pd.DerbyFish) == 0:
			note = fmt.Sprintf("You've no %s left in your bag to put on the steelyard. It doesn't count.", fishShort(pd.DerbyFish))
		default:
			all = append(all, entry{p, pd.DerbyFish, pd.DerbyBest})
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].oz > all[j].oz })
	entrants := len(d.entrants)
	if entered {
		entrants++
	}
	purse := derbyPurse + derbyFee*entrants
	if len(all) == 0 {
		if host != nil {
			host.Say("Not a fish worth weighing all day! The purse waits for next year.", 3.5)
		}
		if entered {
			w.Message("The Wend Derby", note)
		}
		return
	}
	win := all[0]
	text := fmt.Sprintf("%s won the Wend Derby with %s.", win.who.Name, fishDesc(win.id, win.oz))
	if win.who == p {
		p.Coins += purse
		p.P.DerbyWins++
		w.AddFame(2)
		text = fmt.Sprintf("%s won the Wend Derby with %s.", p.Name, fishDesc(win.id, win.oz))
	} else {
		win.who.Coins += purse
	}
	w.festNews(win.who, text)
	if host != nil {
		host.Say(fmt.Sprintf("And the heaviest... %s! %s takes the purse!", capFirst(fishDesc(win.id, win.oz)), firstName(win.who.Name)), 4)
	}
	for _, a := range w.Actors {
		if a.NPC != nil && a.Map == w.Over && !a.Sleeping && a != host && d.table != nil && dist(a.X, a.Y, d.table.X, d.table.Y) < 10*TS && a.BubbleT <= 0 && w.amb().Chance(0.5) {
			a.Say(pickAmb(w, "Hurrah!", "Well caught!", "Next year, mark me."), 2)
		}
	}
	near := entered || (p != nil && d.table != nil && p.Map == w.Over && dist(p.X, p.Y, d.table.X, d.table.Y) < 14*TS)
	if !near {
		return
	}
	var lines []string
	for i, en := range all {
		if i >= 3 {
			break
		}
		who := en.who.Name
		if en.who == p {
			who = "You"
		}
		lines = append(lines, fmt.Sprintf("%d. %s: %s", i+1, who, fishDesc(en.id, en.oz)))
	}
	msg := "Wen hangs each fish on the steelyard in turn and calls the weight.\n" + strings.Join(lines, "\n")
	if win.who == p {
		msg += fmt.Sprintf("\nThe purse is yours: %d gold, and the bank cheering.", purse)
	} else {
		msg += fmt.Sprintf("\n%s takes the purse of %d gold.", firstName(win.who.Name), purse)
	}
	if note != "" {
		msg += "\n" + note
	}
	w.Message("The Wend Derby", msg)
}
