package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Contests of skill. Not every competition is a fight. Three more come round
// each year, run the same way as the Bouts (announced, registered for,
// with a real purse and a crowd), but judged rather than fought:
//
//   - the Craft Fair in the square, where the smith judges what people have
//     made with their own hands;
//   - the Dancing Contest in the square on a summer evening, judged by the
//     elder;
//   - the Minstrels' Contest on the Kettle's stage in winter, judged by
//     Marta.
//
// Each entrant is called in turn. A villager shows their work, dances or
// plays, and is marked on their real skill. You do the same for real: hand
// the judge something you made, dance one of the dances you know, or play
// the stage's tune. The best marks take the purse.

func init() {
	tourneyDefs = append(tourneyDefs,
		&tourneyDef{Key: "craftfair", Name: "the Craft Fair", What: "the Craft Fair", Kind: "craftsmanship contest", Judged: "craft", Season: 2, Day: 3, Hour: 11, Fee: 2, Max: 8, MaxGold: 20,
			Venue: "square", Where: "the village square, at the judge's table",
			Rules:    "Bring one thing you made with your own hands and show it to the judge when you're called. It's marked on how well it's made and how hard it was to make. You keep it afterwards.",
			Eligible: "Anyone sixteen or older who has made something worth showing.",
			orgRole:  RoleSmith,
			prize: func(w *World) (ItemID, int, *Building) {
				b := w.BuildingByKind(BForge)
				if b != nil && b.Stock[IHammer] > 0 {
					return IHammer, 1, b
				}
				return INone, 0, b
			}},
		&tourneyDef{Key: "dancing", Name: "the Dancing Contest", What: "the dancing", Kind: "dancing contest", Judged: "dance", Season: 1, Day: 3, Hour: 18, Fee: 1, Max: 8, MaxGold: 15,
			Venue: "square", Where: "the village square",
			Rules:    "When you're called, dance one of the dances you know. You're marked on how well you dance it, and a little more for a hard one.",
			Eligible: "Anyone sixteen or older.",
			orgRole:  RoleElder,
			prize:    func(w *World) (ItemID, int, *Building) { return INone, 0, nil }},
		&tourneyDef{Key: "minstrels", Name: "the Minstrels' Contest", What: "the minstrels' contest", Kind: "music contest", Judged: "music", Season: 3, Day: 7, Hour: 19, Fee: 2, Max: 6, MaxGold: 20,
			Venue: "kettle", Where: "the Gilded Kettle, on the stage",
			Rules:    "Bring an instrument. When you're called, take the stage and play one tune. You're marked on how true you play it.",
			Eligible: "Anyone sixteen or older with an instrument.",
			orgRole:  RoleInnkeeper,
			prize: func(w *World) (ItemID, int, *Building) {
				b := w.BuildingByKind(BTavern)
				if b != nil && b.Stock[IAle] > 0 {
					return IAle, min(3, b.Stock[IAle]), b
				}
				return INone, 0, b
			}},
	)
}

// venue: where a competition happens: the map, its centre and the building
// it's in (nil outdoors).
func (w *World) venue(t *Tourney) (*Map, float64, float64, *Building) {
	switch t.def().Venue {
	case "lists":
		x, y := tileCenter((tiltWest+tiltEast)/2, tiltRowB)
		return w.Over, x, y, nil
	case "course":
		s := raceCourse()[0]
		return w.Over, s[0], s[1], nil
	case "common":
		x, y := vigilSpot(5)
		return w.Over, x, y, nil
	case "square":
		x, y := tileCenter(60, 44)
		return w.Over, x, y, nil
	case "kettle":
		if b := w.BuildingByKind(BTavern); b != nil {
			if st := w.objIn(b, OStage); st != nil {
				return st.Map, st.X, st.Y + 2*TS, b
			}
		}
	}
	x, y := ringCentre()
	return w.Over, x, y, nil
}

// judgeSpot: where the organiser stands.
func (w *World) judgeSpot(t *Tourney) (float64, float64) {
	switch t.def().Venue {
	case "lists":
		return tileCenter((tiltWest+tiltEast)/2, tiltRowN-3)
	case "square":
		return tileCenter(60, 46)
	case "kettle":
		_, x, y, _ := w.venue(t)
		return x + 2*TS, y
	}
	return tileCenter(88, 49)
}

