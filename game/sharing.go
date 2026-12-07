package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Things between people. Put something down (X in your pack) and it lies
// where you left it, the same thing, until someone picks it up; knocked
// down in a fight, you may drop what's in your hand. Lend a friend a tool,
// a book or a few coins, agreeing when they'll give it back; most do, some
// are late, and a promise broken is remembered. Ask to borrow from them
// the same way, and give it back when you said, or they'll mind. Share a
// meal: half each. Taste something new and find out whether you like it.
// Read a book with someone who knows more than you, and they'll explain
// the hard words. Tell a friend what food you love, and they'll remember
// it when they bring you something.

// ---- things put down

// DropItem: put one down at your feet.
func (w *World) DropItem(a *Actor, id ItemID) string {
	if id == INone || a.Inv.Count(id) == 0 {
		return ""
	}
	if Items[id].Cat == CatQuest && id != IKeepsake {
		return "Better keep hold of that."
	}
	if a.Map != nil && a.Map.Transient {
		return "Not here: it'd be gone before you turned round." // a town abroad, a stop on the road
	}
	jid := 0
	if id == IJournal && a.P != nil {
		w.heldJournals(a)
		if n := len(a.P.Journals); n > 0 {
			jid = a.P.Journals[n-1]
		}
		w.journalHandedTo(a, 0)
	}
	a.Inv.Take(id, 1)
	if a.P != nil && a.P.Weapon == id && a.Inv.Count(id) == 0 {
		a.P.Weapon = INone
	}
	var o *Object
	t := w.tableAhead(a)
	if t != nil && jid == 0 {
		o = w.putOnTable(t, id, 1) // on the table in front of you
	} else {
		t = nil
		o = w.putDown(a.Map, a.X, a.Y+6, id, 1)
	}
	o.Owner = a // plainly whose it is
	if jid != 0 {
		o.HP = float64(jid) // which book it is
	}
	if t != nil {
		return "You put the " + lower(Items[id].Name) + " on the " + lower(t.Label()) + "."
	}
	return "You put the " + lower(Items[id].Name) + " down."
}

// putDown: something left on the ground, joined with the same thing
// already lying there.
func (w *World) putDown(m *Map, x, y float64, id ItemID, n int) *Object {
	for _, o := range m.Objects {
		if o.Kind == OItem && !o.Hidden && o.Table == nil && ItemID(o.Var) == id && id != IJournal && dist(o.X, o.Y, x, y) < 10 {
			o.Stage += n
			return o
		}
	}
	o := &Object{Kind: OItem, Map: m, X: x, Y: y, TX: int(x) / TS, TY: int(y) / TS, Bld: -1, Var: int(id), Stage: n}
	o.Art = single(groundItemImg(id), 8, 12)
	o.Flat = true
	o.Name = Items[id].Name
	return w.AddObject(o)
}

// PickUpItem: what was put down.
func (w *World) PickUpItem(a *Actor, o *Object) string {
	id := ItemID(o.Var)
	if o.Owner != nil && o.Owner != a && a.hasFx("content") {
		return "You find you don't want it. It isn't yours." // the Law of Selflessness
	}
	if id == IJournal && o.HP > 0 && a.P != nil {
		w.heldJournals(a)
		a.P.Journals = append(a.P.Journals, int(o.HP))
		if j := w.journalByID(int(o.HP)); j != nil {
			j.Holder = a.ID
		}
	}
	a.Inv.Add(id, o.Stage)
	w.RemoveObject(o)
	w.Sound("pickup", a)
	return "You pick up " + strings.ToLower(itemCount(id, o.Stage)) + "."
}

func groundItemImg(id ItemID) *Img {
	m := e.NewImage(16, 14)
	if ic := Items[id].Icon; ic != nil {
		m.Draw(ic, 0, 0)
	}
	return m
}

// dropOnFall: knocked down, you may lose your grip on what you held.
func (w *World) dropOnFall(a *Actor) {
	p := a.P
	if p == nil || p.Weapon == INone || a.Inv.Count(p.Weapon) == 0 || !w.amb().Chance(0.4) || a.Map != nil && a.Map.Transient {
		return
	}
	id := p.Weapon
	a.Inv.Take(id, 1)
	if a.Inv.Count(id) == 0 {
		p.Weapon = INone
	}
	w.putDown(a.Map, a.X+10, a.Y+6, id, 1)
	w.Toast("Your "+lower(Items[id].Name)+" falls from your hand.", 0xffb0a0)
}

