package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Family time (BIRTH §103, §104, §112, §114, §180-186). A childhood is
// lived, not waited out:
//
//   - Toys: a rag doll, a spinning top, a woven ball and a little cart
//     (and the carved wooden animals friends already whittle). They're
//     made by hand or at a bench, bought from Oswin, given, or inherited
//     with a house's things. Nothing hands every home a set.
//   - A parent with time on their hands now and then offers the child
//     something: catch, a story, a song, a look at an animal close by, a
//     game, drawing in the dirt, a walk round the garden, or their
//     letters. The child says yes (talking to them) or lets it pass.
//     Saying yes is twenty minutes of the parent's own day, spent beside
//     the child, and leaves both with a memory. A baby, who can't answer,
//     is sung or told stories to in arms, and hears the words.
//   - Your own birthday comes round on the calendar. The family marks it
//     as they can: a parent with coin buys a toy from Oswin's shelf (or
//     gives one of their own), there's honey or a pie if the larder has
//     one, and the children you play with wish you well. Age changes
//     whether or not anyone remembers.
//   - Bedtime: a parent putting a little one down sings, tells a story or
//     just says goodnight, each household in its own way.
//   - What you remember of growing up is kept, from about three on; of
//     the years before, only a feeling stays.

// ChildMemory: something remembered from childhood.
type ChildMemory struct {
	Day      int     `json:"d"`
	Who      int     `json:"w,omitempty"`
	Text     string  `json:"t"`
	Faint    bool    `json:"f,omitempty"` // from before about three: only a feeling of it
	Map      string  `json:"m,omitempty"` // where it happened
	X        float64 `json:"x,omitempty"`
	Y        float64 `json:"y,omitempty"`
	Recalled bool    `json:"r,omitempty"` // come back to as a grown-up
}

// FamilyOffer: what a parent has offered to do with the child.
type FamilyOffer struct {
	From  int
	Kind  string
	Until float64 // absolute minute it lapses
}

var toyKinds = []ItemID{IRagDoll, ISpinTop, IToyBall, IToyCart}

func init() {
	Items[IRagDoll] = &ItemDef{Name: "Rag doll", Cat: CatMisc, Price: 6, Desc: "A doll sewn from cloth scraps, with wool hair and stitched eyes. A child's to love."}
	Items[ISpinTop] = &ItemDef{Name: "Spinning top", Cat: CatMisc, Price: 3, Desc: "A turned wooden top and a whipping string. Set it going on a flat floor."}
	Items[IToyBall] = &ItemDef{Name: "Woven ball", Cat: CatMisc, Price: 2, Desc: "A ball of plaited reeds round a wool core. Light, and it bounces a little."}
	Items[IToyCart] = &ItemDef{Name: "Little cart", Cat: CatMisc, Price: 5, Desc: "A wooden cart a hand long, with wheels that turn, on a string to pull."}
	Recipes = append(Recipes,
		Recipe{IRagDoll, 1, StBench, map[ItemID]int{ICloth: 1, ICord: 1}, 1},
		Recipe{ISpinTop, 1, StBench, map[ItemID]int{IWood: 1}, 1},
		Recipe{IToyBall, 1, StBench, map[ItemID]int{IReed: 3}, 1},
		Recipe{IToyCart, 1, StBench, map[ItemID]int{IWood: 2}, 1},
	)
}

// paintToyIcon: the toys' icons.
func paintToyIcon(m *Img, id ItemID) {
	switch id {
	case IRagDoll:
		m.FillCircle(8, 4, 3, e.Hex(0xe8c8a0))
		m.FillRect(6, 1, 5, 2, e.Hex(0xb06a3a))
		m.FillRect(5, 7, 7, 6, e.Hex(0xc05a6a))
		m.FillRect(3, 8, 2, 4, e.Hex(0xc05a6a))
		m.FillRect(12, 8, 2, 4, e.Hex(0xc05a6a))
		m.FillRect(6, 13, 2, 2, e.Hex(0x8a5a3a))
		m.FillRect(9, 13, 2, 2, e.Hex(0x8a5a3a))
		m.Set(7, 4, e.Hex(0x3a2a20))
		m.Set(9, 4, e.Hex(0x3a2a20))
	case ISpinTop:
		m.FillEllipse(3, 5, 10, 5, e.Hex(0xb07a44))
		m.FillRect(4, 7, 8, 1, e.Hex(0xd04a3a))
		m.Line(8, 10, 8, 14, e.Hex(0x6a4428))
		m.FillRect(7, 2, 2, 3, e.Hex(0x6a4428))
	case IToyBall:
		m.FillCircle(8, 8, 5, e.Hex(0xc8a860))
		m.Line(4, 6, 12, 10, e.Hex(0x8a7038))
		m.Line(4, 10, 12, 6, e.Hex(0x8a7038))
		m.Line(8, 3, 8, 13, e.Hex(0x8a7038))
	case IToyCart:
		m.FillRect(3, 6, 10, 4, e.Hex(0xb07a44))
		m.FillRect(3, 6, 10, 1, e.Hex(0xd09a5a))
		m.FillCircle(5, 11, 2, e.Hex(0x5a3a22))
		m.FillCircle(11, 11, 2, e.Hex(0x5a3a22))
		m.Line(13, 8, 15, 5, e.Hex(0xd8c8a0))
	}
	m.Outline(cOutline)
}

func isToy(id ItemID) bool {
	return id == ICarving || id == IRagDoll || id == ISpinTop || id == IToyBall || id == IToyCart
}

// toysInStore: Oswin keeps a few toys on a shelf (an older world's store
// takes them on the first day it's seen).
func (w *World) toysInStore() {
	b := w.BuildingByKind(BStore)
	if b == nil || b.StockTarget == nil {
		return
	}
	for _, id := range toyKinds {
		if _, ok := b.StockTarget[id]; !ok {
			b.StockTarget[id] = 1
			b.Stock[id] = 1
		}
	}
}

// PlayWithToy: a while with a toy. Fun, a little of what it's for, and a
// memory the first time.
func (w *World) PlayWithToy(a *Actor, id ItemID) string {
	if a.P == nil {
		return ""
	}
	if bornInWorld(a) && !w.can(a, CapHold) {
		return "Your hands won't hold it yet."
	}
	w.cheer(a, 18)
	w.hobby("play", 0.4)
	what := map[ItemID]string{
		IRagDoll: "You tuck the doll into a corner and tell it about your day.",
		ISpinTop: "You wind the string and pull. The top hums across the floor and wobbles over.",
		IToyBall: "You throw the ball up and catch it, mostly.",
		IToyCart: "You pull the little cart along behind you, its wheels clicking.",
		ICarving: "You walk the wooden animal along the edge of things, making its noises.",
	}[id]
	if !w.isMinor(a) {
		what = map[ItemID]string{
			IRagDoll: "You turn the doll over in your hands. Someone sewed it with care.",
			ISpinTop: "You give the top a whirl. It still hums.",
			IToyBall: "You toss the ball from hand to hand.",
			IToyCart: "You run the little cart along the table.",
			ICarving: "You turn the carving in your fingers.",
		}[id]
	}
	key := fmt.Sprintf("toy:%d", id)
	d := w.devOf(a)
	if d.Seen == nil {
		d.Seen = map[string]int{}
	}
	if _, ok := d.Seen[key]; !ok && w.isMinor(a) {
		d.Seen[key] = w.dayIndex()
		w.rememberChildhood(a, 0, "played with my "+lowerFirst(Items[id].Name))
	}
	return what
}