// presentSpot: where an entrant stands to be judged.
func (w *World) presentSpot(t *Tourney) (*Map, float64, float64) {
	m, x, y, _ := w.venue(t)
	if t.def().Judged == "archery" {
		lx, ly := lineSpot()
		return w.Over, lx, ly
	}
	if t.def().Venue == "kettle" {
		if b := w.BuildingByKind(BTavern); b != nil {
			if st := w.objIn(b, OStage); st != nil {
				return st.Map, st.X, st.Y - 6
			}
		}
	}
	return m, x, y
}

func judgingTableArt() *Art {
	m := e.NewImage(40, 30)
	wood, dark := e.Hex(0x8a5a32), e.Hex(0x5a3a1e)
	m.FillRect(5, 16, 3, 13, dark)
	m.FillRect(32, 16, 3, 13, dark)
	m.FillRect(2, 11, 36, 6, wood)
	m.FillRect(2, 16, 36, 5, e.Hex(0x3a7a4a)) // the cloth
	m.FillRect(8, 4, 8, 7, e.Hex(0xd8d0b8))   // a slate of marks
	m.FillCircle(28, 8, 3, e.Hex(0xd8b048))   // a rosette
	m.Outline(cOutline)
	return single(m, 20, 29)
}

// tableUp: the judge's table goes out in the square for the Craft Fair.
func (w *World) tableUp(t *Tourney) {
	r := &tourneyRing{key: t.Key}
	w.tring = r
	if t.def().Judged == "archery" {
		w.buttUp(r)
		return
	}
	if duelTourney(t) {
		w.wardStonesUp(r)
		return
	}
	if tiltTourney(t) {
		w.listsUp(r)
		return
	}
	if raceTourney(t) {
		w.courseUp(r)
		return
	}
	if t.def().Judged != "craft" {
		return
	}
	jx, jy := w.judgeSpot(t)
	tx, ty := int(jx)/TS, int(jy)/TS-1
	if w.objAtTile(w.Over, tx, ty) == nil && w.Over.Walkable(tx, ty) {
		o := w.put(w.Over, OProp, tx, ty, 0, 0, judgingTableArt())
		o.Name = "Judge's table"
		r.posts = append(r.posts, o)
	}
}

// judgedWill: how keen someone is to enter a contest of skill.
func (w *World) judgedWill(t *Tourney, a *Actor) float64 {
	n := a.NPC
	tr := n.Tr
	s := 0.1 + 0.3*tr.Social + 0.15*tr.Cheer
	switch t.def().Judged {
	case "craft":
		s += 0.3 * tr.Diligent
		switch n.Role {
		case RoleSmith, RoleWoodcutter, RoleHerbalist, RoleFarmer, RoleBaker:
			s += 0.35
		}
	case "music":
		if n.Role == RoleBard {
			s += 0.6
		}
		s += 0.15 * tr.Cheer
	case "dance":
		best := 0.0
		for _, v := range w.dancesOf(a) {
			best = math.Max(best, v)
		}
		s += 0.5 * best
	case "archery":
		switch n.Role {
		case RoleWarden, RoleWoodcutter:
			s += 0.35
		}
		s += 0.2 * tr.Brave
	case "melee":
		s += 0.45*tr.Brave + 0.15*tr.Temper
		if n.Role == RoleWarden {
			s += 0.25
		}
		if w.activeStyle(a) != nil {
			s += 0.2
		}
		s -= 0.02 * float64(max(0, n.Age-45))
	case "vigil":
		s += 0.45*tr.Brave - 0.005*float64(max(0, n.Age-45))
		if n.Role == RoleWarden || n.Role == RoleWoodcutter || n.Role == RoleFarmer {
			s += 0.2
		}
	case "race":
		if n.Role == RoleFarmer || n.Role == RoleWarden {
			s += 0.3
		}
		s += 0.25*tr.Brave - 0.004*float64(max(0, n.Age-40))
	case "forms":
		if n.Role == RoleWarden {
			s += 0.35
		}
		if w.activeStyle(a) != nil {
			s += 0.4
		}
		s += 0.2 * tr.Diligent
	}
	switch n.Role {
	case RoleInnkeeper, RoleCook, RolePriest:
		s -= 0.4
	}
	if n.Age > 70 {
		s -= 0.3
	}
	return s
}