// DroppedSave: something lying where it was put.
type DroppedSave struct {
	Map  string
	X, Y float64
	Item ItemID
	N    int
	On   bool `json:",omitempty"` // on a table's top
}

func (w *World) saveDropped() []DroppedSave {
	var out []DroppedSave
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind == OItem && !o.Hidden {
				out = append(out, DroppedSave{Map: m.ID, X: o.X, Y: o.Y, Item: ItemID(o.Var), N: o.Stage, On: o.Table != nil})
			}
		}
	}
	return out
}

func (w *World) loadDropped(ds []DroppedSave) {
	for _, d := range ds {
		if m := w.Maps[d.Map]; m != nil && itemOK(d.Item) {
			o := w.putDown(m, d.X, d.Y, d.Item, d.N)
			if d.On {
				// back on its table (if the table's still there)
				probe := &Object{Map: m, TX: int(d.X) / TS, TY: int(d.Y) / TS}
				if t := w.under(probe); t != nil {
					o.Table, o.Flat = t, false
				}
			}
		}
	}
}

// ---- lending and borrowing

// Loan: something lent, and when it's due back.
type Loan struct {
	Item     ItemID // INone for coins
	N        int
	Lender   int
	Borrower int
	Due      int // day index
	Done     bool
	OffBack  bool `json:",omitempty"` // the cloak off their own back (lending_more.go)
	Horse    int  `json:",omitempty"` // a horse lent, by actor ID
	Fee      int  `json:",omitempty"` // what was paid for the hire
}

func lendable(id ItemID) bool {
	it := Items[id]
	return it != nil && (it.Cat == CatTool || it.Cat == CatWeapon || id == IBook || id == ILute || id == IFlute || id == IWoodToy || id == IClothBall || id == IWovenBall || clothing(id))
}

// LendTo: lend the item you choose, for some days.
func (w *World) LendTo(p, npc *Actor, id ItemID, days int) string {
	n := npc.NPC
	r := n.R(p.ID)
	if !lendable(id) && id != INone {
		return "That's not something you lend."
	}
	if id == INone {
		if p.Coins < 10 {
			return "You haven't ten coins to lend."
		}
		p.Coins -= 10
		npc.Coins += 10
	} else if !p.Inv.Take(id, 1) {
		return ""
	} else {
		npc.Inv.Add(id, 1)
		w.wearLent(npc, id)
	}
	w.Loans = append(w.Loans, &Loan{Item: id, N: 1, Lender: p.ID, Borrower: npc.ID, Due: w.dayIndex() + days})
	r.Aff = math.Min(100, r.Aff+w.warmth(npc, 2))
	what := "the coins"
	if id != INone {
		what = "it"
		if id == ILute || id == IFlute {
			n.Needs[NFun] = 100
		}
	}
	return fmt.Sprintf("\"Thank you! I'll bring %s back in %d days, I promise.\"", what, days)
}

// BorrowFrom: ask to borrow something they have.
func (w *World) BorrowFrom(p, npc *Actor, days int) string {
	n := npc.NPC
	r := n.R(p.ID)
	if w.owesUnpaid(p.ID, npc.ID) {
		return "\"Lend you more? You've not given back what I lent you. I don't think so.\""
	}
	var id ItemID
	for _, c := range sortedIDs(npc.Inv.Items) {
		if lendable(c) && npc.Inv.Count(c) > 0 {
			id = c
			break
		}
	}
	if id == INone {
		return "\"I've nothing to lend you, I'm afraid.\""
	}
	if r.Aff < 25 || r.Trust < -10 {
		return "\"Lend you my " + lower(Items[id].Name) + "? I don't think so.\""
	}
	npc.Inv.Take(id, 1)
	p.Inv.Add(id, 1)
	w.Loans = append(w.Loans, &Loan{Item: id, N: 1, Lender: npc.ID, Borrower: p.ID, Due: w.dayIndex() + days})
	return fmt.Sprintf("\"Go on then, take my %s. Back in %d days, mind.\"", lower(Items[id].Name), days)
}

