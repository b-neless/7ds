package game

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// The chapel's auction (LIFE §78). When someone dies with no kin to take
// their things, the chapel keeps them. A season on, with nobody come for
// them, the priest sells them at auction in the square: the day and the
// lots go up on the board and the crier calls it. Each lot is cried in
// turn with a starting price; anyone there may bid (you from the auction
// menu at the square; villagers who'd want the thing and have the coin,
// up to what it's worth to them); when the bidding stops the lot goes to
// the highest bidder, who pays the chapel. What the chapel takes goes to
// the poor box, and from there to whoever in the valley is hard up.

// KeptGoods: what the chapel keeps of someone with no kin.
type KeptGoods struct {
	Name  string
	Died  int
	Items map[ItemID]int
}

// Lot: one thing for sale.
type Lot struct {
	Item  ItemID
	N     int
	From  string // whose it was
	Start int    // the opening price
	Bid   int    // the best bid so far (0: none)
	By    int    // who made it
	Sold  bool   `json:",omitempty"`
}

// Auction: the sale.
type Auction struct {
	Day    int // dayIndex
	Hour   float64
	Lots   []*Lot
	Cur    int     // the lot being cried (index)
	LastAt float64 // the last bid, or when it was cried
	Done   bool
	Took   int // what it raised
}

const (
	auctionKeepDays = 20 // how long the chapel waits for kin
	auctionQuiet    = 3.0
	auctionStep     = 2
)

// keepAtChapel: someone's things with no heir, kept for kin.
func (w *World) keepAtChapel(name string, items map[ItemID]int) {
	got := map[ItemID]int{}
	for id, n := range items {
		if id != IGoldCoin && id != ISpoiled && n > 0 && Items[id] != nil {
			got[id] = n
		}
	}
	if len(got) > 0 {
		w.ChapelKeep = append(w.ChapelKeep, &KeptGoods{Name: name, Died: w.dayIndex(), Items: got})
	}
	if c := items[IGoldCoin]; c > 0 {
		w.PoorBox += c
	}
}

// lotValue: what a thing's worth, roughly.
func lotValue(l *Lot) int {
	it := Items[l.Item]
	if it == nil {
		return 1
	}
	return max(1, it.Price*l.N)
}

// auctionDay: a sale called when the chapel's kept things long enough.
func (w *World) auctionDay() {
	if w.Auction != nil && !w.Auction.Done {
		return
	}
	var due []*KeptGoods
	var keep []*KeptGoods
	for _, k := range w.ChapelKeep {
		if w.dayIndex()-k.Died >= auctionKeepDays {
			due = append(due, k)
		} else {
			keep = append(keep, k)
		}
	}
	if len(due) == 0 {
		return
	}
	a := &Auction{Day: w.dayIndex() + 3, Hour: 14}
	for _, k := range due {
		ids := make([]int, 0, len(k.Items))
		for id := range k.Items {
			ids = append(ids, int(id))
		}
		sort.Ints(ids)
		for _, id := range ids {
			l := &Lot{Item: ItemID(id), N: k.Items[ItemID(id)], From: k.Name}
			l.Start = max(1, lotValue(l)*3/10)
			a.Lots = append(a.Lots, l)
		}
	}
	w.ChapelKeep = keep
	w.Auction = a
	var names []string
	for _, l := range a.Lots {
		names = append(names, countName(l.Item, l.N))
		if len(names) == 4 {
			break
		}
	}
	more := ""
	if len(a.Lots) > 4 {
		more = fmt.Sprintf(" and %d more lots", len(a.Lots)-4)
	}
	w.PostNotice(fmt.Sprintf("Day %d: The chapel will sell by auction in the square, %s at two: what was left with it by those with no kin. %s%s.", w.Day(), w.whenDay(a.Day), capFirst(strings.Join(names, ", ")), more))
}

// auctionOn: the sale is under way now.
func (w *World) auctionOn() bool {
	a := w.Auction
	return a != nil && !a.Done && w.dayIndex() == a.Day && w.Hour() >= a.Hour
}

// auctioneer: the priest, at the square.
func (w *World) auctioneer() *Actor {
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RolePriest && !a.NPC.Dead && !a.Removed {
			return a
		}
	}
	return nil
}

// auctionSpot: where it's held.
func auctionSpot() (float64, float64) { return tileCenter(60, 45) }

// atAuction: someone in the square for it.
func (w *World) atAuction(a *Actor) bool {
	x, y := auctionSpot()
	return a.Map == w.Over && dist(a.X, a.Y, x, y) < 8*TS
}