var npcCraftWork = map[Role][]string{
	RoleSmith:      {"a pair of fire tongs", "a hinge worked like a vine", "a hunting knife"},
	RoleWoodcutter: {"a carved stool", "a bowl turned from burr elm", "an axe helve"},
	RoleHerbalist:  {"a basket of woven willow", "a carved salve box"},
	RoleFarmer:     {"a hay rake", "a woven straw hat", "a wooden yoke"},
	RoleBaker:      {"a carved bread board", "a plaited loaf"},
}

// npcEntry: what a villager shows, dances or plays, and their marks, from
// their real trade, training and temperament.
func (w *World) npcEntry(t *Tourney, a *Actor) (float64, string) {
	n := a.NPC
	noise := hash01(fmt.Sprintf("mark%d:%d", t.Day, a.ID))
	switch t.def().Judged {
	case "craft":
		base := 25.0
		switch n.Role {
		case RoleSmith:
			base = 65
		case RoleWoodcutter, RoleHerbalist:
			base = 50
		case RoleFarmer, RoleBaker:
			base = 40
		}
		what := "a whittled spoon"
		if l := npcCraftWork[n.Role]; len(l) > 0 {
			what = l[int(noise*float64(len(l)))%len(l)]
		}
		if n.Master != 0 && n.Craft > 0 {
			base += 20 * n.Craft // an apprentice's progress shows
		}
		return math.Min(100, base+15*n.Tr.Diligent+15*noise), what
	case "music":
		base := 20 + 20*n.Tr.Social + 15*n.Tr.Cheer
		what := "a tune on a borrowed flute"
		if n.Role == RoleBard {
			base, what = 80, "a ballad on the lute"
		}
		return math.Min(100, base+15*noise), what
	case "dance":
		best, key := 0.0, ""
		for k, v := range w.dancesOf(a) {
			if v > best || v == best && k < key {
				best, key = v, k
			}
		}
		what := "a jig of their own"
		if s := danceByKey(key); s != nil {
			what = "the " + s.Name
		}
		return math.Min(100, 15+75*best+10*noise), what
	case "forms":
		return w.formsEntry(t, a)
	}
	return 0, ""
}

// runJudged: each entrant called in turn, marked, and the best crowned.
func (w *World) runJudged(t *Tourney) {
	m := t.match()
	org := w.tOrg(t)
	if m == nil {
		if w.Clock < t.NextAt {
			return
		}
		for i, x := range t.Matches {
			if !x.Done {
				t.Cur = i + 1
				t.CalledAt, t.FightAt = w.Clock, 0
				w.callEntrant(t, x)
				return
			}
		}
		w.judgeAll(t)
		return
	}
	a := w.actorByID(m.A)
	if a == nil || w.eligible(t, a) != "" {
		w.judgedOut(t, m, "withdrew")
		return
	}
	pm, px, py := w.presentSpot(t)
	if w.archeryTurn(t, m, a) {
		return // six arrows loosed and scored
	}
	if a == w.Player {
		if w.Clock-t.CalledAt > tCallWait && t.Shots == 0 {
			if t.def().Judged == "archery" {
				w.returnBow(t, a)
			}
			w.judgedOut(t, m, "didn't answer the call")
		}
		return // your turn is played by you: show, dance, play or shoot
	}
	// a villager: walk up, then show their piece
	if t.FightAt == 0 {
		if a.Map == pm && dist(a.X, a.Y, px, py) < 2*TS {
			t.FightAt = w.Clock
			w.SetActivity(a, w.planPresent(t, a))
			return
		}
		if a.NPC.Act == nil || a.NPC.Act.Label != "going up to be judged" {
			w.callEntrant(t, m)
		}
		if w.Clock-t.CalledAt > tCallWait {
			w.judgedOut(t, m, "didn't answer the call")
		}
		return
	}
	if t.def().Judged == "archery" {
		return // scored arrow by arrow (archeryTurn)
	}
	if w.Clock-t.FightAt >= 4 {
		score, what := w.npcEntry(t, a)
		w.markEntry(t, m, a, score, what)
		if org != nil && org != a {
			org.Say(fmt.Sprintf("%s, %s: %d marks.", firstName(a.Name), what, int(score)), 4)
		}
	}
}

