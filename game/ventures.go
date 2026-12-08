package game

import (
	"fmt"
	"math"
	"strings"
)

// Ventures: the valley's trades keep books, and people chase goals.
//
// Every shop and the tavern keep a weekly ledger. Takings come from real
// sales (yours, villagers' orders, and their everyday shopping, which they
// pay for out of their own purses); costs are deliveries, wages and upkeep.
// A trade that keeps losing money for weeks while its owner's purse runs dry
// shuts its doors, and stays shut until someone with savings and the wish to
// run a business takes it on.
//
// Every adult also holds a goal that steers what they do: saving up, opening
// a business, learning a trade, joining the Wardens, finding a partner, or
// travelling. Goals make progress day by day, change how people spend, and
// end in success the whole valley hears about.

type Ledger struct {
	Sales, Costs int     // this week
	Health       float64 // -1 failing .. +1 thriving
	Strikes      int     // consecutive losing weeks
	Closed       bool
	ClosedDay    int
	History      []int // weekly profit, newest last
	Upkeep       int
}

var tradeUpkeep = map[BKind]int{BTavern: 30}

func (b *Building) isTrade() bool {
	if b.Map != nil && b.Map.Indoor {
		return false // rooms upstairs are part of the inn below
	}
	switch b.Kind {
	case BTavern, BForge, BBakery, BStore, BHerbalist:
		return true
	}
	return false
}

// stipends: people whose work isn't sold over a counter are paid by the
// village, the chapel's offerings or the Archive's patrons.
var stipends = map[Role]int{RoleWarden: 25, RolePriest: 12, RoleScholar: 15, RoleElder: 10, RoleBard: 10}

// openLedgers gives every trade its books (new worlds and old saves).
func (w *World) openLedgers() {
	for _, b := range w.Buildings {
		if b.isTrade() && b.Ledger == nil {
			up := 12 + 2*len(b.StockTarget)
			if v, ok := tradeUpkeep[b.Kind]; ok {
				up = v
			}
			b.Ledger = &Ledger{Health: 0.4, Upkeep: up}
		}
	}
}

func (l *Ledger) profitWeek() int {
	return l.Sales - l.Costs - l.Upkeep
}

// recordSale and recordCost are called wherever money changes hands.
func (b *Building) recordSale(amt int) {
	if b != nil && b.Ledger != nil {
		b.Ledger.Sales += amt
	}
}

func (b *Building) recordCost(amt int) {
	if b != nil && b.Ledger != nil {
		b.Ledger.Costs += amt
	}
}

// everydayShopping: villagers buy what they need from open trades, paying
// from their own purses. People saving hard buy only necessities.
func (w *World) everydayShopping() {
	type want struct {
		chance float64
		kind   BKind
	}
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Removed || n.Dead || n.Jailed || n.Role == RoleChild || a.Coins < 8 || n.Region != "" {
			continue
		}
		saving := n.Goal != nil && !n.Goal.Done && (n.Goal.Kind == GoalSave || n.Goal.Kind == GoalOpenShop || n.Goal.Kind == GoalTravel)
		for _, b := range w.Buildings {
			if b.Ledger == nil || b.Ledger.Closed || b.Owner == a || len(b.StockTarget) == 0 {
				continue
			}
			chance := 0.08
			for id := range b.StockTarget {
				if Items[id] != nil && Items[id].Food > 0 {
					chance = 0.32 // food is bought most days
					break
				}
			}
			if saving && chance < 0.3 {
				continue
			}
			if !w.Rng.Chance(chance) {
				continue
			}
			for _, id := range sortedItems(b.Stock) {
				if n := b.Stock[id]; n <= 0 {
					continue
				}
				price := w.Price(b, id, true)
				if a.Coins-price < 5 {
					continue
				}
				if w.Purchase(a, b, id) {
					break
				}
			}
		}
	}
}

// smithing work: tools wear out and get mended at the forge.
func (w *World) repairsDay() {
	var forge *Building
	for _, b := range w.Buildings {
		if b.Kind == BForge && b.Ledger != nil && !b.Ledger.Closed {
			forge = b
		}
	}
	if forge == nil {
		return
	}
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Removed || n.Dead || a == forge.Owner || a.Coins < 10 {
			continue
		}
		if (n.Role == RoleFarmer || n.Role == RoleWoodcutter || n.Role == RoleWarden || n.Role == RoleFisher) && w.Rng.Chance(0.15) {
			a.Coins -= 6
			w.payOwner(forge, 6)
		}
	}
}