// rememberChildhood: something kept from growing up. Before about three,
// only a feeling of it stays.
func (w *World) rememberChildhood(a *Actor, who int, text string) {
	if a.P == nil || !bornInWorld(a) {
		return
	}
	d := w.devOf(a)
	m := ChildMemory{Day: w.dayIndex(), Who: who, Text: text, Faint: w.ageYears(a) < 3*growScale(a)}
	if a.Map != nil && a.Map.ID != "" {
		m.Map, m.X, m.Y = a.Map.ID, a.X, a.Y
	}
	d.Memories = append(d.Memories, m)
	if len(d.Memories) > 200 {
		d.Memories = d.Memories[len(d.Memories)-200:]
	}
}

// childhoodMemories: as you'd tell them: the early ones only a feeling.
func (w *World) childhoodMemories(a *Actor) []string {
	d := w.devOf(a)
	var out []string
	faint := 0
	for _, m := range d.Memories {
		if m.Faint {
			faint++
			continue
		}
		who := ""
		if x := w.actorByID(m.Who); x != nil && m.Who != 0 {
			who = " (" + w.babyNameFor(a, x) + ")"
		}
		out = append(out, fmt.Sprintf("%s: %s%s", dateOfDay(m.Day), m.Text, who))
	}
	if faint > 0 {
		out = append([]string{"From before you were three: only a warm, blurred sense of being held, and voices."}, out...)
	}
	return out
}

// --------------------------------------------------------------------------
// A parent's offers

var offerKinds = []struct {
	kind, ask, doing, mem string
	minAge                float64
}{
	{"catch", "Shall we play catch?", "playing catch", "played catch with", 2},
	{"story", "Come here, I'll tell you a story.", "telling a story", "was told a story by", 1},
	{"sing", "Shall we have a song?", "singing", "sang with", 0.5},
	{"animal", "Come and see this!", "showing an animal", "was shown an animal by", 1},
	{"hide", "Hide and seek? I'll count.", "playing hide and seek", "played hide and seek with", 3},
	{"draw", "Let's draw something in the dust.", "drawing", "drew pictures with", 3},
	{"garden", "Walk round the garden with me?", "walking in the garden", "walked round the garden with", 1.5},
	{"letters", "Want me to show you some letters?", "teaching letters", "learnt some letters from", 4},
}

// offerTick, every ten minutes: a parent near the child, awake and not at
// work, may offer something to do together.
func (w *World) offerTick() {
	p := w.Player
	if p == nil || !bornInWorld(p) || p.Removed || p.P.Away != "" {
		return
	}
	age := w.ageYears(p) / growScale(p)
	if age < 0.5 || age > 11 {
		return
	}
	if o := p.P.Offer; o != nil {
		if w.absMinute() > o.Until {
			if par := w.actorByID(o.From); par != nil && par.NPC != nil && !w.infantPlayer() {
				par.Say(pickStr(w, "Another time, then.", "Maybe later.", "All right, off you go."), 2.5)
			}
			p.P.Offer = nil
		}
		return
	}
	h := w.Hour()
	if h < 7 || h > 20 || p.Sleeping {
		return
	}
	for _, id := range p.P.Parents {
		par := w.actorByID(id)
		if par == nil || par.NPC == nil || par.NPC.Dead || par.Removed || par.Sleeping || par.Map != p.Map || dist(par.X, par.Y, p.X, p.Y) > 6*TS {
			continue
		}
		if act := par.NPC.Act; act != nil && (act.Kind == ActWork || !act.Interruptible) {
			continue
		}
		free := w.IsRestDay() || h >= 18 || h < 8
		chance := 0.03
		if free {
			chance = 0.08
		}
		if !w.Rng.Chance(chance) {
			continue
		}
		var opts []int
		for i, k := range offerKinds {
			if age < k.minAge {
				continue
			}
			if k.kind == "animal" && w.animalNear(p) == nil {
				continue
			}
			if k.kind == "garden" && len(w.ObjectsOf(p.Map, OGarden)) == 0 {
				continue
			}
			opts = append(opts, i)
		}
		if len(opts) == 0 {
			return
		}
		k := offerKinds[opts[w.Rng.Intn(len(opts))]]
		if w.infantPlayer() {
			// a baby can't answer: songs and stories just happen, in arms
			if k.kind == "sing" || k.kind == "story" {
				w.doOffer(par, k.kind)
			}
			return
		}
		par.Say(k.ask, 4)
		p.P.Offer = &FamilyOffer{From: par.ID, Kind: k.kind, Until: w.absMinute() + 30}
		w.Toast(fmt.Sprintf("%s asks: \"%s\" (talk to them to say yes)", w.babyNameFor(p, par), k.ask), 0xf0e0c0)
		return
	}
}

// animalNear: a creature close enough to show a child.
func (w *World) animalNear(p *Actor) *Actor {
	var best *Actor
	bd := 10.0 * TS
	for _, a := range w.Actors {
		if a.Removed || a.Map != p.Map || a.NPC != nil || a == p || a.P != nil {
			continue
		}
		if a.Pet == nil && a.Wild == nil && a.Horse == nil && a.Bug == nil && a.Hawk == nil {
			continue
		}
		if d := dist(a.X, a.Y, p.X, p.Y); d < bd {
			best, bd = a, d
		}
	}
	return best
}

// offerOptions: the child's answers, at the top of talking to the parent.
func (w *World) offerOptions(npc *Actor) []wheelOpt {
	p := w.Player
	o := p.P.Offer
	if o == nil || o.From != npc.ID {
		return nil
	}
	var doing string
	for _, k := range offerKinds {
		if k.kind == o.Kind {
			doing = k.doing
		}
	}
	return []wheelOpt{
		{"Yes! (" + doing + ")", func() string {
			p.P.Offer = nil
			return w.doOffer(npc, o.Kind)
		}},
		{"Not now", func() string {
			p.P.Offer = nil
			return pickStr(w, "Suit yourself.", "All right. Later, maybe.", "Off you go then.")
		}},
	}
}

