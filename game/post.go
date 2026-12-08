package game

import (
	"fmt"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// The post. Letters come with the morning: thanks from someone you helped,
// an invitation when friends are to be wed, word from the family when
// someone you knew has died, a family recipe from a good friend, a note
// from someone who hasn't seen you in a while, a few lines from whoever
// you're courting, and the season's greeting from the village elder.
// Guilds and companies write too. Until you have a house of your own,
// Marta keeps your post behind the bar at the Kettle; once you do, it goes
// in the box by your door, whose flag is up while something's waiting.
// Gifts come tucked in with the letter. Opened letters stay in the
// journal's Letters page.

type Mail struct {
	From    string
	Subject string
	Body    string
	Sign    string `json:",omitempty"` // how it's signed off ("Hettie")
	Gift    ItemID `json:",omitempty"`
	GiftN   int    `json:",omitempty"`
	Coins   int    `json:",omitempty"`
	Recipe  ItemID `json:",omitempty"` // a family recipe it teaches
	Day     int    // delivered on this day's morning
	Opened  bool   `json:",omitempty"`
	Told    bool   `json:",omitempty"` // the player has been told it came
}

const maxPost = 60

// familyRecipes: dishes no shop sells. A good friend in the trade may write
// one down for you; until then the station doesn't offer it.
var familyRecipes = map[ItemID]Role{
	ISweetPlait: RoleBaker, IHerbBread: RoleHerbalist, ISmokedEel: RoleFisher, IPottage: RoleInnkeeper,
	IHarvestBake: RoleFarmer, IBramblePudding: RoleElder, IChowder: RoleCook,
}

// recipeLetters: how each trade writes its recipe down. %s is the method.
var recipeLetters = map[Role]string{
	RoleBaker:     "You're at my counter so often you may as well learn to bake one thing properly. This is my mother's sweet plait. %s Knock it back once and plait it while it's warm. Don't tell a soul it's that easy.",
	RoleHerbalist: "You asked once what I put in the bread I bring to the sick. Here it is. %s The herbs settle a stomach, and the garlic does the rest. Bake it for anyone who's poorly.",
	RoleFisher:    "Eel. %s Low smoke, all afternoon. Don't hurry it. That's all.",
	RoleInnkeeper: "Since you eat at the Kettle more than some of my lodgers, here's the pottage everyone asks about. %s It's peasant food and proud of it. Don't you dare sell it on the square.",
	RoleFarmer:    "The wife's harvest bake, the one we have on the last day of reaping. %s Use what's in season; it forgives you.",
	RoleElder:     "My grandmother's bramble pudding, and her grandmother's before that. %s Pick the berries yourself; bought ones never taste right. Now it's yours to pass on.",
	RoleCook:      "Aunt Marta says I'm n-not to give away kitchen secrets, but this one's mine. Fisher's chowder. %s Stir it the whole time or the milk catches.",
}

func init() {
	def := func(id ItemID, name string, price int, food float64, desc string) {
		d := &ItemDef{Name: name, Cat: CatFood, Price: price, Desc: desc}
		d.Food = food
		Items[id] = d
	}
	def(ISweetPlait, "Sweet plait", 14, 40, "A braided loaf glazed with honey. A baker's family recipe.")
	def(IHerbBread, "Herb bread", 10, 36, "Bread baked with silverleaf and wild garlic, the kind brought to the sick.")
	def(ISmokedEel, "Smoked eel", 16, 34, "Eel smoked slow over a low fire. Rich and salty.")
	def(IPottage, "Kettle pottage", 12, 50, "Cabbage, carrot and wheat, simmered thick. Peasant food and proud of it.")
	def(IHarvestBake, "Harvest bake", 18, 60, "Garden vegetables baked in egg. Made on the last day of reaping.")
	def(IBramblePudding, "Bramble pudding", 20, 55, "A steamed pudding dark with wild berries. An old family recipe.")
	def(IChowder, "Fisher's chowder", 18, 58, "Fish and carrot in milk. Pip's own.")
	finishItems(ISweetPlait, IHerbBread, ISmokedEel, IPottage, IHarvestBake, IBramblePudding, IChowder)
	Recipes = append(Recipes,
		Recipe{ISweetPlait, 2, StOven, map[ItemID]int{IFlour: 1, IEgg: 1, IHoney: 1}, 2},
		Recipe{IHerbBread, 2, StOven, map[ItemID]int{IFlour: 1, IHerb: 1, IRamsons: 1}, 1},
		Recipe{ISmokedEel, 2, StStove, map[ItemID]int{IEel: 1, IFirewood: 1}, 1},
		Recipe{IPottage, 2, StStove, map[ItemID]int{ICabbage: 1, ICarrot: 1, IWheat: 1}, 1},
		Recipe{IHarvestBake, 1, StOven, map[ItemID]int{ICarrot: 1, ICabbage: 1, IEgg: 1}, 2},
		Recipe{IBramblePudding, 1, StOven, map[ItemID]int{IBerries: 2, IFlour: 1, IMilk: 1}, 2},
		Recipe{IChowder, 2, StStove, map[ItemID]int{IFish: 1, IMilk: 1, ICarrot: 1}, 2},
	)
}

func paintPostIcon(m *Img, id ItemID) bool {
	switch id {
	case ISweetPlait:
		for i := 0; i < 3; i++ {
			m.FillEllipse(2+i*4, 6+i%2, 6, 6, e.Hex(0xc8883a))
			m.FillEllipse(3+i*4, 7+i%2, 3, 2, e.Hex(0xf0c070))
		}
	case IHerbBread:
		m.FillEllipse(2, 5, 12, 8, e.Hex(0xb88a4a))
		m.FillEllipse(4, 6, 8, 3, e.Hex(0xe0b878))
		m.Set(6, 9, e.Hex(0x5a9a3a))
		m.Set(9, 8, e.Hex(0x5a9a3a))
		m.Set(11, 10, e.Hex(0x5a9a3a))
	case ISmokedEel:
		m.Line(2, 11, 13, 5, e.Hex(0x6a4020))
		m.Line(2, 12, 13, 6, e.Hex(0x8a5a30))
		m.Line(3, 12, 13, 7, e.Hex(0x6a4020))
		m.Set(13, 5, e.Hex(0x3a2010))
	case IPottage, IChowder:
		bowl, top := e.Hex(0x7a5a3a), e.Hex(0xa8b048)
		if id == IChowder {
			top = e.Hex(0xece0c0)
		}
		m.FillEllipse(1, 7, 14, 8, bowl)
		m.FillEllipse(2, 5, 12, 5, top)
		m.Set(6, 6, e.Hex(0xe87a2a))
		m.Set(10, 7, e.Hex(0xe87a2a))
	case IHarvestBake:
		m.FillRect(1, 6, 14, 8, e.Hex(0x8a5a3a))
		m.FillRect(2, 6, 12, 5, e.Hex(0xe8c050))
		m.Set(5, 8, e.Hex(0xe87a2a))
		m.Set(9, 7, e.Hex(0x6aa040))
		m.Set(11, 9, e.Hex(0xe87a2a))
	case IBramblePudding:
		m.FillEllipse(2, 4, 12, 10, e.Hex(0x4a1a3a))
		m.FillEllipse(4, 5, 6, 3, e.Hex(0x7a3a5a))
		m.FillRect(2, 12, 12, 2, e.Hex(0xf0e8dc))
	default:
		return false
	}
	return true
}

// knowsRecipe: a family recipe needs teaching; everything else is common
// knowledge.
func (w *World) knowsRecipe(id ItemID) bool {
	if id >= InvSlot0 {
		return w.knowsInventedRecipe(id)
	}
	if _, ok := familyRecipes[id]; !ok {
		return true
	}
	p := w.Player
	return p != nil && p.P != nil && p.P.PostOnce["recipe:"+Items[id].Name] < 0
}

// postOnce: when something was last sent (0 never). Recipes are stored as
// -1 once learnt.
func (w *World) postOnce(k string) int {
	pd := w.Player.P
	if pd.PostOnce == nil {
		pd.PostOnce = map[string]int{}
	}
	return pd.PostOnce[k]
}

// postLongAgo: never sent, or not for at least this many days.
func (w *World) postLongAgo(k string, days int) bool {
	last := w.postOnce(k)
	return last == 0 || last-1 < w.dayIndex()-days // stored as day+1
}

func (w *World) markPost(k string, v int) {
	w.postOnce(k)
	w.Player.P.PostOnce[k] = v
}

// sendLetter puts a letter in the post. One dated today or earlier is
// waiting right away (sent round by hand).
func (w *World) sendLetter(m Mail) {
	p := w.Player
	if p == nil || p.P == nil || p.P.Dead {
		return
	}
	pd := p.P
	pd.Post = append(pd.Post, m)
	if len(pd.Post) > maxPost {
		for i, old := range pd.Post {
			if old.Opened {
				pd.Post = append(pd.Post[:i], pd.Post[i+1:]...)
				break
			}
		}
	}
	if m.Day <= w.dayIndex() {
		w.announcePost()
	}
}

// letterNote: a letter whose news can't wait (a guild, a company). It's
// read on the spot and filed.
func (w *World) letterNote(from, body string, col uint32) {
	w.Toast("A letter from "+from+": "+body, col)
	if p := w.Player; p != nil && p.P != nil {
		p.P.Post = append(p.P.Post, Mail{From: from, Subject: "News", Body: body, Day: w.dayIndex(), Opened: true, Told: true})
	}
}

// postWaiting: delivered letters not yet opened, newest first.
func (w *World) postWaiting() []int {
	var out []int
	p := w.Player
	if p == nil || p.P == nil {
		return nil
	}
	for i := len(p.P.Post) - 1; i >= 0; i-- {
		if m := p.P.Post[i]; !m.Opened && m.Day <= w.dayIndex() {
			out = append(out, i)
		}
	}
	return out
}

// postWhere: where the post waits for you.
func (w *World) postWhere() string {
	if w.playerHouse() != nil {
		return "in the box by your door"
	}
	return "with Marta at the Kettle"
}

// announcePost tells the player about letters they haven't heard of.
func (w *World) announcePost() {
	pd := w.Player.P
	var from []string
	for i := range pd.Post {
		m := &pd.Post[i]
		if m.Told || m.Opened || m.Day > w.dayIndex() {
			continue
		}
		m.Told = true
		from = append(from, m.Sign)
	}
	w.refreshMailbox()
	if len(from) == 0 {
		return
	}
	what := "A letter from " + from[0] + " is waiting "
	if len(from) > 1 {
		what = fmt.Sprintf("%d letters are waiting ", len(from))
	}
	w.Toast(what+w.postWhere()+".", 0xf0e0b0)
	w.Sound("ui2", nil)
}

// openLetter reads a letter and takes whatever came with it.
func (w *World) openLetter(i int) string {
	p := w.Player
	pd := p.P
	if i < 0 || i >= len(pd.Post) {
		return ""
	}
	m := &pd.Post[i]
	if m.Opened {
		return ""
	}
	m.Opened, m.Told = true, true
	var got []string
	if m.Gift != INone && m.GiftN > 0 {
		p.Inv.Add(m.Gift, m.GiftN)
		got = append(got, itemCount(m.Gift, m.GiftN))
	}
	if m.Coins > 0 {
		p.Coins += m.Coins
		got = append(got, fmt.Sprintf("%d gold", m.Coins))
	}
	if m.Recipe != INone {
		w.markPost("recipe:"+Items[m.Recipe].Name, -1)
		got = append(got, "a recipe for "+strings.ToLower(Items[m.Recipe].Name))
	}
	w.refreshMailbox()
	if len(got) == 0 {
		return ""
	}
	return "Tucked inside: " + strings.Join(got, " and ") + "."
}

// enclosed describes what's in a letter, for the reading pane.
func (m Mail) enclosed() []string {
	var out []string
	if m.Gift != INone && m.GiftN > 0 {
		out = append(out, "Enclosed: "+itemCount(m.Gift, m.GiftN))
	}
	if m.Coins > 0 {
		out = append(out, fmt.Sprintf("Enclosed: %d gold", m.Coins))
	}
	if m.Recipe != INone {
		for _, r := range Recipes {
			if r.Out == m.Recipe {
				out = append(out, fmt.Sprintf("Recipe: %s (%s)", Items[r.Out].Name, StationNames[r.Station]))
			}
		}
	}
	return out
}

// ---- who writes, and when -------------------------------------------------

// thanksGift: what a grateful villager tucks into a thank-you note.
func thanksGift(r Role) (ItemID, int) {
	switch r {
	case RoleBaker:
		return IBread, 2
	case RoleInnkeeper, RoleCook:
		return IStew, 1
	case RoleHerbalist:
		return IPotion, 1
	case RoleFarmer:
		return IApple, 3
	case RoleFisher:
		return IFish, 2
	case RoleElder:
		return IPie, 1
	case RoleWoodcutter:
		return IFirewood, 4
	case RoleWarden, RolePriest:
		return IBandage, 2
	case RoleSmith:
		return IIronIngot, 1
	case RoleChild:
		return IFlowers, 1
	}
	return INone, 0
}

func (w *World) mailFrom(a *Actor, subject, body string) Mail {
	return Mail{From: a.Name, Sign: firstName(a.Name), Subject: subject, Body: body, Day: w.dayIndex() + 1}
}

// helpedWith: how a request is remembered in a thank-you note.
var helpedWith = map[string]string{
	"ore": "the iron ore", "flour": "the flour", "wolves": "those wolves", "grave": "Harl's grave",
	"timber": "the timber", "fish": "the trout", "crystal": "the crystal",
}

func questHelp(q *Quest) string {
	if i := strings.LastIndex(q.ID, "|"); i >= 0 {
		if s := helpedWith[q.ID[i+1:]]; s != "" {
			return s
		}
	}
	return "what you did for me"
}

// thankYouLetter: the morning after you help someone, a note.
func (w *World) thankYouLetter(a *Actor, what string) {
	if a == nil || a.NPC == nil || w.Player == nil {
		return
	}
	n := a.NPC
	body := pickAmb(w,
		"I wanted to say properly how grateful I am for your help with "+what+". It meant more than I said at the time.",
		"Thank you again for "+what+". I've told everyone who'll listen. You're welcome at my door any time.",
		"A short note to say thank you for "+what+". Not many would have bothered.")
	if n.Role == RoleChild {
		body = "Thank you for helping with " + what + ". You are the best. I drew you on the back but Mum says it looks like a potato. It is you."
	}
	m := w.mailFrom(a, "Thank you", body)
	if n.R(w.Player.ID).Aff >= 0 {
		m.Gift, m.GiftN = thanksGift(n.Role)
		if m.Gift != INone {
			m.Gift = w.notHated(a, m.Gift)
		}
		if m.Gift == INone && n.Role == RoleMerchant {
			m.Coins = 8
		}
	}
	w.sendLetter(m)
}

// weddingInvite: friends of the couple hear first, by hand.
func (w *World) weddingInvite(a, b *Actor) {
	p := w.Player
	if p == nil || p.P == nil {
		return
	}
	var host *Actor
	best := 24.0
	for _, x := range []*Actor{a, b} {
		if x.NPC != nil && x.NPC.R(p.ID).Aff > best {
			host, best = x, x.NPC.R(p.ID).Aff
		}
	}
	if host == nil {
		return
	}
	other := b
	if host == b {
		other = a
	}
	m := w.mailFrom(host, "An invitation", fmt.Sprintf("%s and I are to be married tomorrow at eleven, at the Chapel of the Dawn. It wouldn't feel right without you there. Wear something clean!", firstName(other.Name)))
	m.Day = w.dayIndex()
	w.sendLetter(m)
}

// funeralWord: the family lets you know.
func (w *World) funeralWord(t *Actor) {
	p := w.Player
	if p == nil || p.P == nil || t.NPC == nil {
		return
	}
	r := t.NPC.Rel[p.ID]
	if r == nil || r.Fam < 20 && r.Aff < 20 {
		return
	}
	var kin *Actor
	if s := w.actorByID(t.NPC.Spouse); s != nil && s.NPC != nil && !s.NPC.Dead && !s.Removed {
		kin = s
	} else {
		for _, o := range w.Actors {
			if o.NPC != nil && o != t && !o.NPC.Dead && !o.Removed && o.Kind == KNPC && o.NPC.Role != RoleChild {
				if rr := o.NPC.Rel[t.ID]; rr != nil && rr.Family {
					kin = o
					break
				}
			}
		}
	}
	fond := "They spoke well of you."
	if r.Aff >= 40 {
		fond = "They were fond of you, you know. They said so more than once."
	}
	body := fmt.Sprintf("I'm sorry to be the one to tell you that %s has died. We lay them to rest tomorrow at three, in the chapel yard. %s Come if you can.", t.Name, fond)
	m := Mail{From: "the family of " + t.Name, Sign: "The family", Subject: "Sad news", Body: body, Day: w.dayIndex()}
	if kin != nil {
		m.From, m.Sign = kin.Name, firstName(kin.Name)
	}
	w.sendLetter(m)
}

// caseThanks: the victim of a theft you solved writes.
func (w *World) caseThanks(cs *Case) {
	v := w.actorByID(cs.Victim)
	if v == nil || v.NPC == nil || v.NPC.Dead {
		return
	}
	m := w.mailFrom(v, "The theft", "The Wardens told me it was you who got to the bottom of things. I can sleep again. Please take this, and don't argue.")
	m.Gift, m.GiftN = thanksGift(v.NPC.Role)
	if m.Gift != INone {
		m.Gift = w.notHated(v, m.Gift)
	}
	if m.Gift == INone {
		m.Coins = 6
	}
	w.sendLetter(m)
}

// postMorning: the day's letters, written overnight and delivered at
// eight. Reads the ambient generator so the rest of the world is
// unaffected.
func (w *World) postMorning() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Dead || p.Name == "" {
		return
	}
	w.ensureMailbox()
	w.taxDay()
	w.servicesDay()
	today := w.dayIndex()
	rng := w.amb()
	// the season's greeting from the elder (or the priest)
	if w.SeasonDay() == 1 {
		key := fmt.Sprintf("season:%d", w.Year()*4+w.Season())
		if w.postOnce(key) == 0 {
			if from := w.villageVoice(); from != nil {
				w.markPost(key, today)
				s := w.Season()
				fest := FestivalNames[s]
				line := fmt.Sprintf("%s is on the fifth, in the square", capFirst(fest))
				if contestNames[s] != "" {
					line += ", with the " + contestNames[s] + " as ever"
				}
				m := w.mailFrom(from, MonthNames[s]+" again", fmt.Sprintf("%s has come round again. %s. Do come; it isn't the same without new faces.", MonthNames[s], line))
				m.Day = today
				w.sendLetter(m)
			}
		}
	}
	people := w.Actors
	var recipe, miss []*Actor
	var court *Actor
	for _, a := range people {
		n := a.NPC
		if n == nil || a.Removed || n.Dead || a.Kind != KNPC || n.Away != "" {
			continue
		}
		r := n.Rel[p.ID]
		if r == nil {
			continue
		}
		if r.Aff >= 50 && r.Fam >= 30 && w.recipeFor(n.Role) != INone {
			recipe = append(recipe, a)
		}
		if last := n.Greeted[-p.ID]; r.Aff >= 45 && last > 0 && w.Clock-last > 7*1440 && w.postLongAgo("miss:"+a.Name, 20) && n.Role != RoleChild {
			miss = append(miss, a)
		}
		if p.P.Courting == a.ID && r.Romance == RomCourting {
			court = a
		}
	}
	sort.Slice(recipe, func(i, j int) bool { return recipe[i].ID < recipe[j].ID })
	sort.Slice(miss, func(i, j int) bool { return miss[i].ID < miss[j].ID })
	switch {
	case len(recipe) > 0 && rng.Chance(0.3):
		a := recipe[rng.Intn(len(recipe))]
		w.recipeLetter(a)
	case len(miss) > 0 && rng.Chance(0.25):
		a := miss[rng.Intn(len(miss))]
		w.markPost("miss:"+a.Name, w.today1())
		place := "about the village"
		if b := a.NPC.Work; b != nil {
			place = "at " + b.Display()
		}
		m := w.mailFrom(a, "Where've you got to?", pickAmb(w,
			"I haven't seen you "+place+" in an age. I hope you're keeping well. Come by when you can; I've news.",
			"It's been quiet without you "+place+". Don't be a stranger.",
			"Someone said they'd seen you on the road and I realised I hadn't in over a week. Come and tell me everything."))
		m.Day = today
		w.sendLetter(m)
	case court != nil && w.postLongAgo("court", 6) && rng.Chance(0.35):
		w.markPost("court", w.today1())
		m := w.mailFrom(court, "A few lines", pickAmb(w,
			"I keep meaning to say this to your face and losing my nerve, so here it is in ink: I think of you more than is sensible.",
			"I walked past where we talked last and found I was smiling at nothing. People must think I've gone soft.",
			"Come and find me when you have an hour. Any hour. I'll make time."))
		m.Day = today
		w.sendLetter(m)
	}
	w.announcePost()
}

