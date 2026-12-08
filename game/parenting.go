package game

import (
	"fmt"
	"math"
	"strings"
)

// Parents and what they hope for. Every parent has their own way of
// bringing children up, from their own nature: warm or reserved, strict or
// easy, patient or short, anxious or trusting, keen to spend on schooling
// or not, ready to let a child choose or not. And every parent hopes for
// something: a farmer like them, a knight, a scholar, someone who'll be
// happy. Children grow leanings of their own from their own natures, and
// these can differ.
//
// Hopes shape what parents do. The keen ones spend real coin: a book from
// Oswin's shelves, lessons paid to a teacher, a word with Mira about magic.
// When an apprenticeship is found, a strict parent pushes the trade they
// hoped for; an easy one lets the child follow their own leaning. When the
// child comes of age they choose, and it's remembered either way: a parent
// whose hopes came true is proud; one whose child chose differently may
// come round to it, or not, and the two may fall out over it.

// Parenting: how someone brings children up, from their nature.
type Parenting struct {
	Warmth, Strict, Patience, Protect, Invest, Freedom float64
}

func parentingOf(n *NPC) Parenting {
	t := n.Tr
	return Parenting{
		Warmth:   clamp01(0.4*t.Cheer + 0.4*t.Generous + 0.2*t.Social),
		Strict:   clamp01(0.4*t.Diligent + 0.3*t.Pious + 0.3*t.Temper),
		Patience: clamp01(1 - t.Temper*0.8),
		Protect:  clamp01(1 - t.Brave*0.8),
		Invest:   clamp01(0.5*t.Diligent + 0.5*t.Curious),
		Freedom:  clamp01(0.5*t.Brave + 0.3*t.Curious + 0.2*(1-t.Pious)),
	}
}

func clamp01(x float64) float64 { return math.Max(0, math.Min(1, x)) }

// hope kinds, and the trade each means for an apprenticeship
var hopeTrade = map[string][]Role{
	"farmer":       {RoleFarmer},
	"knight":       {RoleWarden},
	"scholar":      {RoleScholar},
	"mage":         {RoleScholar},
	"adventurer":   nil,
	"merchant":     {RoleMerchant, RoleInnkeeper},
	"artist":       {RoleBard},
	"craftsperson": {RoleSmith, RoleWoodcutter, RoleBaker},
	"priest":       {RolePriest},
	"happy":        nil,
	"fisher":       {RoleFisher},
	"healer":       {RoleHerbalist},
	"ruler":        nil,
	"animals":      {RoleFarmer},
}

var hopeWords = map[string]string{
	"farmer": "a farmer, with land of their own", "knight": "a Warden, or a knight", "scholar": "a scholar",
	"mage": "a mage", "adventurer": "an adventurer", "merchant": "a merchant with a good business",
	"artist": "a musician", "craftsperson": "a craftsman with a trade in their hands", "priest": "a priest of the Dawn",
	"happy": "happy, whatever they do", "fisher": "a fisher on the Wend", "healer": "a healer",
	"ruler": "fit to rule, a credit to the crown", "animals": "a keeper of animals: a herder, a groom, a falconer",
}

// roleHope: what a parent of a trade tends to hope for.
func roleHope(r Role) string {
	switch r {
	case RoleFarmer:
		return "farmer"
	case RoleWarden:
		return "knight"
	case RoleScholar:
		return "scholar"
	case RoleMerchant, RoleInnkeeper, RoleCook:
		return "merchant"
	case RoleBard:
		return "artist"
	case RoleSmith, RoleWoodcutter, RoleBaker:
		return "craftsperson"
	case RolePriest:
		return "priest"
	case RoleFisher:
		return "fisher"
	case RoleHerbalist:
		return "healer"
	}
	return "happy"
}

// hopesOf: what a parent hopes their children become (set once, then
// kept, though it can change).
func (w *World) hopesOf(a *Actor) string {
	n := a.NPC
	if n == nil {
		return ""
	}
	if n.Hopes != "" {
		return n.Hopes
	}
	if royalWork(n.Occupation) {
		return "ruler" // a child of the crown: fit to rule (royals.go)
	}
	h := hash01(fmt.Sprintf("hope:%d:%s", a.ID, a.Name))
	t := n.Tr
	switch {
	case h < 0.45:
		return roleHope(n.Role) // the family trade
	case h < 0.55 && t.Brave > 0.6:
		return "knight"
	case h < 0.65 && t.Curious > 0.6:
		return "scholar"
	case h < 0.72 && t.Pious > 0.6:
		return "priest"
	case h < 0.8 && t.Diligent > 0.5:
		return "merchant"
	case h < 0.86 && n.Magic.Potential > 0.4:
		return "mage"
	}
	return "happy"
}