// wantOf: how much a villager would pay for a lot (0: not interested).
func (w *World) wantOf(a *Actor, l *Lot) int {
	n := a.NPC
	it := Items[l.Item]
	if it == nil || isChild(a) || n.Dead {
		return 0
	}
	f := 0.0
	switch {
	case it.Cat == CatTool && (n.Role == RoleSmith || n.Role == RoleWoodcutter || n.Role == RoleFarmer):
		f = 0.9
	case it.Cat == CatWeapon && n.Role == RoleWarden:
		f = 0.85
	case it.Cat == CatFood && (n.Role == RoleCook || n.Role == RoleInnkeeper || n.Role == RoleBaker):
		f = 0.7
	case it.Cat == CatMaterial && (n.Role == RoleSmith || n.Role == RoleMerchant):
		f = 0.6
	case n.Role == RoleMerchant:
		f = 0.5 // to sell on
	default:
		f = 0.25 + 0.3*hash01(fmt.Sprintf("want%d:%d:%d", a.ID, l.Item, w.dayIndex()))
	}
	return int(math.Min(float64(lotValue(l))*f, float64(a.Coins)*0.6))
}

// auctionTick: each game minute of the sale: lots cried, bids made, lots
// knocked down.
func (w *World) auctionTick() {
	if !w.auctionOn() {
		if a := w.Auction; a != nil && !a.Done && w.dayIndex() > a.Day {
			// nobody held it (no priest, say): it waits for the next
			a.Day = w.dayIndex() + 2
		}
		return
	}
	a := w.Auction
	priest := w.auctioneer()
	if priest == nil {
		return
	}
	if a.Cur >= len(a.Lots) {
		w.closeAuction()
		return
	}
	l := a.Lots[a.Cur]
	if a.LastAt == 0 {
		a.LastAt = w.Clock
		if priest.BubbleT <= 0 {
			priest.Say(fmt.Sprintf("Lot %d: %s, that was %s's. Who'll start me at %d?", a.Cur+1, countName(l.Item, l.N), firstName(l.From), l.Start), 4)
		}
		return
	}
	// the villagers there who want it bid against the best bid, if it's
	// within what it's worth to them
	price := l.Start
	if l.Bid > 0 {
		price = l.Bid + auctionStep
	}
	var best *Actor
	bw := 0
	for _, b := range w.Actors {
		if b.NPC == nil || b.ID == l.By || b == priest || !w.atAuction(b) {
			continue
		}
		if want := w.wantOf(b, l); want >= price && want > bw {
			best, bw = b, want
		}
	}
	if best != nil && w.Clock-a.LastAt >= 1 {
		l.Bid, l.By, a.LastAt = price, best.ID, w.Clock
		if best.BubbleT <= 0 {
			best.Say(fmt.Sprintf("%d!", price), 1.5)
		}
		return
	}
	if w.Clock-a.LastAt < auctionQuiet {
		return
	}
	// going, going, gone
	w.knockDown(l, priest)
	a.Cur++
	a.LastAt = 0
}

// knockDown: the lot goes to the best bid, or back to the chapel.
func (w *World) knockDown(l *Lot, priest *Actor) {
	a := w.Auction
	if l.Bid == 0 {
		priest.Say("No bids? It goes back to the chapel.", 3)
		w.keepAtChapel(l.From, map[ItemID]int{l.Item: l.N})
		return
	}
	buyer := w.actorByID(l.By)
	if buyer == nil || buyer.Coins < l.Bid {
		priest.Say("The bidder can't pay. It goes back to the chapel.", 3)
		w.keepAtChapel(l.From, map[ItemID]int{l.Item: l.N})
		return
	}
	buyer.Coins -= l.Bid
	buyer.Inv.Add(l.Item, l.N)
	w.PoorBox += l.Bid
	a.Took += l.Bid
	l.Sold = true
	priest.Say(fmt.Sprintf("Sold, to %s, for %d!", firstName(buyer.Name), l.Bid), 3)
	if buyer == w.Player {
		w.Toast(fmt.Sprintf("You've bought %s for %d.", countName(l.Item, l.N), l.Bid), 0xffe060)
	}
}

// closeAuction: the sale's over.
func (w *World) closeAuction() {
	a := w.Auction
	a.Done = true
	if p := w.auctioneer(); p != nil {
		p.Say(fmt.Sprintf("That's all. %d for the poor box. Thank you, all.", a.Took), 4)
	}
	w.ChronicleKind(HGeneral, 1, fmt.Sprintf("The chapel sold the belongings of those with no kin at auction in the square, raising %d coins for the poor.", a.Took))
}