// ledgersWeek closes the books every seventh day.
func (w *World) ledgersWeek() {
	for _, a := range w.Actors {
		if n := a.NPC; n != nil && !a.Removed && !n.Dead && !n.Jailed {
			a.Coins += stipends[n.Role]
		}
	}
	for _, b := range w.Buildings {
		l := b.Ledger
		if l == nil {
			continue
		}
		if b.Kind == BForge && !l.Closed {
			// the Warden post's standing order for mending arms and shoeing
			w.payOwner(b, 30)
		}
		if l.Closed {
			l.Sales, l.Costs = 0, 0
			continue
		}
		// wages for the hands who work there
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Work == b && a != b.Owner && !a.NPC.Dead && !a.Removed {
				wage := 12
				if b.Owner != nil && b.Owner.Coins >= wage {
					b.Owner.Coins -= wage
					a.Coins += wage
				}
				l.Costs += wage
			}
		}
		if b.Owner != nil {
			b.Owner.Coins = max(0, b.Owner.Coins-l.Upkeep)
		}
		p := l.profitWeek()
		l.History = append(l.History, p)
		if len(l.History) > 8 {
			l.History = l.History[1:]
		}
		l.Health = l.Health*0.6 + 0.4*math.Max(-1, math.Min(1, float64(p)/float64(max(l.Upkeep, 1))))
		if p < 0 {
			l.Strikes++
		} else {
			l.Strikes = 0
		}
		purse := 0
		if b.Owner != nil {
			purse = b.Owner.Coins
		}
		if l.Strikes >= 3 && purse < l.Upkeep*2 {
			w.closeTrade(b)
		}
		l.Sales, l.Costs = 0, 0
	}
}

func (w *World) closeTrade(b *Building) {
	l := b.Ledger
	l.Closed = true
	l.ClosedDay = w.Day()
	w.PostNotice(b.Name + " has closed its doors.")
	w.Say("%s closed after %d losing weeks", b.Name, l.Strikes)
	if o := b.Owner; o != nil && o.NPC != nil {
		o.NPC.Remember(w, MemGrief, 0, 0.6, "lost the business")
		if o.NPC.Goal == nil || o.NPC.Goal.Done {
			o.NPC.Goal = &Goal{Kind: GoalOpenShop, Target: 150, Since: w.Day(), Note: "reopen " + b.Name}
			o.NPC.Ambition = "reopen " + b.Name
		}
	}
}

// reopenTrade: someone with savings and the wish takes on a shut trade.
func (w *World) reopenTrade(b *Building, a *Actor) {
	l := b.Ledger
	cost := 80
	a.Coins -= cost
	l.Closed, l.Strikes, l.Health = false, 0, 0.25
	l.History = nil
	fresh := b.Owner != a
	b.Owner = a
	for id, t := range b.StockTarget {
		b.Stock[id] = max(b.Stock[id], t/2)
	}
	if fresh {
		w.PostNotice(b.Name + " has reopened under " + a.Name + ".")
	} else {
		w.PostNotice(b.Name + " is open again!")
	}
	a.Say("My own business at last!", 4)
}

// IsClosedTrade reports a shut business (its doors stay locked).
func (b *Building) IsClosedTrade() bool { return b.Ledger != nil && b.Ledger.Closed }

// tradeTalk: what a keeper says when asked how business is.
func (w *World) tradeTalk(npc *Actor) string {
	for _, b := range w.Buildings {
		if b.Owner != npc || b.Ledger == nil {
			continue
		}
		l := b.Ledger
		switch {
		case l.Closed:
			return fmt.Sprintf("%s is shut. I couldn't make it pay. One day, maybe.", b.Name)
		case l.Health > 0.5:
			return fmt.Sprintf("Business is good! %s has never been busier.", b.Name)
		case l.Health > 0:
			return fmt.Sprintf("%s keeps its head above water.", b.Name)
		case l.Strikes >= 2:
			return "Truth be told, I'm losing money every week. I don't know how long we'll last."
		default:
			return "Times are lean. People aren't spending."
		}
	}
	return ""
}

