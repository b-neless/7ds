package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Investigations. A theft nobody saw still leaves traces: footprints at the
// scene, a figure glimpsed on the way home, a purse that was empty the day
// before, a housemate who noticed what came through the door. Every clue is
// worked out from the real culprit and the real village, and each one fits
// a set of people. The Wardens work a case a clue a day; take one on and you
// can work it faster yourself by asking around, then name the culprit.
//
// Villagers who are desperate (an empty purse) sometimes steal food from a
// shop at night. The player's own unseen crimes are investigated the same
// way, and enough evidence brings the Wardens to the player's door.

type ClueKind int

const (
	ClueTrace ClueKind = iota
	ClueSighting
	ClueMotive
	ClueGoods
)

var clueKindNames = [...]string{"Traces", "Sighting", "Motive", "Seen with the goods"}

// Clue is one piece of evidence and everybody it fits.
type Clue struct {
	Kind     ClueKind
	Holder   int // who knows it (the victim for traces)
	Text     string
	Matches  []int // actor IDs consistent with it
	Found    bool  // the player has it
	Wardens  bool  // the Wardens have it
	NeedsAff bool  // the holder only tells someone they like
}

type CaseState int

const (
	CaseOpen CaseState = iota
	CaseSolved
	CaseCold
)

// Case is a crime under investigation.
type Case struct {
	ID       int
	Day      int
	Place    string
	Bld      int
	Victim   int
	Culprit  int
	Item     ItemID
	Count    int
	Clues    []*Clue
	State    CaseState
	PlayerOn bool  // the player is helping the Wardens
	Dropped  bool  // the Wardens took it off the player after bad accusations
	Accused  []int // people the player wrongly accused
	Asked    []int // people the player has asked
	Reward   int
	Sal      float64
	Solver   string `json:",omitempty"`
	Told     bool   `json:",omitempty"` // the village has heard about it
}

func (c *Case) asked(id int) bool {
	for _, x := range c.Asked {
		if x == id {
			return true
		}
	}
	return false
}

func (w *World) caseByID(id int) *Case {
	for _, c := range w.Cases {
		if c.ID == id {
			return c
		}
	}
	return nil
}

// suspects: everyone who could have done it.
func (w *World) suspects() []*Actor {
	var out []*Actor
	for _, a := range w.Actors {
		if a.Removed && a != w.Player {
			continue
		}
		if a == w.Player || (a.NPC != nil && a.Kind == KNPC && !a.NPC.Dead && a.NPC.Role != RoleChild && a.NPC.Away == "") {
			out = append(out, a)
		}
	}
	return out
}

// ---- describing people the way a witness would

func hairWord(c uint32) string {
	best, bd := 0, math.Inf(1)
	for i, h := range HairColors {
		if d := colourDist(c, h); d < bd {
			best, bd = i, d
		}
	}
	// by night colours blur: dark, light or something odd
	switch HairColorNames[best] {
	case "Black", "Dark brown", "Brown", "Auburn":
		return "dark"
	case "Blond", "Platinum", "Grey", "Silver", "Ginger":
		return "light"
	}
	return "oddly coloured"
}

func clothWord(c uint32) string {
	best, bd := 0, math.Inf(1)
	for i, h := range ClothColors {
		if d := colourDist(c, h); d < bd {
			best, bd = i, d
		}
	}
	switch ClothNames[best] {
	case "Crimson", "Rose", "Rust":
		return "red"
	case "Royal blue", "Midnight", "Navy", "Teal":
		return "blue"
	case "Forest", "Moss":
		return "green"
	case "Saffron":
		return "yellow"
	case "Violet":
		return "purple"
	case "Linen":
		return "pale"
	case "Leather":
		return "brown"
	}
	return "grey"
}

// itemCount: "a bread loaf", "berry pie (2)".
func itemCount(id ItemID, n int) string {
	name := strings.ToLower(Items[id].Name)
	if n == 1 {
		return aOrAn(name)
	}
	return fmt.Sprintf("%s (%d)", name, n)
}

func aOrAn(s string) string {
	if s != "" && strings.ContainsRune("aeiou", rune(s[0])) {
		return "an " + s
	}
	return "a " + s
}