// villageVoice: who writes to everyone at the turn of the season.
func (w *World) villageVoice() *Actor {
	if w.Pol != nil {
		if a := w.actorByID(w.Pol.Elder); a != nil && a.NPC != nil && !a.NPC.Dead && !a.Removed {
			return a // whoever the moot chose
		}
	}
	var priest *Actor
	for _, a := range w.Actors {
		if a.NPC == nil || a.Removed || a.NPC.Dead || a.Kind != KNPC {
			continue
		}
		if a.NPC.Role == RoleElder {
			return a
		}
		if a.NPC.Role == RolePriest && priest == nil {
			priest = a
		}
	}
	return priest
}

// recipeFor: the family recipe someone in this trade could still send
// (checked in item order, so the same world always writes the same letters).
func (w *World) recipeFor(r Role) ItemID {
	for id := ItemID(1); id < NumItems; id++ {
		if role, ok := familyRecipes[id]; ok && role == r && w.postOnce("recipe:"+Items[id].Name) == 0 {
			return id
		}
	}
	return INone
}

// recipeLetter: a friend writes down a family recipe.
func (w *World) recipeLetter(a *Actor) {
	id := w.recipeFor(a.NPC.Role)
	if id == INone {
		return
	}
	var method string
	for _, r := range Recipes {
		if r.Out == id {
			ids := make([]ItemID, 0, len(r.In))
			for in := range r.In {
				ids = append(ids, in)
			}
			sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
			var parts []string
			for _, in := range ids {
				parts = append(parts, itemCount(in, r.In[in]))
			}
			method = capFirst(strings.Join(parts, ", ")) + ", and the " + StationNames[r.Station] + "."
		}
	}
	w.markPost("recipe:"+Items[id].Name, w.dayIndex())
	m := w.mailFrom(a, Items[id].Name, fmt.Sprintf(recipeLetters[a.NPC.Role], method))
	m.Day, m.Recipe = w.dayIndex(), id
	w.sendLetter(m)
}

