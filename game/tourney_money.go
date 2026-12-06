package game

import (
	"fmt"
	"math"
	"sort"

	e "github.com/b-neless/7ds/engine"
)

// The money round a village fight. There's no gate to the green, so no
// admission: instead the hat goes round the watchers once the bouts are
// under way, and what's in it goes into the purse. And the Kettle's
// keeper keeps a book: anyone watching (you included) may put a few
// pennies on a fighter before the bout begins, at odds he sets by how
// the two are reckoned. He takes the stakes, pays winners out of his own
// coin, gives stakes back on a bout that isn't fought, and won't take a
// bet he couldn't pay. No one bets on a bout they're fighting in.

// Wager: a stake with the book on one bout.
type Wager struct {
	Who   int // the bettor
	M     int // the match, by index
	On    int // the fighter backed
	Stake int
	Pay   int // what comes back if they win, stake included
}

const hatAfter = 0.3 // hours after the start the hat goes round

// fightTourney: a contest of bouts (not one that's judged).
func fightTourney(t *Tourney) bool {
	return t.def().Judged == "" && (t.def().Venue == "ring" || t.def().Venue == "lists")
}

// bookie: who keeps the book: the Kettle's keeper, if they're not
// fighting or running it.
func (w *World) bookie(t *Tourney) *Actor {
	if !fightTourney(t) {
		return nil
	}
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Role != RoleInnkeeper || n.Dead || a.Removed || t.entered(a.ID) || a == w.tOrg(t) {
			continue
		}
		return a
	}
	return nil
}

// nearVenue: close enough to the ring to hand over coins.
func (w *World) nearVenue(t *Tourney, a *Actor) bool {
	m, x, y, _ := w.venue(t)
	return a.Map == m && dist(a.X, a.Y, x, y) < 14*TS
}

// betMatch: the next bout that can still be bet on (both fighters known,
// not yet begun), by index; -1 for none.
func (w *World) betMatch(t *Tourney) int {
	if t.State != 1 || !fightTourney(t) {
		return -1
	}
	for i, m := range t.Matches {
		if m.Done || m.A == 0 || m.B == 0 {
			continue
		}
		if t.Cur == i+1 && t.FightAt > 0 {
			return -1 // already fighting: the book's closed on it
		}
		return i
	}
	return -1
}

// odds: what a penny on this fighter brings back if they win, stake and
// all: by how the two are reckoned, less the keeper's tenth.
func (w *World) odds(t *Tourney, m *TMatch, on int) float64 {
	a, b := w.actorByID(m.A), w.actorByID(m.B)
	if a == nil || b == nil {
		return 0
	}
	pa, pb := w.boutPower(a), w.boutPower(b)
	p := pa / (pa + pb)
	if on == m.B {
		p = 1 - p
	}
	o := e2(math.Max(1.15, math.Min(6, 0.9/p)))
	return o
}

// e2: rounded to the nearest twentieth, as odds are given.
func e2(x float64) float64 { return math.Round(x*20) / 20 }

// owed: what the book stands to pay out on bets still open.
func (t *Tourney) owed() int {
	s := 0
	for _, b := range t.Bets {
		if m := t.Matches[b.M]; !m.Done {
			s += b.Pay
		}
	}
	return s
}

// betOf: who's already backed someone in this bout.
func (t *Tourney) betOf(who, mi int) *Wager {
	for _, b := range t.Bets {
		if b.Who == who && b.M == mi {
			return b
		}
	}
	return nil
}

// takeBet: the book takes a stake (or says why not).
func (w *World) takeBet(t *Tourney, a *Actor, mi, on, stake int) (string, bool) {
	book := w.bookie(t)
	if book == nil {
		return "Nobody's keeping a book on this one.", false
	}
	if mi < 0 || mi >= len(t.Matches) || w.betMatch(t) != mi {
		return "The book's closed on that bout.", false
	}
	m := t.Matches[mi]
	if a.ID == m.A || a.ID == m.B {
		return "You can't bet on a bout you're fighting in.", false
	}
	if on != m.A && on != m.B {
		return "That fighter isn't in this bout.", false
	}
	if t.betOf(a.ID, mi) != nil {
		return "You've already a bet on this bout.", false
	}
	if a.Coins < stake || stake <= 0 {
		return "You haven't the coin for that.", false
	}
	pay := int(math.Floor(float64(stake) * w.odds(t, m, on)))
	if book.Coins+stake < t.owed()+pay {
		return fmt.Sprintf("%s shakes their head: \"I couldn't pay that out if it came in.\"", firstName(book.Name)), false
	}
	a.Coins -= stake
	book.Coins += stake
	t.Bets = append(t.Bets, &Wager{Who: a.ID, M: mi, On: on, Stake: stake, Pay: pay})
	return fmt.Sprintf("%s takes your %d pennies on %s. If %s wins, you get %d back.", firstName(book.Name), stake, (w.nameOf(on)), (w.nameOf(on)), pay), true
}