// doOffer: the parent spends the time with the child, at the child's side.
func (w *World) doOffer(par *Actor, kind string) string {
	p := w.Player
	var k = offerKinds[0]
	for _, x := range offerKinds {
		if x.kind == kind {
			k = x
		}
	}
	anim := AnIdle
	switch kind {
	case "catch":
		anim = AnPlay
	case "sing":
		anim = AnTalk
	}
	act := newAct(ActSocial, k.doing+" with "+firstName(p.Name),
		&Step{Kind: SFollow, Who: p, Dur: 60},
		use(anim, HNone, 20, func(w *World, a *Actor) bool {
			w.offerDone(a, kind)
			return true
		}))
	act.Interruptible = false
	w.SetActivity(par, act)
	switch kind {
	case "story":
		if fs := w.familyStory(par); fs != "" && w.Rng.Chance(0.5) {
			w.hearLine(p, par, fs, 3)
			par.Say(fs, 6)
			w.rememberChildhood(p, par.ID, "heard a true family story from")
			break
		}
		w.hearLine(p, par, pickStr(w, "Once, long ago, there was a little fox who wanted to see the sea. So one morning she set off down the river...",
			"There was once a knight who was afraid of the dark. Every night he left a candle burning, until one night the candle went out...",
			"A long time ago, before the bridge, the river had a spirit, and she liked songs best of all..."), 3)
	case "sing":
		w.hearLine(p, par, "Hush now, the moon's up, the lambs are all sleeping, the river runs softly and stars are a-keeping.", 3)
		w.Sound("coo", par)
	}
	return pickStr(w, "*smiles* Come on, then.", "Right! Here we go.", "Good. Just us.")
}

// offerDone: what twenty minutes together leaves.
func (w *World) offerDone(par *Actor, kind string) {
	p := w.Player
	if p == nil || par.NPC == nil {
		return
	}
	var k = offerKinds[0]
	for _, x := range offerKinds {
		if x.kind == kind {
			k = x
		}
	}
	w.cheer(p, 25)
	d := w.devOf(p)
	if d.Familiar == nil {
		d.Familiar = map[int]float64{}
	}
	d.Familiar[par.ID] = math.Min(1, d.Familiar[par.ID]+0.05)
	r := par.NPC.R(p.ID)
	r.Aff = math.Min(100, r.Aff+3)
	switch kind {
	case "catch":
		d.Practice["throw"] += 1
		w.hobby("play", 0.5)
	case "story":
		w.hobby("books", 0.4)
	case "sing":
		w.hobby("music", 0.4)
	case "animal":
		if a := w.animalNear(p); a != nil {
			if d.Seen == nil {
				d.Seen = map[string]int{}
			}
			key := "animal:" + a.Name
			if _, ok := d.Seen[key]; !ok {
				d.Seen[key] = w.dayIndex()
			}
		}
	case "draw":
		w.hobby("crafting", 0.3)
	case "garden":
		w.hobby("garden", 0.4)
		w.revealNear(p, 8)
	case "letters":
		w.learnLetters(p, 1)
		w.hobby("books", 0.3)
	case "hide":
		w.hobby("play", 0.5)
	}
	w.rememberChildhood(p, par.ID, k.mem+" "+w.babyNameFor(p, par))
	par.NPC.Remember(w, MemChild, p.ID, 0.3, fmt.Sprintf("%s with %s, on %s", k.doing, firstName(p.Name), w.DateString()))
	par.Say(pickStr(w, "That was nice.", "Again some time.", "Right, back to it."), 2.5)
}

// --------------------------------------------------------------------------
// Your birthday

// playerBirthday: the morning of the born player's birthday.
func (w *World) playerBirthday() {
	p := w.Player
	if p == nil || !bornInWorld(p) || p.Removed {
		return
	}
	born := int(math.Floor(p.P.BornAt / 1440))
	today := w.dayIndex() + w.DayOffset*0
	days := int(math.Floor(w.absMinute()/1440)) - born
	_ = today
	if days <= 0 || days%DaysPerYear != 0 {
		return
	}
	age := days / DaysPerYear
	w.Toast(fmt.Sprintf("Today you're %d.", age), 0xffe0a0)
	w.newClothesFor(p, age) // a young child's clothes are chosen for them (clothes_child.go)
	var gift ItemID
	for _, id := range p.P.Parents {
		par := w.actorByID(id)
		if par == nil || par.NPC == nil || par.NPC.Dead {
			continue
		}
		par.Say(pickStr(w, fmt.Sprintf("Happy birthday, %s!", firstName(p.Name)), fmt.Sprintf("%d years old! Where did that go?", age), "There's my birthday child."), 4)
		if gift != INone || age > 12 {
			continue
		}
		// a toy: one of their own to give, or bought from Oswin's shelf
		for _, t := range toyKinds {
			if par.Inv.Count(t) > 0 {
				par.Inv.Take(t, 1)
				gift = t
				break
			}
		}
		if gift == INone {
			if b := w.BuildingByKind(BStore); b != nil {
				for _, t := range toyKinds {
					price := Items[t].Price
					if b.Stock[t] > 0 && par.Coins >= price+10 {
						b.Stock[t]--
						par.Coins -= price
						if keeper := w.ShopKeeper(b); keeper != nil {
							keeper.Coins += price
						}
						gift = t
						break
					}
				}
			}
		}
		if gift != INone {
			p.Inv.Add(gift, 1)
			w.keepsake(p, gift, fmt.Sprintf("given you by %s for your birthday, when you were %d", firstName(par.Name), int(w.ageYears(p)/growScale(p)+0.5)))
			w.Toast(fmt.Sprintf("%s gives you a %s.", w.babyNameFor(p, par), lowerFirst(Items[gift].Name)), 0xffe0a0)
			w.rememberChildhood(p, par.ID, fmt.Sprintf("was given a %s for my birthday by", lowerFirst(Items[gift].Name)))
		}
		// something sweet, if the larder has it
		if pan := w.pantryOf(par.NPC.Home); pan != nil && pan.Items != nil {
			for _, sweet := range []ItemID{IPie, IHoney} {
				if pan.Items[sweet] > 0 {
					pan.Items[sweet]--
					w.cheer(p, 15)
					w.Toast(fmt.Sprintf("There's %s for your birthday.", lowerFirst(Items[sweet].Name)), 0xffe0a0)
					break
				}
			}
		}
	}
	// the children you play with
	for _, a := range w.Actors {
		if a.NPC == nil || a.NPC.Dead || a.Removed || a.Map != p.Map || !w.isChildNPC(a) {
			continue
		}
		if r := a.NPC.R(p.ID); r.Fam > 30 {
			a.Say(pickStr(w, "Happy birthday!", "It's your birthday!", fmt.Sprintf("You're %d now!", age)), 3)
		}
	}
	w.PostNotice(fmt.Sprintf("Day %d: Many happy returns to %s, %d today.", w.Day(), p.Name, age))
	w.rememberChildhood(p, 0, fmt.Sprintf("turned %d", age))
}

// isChildNPC: a villager still a child.
func (w *World) isChildNPC(a *Actor) bool {
	return a.NPC != nil && w.AgeOf(a) < adultAge(raceOf(a))
}