// owesUnpaid: the borrower has something overdue of the lender's.
func (w *World) owesUnpaid(borrower, lender int) bool {
	for _, l := range w.Loans {
		if !l.Done && l.Borrower == borrower && l.Lender == lender && w.dayIndex() > l.Due {
			return true
		}
	}
	return false
}

// ReturnLoan: give back something you borrowed from them.
func (w *World) ReturnLoan(p, npc *Actor) string {
	for _, l := range w.Loans {
		if l.Done || l.Borrower != p.ID || l.Lender != npc.ID {
			continue
		}
		if l.Horse != 0 {
			return w.returnHorse(p, npc, l)
		}
		if l.OffBack {
			if !p.Inv.Take(l.Item, 1) && !w.unequipTake(p, l.Item) {
				return "You haven't got their " + lower(Items[l.Item].Name) + " on you."
			}
			w.cloakBack(npc)
			l.Done = true
			npc.NPC.R(p.ID).Trust = math.Min(100, npc.NPC.R(p.ID).Trust+3)
			return "\"Thank you. I was starting to feel the cold.\""
		}
		if l.Item != INone && !p.Inv.Take(l.Item, 1) {
			return "You haven't got their " + lower(Items[l.Item].Name) + " on you."
		}
		if l.Item != INone {
			npc.Inv.Add(l.Item, 1)
		}
		l.Done = true
		r := npc.NPC.R(p.ID)
		if w.dayIndex() <= l.Due {
			r.Trust = math.Min(100, r.Trust+5)
			r.Aff = math.Min(100, r.Aff+2)
			return "\"Back when you said! Thank you.\""
		}
		r.Trust = math.Min(100, r.Trust+1)
		return "\"Late, but back. Thank you.\""
	}
	return ""
}

// loansDay: borrowers bring things back, mostly on time; a broken promise
// is remembered.
func (w *World) loansDay() {
	today := w.dayIndex()
	for _, l := range w.Loans {
		if l.Done {
			continue
		}
		lender, borrower := w.actorByID(l.Lender), w.actorByID(l.Borrower)
		if lender == nil || borrower == nil {
			l.Done = true
			continue
		}
		switch {
		case borrower.NPC != nil && lender == w.Player:
			// they bring it back, or don't
			n := borrower.NPC
			reliable := 0.3 + 0.6*n.Tr.Diligent
			if today >= l.Due && (w.amb().Chance(reliable) || today > l.Due+3) && !borrower.Removed && !n.Dead {
				if l.Item == INone {
					borrower.Coins = max(0, borrower.Coins-10)
					lender.Coins += 10
				} else if borrower.Inv.Take(l.Item, 1) {
					lender.Inv.Add(l.Item, 1)
					if n.WearsLent == l.Item {
						n.WearsLent = INone
						w.dressForWeather()
					}
				}
				l.Done = true
				what := "the ten coins"
				if l.Item != INone {
					what = "your " + lower(Items[l.Item].Name)
				}
				w.Toast(fmt.Sprintf("%s brings back %s. \"Thank you for the loan.\"", firstName(borrower.Name), what), 0xd0e0c0)
			}
		case lender.NPC != nil && borrower == w.Player:
			// they wait, then they mind
			if today == l.Due+2 {
				lender.NPC.R(w.Player.ID).Trust -= 10
				lender.NPC.R(w.Player.ID).Aff -= 4
				lender.NPC.Remember(w, MemBrokenPromise, w.Player.ID, 0.5, "never gave back my "+loanWhat(l))
				what := loanWhat(l)
				if l.Item == INone && l.Horse == 0 {
					what = "coins"
				}
				w.Toast(firstName(lender.Name)+" is still waiting for their "+what+" back.", 0xffc0a0)
			}
		}
	}
	keep := w.Loans[:0]
	for _, l := range w.Loans {
		if !l.Done || today-l.Due < 30 {
			keep = append(keep, l)
		}
	}
	w.Loans = keep
}

func itemOr(id ItemID, s string) string {
	if id == INone {
		return s
	}
	return Items[id].Name
}