// villagersBet: when a bout's called, a few of the watchers put a penny
// or three on the one they favour: their own kin or friend, or the one
// reckoned stronger.
func (w *World) villagersBet(t *Tourney, mi int) {
	if w.bookie(t) == nil || mi < 0 {
		return
	}
	m := t.Matches[mi]
	fa, fb := w.actorByID(m.A), w.actorByID(m.B)
	if fa == nil || fb == nil {
		return
	}
	var ids []int
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || a.Sleeping || isChild(a) || a == w.bookie(t) || !w.nearVenue(t, a) {
			continue
		}
		if a.ID == m.A || a.ID == m.B || a.ID == t.Marshal || a.Coins < 10 || n.Tr.Pious > 0.7 {
			continue
		}
		ids = append(ids, a.ID)
	}
	sort.Ints(ids)
	placed := 0
	for _, id := range ids {
		if placed >= 6 {
			break
		}
		a := w.actorByID(id)
		n := a.NPC
		on := m.A
		if w.boutPower(fb) > w.boutPower(fa) {
			on = m.B
		}
		keen := 0.2 + 0.2*n.Tr.Brave
		for _, f := range []*Actor{fa, fb} {
			if r := n.Rel[f.ID]; r != nil && (r.Family || r.Aff > 40) {
				on, keen = f.ID, keen+0.3
			}
		}
		if hash01(fmt.Sprintf("bet%d:%d:%d", t.Day, mi, id)) >= keen {
			continue
		}
		stake := 1 + int(hash01(fmt.Sprintf("stake%d:%d:%d", t.Day, mi, id))*3)
		if _, ok := w.takeBet(t, a, mi, on, stake); ok {
			placed++
		}
	}
}

// settleBets: the bout's decided. Winners are paid; a bout not fought
// gives the stakes back.
func (w *World) settleBets(t *Tourney, m *TMatch, how string) {
	mi := -1
	for i, x := range t.Matches {
		if x == m {
			mi = i
		}
	}
	book := w.bookie(t)
	void := how == "walkover" || how == "withdrawal" || how == "forfeit" || how == "bye"
	p := w.Player
	for _, b := range t.Bets {
		if b.M != mi {
			continue
		}
		a := w.actorByID(b.Who)
		if a == nil {
			continue
		}
		back := 0
		switch {
		case void:
			back = b.Stake
		case m.Win == b.On:
			back = b.Pay
		}
		if book != nil {
			back = min(back, book.Coins)
			book.Coins -= back
		} else {
			back = 0
		}
		a.Coins += back
		switch {
		case a == p && void:
			w.Toast(fmt.Sprintf("The bout wasn't fought: your %d pennies come back.", back), 0xe0d0a0)
		case a == p && back > 0:
			w.Toast(fmt.Sprintf("Your bet on %s came in: %d pennies.", (w.nameOf(b.On)), back), 0xffe060)
		case a == p:
			w.Toast(fmt.Sprintf("Your %d pennies on %s are gone.", b.Stake, (w.nameOf(b.On))), 0xe0a080)
		case back > b.Stake && a.BubbleT <= 0 && w.amb().Chance(0.4):
			a.Say(pickAmb(w, "Ha! Pay up!", "I knew it!", "That's my supper paid for."), 2)
		}
	}
}

// refundBets: called off: every open stake goes back.
func (w *World) refundBets(t *Tourney) {
	book := w.bookie(t)
	for _, b := range t.Bets {
		if t.Matches[b.M].Done {
			continue
		}
		if a := w.actorByID(b.Who); a != nil && book != nil {
			back := min(b.Stake, book.Coins)
			book.Coins -= back
			a.Coins += back
		}
	}
	t.Bets = nil
}