// bedtimeWords: what a parent says putting a little one down; each
// household its own way (BIRTH §114).
func (w *World) bedtimeWords(par, child *Actor) string {
	h := hash01(fmt.Sprintf("bedtime:%d", par.ID))
	switch {
	case h < 0.3:
		return pickStr(w, "Hush now. The moon's up and the lambs are asleep...", "Lullay, lullay, the river's low...", "*hums the old cradle song*")
	case h < 0.6:
		return pickStr(w, "...and the little fox found the sea at last. Now sleep.", "One more story? No. Tomorrow.", "...and that's why owls say who. Goodnight.")
	case h < 0.8:
		return pickStr(w, "Night night. Sleep tight.", "Sleep well, little one.", "Goodnight. I'm just through there.")
	}
	return pickStr(w, "*tucks the blanket in, checks the shutters, and kisses a forehead*", "*smooths the bedding and sits a while*")
}

// cheer: a child's spirits lifted (a little one's comfort, an older
// child's mood).
func (w *World) cheer(a *Actor, amt float64) {
	if c := w.careOf(a); c != nil {
		c.Comfort = math.Min(100, c.Comfort+amt)
	}
}

// --------------------------------------------------------------------------
// Questions (BIRTH §93): a child who has sentences asks, and is answered
// with what the person they ask actually knows.

// childQuestions: a born child's questions, at the top of talking.
func (w *World) childQuestions(npc *Actor) []wheelOpt {
	p := w.Player
	if !bornInWorld(p) || !w.isMinor(p) || !w.can(p, CapSentences) || npc.NPC == nil || npc.Sleeping {
		return nil
	}
	var o []wheelOpt
	if !hasStr(w.devOf(p).Words, firstName(npc.Name)) {
		o = append(o, wheelOpt{"Who are you?", func() string {
			d := w.devOf(p)
			d.Words = append(d.Words, firstName(npc.Name)) // introduced: the name is known
			line := fmt.Sprintf("I'm %s. %s", firstName(npc.Name), jobIntro(npc))
			w.hearLine(p, npc, line, 2)
			return line
		}})
	}
	o = append(o, wheelOpt{"What's that?", func() string { return w.whatsThat(npc) }})
	return o
}

func jobIntro(npc *Actor) string {
	if t := npc.NPC.Title; t != "" {
		return "I'm the " + lower(t) + " hereabouts."
	}
	return "I live here in the valley."
}

// whatsThat: the nearest thing of note, named by someone who knows it.
func (w *World) whatsThat(npc *Actor) string {
	p := w.Player
	d := w.devOf(p)
	if d.Seen == nil {
		d.Seen = map[string]int{}
	}
	// a creature close by
	for _, a := range w.Actors {
		if a.Removed || a.Map != p.Map || a.Wild == nil || dist(a.X, a.Y, p.X, p.Y) > 8*TS {
			continue
		}
		key := wildSpeciesKey(a.Wild.Kind)
		if key == "" {
			continue
		}
		sp := Species[spIdx(key)]
		w.beastDiscover(key, "seen")
		d.Seen["animal:"+key] = w.dayIndex()
		line := fmt.Sprintf("That's a %s. Don't chase it.", lower(sp.Name))
		w.hearLine(p, npc, line, 2)
		return line
	}
	// a building
	var best *Building
	bd := 10.0 * TS
	for _, b := range w.Buildings {
		if b.Map != p.Map {
			continue
		}
		cx, cy := float64((b.X+b.W/2)*TS), float64((b.Y+b.H/2)*TS)
		if dd := dist(cx, cy, p.X, p.Y); dd < bd {
			best, bd = b, dd
		}
	}
	if best != nil {
		p.P.Codex["place:"+best.Name] = true
		line := fmt.Sprintf("That's %s.", best.Display())
		if k := w.keeperOfPlace(best); k != nil && k != npc {
			line += fmt.Sprintf(" %s works there.", firstName(k.Name))
		} else if k == npc {
			line = "That's mine! " + line
		}
		w.hearLine(p, npc, line, 2)
		return line
	}
	line := pickStr(w, "That? That's the sky, love.", "Just the wind.", "Nothing to worry about.")
	w.hearLine(p, npc, line, 1)
	return line
}

// keeperOfPlace: who works or lives at a building.
func (w *World) keeperOfPlace(b *Building) *Actor {
	if k := w.ShopKeeper(b); k != nil {
		return k
	}
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && a.NPC.Home == b {
			return a
		}
	}
	return nil
}

// --------------------------------------------------------------------------
// Family stories (BIRTH §184): a parent's story is sometimes a true one,
// from the chronicle: what the child's own family did before them.

// familyStory: a chronicle entry about the parent's own family, told.
func (w *World) familyStory(par *Actor) string {
	fam := map[int]string{par.ID: "me"}
	if par.NPC != nil {
		for i, id := range par.NPC.Parents {
			if id != 0 {
				fam[id] = []string{"your grandmother", "your grandfather"}[i%2]
			}
		}
	}
	var picks []*HistEntry
	for _, h := range w.History {
		for _, id := range h.Who {
			if _, ok := fam[id]; ok && h.Kind != HBirth {
				picks = append(picks, h)
				break
			}
		}
	}
	if len(picks) == 0 {
		return ""
	}
	h := picks[w.Rng.Intn(len(picks))]
	return fmt.Sprintf("This really happened, in %d: %s", h.Year, h.Text)
}

// --------------------------------------------------------------------------
// Places remembered (BIRTH §187): coming back as a grown-up to somewhere
// a childhood memory happened brings it back, once.

func (w *World) rememberPlaceTick() {
	p := w.Player
	if p == nil || !bornInWorld(p) || w.isMinor(p) || p.P.Dev == nil {
		return
	}
	d := p.P.Dev
	for i := range d.Memories {
		m := &d.Memories[i]
		if m.Faint || m.Map == "" || m.Recalled || m.Map != p.Map.ID {
			continue
		}
		if dist(m.X, m.Y, p.X, p.Y) < 2.5*TS && w.dayIndex()-m.Day > DaysPerYear*3 {
			m.Recalled = true
			w.Toast(fmt.Sprintf("You remember: you %s, here, when you were small.", m.Text), 0xe8d8b8)
			return
		}
	}
}

// --------------------------------------------------------------------------
// Lessons, really attended (BIRTH §123-126, §229). On working mornings
// the village's children sit with the teacher from eight till eleven. A
// child born in the world who is there, in the room with the teacher,
// learns as the morning goes: their letters, a tongue the teacher knows,
// a little of the world; it counts as being at lessons (nobody sends word
// home), and they make friends of the children beside them. Parents see
// to it: a young child is walked there; an older one is told to go.