func colourDist(a, b uint32) float64 {
	dr := float64(a>>16&255) - float64(b>>16&255)
	dg := float64(a>>8&255) - float64(b>>8&255)
	db := float64(a&255) - float64(b&255)
	return dr*dr*0.3 + dg*dg*0.59 + db*db*0.11
}

func lookOf(a *Actor) *Look {
	if a.Sheet != nil {
		return &a.Sheet.Look
	}
	if a.P != nil {
		return &a.P.Look
	}
	return nil
}

// headWord is what shows of someone's head from a distance.
func headWord(a *Actor) string {
	l := lookOf(a)
	if l == nil {
		return "?"
	}
	switch l.Hat {
	case HatHood:
		return "a hood"
	case HatHelm:
		return "a helmet"
	case HatScarf:
		return "a headscarf"
	case HatStraw:
		return "a straw hat"
	}
	if l.Hair == HairBald {
		return "a bald head"
	}
	return hairWord(l.HairC) + " hair"
}

func sizeWord(a *Actor) string {
	l := lookOf(a)
	if a.Big || l != nil && l.Race == Giant {
		return "huge"
	}
	if l == nil {
		return "ordinary"
	}
	switch l.Height {
	case 0:
		return "small"
	case 2:
		return "large"
	}
	return "ordinary"
}

func compass(dx, dy float64) string {
	if math.Abs(dx) > math.Abs(dy) {
		if dx > 0 {
			return "east"
		}
		return "west"
	}
	if dy > 0 {
		return "south"
	}
	return "north"
}

// homeOfSuspect is where someone goes at night.
func (w *World) homeOfSuspect(a *Actor) *Building {
	if a == w.Player {
		return w.petHome()
	}
	if a.NPC != nil {
		return a.NPC.Home
	}
	return nil
}

func (w *World) matching(f func(a *Actor) bool) []int {
	var ids []int
	for _, a := range w.suspects() {
		if f(a) {
			ids = append(ids, a.ID)
		}
	}
	return ids
}