// passTheHat: once the bouts are under way, the hat goes round the
// watchers for the purse.
func (w *World) passTheHat(t *Tourney) {
	if t.HatRound || t.State != 1 || w.Hour() < t.def().Hour+hatAfter {
		return
	}
	t.HatRound = true
	org := w.tOrg(t)
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || isChild(a) || a == org || t.entered(a.ID) || !w.nearVenue(t, a) || a.Coins < 5 {
			continue
		}
		if hash01(fmt.Sprintf("hat%d:%d", t.Day, a.ID)) > 0.75 {
			continue
		}
		give := 1
		if a.Coins > 60 {
			give = 2
		}
		a.Coins -= give
		t.Hat += give
		if t.HatFrom == nil {
			t.HatFrom = map[int]int{}
		}
		t.HatFrom[a.ID] += give
	}
	if org != nil && org.BubbleT <= 0 {
		org.Say("The hat's going round, friends. It all goes in the purse.", 3)
	}
}

// PutInHat: your penny (or more) in the hat for the purse.
func (w *World) PutInHat(t *Tourney, n int) string {
	p := w.Player
	switch {
	case t.State != 1 || !t.HatRound:
		return "The hat hasn't gone round yet."
	case !w.nearVenue(t, p):
		return "You'd have to be there to put anything in the hat."
	case p.Coins < n:
		return "You haven't the coin."
	}
	p.Coins -= n
	t.Hat += n
	if t.HatFrom == nil {
		t.HatFrom = map[int]int{}
	}
	t.HatFrom[p.ID] += n
	return fmt.Sprintf("You drop %d pennies in the hat. It's %d in all, for the purse.", n, t.Hat)
}

// refundHat: called off after the hat went round: it's given back.
func (w *World) refundHat(t *Tourney) {
	for id, n := range t.HatFrom {
		if a := w.actorByID(id); a != nil {
			a.Coins += n
		}
	}
	t.Hat, t.HatFrom = 0, nil
}

// moneyLines: the hat and the book, for the notice.
func (w *World) moneyLines(t *Tourney) []string {
	if !fightTourney(t) {
		return nil
	}
	var l []string
	if t.HatRound {
		l = append(l, fmt.Sprintf("Hat: %d pennies from the watchers, for the purse (no gate on the green, so no admission).", t.Hat))
	} else {
		l = append(l, "Hat: goes round the watchers once it starts, for the purse (no admission on the green).")
	}
	if m := w.actorByID(t.Marshal); m != nil {
		l = append(l, fmt.Sprintf("Marshal: %s keeps the ring, for %d coins from the organiser.", m.Name, marshalWage))
	}
	if t.Council > 0 {
		l = append(l, fmt.Sprintf("The council has put %d from the village chest into the purse.", t.Council))
	}
	if m := w.actorByID(t.Marshal); m != nil {
		l = append(l, fmt.Sprintf("Marshal: %s keeps the ring, for %d coins from the organiser.", m.Name, marshalWage))
	}
	if t.Council > 0 {
		l = append(l, fmt.Sprintf("The council has put %d from the village chest into the purse.", t.Council))
	}
	if b := w.bookie(t); b != nil {
		s := fmt.Sprintf("Book: %s takes bets before each bout.", b.Name)
		if mi := w.betMatch(t); mi >= 0 {
			m := t.Matches[mi]
			s += fmt.Sprintf(" Next: %s at %.2f, %s at %.2f.", (w.nameOf(m.A)), w.odds(t, m, m.A), (w.nameOf(m.B)), w.odds(t, m, m.B))
		}
		if bt := w.betMatchOf(t, w.Player.ID); bt != nil {
			s += fmt.Sprintf(" Your %d on %s pays %d.", bt.Stake, (w.nameOf(bt.On)), bt.Pay)
		}
		l = append(l, s)
	}
	return l
}

// betMatchOf: your open bet, if any.
func (w *World) betMatchOf(t *Tourney, who int) *Wager {
	for _, b := range t.Bets {
		if b.Who == who && !t.Matches[b.M].Done {
			return b
		}
	}
	return nil
}

// WagerMenu: a few pennies on the next bout, at the book's odds.
type WagerMenu struct {
	t   *Tourney
	l   list
	msg string
}

func (m *WagerMenu) Name() string { return "wager" }