// schoolRun: at half past seven on a working morning.
func (w *World) schoolRun() {
	p := w.Player
	if p == nil || !bornInWorld(p) || !w.isMinor(p) || w.IsRestDay() || p.P.Away != "" {
		return
	}
	age := w.ageYears(p) / growScale(p)
	h := w.Hour()
	today := w.dayIndex() + 1
	if age < 5 || age >= 13 || h < 7.5 || h >= 8 || p.P.SchoolRunDay == today {
		return
	}
	t, b := w.teacher()
	if t == nil || b == nil {
		return
	}
	p.P.SchoolRunDay = today
	pars := w.playerParents()
	if len(pars) == 0 {
		return
	}
	// whichever parent is up and free (taking turns when both are)
	par := pars[w.dayIndex()%len(pars)]
	var free *Actor
	for i := range pars {
		x := pars[(w.dayIndex()+i)%len(pars)]
		if !x.Sleeping && (x.NPC.Act == nil || x.NPC.Act.Interruptible) && x.Map == p.Map && dist(x.X, x.Y, p.X, p.Y) < 12*TS {
			free = x
			break
		}
	}
	if age >= 9 || free == nil {
		for _, x := range pars {
			if !x.Sleeping {
				par = x
			}
		}
		if par.Sleeping {
			return // everyone's still abed: it's up to the child
		}
		w.Message("Lessons", fmt.Sprintf("%s: \"Lessons, %s! %s won't wait.\"", firstName(par.Name), firstName(p.Name), firstName(t.Name)))
		return
	}
	// walk them there
	par = free
	dx, dy := b.DoorTile(0)
	x, y := tileCenter(dx, dy+1)
	par.Say(fmt.Sprintf("Come on, %s, lessons. I'll walk you.", firstName(p.Name)), 4)
	act := newAct(ActSocial, "walking "+firstName(p.Name)+" to lessons",
		&Step{Kind: SFollow, Who: p, Dur: 20},
		goTo(b.Map, x, y),
		fxS(func(w *World, a *Actor) bool {
			if dist(p.X, p.Y, a.X, a.Y) < 4*TS {
				a.Say("In you go. Be good.", 3)
			} else {
				a.Say(fmt.Sprintf("%s? ...Where's that child got to?", firstName(p.Name)), 3)
			}
			return true
		}))
	act.Interruptible = false
	w.SetActivity(par, act)
	w.Toast(fmt.Sprintf("%s is walking you to lessons.", w.babyNameFor(p, par)), 0xe0e0c0)
}

// lessonTick, each minute: a child in the room with the teacher learns.
func (w *World) lessonTick() {
	p := w.Player
	if p == nil || !bornInWorld(p) || !w.isMinor(p) || w.IsRestDay() || p.Sleeping {
		return
	}
	h := w.Hour()
	if h < 8 || h >= 11 {
		return
	}
	age := w.ageYears(p) / growScale(p)
	if age < 5 {
		return
	}
	t, b := w.teacher()
	if t == nil || b == nil || w.BuildingAt(p.Map, p.X, p.Y) != b || w.BuildingAt(t.Map, t.X, t.Y) != b {
		return
	}
	today := w.dayIndex() + 1
	if p.P.SchoolDay != today {
		p.P.SchoolDay = today // there: nobody sends word home
		w.Toast(fmt.Sprintf("You sit with the other children. %s begins.", firstName(t.Name)), 0xe0e0c0)
	}
	w.learnLetters(p, 1.0/60)
	if l := w.studyTongueWith(t); l != "" {
		w.learnTongue(p, l, 0.01/60) // a tongue she knows (timectl.go)
	}
	w.Grow(p, "arcana", 0.1/60, 0)
	w.hobby("books", 1.0/60)
	if int(w.Clock)%60 == 0 {
		w.hearLine(p, t, pickStr(w, "Now, all together: A, B, C...", "Who can tell me what this letter is?", "Slates out. Copy what I write.", "Listen carefully, this is the river's name in the old tongue."), 2)
	}
	if h >= 10.9 && p.P.LessonFriendsDay != today {
		p.P.LessonFriendsDay = today
		w.lessonFriends(p)
	}
}

// --------------------------------------------------------------------------
// Asking (BIRTH §129, §130). A child can ask a parent whether they may go
// somewhere: to play at a friend's house, down to the river, into the
// woods, round the market, or off to another town. The parent weighs the
// real things: how far it is from home, how dangerous (deep water for a
// child who can't swim, the woods with wolves about or after dark), the
// child's age, whether they know the way, whether a friend is going, the
// chores still to do, the weather, and how they've behaved lately (lessons
// skipped, out past dark). Their own nature tips it: a protective parent
// says no more, a freer one yes. Asking to play next door is not asking
// to walk to Kingsbridge.

// Permission: what a parent said today.
type Permission struct {
	Place string
	Day   int
	Yes   bool
}

type askPlace struct {
	key, label string
	m          *Map // the map it's on (nil: the valley's)
	x, y       float64
	danger     float64 // 0 safe .. 1 dangerous for a child
	far        bool    // out of the valley
	friend     *Actor
}

// askPlaces: where a child might ask to go, from where they are.
func (w *World) askPlaces(p *Actor) []askPlace {
	if lp := w.familyPlace(p); lp != nil {
		return w.askPlacesIn(p, lp) // a child out in the realm asks after its own place
	}
	var out []askPlace
	// a friend's house
	var best *Actor
	bf := 30.0
	for _, a := range w.Actors {
		if a.NPC == nil || a.NPC.Dead || a.Removed || !w.isChildNPC(a) || a.NPC.Home == nil {
			continue
		}
		if r := a.NPC.R(p.ID); r.Fam > bf {
			best, bf = a, r.Fam
		}
	}
	if best != nil {
		dx, dy := best.NPC.Home.DoorTile(0)
		x, y := tileCenter(dx, dy+1)
		out = append(out, askPlace{key: "friend", label: "to play at " + firstName(best.Name) + "'s", x: x, y: y, friend: best})
	}
	at := &Actor{Map: w.Over, X: p.X, Y: p.Y}
	if p.Map != w.Over {
		if h := w.homeOfParents(p); h != nil {
			dx, dy := h.DoorTile(0)
			at.X, at.Y = tileCenter(dx, dy+1)
		}
	}
	if x, y, _, ok := w.bankSpot(at); ok {
		d := 0.5
		if !w.can(p, CapSwim) {
			d = 0.8
		}
		out = append(out, askPlace{key: "river", label: "down to the river", x: x, y: y, danger: d})
	}
	if st := w.ObjectsOf(w.Over, OStall); len(st) > 0 {
		out = append(out, askPlace{key: "market", label: "round the market", x: st[0].X, y: st[0].Y, danger: 0.1})
	}
	for _, o := range w.Over.Objects {
		if o.Kind == OTree && !o.Hidden && w.BuildingAt(w.Over, o.X, o.Y) == nil && dist(o.X, o.Y, at.X, at.Y) > 20*TS {
			d := 0.6
			if w.wolvesAbout() {
				d = 0.95
			}
			out = append(out, askPlace{key: "woods", label: "into the woods", x: o.X, y: o.Y, danger: d})
			break
		}
	}
	out = append(out, askPlace{key: "town", label: "to the next town", far: true, danger: 0.7})
	return out
}