// buildClues works out the evidence a crime at (sx, sy) by c leaves.
func (w *World) buildClues(cs *Case, c *Actor, sx, sy float64, item ItemID) {
	victim := w.actorByID(cs.Victim)
	// traces at the scene: the size of the prints and which way they lead
	size := sizeWord(c)
	dir := "into the lanes"
	var dirOf func(a *Actor) string
	if h := w.homeOfSuspect(c); h != nil {
		hx, hy := h.Center()
		dir = compass(hx-sx, hy-sy)
		dirOf = func(a *Actor) string {
			if b := w.homeOfSuspect(a); b != nil {
				bx, by := b.Center()
				return compass(bx-sx, by-sy)
			}
			return ""
		}
	}
	text := fmt.Sprintf("There were %s footprints in the dust by the counter, heading %s.", size, dir)
	if dirOf == nil {
		text = fmt.Sprintf("There were %s footprints in the dust by the counter.", size)
	}
	holder := 0
	if victim != nil {
		holder = victim.ID
	}
	cs.Clues = append(cs.Clues, &Clue{Kind: ClueTrace, Holder: holder, Text: text, Matches: w.matching(func(a *Actor) bool {
		return sizeWord(a) == size && (dirOf == nil || dirOf(a) == dir)
	})})
	// sightings: the people awake at night near the scene
	var watchers []*Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a == c || a == victim || a.Removed || n.Dead || n.Role == RoleChild || n.Away != "" {
			continue
		}
		nightOwl := n.Role == RoleWarden || n.Role == RoleInnkeeper || n.Role == RoleBard || n.Role == RoleCook
		near := false
		if n.Home != nil {
			hx, hy := n.Home.Center()
			near = dist(hx, hy, sx, sy) < 14*TS
		}
		if nightOwl || near {
			watchers = append(watchers, a)
		}
	}
	for i := len(watchers) - 1; i > 0; i-- {
		j := w.amb().Intn(i + 1)
		watchers[i], watchers[j] = watchers[j], watchers[i]
	}
	head := headWord(c)
	cloth := "dark"
	if l := lookOf(c); l != nil {
		cloth = clothWord(l.C1)
	}
	place := cs.Place
	if len(watchers) > 0 {
		cs.Clues = append(cs.Clues, &Clue{Kind: ClueSighting, Holder: watchers[0].ID,
			Text:    fmt.Sprintf("I saw someone near %s late last night. Couldn't see a face, but %s, I'm sure of that.", place, head),
			Matches: w.matching(func(a *Actor) bool { return headWord(a) == head })})
	}
	if len(watchers) > 1 {
		cs.Clues = append(cs.Clues, &Clue{Kind: ClueSighting, Holder: watchers[1].ID,
			Text:    fmt.Sprintf("Somebody in %s clothes hurried past my window after dark, from the direction of %s.", cloth, place),
			Matches: w.matching(func(a *Actor) bool { l := lookOf(a); return l != nil && clothWord(l.C1) == cloth })})
	}
	if c.NPC != nil {
		// motive: who has been short of money lately
		var broke []*Actor
		for _, a := range w.suspects() {
			if a.NPC != nil && a != c && a.Coins < 12 && w.amb().Chance(0.6) {
				broke = append(broke, a)
			}
		}
		names := firstName(c.Name) + " has"
		ids := []int{c.ID}
		if len(broke) > 0 {
			o := broke[w.amb().Intn(len(broke))]
			if w.amb().Chance(0.5) {
				names = firstName(o.Name) + " and " + firstName(c.Name) + " have both"
			} else {
				names = firstName(c.Name) + " and " + firstName(o.Name) + " have both"
			}
			ids = append(ids, o.ID)
		}
		var keeper *Actor
		for _, a := range w.Actors {
			if a.NPC != nil && !a.Removed && a != c && a.ID != cs.Victim && (a.NPC.Role == RoleMerchant || a.NPC.Role == RoleInnkeeper) {
				keeper = a
				break
			}
		}
		if keeper != nil {
			cs.Clues = append(cs.Clues, &Clue{Kind: ClueMotive, Holder: keeper.ID,
				Text: fmt.Sprintf("Money's tight for some. %s been asking me for credit this week.", names), Matches: ids})
		}
		// goods: someone at home noticed
		if h := c.NPC.Home; h != nil {
			for _, a := range h.Residents {
				if a != c && a.NPC != nil && !a.Removed && a.NPC.Role != RoleChild && a.ID != cs.Victim {
					what := "food"
					if item != INone {
						what = aOrAn(strings.ToLower(Items[item].Name))
					}
					cs.Clues = append(cs.Clues, &Clue{Kind: ClueGoods, Holder: a.ID, NeedsAff: true,
						Text:    fmt.Sprintf("...%s came home last night with %s. I didn't ask where the coin came from. Please don't tell anyone I said so.", firstName(c.Name), what),
						Matches: []int{c.ID}})
					break
				}
			}
		}
	}
}