// ---------------------------------------------------------------------------
// Goals

type GoalKind int

const (
	GoalNone GoalKind = iota
	GoalSave
	GoalOpenShop
	GoalLearnTrade
	GoalWarden
	GoalPartner
	GoalTravel
	GoalSettle // a home of their own out in the country (habitation.go)
)

var GoalNames = map[GoalKind]string{GoalSave: "saving up", GoalOpenShop: "a business of their own", GoalLearnTrade: "learning a trade",
	GoalWarden: "joining the Wardens", GoalPartner: "finding a partner", GoalTravel: "travelling", GoalSettle: "a home of their own"}

type Goal struct {
	Kind     GoalKind
	Target   int     `json:",omitempty"` // coins, or days of practice
	Progress float64 `json:",omitempty"`
	Since    int     `json:",omitempty"`
	Done     bool    `json:",omitempty"`
	DoneDay  int     `json:",omitempty"`
	Note     string  `json:",omitempty"`
	Trade    Role    `json:",omitempty"`
	TripBack int     `json:",omitempty"` // day a traveller comes home
	TripTo   string  `json:",omitempty"`
}

// goalFromAmbition turns someone's stated dream into a goal that steers them.
func goalFromAmbition(w *World, a *Actor) *Goal {
	n := a.NPC
	s := strings.ToLower(n.Ambition)
	g := &Goal{Since: w.Day()}
	switch {
	case n.Role == RoleChild:
		return nil
	case n.Role == RoleWarden:
		// already a Warden: rising through the ranks is mastery of the work
		g.Kind, g.Target, g.Trade = GoalLearnTrade, 45, n.Role
	case strings.Contains(s, "shop") || strings.Contains(s, "business") || strings.Contains(s, "outsell") || strings.Contains(s, "reopen"):
		g.Kind, g.Target = GoalOpenShop, 150
	case strings.Contains(s, "warden") || strings.Contains(s, "captain") || strings.Contains(s, "hollowing"):
		g.Kind, g.Target = GoalWarden, 30
	case strings.Contains(s, "see ") || strings.Contains(s, "kingdom") || strings.Contains(s, "sea") || strings.Contains(s, "belong") || strings.Contains(s, "king"):
		g.Kind, g.Target, g.TripTo = GoalTravel, 60, pickStr(w, "Kingsbridge", "the coast", "Aurenne", "the high passes")
	case strings.Contains(s, "richest") || strings.Contains(s, "buy ") || strings.Contains(s, "house"):
		g.Kind, g.Target = GoalSave, 220
	case strings.Contains(s, "pass the forge") || strings.Contains(s, "magic") || strings.Contains(s, "learn"):
		g.Kind, g.Target, g.Trade = GoalLearnTrade, 40, n.Role
	default:
		if n.Spouse == 0 && n.Age >= 18 && w.Rng.Chance(0.4) {
			g.Kind, g.Target = GoalPartner, 0
		} else {
			g.Kind, g.Target = GoalSave, 80+w.Rng.Intn(120)
		}
	}
	return g
}