// familyPlace: the live place out in the realm a child's family lives in
// (nil for the valley).
func (w *World) familyPlace(p *Actor) *LivePlace {
	if p == nil || p.P == nil {
		return nil
	}
	for _, id := range p.P.Parents {
		if a := w.actorByID(id); a != nil && a.NPC != nil && a.NPC.Region != "" {
			return w.livePlace(a.NPC.Region)
		}
	}
	return w.livePlaceOf(p.Map)
}

// askPlacesIn: where a child out in the realm might ask to go: a friend's
// (a child of the place living there), round the market or the square,
// out past the gate, or to another town.
func (w *World) askPlacesIn(p *Actor, lp *LivePlace) []askPlace {
	var out []askPlace
	m := w.liveMap(lp)
	if m == nil {
		return nil
	}
	var best *Actor
	bf := 30.0
	for _, a := range w.Actors {
		if a.NPC == nil || a.NPC.Dead || a.Removed || !w.isChildNPC(a) || a.NPC.Home == nil || a.NPC.Region != lp.Name || w.isSibling(a) {
			continue
		}
		if r := a.NPC.R(p.ID); r.Fam > bf {
			best, bf = a, r.Fam
		}
	}
	if best != nil {
		dx, dy := best.NPC.Home.DoorTile(0)
		x, y := tileCenter(dx, dy+1)
		out = append(out, askPlace{key: "friend", label: "to play at " + firstName(best.Name) + "'s", m: m, x: x, y: y, friend: best})
	}
	if st := w.foodStall(m); st != nil {
		out = append(out, askPlace{key: "market", label: "round the market", m: m, x: st.X, y: st.Y, danger: 0.15})
	} else if wl := w.townWell(m); wl != nil {
		out = append(out, askPlace{key: "market", label: "down to the well", m: m, x: wl.X, y: wl.Y, danger: 0.1})
	}
	gx, gy := tileCenter(2, m.townSpawnY())
	d := 0.6
	if w.wolvesAbout() {
		d = 0.95
	}
	out = append(out, askPlace{key: "woods", label: "out past the gate", m: m, x: gx, y: gy, danger: d})
	out = append(out, askPlace{key: "town", label: "to the next town", far: true, danger: 0.7})
	return out
}

// askOptions: the child's "Can I go...?" at the top of talking to a parent.
func (w *World) askOptions(npc *Actor) []wheelOpt {
	p := w.Player
	if !bornInWorld(p) || !w.isMinor(p) || !w.can(p, CapSentences) || !w.isParentOf(npc, p) || npc.Sleeping {
		return nil
	}
	var o []wheelOpt
	for _, pl := range w.askPlaces(p) {
		pl := pl
		o = append(o, wheelOpt{"Can I go " + pl.label + "?", func() string {
			yes, why := w.mayGo(npc, p, pl)
			p.P.Asked = append(p.P.Asked, Permission{Place: pl.key, Day: w.dayIndex(), Yes: yes})
			if len(p.P.Asked) > 30 {
				p.P.Asked = p.P.Asked[len(p.P.Asked)-30:]
			}
			if yes {
				w.rememberChildhood(p, npc.ID, "was let go "+pl.label+" by")
			}
			return why
		}})
	}
	return o
}

// mayGo: the parent's answer, and their reason.
func (w *World) mayGo(par, p *Actor, pl askPlace) (bool, string) {
	pa := parentingOf(par.NPC)
	age := w.ageYears(p) / growScale(p)
	home := w.homeOfParents(p)
	distT := 0.0
	if home != nil && !pl.far {
		dx, dy := home.DoorTile(0)
		hx, hy := tileCenter(dx, dy+1)
		distT = dist(hx, hy, pl.x, pl.y) / TS
	}
	// what speaks for it
	score := (age-4)*0.12 + pa.Freedom*0.5 - pa.Protect*0.5
	score -= pl.danger * 0.9
	score -= distT / 120
	if pl.far {
		score -= 1.2
	}
	am := pl.m
	if am == nil {
		am = w.Over
	}
	known := pl.far == false && am.In(int(pl.x)/TS, int(pl.y)/TS) && am.Explored[(int(pl.y)/TS)*am.W+int(pl.x)/TS]
	if known {
		score += 0.15
	}
	if pl.friend != nil {
		score += 0.35 // a friend's house, with a friend's parents there
	}
	// and against
	reasons := []string{}
	if pl.danger >= 0.8 && pl.key == "river" {
		reasons = append(reasons, "you can't swim yet")
	}
	if pl.key == "woods" && w.wolvesAbout() {
		reasons = append(reasons, "there are wolves about")
	}
	if w.IsNight() || w.Hour() >= 19 {
		score -= 0.8
		reasons = append(reasons, "it'll be dark soon")
	}
	if wt := w.Weather; wt.Rain > 0.6 || wt.Snow > 0.5 || wt.Wind > 0.7 {
		score -= 0.4
		reasons = append(reasons, "not in this weather")
	}
	pd := p.P
	if pd.Chore != "" && pd.ChoreDay == w.dayIndex()+1 && !pd.ChoreDone {
		score -= 0.5
		reasons = append(reasons, "not until you've done "+choreWords[pd.Chore])
	}
	if pd.TruantDay > w.dayIndex()-5 || pd.CurfewDay > w.dayIndex()-5 {
		score -= 0.4
		reasons = append(reasons, "not after last time")
	}
	if pl.far {
		reasons = append(reasons, "it's days away, and you're far too young to go alone")
	}
	yes := score > 0
	if yes {
		switch {
		case pl.friend != nil:
			return true, fmt.Sprintf("Go on, then. Be back for supper, and mind %s's mother.", firstName(pl.friend.Name))
		case pl.danger > 0.4:
			return true, "All right. Stay where people can see you, and come straight home if anything happens."
		}
		return true, pickStr(w, "Yes, go on. Back by supper.", "Off you go, then.", "Mind how you go.")
	}
	if len(reasons) == 0 {
		reasons = append(reasons, "you're too young for that yet")
	}
	return false, "No. " + strings.ToUpper(reasons[0][:1]) + reasons[0][1:] + "."
}

// --------------------------------------------------------------------------
// Ambitions forming (BIRTH §131): from about twelve, what a child has
// spent their days on turns into something they'd like to be. It can
// change as they do, and is settled when they come of age.