// loanWhat: the thing lent, in words.
func loanWhat(l *Loan) string {
	if l.Horse != 0 {
		return "horse"
	}
	return lower(itemOr(l.Item, "money"))
}

// ---- meals, tastes and reading

// ShareMeal: half your food for them, half for you.
func (w *World) ShareMeal(p, npc *Actor) string {
	var id ItemID
	for _, c := range sortedIDs(p.Inv.Items) {
		if it := Items[c]; it != nil && it.Food >= 15 && it.Cat == CatFood {
			id = c
			break
		}
	}
	if id == INone {
		return "You've nothing much to share."
	}
	n := npc.NPC
	r := n.R(p.ID)
	if n.Needs[NHunger] > 85 && n.Tr.Social < 0.6 {
		return "\"That's kind, but I've just eaten.\""
	}
	for _, d := range n.Dislikes {
		if d == id {
			return "\"Oh, not " + lower(Items[id].Name) + ", thank you. Can't abide it.\""
		}
	}
	p.Inv.Take(id, 1)
	it := Items[id]
	p.P.Needs.Hunger = math.Min(100, p.P.Needs.Hunger+it.Food*0.45)
	n.Needs[NHunger] = math.Min(100, n.Needs[NHunger]+it.Food*0.5)
	n.Needs[NSocial] = math.Min(100, n.Needs[NSocial]+15)
	if n.MealDay != w.Day()+1 {
		n.MealDay = w.Day() + 1
		r.Aff = math.Min(100, r.Aff+w.warmth(npc, 4))
		n.Remember(w, MemGift, p.ID, 0.4, "shared their "+lower(it.Name)+" with me")
	}
	w.tasteOf(p, id)
	return fmt.Sprintf("You break the %s in two and share it. \"Thank you. That's good company.\"", lower(it.Name))
}

// tasteOf: whether you turn out to like a food (found out the first time).
func (w *World) tasteOf(p *Actor, id ItemID) int {
	pd := p.P
	if pd.Tastes == nil {
		pd.Tastes = map[ItemID]int{}
	}
	if t, ok := pd.Tastes[id]; ok {
		return t
	}
	h := hash01(fmt.Sprintf("taste%d.%d.%d", w.Seed, p.ID, id))
	t := 0
	switch {
	case h < 0.18:
		t = -1
	case h > 0.62:
		t = 1
	}
	pd.Tastes[id] = t
	switch t {
	case 1:
		w.Toast("The first taste of "+lower(Items[id].Name)+": you find you love it.", 0xffe0a0)
	case -1:
		w.Toast("The first taste of "+lower(Items[id].Name)+": you find you can't stand it.", 0xe0c0b0)
	default:
		w.Toast("The first taste of "+lower(Items[id].Name)+": not bad.", 0xe0e0d0)
	}
	return t
}

// tasteMood: what a liked or disliked food does as you eat it.
func (w *World) tasteMood(p *Actor, id ItemID) {
	if Items[id] == nil || Items[id].Cat != CatFood || Items[id].Food <= 0 {
		return
	}
	switch w.tasteOf(p, id) {
	case 1:
		p.P.Needs.Hunger = math.Min(100, p.P.Needs.Hunger+4) // savoured
	case -1:
		p.P.Needs.Hunger = math.Max(0, p.P.Needs.Hunger-4) // forced down
	}
}

// ReadTogether: a book shared with someone who knows more.
func (w *World) ReadTogether(p, npc *Actor) string {
	n := npc.NPC
	if p.Inv.Count(IBook) == 0 {
		return "You haven't a book to read together."
	}
	if n.ReadDay == w.Day()+1 {
		return "\"My eyes are tired. Tomorrow?\""
	}
	learned := n.Role == RoleScholar || n.Role == RolePriest || n.Role == RoleElder || n.Tr.Curious > 0.65
	if !learned {
		return "\"Me? I never had much of my letters. You read it to me.\""
	}
	n.ReadDay = w.Day() + 1
	n.Needs[NSocial] = math.Min(100, n.Needs[NSocial]+15)
	r := n.R(p.ID)
	r.Aff = math.Min(100, r.Aff+w.warmth(npc, 2))
	words := []string{"\"thrice-reaved\" means burnt and rebuilt three times", "a \"moot\" is the old word for a gathering to settle disputes", "\"wend\" is the old word for a river's bend, hence the name", "\"hollowing\" means the corruption, in the old texts", "a \"reeve\" kept the lord's accounts", "\"leal\" means loyal, in the northern speech"}
	word := words[int(hash01(fmt.Sprintf("word%d.%d", w.Seed, w.Day()))*float64(len(words)))%len(words)]
	if p.P != nil {
		p.P.GrowSkill("lore", 1.5)
	}
	return "You read together a while. " + firstName(npc.Name) + " explains that " + word + "."
}