// ---- the mailbox ----------------------------------------------------------

// playerHouse: the house the player lives in, if any.
func (w *World) playerHouse() *Building {
	p := w.Player
	if p == nil {
		return nil
	}
	if b := w.homeOfSpouse(p); b != nil {
		return b
	}
	for _, b := range w.Buildings {
		if b.Owner == p && (b.Kind == BHouse || b.Kind == BCabin || b.Kind == BFarmhouse) && len(b.Doors) > 0 {
			return b
		}
	}
	return nil
}

func (w *World) mailbox() *Object {
	for _, m := range w.Maps {
		for _, o := range m.Objects {
			if o.Kind == OMailbox && !o.Hidden {
				return o
			}
		}
	}
	return nil
}

var mailboxArt [2]*Art

// boxBy: the box stands by this house's door.
func (w *World) boxBy(box *Object, b *Building) bool {
	ox, oy := b.Outside()
	d := box.TX - ox
	return box.Map == b.Map && box.TY == oy && d >= -2 && d <= 2
}

// ensureMailbox puts a post box by the door of the player's house (and
// takes away one by a house they've left).
func (w *World) ensureMailbox() {
	b := w.playerHouse()
	box := w.mailbox()
	if box != nil && (b == nil || !w.boxBy(box, b)) {
		w.RemoveObject(box)
		box = nil
	}
	if b == nil || box != nil {
		w.refreshMailbox()
		return
	}
	ox, oy := b.Outside()
	for _, dx := range []int{1, -1, 2, -2} {
		tx := ox + dx
		if b.Map.In(tx, oy) && b.Map.Walkable(tx, oy) && !w.objAt(b.Map, tx, oy) {
			box = w.put(b.Map, OMailbox, tx, oy, 0, 0, nil)
			box.Name = "Post box"
			break
		}
	}
	w.refreshMailbox()
}