// BidAtAuction: your bid on the lot being cried.
func (w *World) BidAtAuction(p *Actor) string {
	a := w.Auction
	switch {
	case !w.auctionOn() || a.Cur >= len(a.Lots):
		return "There's nothing being cried just now."
	case !w.atAuction(p):
		return "You'd have to be in the square to bid."
	}
	l := a.Lots[a.Cur]
	price := l.Start
	if l.Bid > 0 {
		price = l.Bid + auctionStep
	}
	if l.By == p.ID {
		return "The bid's yours already."
	}
	if p.Coins < price {
		return fmt.Sprintf("You haven't %d coins.", price)
	}
	l.Bid, l.By, a.LastAt = price, p.ID, w.Clock
	return fmt.Sprintf("You bid %d for %s.", price, countName(l.Item, l.N))
}

// poorBoxDay: what's in the poor box goes to whoever's hard up.
func (w *World) poorBoxDay() {
	if w.PoorBox <= 0 {
		return
	}
	var poorest *Actor
	for _, a := range w.Actors {
		if a.NPC == nil || a.NPC.Dead || a.Removed || isChild(a) || a.Kind != KNPC {
			continue
		}
		if a.Coins < 5 && (poorest == nil || a.Coins < poorest.Coins || a.Coins == poorest.Coins && a.ID < poorest.ID) {
			poorest = a
		}
	}
	if poorest == nil {
		return
	}
	give := min(w.PoorBox, 10)
	w.PoorBox -= give
	poorest.Coins += give
}

// AuctionMenu: the lot being cried, and your bid.
type AuctionMenu struct {
	l   list
	msg string
}

func (m *AuctionMenu) Name() string { return "auction" }

func (m *AuctionMenu) Update(g *Game) bool {
	w := g.W
	m.l.items = append(m.l.items[:0], "Bid", "Close")
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = 150, 240, 200, 14, 3
	switch m.l.update(g) {
	case 0:
		m.msg = w.BidAtAuction(w.Player)
	case 1, -2:
		return true
	}
	return !w.auctionOn()
}

func (m *AuctionMenu) Draw(g *Game, fb *Img) {
	w := g.W
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 130, 60, 380, 260)
	header(fb, 146, 68, "The chapel's auction")
	a := w.Auction
	y := 92
	if a != nil && a.Cur < len(a.Lots) {
		l := a.Lots[a.Cur]
		lines := []string{fmt.Sprintf("Lot %d of %d: %s (%s's)", a.Cur+1, len(a.Lots), countName(l.Item, l.N), l.From),
			Items[l.Item].Desc}
		if l.Bid > 0 {
			lines = append(lines, fmt.Sprintf("Best bid: %d, %s. Your bid would be %d.", l.Bid, w.nameOf(l.By), l.Bid+auctionStep))
		} else {
			lines = append(lines, fmt.Sprintf("No bids yet; it starts at %d.", l.Start))
		}
		lines = append(lines, fmt.Sprintf("You have %d coins.", w.Player.Coins))
		for _, s := range lines {
			for _, ll := range wrapTo(s, 350) {
				fb.Text(146, y, ll, uiInk, 1)
				y += 10
			}
			y += 2
		}
	}
	m.l.draw(fb, uiInk)
	if m.msg != "" {
		for i, ll := range wrapTo(m.msg, 350) {
			fb.Text(146, 290+i*10, ll, uiSel, 1)
		}
	}
}

// planAuction: the priest cries it; those who'd want something, and the
// curious, come to the square.
func (w *World) planAuction(a *Actor) *Activity {
	n := a.NPC
	x, y := auctionSpot()
	if a == w.auctioneer() {
		act := newAct(ActWork, "crying the auction", goTo(w.Over, x, y-TS), use(AnTalk, HNone, 60, nil))
		act.Interruptible = false
		act.Until = w.Clock + 60
		return act
	}
	if isChild(a) || n.Away != "" {
		return nil
	}
	keen := n.Tr.Curious > 0.65
	for _, l := range w.Auction.Lots[min(w.Auction.Cur, len(w.Auction.Lots)):] {
		keen = keen || w.wantOf(a, l) >= l.Start
	}
	if !keen || n.BlockAt(w.Hour()) == ActWork && !w.IsRestDay() && n.Tr.Curious < 0.8 {
		return nil
	}
	ox := float64(a.ID%7-3) * TS
	oy := float64(a.ID%3+1) * TS
	act := newAct(ActFestival, "at the auction", goTo(w.Over, x+ox, y+oy), &Step{Kind: SFace, X: x, Y: y - TS}, use(AnIdle, HNone, 30, nil))
	act.Until = w.Clock + 40
	return act
}