func (w *World) teenAmbition() {
	p := w.Player
	if p == nil || !bornInWorld(p) || !w.isMinor(p) {
		return
	}
	age := w.ageYears(p) / growScale(p)
	if age < 12 || w.dayIndex()%DaysPerSeason != 0 {
		return
	}
	best, bv := "", 2.0
	for k, v := range p.P.Hobbies {
		if k != "play" && (v > bv || v == bv && k < best) {
			best, bv = k, v
		}
	}
	want := hobbyHope[best]
	if want == "" || want == p.P.Ambition {
		return
	}
	first := p.P.Ambition == ""
	p.P.Ambition = want
	if first {
		w.Message("Growing up", fmt.Sprintf("All the time you've spent on %s: you catch yourself thinking you'd like to be %s one day.", best, strings.TrimSuffix(hopeWords[want], ", whatever they do")))
	} else {
		w.Message("Growing up", fmt.Sprintf("Lately it's %s you think about. Maybe you'd rather be %s.", best, strings.TrimSuffix(hopeWords[want], ", whatever they do")))
	}
	w.rememberChildhood(p, 0, "began to want to be "+strings.TrimSuffix(hopeWords[want], ", whatever they do"))
	for _, par := range w.playerParents() {
		if hope := w.hopesOf(par); hope != "" && hope != want && hope != "happy" {
			par.Say(fmt.Sprintf("%s? We'll see. There's time.", strings.TrimSuffix(hopeWords[want], ", whatever they do")), 4)
		}
	}
}

// --------------------------------------------------------------------------
// Leaving home, and coming back (BIRTH §244-246). A life born here that
// sets up a home of its own leaves its parents' house: they take it as
// they are (proud, worried, excited, sad), send you off with what they
// can spare, and ask you to write. If a season goes by without a visit,
// a letter comes. Now and then a parent walks over to see the place.
// Coming back after a long while, parents and childhood friends greet you
// with the actual things you did together: they remember.

// leftHome: called when a born life gets a home of its own.
func (w *World) leftHome() string {
	p := w.Player
	if p == nil || !bornInWorld(p) || p.P.LeftHome != 0 {
		return ""
	}
	p.P.LeftHome = w.dayIndex() + 1
	var lines []string
	for _, par := range w.playerParents() {
		pa := parentingOf(par.NPC)
		fn := firstName(par.Name)
		switch {
		case pa.Protect > 0.65:
			lines = append(lines, fmt.Sprintf("%s holds on a bit too long. \"Lock the door at night. And eat properly.\"", fn))
		case pa.Warmth > 0.6 && pa.Freedom > 0.5:
			lines = append(lines, fmt.Sprintf("%s beams. \"A place of your own! I knew you'd manage it.\"", fn))
		case pa.Freedom > 0.6:
			lines = append(lines, fmt.Sprintf("%s grins. \"Go on, then. Make your own mistakes.\"", fn))
		default:
			lines = append(lines, fmt.Sprintf("%s goes quiet, then says: \"The house'll be strange without you.\"", fn))
		}
		// what they can spare
		if pan := w.pantryOf(par.NPC.Home); pan != nil && pan.Items != nil {
			for _, f := range []ItemID{IBread, IApple, ICheese} {
				if pan.Items[f] > 0 {
					pan.Items[f]--
					p.Inv.Add(f, 1)
					lines = append(lines, fmt.Sprintf("%s wraps up %s for you.", fn, lower(article(Items[f].Name))))
					break
				}
			}
		}
		if par.Coins >= 40 {
			gift := 10 + int(pa.Warmth*10)
			par.Coins -= gift
			p.Coins += gift
			lines = append(lines, fmt.Sprintf("%s presses %d coins on you. \"For the first weeks.\"", fn, gift))
		}
		par.NPC.Remember(w, MemChild, p.ID, 0.7, fmt.Sprintf("watched %s leave home, on %s", firstName(p.Name), w.DateString()))
	}
	if len(lines) > 0 {
		lines = append(lines, "\"Write to us. Or better, come for supper.\"")
	}
	w.rememberChildhood(p, 0, "left home for a place of my own")
	return strings.Join(lines, " ")
}

// homeTiesDay, each day: a grown child who's left home. A season with no
// visit brings a letter; now and then a parent comes round.
func (w *World) homeTiesDay() {
	p := w.Player
	if p == nil || !bornInWorld(p) || p.P.LeftHome == 0 {
		return
	}
	pars := w.playerParents()
	if len(pars) == 0 {
		return
	}
	last := p.P.LastMet[pars[0].ID]
	for _, par := range pars[1:] {
		last = max(last, p.P.LastMet[par.ID])
	}
	if last == 0 {
		last = p.P.LeftHome
	}
	par := pars[w.dayIndex()%len(pars)]
	if w.dayIndex()-last > DaysPerSeason && w.postLongAgo("home-letter", DaysPerSeason) {
		w.markPost("home-letter", w.dayIndex()+1)
		body := fmt.Sprintf("Dear %s, it's been a while. All well here. %s We think of you. Come for supper when you can. Your loving %s",
			firstName(p.Name), w.homeNews(par), firstName(par.Name))
		w.sendLetter(Mail{From: par.Name, Subject: "From home", Body: body, Day: w.dayIndex()})
	}
	// a visit: a rest-day afternoon, if they're about
	if b := w.ownedHome(p); b != nil && w.IsRestDay() && w.Rng.Chance(0.15) && !par.Sleeping && (par.NPC.Act == nil || par.NPC.Act.Interruptible) {
		dx, dy := b.DoorTile(0)
		x, y := tileCenter(dx, dy+1)
		act := newAct(ActSocial, "visiting "+firstName(p.Name), goTo(b.Map, x, y), use(AnIdle, HNone, 30, func(w *World, a *Actor) bool {
			if dist(p.X, p.Y, a.X, a.Y) < 6*TS {
				a.Say(pickStr(w, "Thought I'd see how you're getting on.", "Brought you a little something. Don't tell your father.", "So this is the place! Not bad at all."), 4)
				p.P.LastMet[a.ID] = w.dayIndex()
			} else {
				a.Say("Not in. Never mind.", 2)
			}
			return true
		}))
		w.SetActivity(par, act)
	}
}

// homeNews: a line of what's happened at home lately.
func (w *World) homeNews(par *Actor) string {
	for i := len(w.History) - 1; i >= 0 && i > len(w.History)-40; i-- {
		h := w.History[i]
		for _, id := range h.Who {
			if id == par.ID || par.NPC != nil && (id == par.NPC.Parents[0] || id == par.NPC.Parents[1] || hasInt(par.NPC.Children, id)) {
				return "News: " + h.Text
			}
		}
	}
	return "Nothing much changes."
}

// noteMet: the player and someone talked today.
func (w *World) noteMet(npc *Actor) {
	p := w.Player
	if p == nil || p.P == nil || npc == nil {
		return
	}
	if p.P.LastMet == nil {
		p.P.LastMet = map[int]int{}
	}
	p.P.LastMet[npc.ID] = w.dayIndex()
}

