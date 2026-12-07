package game

import (
	"fmt"
	"math"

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
	Day   int    `json:"d"`
	Who   int    `json:"w,omitempty"`
	Text  string `json:"t"`
	Faint bool   `json:"f,omitempty"` // from before about three: only a feeling of it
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