// leaningOf: what a child is drawn to, from their own nature (and, once
// apprenticed, what the work has made of it).
func (w *World) leaningOf(a *Actor) string {
	n := a.NPC
	if n == nil {
		return ""
	}
	if n.Leaning != "" {
		return n.Leaning
	}
	t := n.Tr
	type c struct {
		k string
		s float64
	}
	cs := []c{
		{"knight", t.Brave*0.8 + t.Temper*0.2},
		{"scholar", t.Curious*0.8 + t.Diligent*0.2},
		{"artist", t.Social*0.4 + t.Cheer*0.6},
		{"craftsperson", t.Diligent*0.7 + t.Brave*0.2},
		{"priest", t.Pious * 0.9},
		{"merchant", t.Social*0.5 + t.Generous*0.3},
		{"adventurer", t.Brave*0.5 + t.Curious*0.5},
		{"farmer", (1-t.Social)*0.5 + t.Diligent*0.4},
		{"mage", n.Magic.Potential * 1.1},
	}
	best, bs := "happy", 0.0
	for _, x := range cs {
		s := x.s + 0.15*hash01(fmt.Sprintf("lean:%d:%s", a.ID, x.k))
		if s > bs {
			best, bs = x.k, s
		}
	}
	return best
}

// parentsOfID: a child's living parents.
func (w *World) livingParents(a *Actor) []*Actor {
	var out []*Actor
	if a.NPC == nil {
		return out
	}
	for _, id := range a.NPC.Parents {
		if p := w.actorByID(id); p != nil && p.NPC != nil && !p.NPC.Dead {
			out = append(out, p)
		}
	}
	return out
}

// hopeFit: how well a master's trade fits what the family wants, weighed by
// how much say the child gets.
func (w *World) hopeFit(child *Actor, r Role) float64 {
	s := 0.0
	lean := w.leaningOf(child)
	for _, x := range hopeTrade[lean] {
		if x == r {
			s += 0.3
		}
	}
	for _, p := range w.livingParents(child) {
		pa := parentingOf(p.NPC)
		for _, x := range hopeTrade[w.hopesOf(p)] {
			if x == r {
				s += 0.4 * pa.Strict * (1 - pa.Freedom*0.5)
			}
		}
	}
	return s
}

// parentsInvestDay: once a season, keen parents spend real coin on what
// they hope for their children.
func (w *World) parentsInvestDay() {
	if w.SeasonDay() != 2 {
		return
	}
	if p := w.Player; p != nil && p.P != nil && w.isMinor(p) && p.P.Age >= 6 {
		for _, par := range w.playerParents() {
			pa := parentingOf(par.NPC)
			if pa.Invest >= 0.5 && hash01(fmt.Sprintf("investp:%d:%d", par.ID, w.dayIndex())) <= pa.Invest && w.investInPlayer(par) {
				break
			}
		}
	}
	for _, c := range w.Actors {
		n := c.NPC
		if n == nil || c.Removed || n.Dead || n.Away != "" || n.Region != "" || n.Role != RoleChild || w.AgeOf(c) < 6 {
			continue
		}
		for _, p := range w.livingParents(c) {
			pa := parentingOf(p.NPC)
			if pa.Invest < 0.5 || hash01(fmt.Sprintf("invest:%d:%d:%d", p.ID, c.ID, w.dayIndex())) > pa.Invest {
				continue
			}
			if w.invest(p, c, w.hopesOf(p)) {
				break // one outlay a season per child
			}
		}
	}
}

// invest: a parent buys or arranges something for a child, if they can
// afford it.
func (w *World) invest(p, c *Actor, hope string) bool {
	n := c.NPC
	switch hope {
	case "scholar", "priest":
		store := w.BuildingByKind(BStore)
		price := 0
		if it := Items[IBook]; it != nil {
			price = it.Price
		}
		if store == nil || store.Stock[IBook] <= 0 || p.Coins < price+10 || price == 0 {
			return false
		}
		store.Stock[IBook]--
		p.Coins -= price
		store.Till += price
		c.Inv.Add(IBook, 1)
		n.Lessons += 10
		n.Remember(w, MemGift, p.ID, 0.4, "bought me a book to learn from")
		w.ChronicleKind(HGeneral, 0, fmt.Sprintf("%s bought %s a book, hoping for a scholar.", p.Name, firstName(c.Name)), p.ID, c.ID)
		return true
	case "knight":
		teachers := w.teachersOf("stoneroot")
		var t *Actor
		for _, x := range teachers {
			if x != p && x.NPC != nil && !x.NPC.Dead {
				t = x
				break
			}
		}
		if t == nil || p.Coins < 15 {
			return false
		}
		p.Coins -= 10
		t.Coins += 10
		w.practise(c, "stoneroot", 2)
		n.Remember(w, MemGift, p.ID, 0.4, "paid "+firstName(t.Name)+" to teach me the sword")
		w.ChronicleKind(HGeneral, 0, fmt.Sprintf("%s paid %s to teach %s to fight.", p.Name, t.Name, firstName(c.Name)), p.ID, c.ID, t.ID)
		return true
	case "mage":
		mira := w.ByName["Mira Venn"]
		if mira == nil || mira.NPC == nil || mira.NPC.Dead || n.Magic.Potential < 0.3 || p.Coins < 12 {
			return false
		}
		p.Coins -= 8
		mira.Coins += 8
		n.Magic.Control = math.Min(1, n.Magic.Control+0.08)
		n.Remember(w, MemGift, p.ID, 0.5, "took me to Mira Venn for lessons in magic")
		w.ChronicleKind(HGeneral, 0, fmt.Sprintf("%s took %s to Mira Venn to learn to master their gift.", p.Name, firstName(c.Name)), p.ID, c.ID)
		return true
	case "merchant", "farmer", "craftsperson", "fisher", "healer":
		// set a little by for the child's start in life
		if p.Coins < 30 {
			return false
		}
		p.Coins -= 5
		n.Savings += 5
		return true
	}
	return false
}