// reunionLine: after a long time apart, what someone who shared your
// childhood says, from what you actually did together ("" if nothing).
func (w *World) reunionLine(npc *Actor) string {
	p := w.Player
	if p == nil || !bornInWorld(p) || w.isMinor(p) || p.P.Dev == nil || npc.NPC == nil {
		return ""
	}
	last, ok := p.P.LastMet[npc.ID]
	if ok && w.dayIndex()-last < DaysPerYear {
		return ""
	}
	var shared []ChildMemory
	for _, m := range p.P.Dev.Memories {
		if m.Who == npc.ID && !m.Faint {
			shared = append(shared, m)
		}
	}
	if len(shared) == 0 {
		return ""
	}
	m := shared[int(hash01(fmt.Sprintf("reunion:%d:%d", npc.ID, w.dayIndex()))*float64(len(shared)))%len(shared)]
	years := max(1, (w.dayIndex()-m.Day)/DaysPerYear)
	what := m.Text
	if strings.HasSuffix(what, " by") || strings.HasSuffix(what, " with") || strings.HasSuffix(what, " from") {
		what = what[:strings.LastIndex(what, " ")]
	}
	if w.isParentOf(npc, p) {
		return fmt.Sprintf("Look at you! Come here. ...Do you remember, %d years ago, when you %s? You loved that.", years, what)
	}
	return fmt.Sprintf("Is that really you? It's been years! I still think about when we %s, %d years back.", what, years)
}

// --------------------------------------------------------------------------
// Helping at a parent's work (BIRTH §109, §110, §146-148). Some working
// mornings a parent asks a child of six or more to come and give them a
// hand: at the forge, in the fields, on the river, at the bakery, the
// store, the inn. Half an hour beside them while they work (in the place,
// with the parent there) is the chore done; the child picks up something
// of the trade, and remembers it.

var tradeHelp = map[Role]string{
	RoleSmith:      "you can work the bellows",
	RoleFarmer:     "there's weeding and stones to clear",
	RoleFisher:     "you can bait hooks and mind the creel",
	RoleBaker:      "you can knead and shape the loaves",
	RoleMerchant:   "you can mind the counter and count stock",
	RoleInnkeeper:  "there are tankards to wash",
	RoleCook:       "there are onions to peel",
	RoleHerbalist:  "you can sort the herbs to dry",
	RoleWoodcutter: "you can stack the split wood",
}

// regionHelp: out in the realm, by the trade as the place has it, where a
// parent works and what a child can do there.
var regionHelp = map[string][2]string{
	"farmer":     {"out in the fields", "there's weeding and stones to clear"},
	"herder":     {"out with the herds", "you can help me bring them in"},
	"fisher":     {"out on the water", "you can bait hooks and mind the creel"},
	"smith":      {"at the forge", "you can work the bellows"},
	"craftsman":  {"at the workshop", "you can sort the stock and sweep up"},
	"woodcutter": {"out in the woods", "you can stack the split wood"},
	"merchant":   {"at the stall", "you can mind it with me and learn the goods"},
	"trader":     {"at the stall", "you can mind it with me and learn the goods"},
}

var tradeHobby = map[Role]string{
	RoleSmith: "crafting", RoleFarmer: "garden", RoleFisher: "fishing", RoleBaker: "crafting",
	RoleMerchant: "trading", RoleInnkeeper: "play", RoleCook: "crafting", RoleHerbalist: "garden", RoleWoodcutter: "crafting",
}

// helpTick, each minute: time spent helping where the parent works.
func (w *World) helpTick() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Chore != "help" || p.P.ChoreDone || p.P.ChoreDay != w.dayIndex()+1 {
		return
	}
	par := w.actorByID(p.P.ChoreBy)
	if par != nil && par.NPC != nil && par.NPC.Work == nil && par.NPC.Region != "" && !par.Sleeping {
		w.regionHelpTick(p, par)
		return
	}
	if par == nil || par.NPC == nil || par.NPC.Work == nil || par.Sleeping {
		return
	}
	b := par.NPC.Work
	at := w.BuildingAt(p.Map, p.X, p.Y) == b || p.Map == par.Map && dist(p.X, p.Y, par.X, par.Y) < 3*TS
	if !at || w.BuildingAt(par.Map, par.X, par.Y) != b && dist(p.X, p.Y, par.X, par.Y) > 3*TS {
		return
	}
	p.P.HelpMins++
	if p.P.HelpMins == 1 {
		par.Say(fmt.Sprintf("There you are. Here: %s.", tradeHelp[par.NPC.Role]), 4)
	}
	if p.P.HelpMins >= 30 {
		w.hobby(tradeHobby[par.NPC.Role], 1)
		w.rememberChildhood(p, par.ID, "helped at "+lower(b.Display())+" with")
		w.choreDone("help")
	}
}

// regionHelpTick: out in the realm, a minute beside a parent at their work
// (wherever the place has it: the stall in the square, the fields, the
// workshop), while they're at it. A merchant or travelling trader names the
// goods as the child minds the stall with them, the place's own and what
// they've brought (so a child of the stalls knows what things are worth,
// and gets a fairer price for it: economy.go), and in the trade's Common.
func (w *World) regionHelpTick(p, par *Actor) {
	n := par.NPC
	h := regionHelp[n.Occupation]
	if h[0] == "" || n.Act == nil || n.Act.Kind != ActWork || p.Map != par.Map || dist(p.X, p.Y, par.X, par.Y) > 3*TS {
		return
	}
	p.P.HelpMins++
	if p.P.HelpMins == 1 {
		par.Say(fmt.Sprintf("There you are. Here: %s.", h[1]), 4)
	}
	stall := n.Occupation == "merchant" || n.Occupation == "trader"
	if stall && int(p.P.HelpMins)%10 == 5 {
		if g := w.goodsNamed(par); g != "" {
			par.Say(g, 4)
			w.hearLine(p, par, g, 2)
		}
		if w.profOf(par, common) >= 0.5 {
			w.learnTongue(p, common, 0.004) // the trade's tongue, at the stall
		}
	}
	if p.P.HelpMins >= 30 {
		w.hobby(tradeHobby[tradeRole(n.Occupation)], 1)
		w.rememberChildhood(p, par.ID, "helped "+h[0]+" with")
		w.choreDone("help")
	}
}

// goodsNamed: a merchant parent naming a good of the stall to the child
// beside them: what it is and what it fetches.
func (w *World) goodsNamed(par *Actor) string {
	lp := w.livePlace(par.NPC.Region)
	if lp == nil || lp.Facts == nil || len(lp.Facts.Goods) == 0 {
		return ""
	}
	g := lp.Facts.Goods[(w.dayIndex()+int(w.Clock/10))%len(lp.Facts.Goods)]
	return pickAmb(w, "This is "+g+". Feel it: that's good "+g+", and it's worth what we ask.",
		"See the "+g+"? Never let it go for less than it's worth.",
		"Someone will ask for "+g+". You tell them the price, and you don't drop it.")
}