// refreshMailbox raises the flag while letters wait.
func (w *World) refreshMailbox() {
	box := w.mailbox()
	if box == nil {
		return
	}
	i := 0
	if len(w.postWaiting()) > 0 {
		i = 1
	}
	if mailboxArt[i] == nil {
		mailboxArt[i] = nativeArt(3, 13, paintMailboxN(i == 1))
	}
	box.Art = mailboxArt[i]
}

// PaintMailbox: a wooden box on a post, its little red flag up or down.
func PaintMailbox(flag bool) *Img {
	m := e.NewImage(16, 28)
	wood, dark := e.Hex(0x8a5a32), e.Hex(0x5a3a22)
	shadedRect(m, 6, 12, 3, 15, wood)
	shadedRect(m, 1, 3, 12, 10, e.Hex(0x6a7a5a))
	m.FillRect(2, 2, 10, 2, e.Hex(0x7a8a6a))
	m.FillRect(3, 6, 6, 4, e.Hex(0x3a3a2a))
	m.HLine(3, 8, 6, dark)
	if flag {
		m.FillRect(13, 1, 1, 8, dark)
		m.FillRect(14, 1, 2, 3, e.Hex(0xd04838))
	} else {
		m.FillRect(13, 8, 1, 4, dark)
		m.FillRect(13, 11, 3, 1, e.Hex(0xa03828))
	}
	m.Outline(cOutline)
	return m
}