// goalsDay moves everyone's goals along and sees them through.
func (w *World) goalsDay() {
	today := w.Day()
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || n.Jailed || n.Region != "" {
			continue
		}
		if n.Goal == nil && n.Role != RoleChild && n.Ambition != "" {
			n.Goal = goalFromAmbition(w, a)
		}
		g := n.Goal
		if g == nil || g.Done {
			continue
		}
		// a traveller on the road
		if g.Kind == GoalTravel && g.TripBack > 0 {
			if today >= g.TripBack && a.Removed && n.Away == "" {
				w.comeHome(a)
			}
			continue
		}
		if a.Removed {
			continue
		}
		switch g.Kind {
		case GoalSave:
			g.Progress = float64(a.Coins)
			if a.Coins >= g.Target {
				w.goalDone(a, "has saved "+itoa(g.Target)+" gold")
			}
		case GoalOpenShop:
			g.Progress = float64(a.Coins)
			if a.Coins >= g.Target {
				for _, b := range w.Buildings {
					if b.IsClosedTrade() && (b.Owner == a || b.Owner == nil || b.Owner.Removed || b.Owner.NPC == nil || b.Owner.NPC.Dead || today-b.Ledger.ClosedDay >= 14) {
						w.reopenTrade(b, a)
						w.goalDone(a, "took on "+b.Name)
						break
					}
				}
			}
		case GoalLearnTrade, GoalWarden:
			// practice after work: steadier for the diligent
			g.Progress += 0.6 + n.Tr.Diligent*0.8
			if g.Progress >= float64(g.Target) {
				switch {
				case g.Kind == GoalWarden:
					n.Title = "Warden recruit"
					w.goalDone(a, "has joined the Wardens as a recruit")
				case n.Role == RoleWarden:
					if !strings.Contains(n.Title, "Captain") {
						n.Title = "Warden sergeant"
					}
					w.goalDone(a, "has been commended by the Wardens")
				default:
					n.Title = "Master " + strings.ToLower(RoleTitles[n.Role])
					w.goalDone(a, "has mastered the "+strings.ToLower(RoleTitles[n.Role])+"'s craft")
				}
			}
		case GoalSettle:
			if d := w.dwellingOf(a); d != nil {
				g.Progress = float64(d.Stage)
				if d.Stage >= 2 {
					w.goalDone(a, "has built a home of their own out in the country")
				}
			}
		case GoalPartner:
			if n.Spouse != 0 {
				w.goalDone(a, "has found someone to share a life with")
			}
		case GoalTravel:
			g.Progress = float64(a.Coins)
			if a.Coins >= g.Target && (n.Home != nil || n.Role == RoleTraveller) && w.Rng.Chance(0.2) {
				w.setOff(a)
			}
		}
	}
}

func (w *World) goalDone(a *Actor, what string) {
	g := a.NPC.Goal
	g.Done, g.DoneDay = true, w.Day()
	a.NPC.Remember(w, MemQuestDone, 0, 0.8, "achieved: "+what)
	w.PostNotice(a.Name + " " + what + ".")
	a.Say("I did it!", 4)
	if a.Seat == nil && !a.Removed {
		a.PlayAnim(AnCheer, HNone, 2) // and they show it
	}
}

// setOff: a traveller leaves for a while.
func (w *World) setOff(a *Actor) {
	g := a.NPC.Goal
	g.TripBack = w.Day() + 5 + w.Rng.Intn(6)
	a.Coins -= g.Target / 2
	a.Removed = true
	w.PostNotice(a.Name + " has set off for " + g.TripTo + ".")
}

func (w *World) comeHome(a *Actor) {
	g := a.NPC.Goal
	a.Removed = false
	if n := a.NPC; n.Home != nil && n.Home.Map != nil {
		if len(n.Home.Doors) > 0 {
			dx, dy := n.Home.DoorTile(0)
			w.Teleport(a, n.Home.Map, float64(dx)*TS+TS/2, float64(dy+1)*TS+TS/2)
		}
	}
	a.Coins += 10 + w.Rng.Intn(30)
	w.goalDone(a, "is back from "+g.TripTo+" with stories to tell")
	w.reunited(a)
}

// onTrip: away travelling, coming back.
func onTrip(a *Actor) bool {
	g := a.NPC.Goal
	return g != nil && g.Kind == GoalTravel && !g.Done && g.TripBack > 0
}

// goalTalk: what someone says about where they've got to.
func (w *World) goalTalk(a *Actor) string {
	g := a.NPC.Goal
	if g == nil {
		return ""
	}
	if g.Done {
		return "I got what I wanted, you know. Now I'm not sure what's next."
	}
	switch g.Kind {
	case GoalSave, GoalOpenShop, GoalTravel:
		left := g.Target - a.Coins
		if left <= 0 {
			return "I've got the money now. Just waiting for the right moment."
		}
		return fmt.Sprintf("I'm putting coins aside. About %d gold still to go.", left)
	case GoalLearnTrade, GoalWarden:
		pct := int(100 * g.Progress / float64(max(g.Target, 1)))
		return fmt.Sprintf("I practise every evening. I reckon I'm %d%% of the way there.", pct)
	case GoalPartner:
		return "I'd like someone to come home to. Is that so much to ask?"
	}
	return ""
}