// Suspects is everyone the found clues still fit.
func (w *World) caseSuspects(cs *Case, wardens bool) []*Actor {
	var sets [][]int
	for _, cl := range cs.Clues {
		if (wardens && cl.Wardens) || (!wardens && cl.Found) {
			sets = append(sets, cl.Matches)
		}
	}
	var out []*Actor
	for _, a := range w.suspects() {
		ok := true
		for _, s := range sets {
			in := false
			for _, id := range s {
				if id == a.ID {
					in = true
				}
			}
			if !in {
				ok = false
				break
			}
		}
		if ok && a.ID != cs.Victim && (wardens || a != w.Player) {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// ---- crimes

// PettyTheft: a desperate villager takes food from a shop at night.
func (w *World) PettyTheft(c *Actor, b *Building) *Case {
	if c.hasFx("content") {
		return nil // the Law of Selflessness: they don't want it
	}

	var items []ItemID
	for id, n := range b.Stock {
		if n > 0 && Items[id].Cat == CatFood {
			items = append(items, id)
		}
	}
	if len(items) == 0 {
		return nil
	}
	sort.Slice(items, func(i, j int) bool { return items[i] < items[j] })
	it := items[w.amb().Intn(len(items))]
	n := min(b.Stock[it], 1+w.amb().Intn(2))
	b.Stock[it] -= n
	c.Inv.Add(it, n)
	victim := b.Owner
	if victim == nil && len(b.Residents) > 0 {
		victim = b.Residents[0]
	}
	cs := &Case{ID: w.NewID(), Day: w.Day(), Place: b.Name, Bld: w.buildingIndex(b), Culprit: c.ID, Item: it, Count: n, Reward: 25 + 10*n, Sal: 0.4}
	if victim != nil {
		cs.Victim = victim.ID
		victim.NPC.Remember(w, MemTheft, 0, 0.4, "robbed in the night")
	}
	sx, sy := b.Center()
	w.buildClues(cs, c, sx, sy, it)
	w.Cases = append(w.Cases, cs)
	w.Say("Case %d: %s stole %d %s from %s", cs.ID, c.Name, n, Items[it].Name, b.Name)
	w.PostNotice(fmt.Sprintf("Day %d: Thieves at %s in the night: %s gone. The Wardens will pay %d coins to whoever names the culprit. Speak to a Warden.",
		cs.Day, b.Name, itemCount(it, n), cs.Reward))
	w.lawEvent("crime", c, nil) // what the Laws watch for (threads_laws.go)
	w.lawEvent("acquire", c, nil)
	return cs
}

func (w *World) buildingIndex(b *Building) int {
	for i, x := range w.Buildings {
		if x == b {
			return i
		}
	}
	return -1
}

// unseenCrime opens a case for a crime of the player's nobody saw.
func (w *World) unseenCrime(p *Actor, kind CrimeKind, victim *Actor) {
	if kind != CrimeTheft && kind != CrimeVandal {
		return
	}
	b := w.BuildingAt(p.Map, p.X, p.Y)
	place := w.placeName(p.X, p.Y)
	bi := -1
	if b != nil {
		place, bi = b.Name, w.buildingIndex(b)
	}
	// one case per place per day: a spree is one crime to the Wardens
	for _, c := range w.Cases {
		if c.Culprit == p.ID && c.Place == place && c.Day == w.Day() && c.State == CaseOpen {
			return
		}
	}
	cs := &Case{ID: w.NewID(), Day: w.Day(), Place: place, Bld: bi, Culprit: p.ID, Reward: 30, Sal: crimeSeverity[kind] * 0.6}
	if victim != nil {
		cs.Victim = victim.ID
	}
	x, y := p.X, p.Y
	if b != nil {
		x, y = b.Center()
	}
	w.buildClues(cs, p, x, y, INone)
	w.Cases = append(w.Cases, cs)
}

// casesDay: villagers in need may steal; the Wardens work each open case.
func (w *World) casesDay() {
	day := w.Day()
	pid := -1
	if w.Player != nil {
		pid = w.Player.ID
	}
	var warden *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleWarden && !a.Removed && !a.NPC.Dead {
			warden = a
			break
		}
	}
	open := 0
	for _, c := range w.Cases {
		if c.State == CaseOpen && c.Culprit != pid {
			open++
		}
	}
	if open == 0 {
		w.maybePettyTheft()
	}
	for _, cs := range w.Cases {
		if cs.State != CaseOpen {
			continue
		}
		if !cs.Told && cs.Culprit == pid {
			cs.Told = true
			w.PostNotice(fmt.Sprintf("Day %d: Trouble at %s in the night. The Wardens are asking questions.", w.Day(), cs.Place))
		}
		// a clue a day, if there's a Warden to find it
		if warden != nil {
			for _, cl := range cs.Clues {
				if !cl.Wardens {
					cl.Wardens = true
					break
				}
			}
		}
		if cs.Culprit != pid && !cs.PlayerOn && w.wardensBringCase(cs) {
			continue // the Wardens bring them before the court (justice.go)
		}
		sus := w.caseSuspects(cs, true)
		if cs.Culprit == pid && len(sus) == 1 && sus[0] == w.Player {
			// the evidence points at you and nobody else
			cs.State = CaseSolved
			cs.Solver = "the Wardens"
			victim := w.actorByID(cs.Victim)
			ev := w.NewEvent(EvTheft, w.Player, victim, cs.Place, cs.Sal, true)
			w.Crime.Report(w, ev, warden)
			w.Toast("The Wardens have pieced together who was behind the trouble at "+cs.Place+".", 0xff8060)
			continue
		}
		if day-cs.Day >= 8 {
			cs.State = CaseCold
			if cs.Culprit != pid {
				w.PostNotice(fmt.Sprintf("Day %d: The Wardens have given up on the theft at %s. Whoever it was got away with it.", day, cs.Place))
			}
		}
	}
	// forget long-closed cases
	keep := w.Cases[:0]
	for _, c := range w.Cases {
		if c.State == CaseOpen || day-c.Day < 30 {
			keep = append(keep, c)
		}
	}
	w.Cases = keep
}

func (w *World) maybePettyTheft() {
	var shops []*Building
	for _, b := range w.Buildings {
		if b.isTrade() && (b.Kind == BBakery || b.Kind == BStore || b.Kind == BTavern) && !b.IsClosedTrade() {
			shops = append(shops, b)
		}
	}
	if len(shops) == 0 {
		return
	}
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Removed || n.Dead || n.Jailed || n.Away != "" || n.Role == RoleChild || n.Role == RoleWarden || n.Role == RolePriest || n.Role == RoleElder {
			continue
		}
		if a.Coins >= 6 || n.Tr.Generous > 0.6 || !w.amb().Chance(0.12+0.15*(1-n.Tr.Generous)) {
			continue
		}
		b := shops[w.amb().Intn(len(shops))]
		if b.Owner == a || n.Work == b || n.Home == b {
			continue
		}
		if w.PettyTheft(a, b) != nil {
			return
		}
	}
}

// ---- the player's side

// openCaseForPlayer is the case a Warden can hand the player.
func (w *World) openCaseForPlayer() *Case {
	for _, c := range w.Cases {
		if c.State == CaseOpen && c.Culprit != w.Player.ID && !c.Dropped {
			return c
		}
	}
	return nil
}

// PlayerCases are the cases the player is working.
func (w *World) PlayerCases() []*Case {
	var out []*Case
	for _, c := range w.Cases {
		if c.PlayerOn {
			out = append(out, c)
		}
	}
	return out
}

func (w *World) activeCase() *Case {
	for _, c := range w.Cases {
		if c.PlayerOn && c.State == CaseOpen && !c.Dropped {
			return c
		}
	}
	return nil
}

// TakeCase: a Warden asks for the player's help.
func (w *World) TakeCase(cs *Case) string {
	cs.PlayerOn = true
	what := "things"
	if cs.Item != INone {
		what = itemCount(cs.Item, cs.Count)
	}
	return fmt.Sprintf("Somebody took %s from %s on the night of day %d. Ask around: start with %s, and anyone who was up late. Find out who, then name them to their face. %d coins if you're right.",
		what, cs.Place, cs.Day, w.nameOf(cs.Victim), cs.Reward)
}

// AskAboutCase: what an NPC knows about the case.
func (w *World) AskAboutCase(cs *Case, npc *Actor) string {
	p := w.Player
	if !cs.asked(npc.ID) {
		cs.Asked = append(cs.Asked, npc.ID)
	}
	if npc.ID == cs.Culprit {
		w.claim(npc, VLie)
		return pickAmb(w, "Me? I was home all night. Ask anyone. ...Why are you looking at me like that?",
			"A theft? Terrible. Terrible. I don't know anything about it. Excuse me.",
			"I— no. Nothing. I saw nothing. I have to go.")
	}
	var told []string
	for _, cl := range cs.Clues {
		if cl.Holder != npc.ID {
			continue
		}
		if cl.NeedsAff && npc.NPC.R(p.ID).Aff < 10 {
			told = append(told, "I'd rather not talk about it. Not with you.")
			w.claim(npc, VRefusal)
			continue
		}
		cl.Found = true
		told = append(told, cl.Text)
	}
	if len(told) > 0 {
		return strings.Join(told, " ")
	}
	return pickAmb(w, "I didn't see a thing, sorry. I was fast asleep.", "Can't help you there. I was home with the shutters closed.", "No idea. Have you asked the Wardens?")
}

// Accuse names someone as the culprit.
func (w *World) Accuse(cs *Case, npc *Actor) string {
	p := w.Player
	n := npc.NPC
	found := 0
	for _, cl := range cs.Clues {
		if cl.Found {
			found++
		}
	}
	if npc.ID == cs.Culprit {
		cs.State = CaseSolved
		cs.Solver = p.Name
		// what's left goes back
		if cs.Item != INone && cs.Bld >= 0 && cs.Bld < len(w.Buildings) {
			back := min(npc.Inv.Count(cs.Item), cs.Count)
			npc.Inv.Take(cs.Item, back)
			w.Buildings[cs.Bld].Stock[cs.Item] += back
		}
		fine := min(npc.Coins, 10)
		npc.Coins -= fine
		if v := w.actorByID(cs.Victim); v != nil && v.NPC != nil {
			v.Coins += fine
			v.NPC.R(p.ID).Aff = math.Min(100, v.NPC.R(p.ID).Aff+12)
			v.NPC.Remember(w, MemHelped, p.ID, 0.5, "caught the thief")
		}
		n.R(p.ID).Aff = math.Max(-100, n.R(p.ID).Aff-15)
		n.Remember(w, MemArrested, p.ID, 0.6, "exposed me as a thief")
		n.Emo.Fear = math.Min(1, n.Emo.Fear+0.4)
		p.Coins += cs.Reward
		w.AddFame(2)
		w.Sound("coin", nil)
		w.PostNotice(fmt.Sprintf("Day %d: The theft at %s is solved: %s owned up, thanks to %s. Restitution has been made.", w.Day(), cs.Place, npc.Name, p.Name))
		w.caseThanks(cs)
		w.confessionHearing(cs, npc) // sentence before the elder (justice.go)
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Role == RoleWarden {
				a.NPC.R(p.ID).Respect = math.Min(100, a.NPC.R(p.ID).Respect+10)
			}
		}
		if found <= 1 {
			return "...How did you— Fine. FINE. It was me. I was hungry and I had nothing. I'll pay it back. (The Wardens send your reward: " + itoa(cs.Reward) + " coins.)"
		}
		return pickAmb(w, "...It was me. I was hungry and there was nothing in the house. I'm sorry. I'll make it right.",
			"I— yes. Yes, all right. I took it. Don't look at me like that, you've never been that hungry.") +
			" (The Wardens send your reward: " + itoa(cs.Reward) + " coins.)"
	}
	cs.Accused = append(cs.Accused, npc.ID)
	r := n.R(p.ID)
	r.Aff = math.Max(-100, r.Aff-25)
	r.Trust = math.Max(0, r.Trust-20)
	n.Remember(w, MemInsult, p.ID, 0.7, "accused me of theft")
	n.Emo.Anger = math.Min(1, n.Emo.Anger+0.5)
	if len(cs.Accused) >= 2 {
		cs.Dropped = true
		return "How DARE you! I've never stolen a thing in my life! ...And word is you've been pointing fingers all over the village. The Wardens won't want your help after this."
	}
	return pickAmb(w, "How DARE you! I've never stolen a thing in my life!", "Me?! Get out of my sight.", "You've got the wrong person, and you'll regret saying that.")
}