// ---- reading --------------------------------------------------------------

// LetterMenu shows the letters that have come, newest first, the unopened
// ones starred. Opening one takes what's inside.
type LetterMenu struct {
	l    list
	idx  []int
	note string
	open int
}

func (m *LetterMenu) Name() string { return "letters" }

func (m *LetterMenu) rows(w *World) {
	pd := w.Player.P
	m.idx = m.idx[:0]
	for i := len(pd.Post) - 1; i >= 0 && len(m.idx) < 40; i-- {
		if pd.Post[i].Day <= w.dayIndex() {
			m.idx = append(m.idx, i)
		}
	}
	m.l.items = m.l.items[:0]
	for _, i := range m.idx {
		lm := pd.Post[i]
		lbl := lm.Sign + ": " + lm.Subject
		if !lm.Opened {
			lbl = "* " + lbl
		}
		if len(lbl) > 26 {
			lbl = lbl[:24] + ".."
		}
		m.l.items = append(m.l.items, lbl)
	}
}

func (m *LetterMenu) Update(g *Game) bool {
	w := g.W
	if g.In.Pressed(e.ARight) || g.In.MouseClicked(0) && mouseIn(g, 440, 308, 128, 16) {
		g.In.Consume(e.ARight)
		g.In.ConsumeMouse(0)
		g.UI.close(m)
		g.UI.open(&WriteMenu{})
		return false
	}
	m.rows(w)
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = 80, 82, 160, 13, 17
	c := m.l.update(g)
	if c == -2 || len(m.idx) == 0 && (g.In.Pressed(e.AConfirm) || g.In.Pressed(e.AInteract)) {
		g.In.Consume(e.AConfirm)
		g.In.Consume(e.AInteract)
		return true
	}
	if g.In.Pressed(e.AInteract) {
		g.In.Consume(e.AInteract)
		c = m.l.sel
	}
	if c >= 0 && c < len(m.idx) {
		i := m.idx[c]
		if !w.Player.P.Post[i].Opened {
			m.note = w.openLetter(i)
			m.open = i
			w.Sound("ui2", nil)
		}
	}
	return false
}