// callEntrant: next up.
func (w *World) callEntrant(t *Tourney, m *TMatch) {
	a := w.actorByID(m.A)
	org := w.tOrg(t)
	if a == nil {
		return
	}
	if org != nil && w.Clock-t.CalledAt < 1 {
		org.Say(fmt.Sprintf("Next: %s!", firstName(a.Name)), 3)
	}
	if a == w.Player {
		switch t.def().Judged {
		case "craft":
			w.Toast("Your turn at the Craft Fair: talk to the judge to show what you made.", 0xffe060)
		case "dance":
			w.Toast("Your turn: dance one of your dances (Actions menu, Dance) in the square.", 0xffe060)
		case "music":
			w.Toast("Your turn: take the Kettle's stage and play.", 0xffe060)
		case "archery":
			t.Shots, t.Pts = 0, 0
			w.lendBow(t, a)
			w.Toast("Your turn at the butts: stand at the line, face the butt and loose six arrows.", 0xffe060)
		case "forms":
			w.Toast("Your turn: at a training post in the yard, show your forms for the captain.", 0xffe060)
		}
		return
	}
	t.Shots, t.Pts = 0, 0
	if a.NPC == nil {
		return
	}
	if a.Seat != nil || a.Sleeping {
		w.StandUp(a)
		a.Sleeping = false
	}
	pm, px, py := w.presentSpot(t)
	act := newAct(ActFestival, "going up to be judged", goTo(pm, px, py), use(AnIdle, HNone, 30, nil))
	act.Interruptible = false
	act.Until = w.Clock + 40
	a.NPC.Act = act
	w.SetActivity(a, act)
}

// planPresent: showing the work, dancing or playing for the judge.
func (w *World) planPresent(t *Tourney, a *Actor) *Activity {
	var an Anim = AnIdle
	held := HNone
	switch t.def().Judged {
	case "music":
		an, held = AnPlay, HLute
	case "dance":
		an = AnDance
		best, key := 0.0, ""
		for k, v := range w.dancesOf(a) {
			if v > best || v == best && k < key {
				best, key = v, k
			}
		}
		if s := danceByKey(key); s != nil {
			an = s.An
		}
	case "craft":
		an, held = AnTalk, HBasket
	case "archery":
		return w.planShoot(t, a)
	case "forms":
		an, held = AnAttack, HFists
	}
	act := newAct(ActFestival, "being judged", use(an, held, 5, nil))
	act.Interruptible = false
	act.Until = w.Clock + 6
	return act
}

// markEntry: the judge's marks.
func (w *World) markEntry(t *Tourney, m *TMatch, a *Actor, score float64, what string) {
	m.Score, m.What, m.Done, m.How = score, what, true, "marked"
	t.Cur, t.FightAt = 0, 0
	t.NextAt = w.Clock + 2
	if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "being judged" {
		a.NPC.Act.Done = true
		w.SetActivity(a, nil)
	}
	// the crowd's verdict
	_, cx, cy, _ := w.venue(t)
	for _, b := range w.Actors {
		n := b.NPC
		if n == nil || b == a || b.Sleeping || b.Map != a.Map || dist(b.X, b.Y, cx, cy) > 9*TS || b.BubbleT > 0 || !w.amb().Chance(0.5) {
			continue
		}
		r := n.Rel[a.ID]
		switch {
		case r != nil && (r.Family || n.Spouse == a.ID || hasInt(n.Children, a.ID)):
			b.Say(pickAmb(w, "That's my "+kinWord(n, a)+"!", "Beautiful! Just beautiful!"), 2.5)
		case score >= 75:
			b.Say(pickAmb(w, "Bravo!", "*claps*", "Now that's skill."), 2.5)
			b.PlayAnim(AnClap, HNone, 1)
		case score < 35:
			b.Say(pickAmb(w, "Well... they tried.", "Brave of them, anyway."), 2.5)
		default:
			b.Say(pickAmb(w, "Not bad at all.", "*claps*"), 2.5)
		}
	}
}