// caseOptions are the conversation choices an investigation adds.
func (g *Game) caseOptions(npc *Actor) []wheelOpt {
	w := g.W
	n := npc.NPC
	var o []wheelOpt
	add := func(l string, f func() string) { o = append(o, wheelOpt{l, f}) }
	if n == nil || n.Role == RoleChild {
		return nil
	}
	if n.Role == RoleWarden {
		if cs := w.openCaseForPlayer(); cs != nil && !cs.PlayerOn && w.activeCase() == nil {
			add("Any cases I can help with?", func() string { return w.TakeCase(cs) })
		}
		if cs := w.activeCase(); cs != nil {
			add("Compare notes on the case", func() string {
				shared := 0
				for _, cl := range cs.Clues {
					if cl.Wardens && !cl.Found {
						cl.Found = true
						shared++
					}
				}
				sus := w.caseSuspects(cs, false)
				msg := "Nothing new from us yet. Keep asking around."
				if shared > 0 {
					msg = fmt.Sprintf("Here's what we've turned up: %d thing(s) for your notes.", shared)
				}
				if len(sus) > 0 && len(sus) <= 4 {
					var names []string
					for _, a := range sus {
						names = append(names, firstName(a.Name))
					}
					msg += " By my reckoning it's one of " + strings.Join(names, ", ") + "."
				}
				return msg + " (Your notes are in the journal, under Cases.)"
			})
		}
	}
	cs := w.activeCase()
	if cs == nil {
		return o
	}
	if g.accusing == npc {
		add("Yes: you're the thief", func() string {
			g.accusing = nil
			return w.Accuse(cs, npc)
		})
		add("No, never mind", func() string {
			g.accusing = nil
			return ""
		})
		return o
	}
	label := "Ask about the theft at " + cs.Place
	if npc.ID == cs.Victim {
		label = "About the theft"
	}
	add(label, func() string { return w.AskAboutCase(cs, npc) })
	found := 0
	for _, cl := range cs.Clues {
		if cl.Found {
			found++
		}
	}
	if found > 0 && npc.ID != cs.Victim && n.Role != RoleWarden {
		add("Accuse of the theft...", func() string {
			g.accusing = npc
			return ""
		})
	}
	return o
}