func (m *LetterMenu) Draw(g *Game, fb *Img) {
	w := g.W
	pd := w.Player.P
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 60, 30, 520, 300)
	header(fb, 76, 38, "Letters")
	fb.FillRect(440, 308, 128, 16, uiGold)
	fb.RectLine(440, 308, 128, 16, uiDark)
	fb.TextCentered(504, 312, "Write a letter >", uiInk, 1)
	if len(m.idx) == 0 {
		fb.Text(80, 82, "No letters yet.", uiInk2, 1)
		return
	}
	m.l.draw(fb, uiInk)
	if m.l.sel >= len(m.idx) {
		return
	}
	lm := pd.Post[m.idx[m.l.sel]]
	x, y := 252, 70
	if !lm.Opened {
		// a sealed envelope
		fb.FillRect(x+60, y+60, 180, 110, uiPaperP)
		fb.RectLine(x+60, y+60, 180, 110, e.Hex(0x9a8060))
		fb.Line(x+60, y+60, x+150, y+120, e.Hex(0xb8a080))
		fb.Line(x+239, y+60, x+150, y+120, e.Hex(0xb8a080))
		fb.FillEllipse(x+143, y+113, 14, 14, e.Hex(0x9a2a2a))
		fb.TextCentered(x+150, y+180, "From "+lm.From, uiInk, 1)
		fb.TextCentered(x+150, y+194, "Enter or E to open", uiInk2, 1)
		return
	}
	drawLetterPage(fb, x, y, w, lm, firstName(w.Player.Name))
	if m.note != "" && m.open == m.idx[m.l.sel] {
		for i, l := range e.Wrap(m.note, 350) {
			fb.Text(80, 300+i*10, l, uiSel, 1)
		}
	}
}

// drawLetterPage: a letter on paper, shared with the journal.
func drawLetterPage(fb *Img, x, y int, w *World, lm Mail, to string) {
	fb.FillRect(x, y, 310, 222, uiPaperP)
	fb.RectLine(x, y, 310, 222, e.Hex(0x9a8060))
	fb.Text(x+10, y+8, lm.Subject, uiSelP, 1)
	fb.Text(x+10, y+24, "Dear "+to+",", uiInkP, 1)
	yy := y + 38
	for _, l := range e.Wrap(lm.Body, 288) {
		fb.Text(x+10, yy, l, uiInkP, 1)
		yy += 10
	}
	yy += 6
	sign := lm.Sign
	if sign == "" {
		sign = lm.From
	}
	fb.Text(x+180, yy, "- "+sign, uiInkP, 1)
	yy += 16
	for _, l := range lm.enclosed() {
		fb.Text(x+10, yy, l, uiInk2P, 1)
		yy += 10
	}
}