// judgedOut: an entrant who withdrew or didn't come.
func (w *World) judgedOut(t *Tourney, m *TMatch, why string) {
	m.Done, m.How = true, why
	t.setOut(m.A, why)
	t.Cur, t.FightAt = 0, 0
	t.NextAt = w.Clock + 1
	if a := w.actorByID(m.A); a != nil && a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "going up to be judged" {
		a.NPC.Act.Done = true
	}
}

// judgeAll: the marks are read out, and the best takes it.
func (w *World) judgeAll(t *Tourney) {
	var marked []*TMatch
	for _, m := range t.Matches {
		if m.How == "marked" {
			marked = append(marked, m)
		}
	}
	if len(marked) == 0 {
		w.callOff(t, "Nobody was there to be judged.")
		return
	}
	sort.SliceStable(marked, func(i, j int) bool { return marked[i].Score > marked[j].Score })
	for i, m := range marked {
		if i > 0 {
			t.setOut(m.A, fmt.Sprintf("placed %d%s", i+1, ordinal(i+1)))
		}
		m.Win = 0
	}
	marked[0].Win = marked[0].A
	if len(marked) > 1 {
		if r := w.actorByID(marked[1].A); r != nil {
			t.Runner = r.Name
		}
	}
	// what the others make of it
	win := w.actorByID(marked[0].A)
	for _, m := range marked[1:] {
		a := w.actorByID(m.A)
		if a == nil || a.NPC == nil || win == nil {
			continue
		}
		r := a.NPC.R(win.ID)
		r.Respect = math.Min(100, r.Respect+5)
		if a.NPC.Tr.Temper > 0.75 && a.NPC.Tr.Cheer < 0.35 {
			a.Say("Hmph. Judges.", 2.5)
		} else if a.BubbleT <= 0 {
			a.Say(pickAmb(w, "Well deserved, "+firstName(win.Name)+".", "Next year, I'll have you."), 3)
		}
		if a.NPC.Low < 0.2 {
			a.NPC.Low, a.NPC.LowWhy = 0.2, "didn't place at "+t.def().What
		}
	}
	w.crownChampion(t, marked[0].A)
}

// judgedTurn: it's your turn in a contest of this kind, now.
func (w *World) judgedTurn(p *Actor, kind string) *Tourney {
	t := w.tourneyToday()
	if t == nil || t.State != 1 || t.def().Judged != kind {
		return nil
	}
	m := t.match()
	if m == nil || m.A != p.ID || m.Done {
		return nil
	}
	return t
}

// atVenue: near enough to be judged.
func (w *World) atVenue(t *Tourney, a *Actor) bool {
	m, x, y := w.presentSpot(t)
	return a.Map == m && dist(a.X, a.Y, x, y) < 5*TS
}

// craftable: something the player could have made (any recipe's product).
func craftable(id ItemID) bool {
	for _, r := range Recipes {
		if r.Out == id {
			return true
		}
	}
	return false
}

// craftMarks: an item's marks: how well it's made (your skill at that
// sort of work) and how much it took to make (its worth).
func (w *World) craftMarks(p *Actor, id ItemID) float64 {
	it := Items[id]
	skill := p.P.Skill("woodcraft")
	switch it.Cat {
	case CatWeapon, CatTool:
		skill = math.Max(skill, p.P.Skill("smithing"))
	case CatFood:
		skill = p.P.Skill("cooking")
	}
	return math.Min(100, 20+math.Min(45, float64(it.Price)*0.6)+skill*0.35)
}

// ShowCraft: your piece on the judge's table.
func (w *World) ShowCraft(id ItemID) string {
	p := w.Player
	t := w.judgedTurn(p, "craft")
	if t == nil {
		return "It isn't your turn."
	}
	if !w.atVenue(t, p) {
		return "Bring it to the judge's table."
	}
	if p.Inv.Count(id) == 0 {
		return "You don't have it any more."
	}
	score := w.craftMarks(p, id)
	w.markEntry(t, t.match(), p, score, Items[id].Name)
	return fmt.Sprintf("The judge turns your %s over in their hands, tests the joints, and marks it: %d.", strings.ToLower(Items[id].Name), int(score))
}

// ShowCraftMenu: choosing which of your things to enter.
type ShowCraftMenu struct {
	l   list
	ids []ItemID
}

func (m *ShowCraftMenu) Name() string { return "showcraft" }