// drawCases: the case notes in the journal.
func (m *JournalMenu) drawCases(g *Game, fb *Img, dx int) {
	w := g.W
	cases := w.PlayerCases()
	if m.l.sel >= len(cases) {
		fb.Text(dx, 72, "Wardens sometimes need help with thefts.", uiInk2, 1)
		fb.Text(dx, 84, "Ask one if there are any cases open.", uiInk2, 1)
		return
	}
	cs := cases[m.l.sel]
	fb.Text(dx, 72, "Theft at "+cs.Place, uiSel, 1)
	what := "things"
	if cs.Item != INone {
		what = itemCount(cs.Item, cs.Count)
	}
	fb.Text(dx, 84, fmt.Sprintf("Night of day %d: %s taken. Victim: %s.", cs.Day, what, w.nameOf(cs.Victim)), uiInk2, 1)
	y := 100
	switch {
	case cs.State == CaseSolved:
		fb.Text(dx, y, "Solved by "+cs.Solver+": "+w.nameOf(cs.Culprit)+".", e.Hex(0xa0e0a0), 1)
		y += 14
	case cs.State == CaseCold:
		fb.Text(dx, y, "Gone cold. The thief was never named.", uiInk2, 1)
		y += 14
	case cs.Dropped:
		fb.Text(dx, y, "The Wardens no longer want your help.", e.Hex(0xe09080), 1)
		y += 14
	}
	fb.Text(dx, y, "Clues:", uiInk2, 1)
	y += 12
	n := 0
	for _, cl := range cs.Clues {
		if !cl.Found {
			continue
		}
		n++
		lines := e.Wrap(clueKindNames[cl.Kind]+" ("+firstName(w.nameOf(cl.Holder))+"): "+cl.Text, 290)
		for _, l := range lines {
			if y < 290 {
				fb.Text(dx, y, l, uiInk, 1)
			}
			y += 10
		}
		y += 3
	}
	if n == 0 {
		fb.Text(dx, y, "None yet. Start with "+firstName(w.nameOf(cs.Victim))+".", uiInk, 1)
		y += 12
	}
	if cs.State == CaseOpen && n > 0 {
		sus := w.caseSuspects(cs, false)
		var names []string
		for _, a := range sus {
			names = append(names, firstName(a.Name))
		}
		y = max(y+4, 250)
		who := "people"
		if len(sus) == 1 {
			who = "person"
		}
		fb.Text(dx, y, fmt.Sprintf("Fits %d %s:", len(sus), who), uiInk2, 1)
		for i, l := range e.Wrap(strings.Join(names, ", "), 290) {
			if i < 3 {
				fb.Text(dx, y+12+i*10, l, uiInk, 1)
			}
		}
	}
}