// ---- remembering what you like

// TellFavourite: telling someone what food you love.
func (w *World) TellFavourite(npc *Actor, u *utter) string {
	said := " " + strings.ToLower(u.raw) + " "
	stop := map[string]bool{"jar": true, "mug": true, "loaf": true, "sack": true, "fresh": true, "river": true, "with": true, "slice": true, "bowl": true}
	best, bs := INone, 0
	for id := ItemID(1); id < NumItems; id++ {
		it := Items[id]
		if it == nil || it.Cat != CatFood {
			continue
		}
		for _, wd := range strings.Fields(strings.ToLower(it.Name)) {
			wd = strings.Trim(wd, "'s,")
			if len(wd) >= 4 && !stop[wd] && strings.Contains(said, " "+wd) && len(wd) > bs {
				best, bs = id, len(wd)
			}
		}
	}
	if best == INone {
		return ""
	}
	n := npc.NPC
	if n.KnowsFav == nil {
		n.KnowsFav = map[ItemID]bool{}
	}
	n.KnowsFav[best] = true
	return "I'll remember that. " + Items[best].Name + ", is it?"
}

// giftFor: what a friend would bring you: what they know you love, if
// they have it.
func (w *World) giftFor(npc *Actor, fallback ItemID) ItemID {
	n := npc.NPC
	var known []ItemID
	for id := range n.KnowsFav {
		known = append(known, id)
	}
	sort.Slice(known, func(i, j int) bool { return known[i] < known[j] })
	if len(known) > 0 {
		return known[int(w.amb().Intn(len(known)))]
	}
	return w.notHated(npc, fallback)
}

// notHated: a present they'd give, unless they know you can't stand it,
// when they find something else (flowers, if nothing else).
func (w *World) notHated(npc *Actor, id ItemID) ItemID {
	n := npc.NPC
	if n == nil || !n.KnowsHate[id] {
		return id
	}
	for _, l := range n.Likes {
		if !n.KnowsHate[l] {
			return l
		}
	}
	return IFlowers
}

// LendMenu: what to lend.
type LendMenu struct {
	NPC *Actor
	l   list
	ids []ItemID
}

func (m *LendMenu) Name() string { return "lend" }

func (m *LendMenu) Update(g *Game) bool {
	w := g.W
	p := w.Player
	m.ids = m.ids[:0]
	m.l.items = m.l.items[:0]
	if p.Coins >= 10 {
		m.ids = append(m.ids, INone)
		m.l.items = append(m.l.items, "Ten coins")
	}
	for _, id := range sortedIDs(p.Inv.Items) {
		if lendable(id) && p.Inv.Count(id) > 0 {
			m.ids = append(m.ids, id)
			m.l.items = append(m.l.items, Items[id].Name)
		}
	}
	m.l.items = append(m.l.items, "Never mind")
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = ScreenW/2-90, 120, 180, 14, 10
	c := m.l.update(g)
	if c == -2 || c == len(m.ids) {
		return true
	}
	if c >= 0 {
		w.Toast(firstName(m.NPC.Name)+": "+w.LendTo(p, m.NPC, m.ids[c], 5), 0xe0e0d0)
		return true
	}
	return false
}

func (m *LendMenu) Draw(g *Game, fb *Img) {
	panel(fb, ScreenW/2-100, 96, 200, 30+min(len(m.l.items), 10)*14)
	fb.Text(ScreenW/2-90, 104, "Lend "+firstName(m.NPC.Name)+" (five days):", uiSel, 1)
	m.l.draw(fb, uiInk)
}