func (m *ShowCraftMenu) Update(g *Game) bool {
	w := g.W
	p := w.Player
	m.ids = m.ids[:0]
	m.l.items = m.l.items[:0]
	for _, id := range sortedIDs(p.Inv.Items) {
		if p.Inv.Count(id) > 0 && craftable(id) && Items[id] != nil {
			m.ids = append(m.ids, id)
			m.l.items = append(m.l.items, fmt.Sprintf("%s (about %d marks)", Items[id].Name, int(w.craftMarks(p, id))))
		}
	}
	m.l.items = append(m.l.items, "Never mind")
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = ScreenW/2-110, 120, 220, 14, 10
	c := m.l.update(g)
	if c == -2 || c == len(m.ids) {
		return true
	}
	if c >= 0 {
		w.Toast(w.ShowCraft(m.ids[c]), 0xe0e0d0)
		return true
	}
	return false
}

func (m *ShowCraftMenu) Draw(g *Game, fb *Img) {
	panel(fb, ScreenW/2-120, 96, 240, 30+min(len(m.l.items), 10)*14)
	fb.Text(ScreenW/2-110, 104, "Show the judge something you made:", uiSel, 1)
	m.l.draw(fb, uiInk)
}

// danceForJudges: your dance, if it's your turn.
func (w *World) danceForJudges(p *Actor, key string, skill float64) string {
	t := w.judgedTurn(p, "dance")
	if t == nil || !w.atVenue(t, p) {
		return ""
	}
	s := danceByKey(key)
	if s == nil {
		return ""
	}
	hard := 0.3 // the slow, formal dances are harder to do well
	if s.Occasion == "wedding" || s.Occasion == "holy" {
		hard = 0.6
	}
	score := math.Min(100, 15+75*skill+10*hard)
	w.markEntry(t, t.match(), p, score, "the "+s.Name)
	return fmt.Sprintf(" The judge marks your %s: %d.", s.Name, int(score))
}

// playForJudges: your tune on the stage, if it's your turn.
func (w *World) playForJudges(p *Actor, score float64) string {
	t := w.judgedTurn(p, "music")
	if t == nil || !w.atVenue(t, p) {
		return ""
	}
	marks := math.Min(100, score*100)
	w.markEntry(t, t.match(), p, marks, "a tune on the "+map[bool]string{true: "lute", false: "flute"}[p.Inv.Count(ILute) > 0])
	return fmt.Sprintf(" Marta marks it: %d.", int(marks))
}

// judgedLines: the slate of marks.
func (w *World) judgedLines(t *Tourney, name func(int) string) []string {
	var out []string
	for i, m := range t.Matches {
		s := name(m.A)
		switch {
		case m.How == "marked" && (raceTourney(t) || vigilTourney(t)):
			s += ": " + m.What // a race is placed by the time, not marked
			if m.Win != 0 {
				s += " - WINNER"
			}
		case m.How == "marked":
			s += fmt.Sprintf(": %s, %d marks", m.What, int(m.Score))
			if m.Win != 0 {
				s += " - WINNER"
			}
		case m.Done:
			s += ": " + m.How
		case t.Cur == i+1:
			s += ": up now"
		default:
			s += ": waiting"
		}
		out = append(out, s)
	}
	return out
}

// judgedTalk: what the crowd says while someone's being judged.
func (w *World) judgedTalk(t *Tourney, a *Actor, why string, dm float64) {
	m := t.match()
	if m == nil || a.BubbleT > 0 || !w.amb().Chance(dm*0.04) {
		return
	}
	x := w.actorByID(m.A)
	if x == nil {
		return
	}
	fn := firstName(x.Name)
	switch t.def().Judged {
	case "craft":
		a.Say(pickAmb(w, "Look at the work in that.", "I'd pay good coin for that, "+fn+".", "The judge looks pleased."), 2.5)
	case "music":
		a.Say(pickAmb(w, "Shh! "+fn+"'s playing.", "Oh, I know this one.", "Lovely."), 2.5)
	case "dance":
		a.Say(pickAmb(w, "Light on the feet, that "+fn+"!", "Go on, "+fn+"!", "I could never do that."), 2.5)
	case "archery":
		a.Say(pickAmb(w, "Steady, "+fn+"...", "Ooh, right in the gold!", "Wide! Wind took that one.", "Hold your breath, they say."), 2.5)
	}
}