// comeOfAgeHopes: the child chooses; the parents take it as they do.
func (w *World) comeOfAgeHopes(a *Actor) {
	n := a.NPC
	lean := w.leaningOf(a)
	chose := roleHope(n.Role)
	n.Leaning = chose
	for _, p := range w.livingParents(a) {
		pn := p.NPC
		hope := w.hopesOf(p)
		pa := parentingOf(pn)
		r := pn.R(a.ID)
		rc := n.R(p.ID)
		switch {
		case hope == chose || hope == "happy":
			pn.Remember(w, MemQuestDone, a.ID, 0.6, fmt.Sprintf("watched %s become what I'd hoped", firstName(a.Name)))
			if pn.Bright < 0.5 {
				pn.Bright, pn.BrightWhy = 0.5, fmt.Sprintf("%s's taken up a trade. I couldn't be prouder.", firstName(a.Name))
			}
		case pa.Patience+pa.Freedom > 1.0:
			// they come round to it
			pn.Hopes = chose
			pn.Remember(w, MemQuestDone, a.ID, 0.4, fmt.Sprintf("let %s go their own way", firstName(a.Name)))
		default:
			r.Resent = math.Min(100, r.Resent+10)
			rc.Resent = math.Min(100, rc.Resent+6)
			pn.Remember(w, MemBrokenPromise, a.ID, 0.4, fmt.Sprintf("didn't become %s as I'd hoped", hopeWords[hope]))
			n.Remember(w, MemInsult, p.ID, 0.3, "wanted me to be something else")
			w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s's choice of trade was not what %s had hoped for.", a.Name, p.Name), a.ID, p.ID)
		}
	}
	_ = lean
	if n.Savings > 0 {
		a.Coins += n.Savings // what was set aside goes with them, whatever they chose
		n.Savings = 0
	}
}

// hopesTalk: a parent on what they hope for their children.
func (w *World) hopesTalk(p *Actor) string {
	n := p.NPC
	var kids []*Actor
	for _, id := range n.Children {
		if c := w.actorByID(id); c != nil && c.NPC != nil && !c.NPC.Dead && c.NPC.Role == RoleChild {
			kids = append(kids, c)
		}
	}
	if len(kids) == 0 {
		return ""
	}
	c := kids[0]
	hope := w.hopesOf(p)
	pa := parentingOf(n)
	s := fmt.Sprintf("I'd like to see %s grow up to be %s.", firstName(c.Name), hopeWords[hope])
	lean := w.leaningOf(c)
	switch {
	case lean == hope || hope == "happy":
		s += " And I think that's what " + c.NPC.prn() + " wants too."
	case pa.Freedom > 0.6:
		s += fmt.Sprintf(" Though %s's set on being %s. Well, it's %s life.", c.NPC.prn(), strings.TrimPrefix(hopeWords[lean], "happy, "), map[string]string{"she": "her", "he": "his", "they": "their"}[c.NPC.prn()])
	case pa.Strict > 0.6:
		s += fmt.Sprintf(" %s talks about being %s. %s'll grow out of it.", capFirst(c.NPC.prn()), hopeWords[lean], capFirst(c.NPC.prn()))
	default:
		s += fmt.Sprintf(" Mind, %s keeps on about being %s. We'll see.", c.NPC.prn(), hopeWords[lean])
	}
	return s
}

// leaningTalk: a child on what they want to be.
func (w *World) leaningTalk(c *Actor) string {
	lean := w.leaningOf(c)
	s := fmt.Sprintf("When I'm grown I'm going to be %s!", strings.TrimSuffix(hopeWords[lean], ", whatever they do"))
	if lean == "happy" {
		s = "I don't know what I want to be yet."
	}
	for _, p := range w.livingParents(c) {
		if h := w.hopesOf(p); h != lean && h != "happy" {
			s += fmt.Sprintf(" %s wants me to be %s, though.", parentWord(p), hopeWords[h])
			break
		}
	}
	return s
}

func parentWord(p *Actor) string {
	switch p.NPC.Pron {
	case "she":
		return "Mum"
	case "he":
		return "Dad"
	}
	return firstName(p.Name)
}