func (m *WagerMenu) Update(g *Game) bool {
	w := g.W
	t := m.t
	mi := w.betMatch(t)
	m.l.items = m.l.items[:0]
	type opt struct{ on, stake int }
	var opts []opt
	if mi >= 0 {
		mt := t.Matches[mi]
		for _, on := range []int{mt.A, mt.B} {
			for _, s := range []int{5, 20} {
				m.l.items = append(m.l.items, fmt.Sprintf("%d pennies on %s (pays %d)", s, (w.nameOf(on)), int(math.Floor(float64(s)*w.odds(t, mt, on)))))
				opts = append(opts, opt{on, s})
			}
		}
	}
	m.l.items = append(m.l.items, "Put a penny in the hat", "Back")
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = 150, 200, 300, 14, 7
	c := m.l.update(g)
	switch {
	case c == -2 || c == len(m.l.items)-1:
		return true
	case c == len(m.l.items)-2:
		m.msg = w.PutInHat(t, 1)
	case c >= 0 && c < len(opts):
		m.msg, _ = w.takeBet(t, w.Player, mi, opts[c].on, opts[c].stake)
	}
	return false
}

func (m *WagerMenu) Draw(g *Game, fb *Img) {
	w := g.W
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 130, 60, 380, 270)
	header(fb, 146, 68, "The book and the hat")
	y := 92
	lines := w.moneyLines(m.t)
	if w.betMatch(m.t) < 0 {
		lines = append(lines, "No bout open for bets just now.")
	}
	for _, l := range lines {
		for _, ll := range e.Wrap(l, 350) {
			fb.Text(146, y, ll, uiInk, 1)
			y += 10
		}
		y += 2
	}
	m.l.draw(fb, uiInk)
	if m.msg != "" {
		for i, ll := range e.Wrap(m.msg, 350) {
			fb.Text(146, 300+i*10, ll, uiSel, 1)
		}
	}
}

// ---- the marshal and the council's purse

const marshalWage = 3

// engageMarshal: someone to keep the ring for the organiser, for a wage:
// another Warden if there is one, or a steady villager.
func (w *World) engageMarshal(t *Tourney) {
	if !fightTourney(t) || t.Marshal != 0 {
		return
	}
	org := w.tOrg(t)
	var best *Actor
	bs := -1.0
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || isChild(a) || a.Kind != KNPC || a == org || t.entered(a.ID) || n.Away != "" || n.Jailed {
			continue
		}
		s := n.Tr.Brave + n.Tr.Diligent
		if n.Role == RoleWarden {
			s += 2
		}
		if n.Role == RoleInnkeeper || n.Role == RolePriest || n.Role == RoleElder {
			continue
		}
		if s > bs {
			best, bs = a, s
		}
	}
	if best != nil {
		t.Marshal = best.ID
	}
}

// councilPurse: the council adds to the purse from the village chest, if
// there's coin to spare.
func (w *World) councilPurse(t *Tourney) {
	if !fightTourney(t) || w.Pol == nil || w.Pol.Chest < 20 || t.Council > 0 {
		return
	}
	give := min(10, w.Pol.Chest/4)
	w.Pol.Chest -= give
	t.Council = give
}

// payMarshal: the wage, out of the organiser's own purse.
func (w *World) payMarshal(t *Tourney) {
	m := w.actorByID(t.Marshal)
	org := w.tOrg(t)
	if m == nil || org == nil || m.NPC == nil {
		return
	}
	pay := min(marshalWage, org.Coins)
	org.Coins -= pay
	m.Coins += pay
	if pay > 0 && org.BubbleT <= 0 {
		org.Say(fmt.Sprintf("%d for you, %s, for keeping the ring.", pay, firstName(m.Name)), 3)
	}
}

// planMarshal: at the ring's edge, watching every blow.
func (w *World) planMarshal(t *Tourney, a *Actor) *Activity {
	x, y := tileCenter(91, 46)
	cx, cy := ringCentre()
	if t.def().Venue == "lists" {
		x, y = tileCenter(tiltWest-2, tiltRowB) // at the west end, by the barrier
		cx, cy = tileCenter(tiltEast, tiltRowB)
	}
	act := newAct(ActWork, "marshalling the ring", goTo(w.Over, x, y), &Step{Kind: SFace, X: cx, Y: cy}, use(AnIdle, HSpear, 40, nil))
	act.Interruptible = false
	act.Until = w.Clock + 40
	return act
}
