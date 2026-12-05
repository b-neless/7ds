package game

import (
	"fmt"
	"math"
	"strings"
)

// Rare gifts. Beyond the Seven Threads a few people have something else,
// almost nobody the same: one in forty is born with one, a villager
// sometimes has one and can teach it to a very close friend over three
// sittings, and SIN can grant them. They work through Insight (hold V)
// where they're senses:
//
// Beastspeech: what an animal feels (frightened, hungry, wary of you,
// fond of you, weary...) from the creature's own state; it never makes
// an animal do anything.
// Appraisal: the magic in a thing, read in your bag: its thread, how
// strong, whether it's enchanted, never its history.
// Earthsense: what's under the ground close by: turned earth, old digs,
// sinking mud.
// Presence: people and beasts behind walls and roofs within a short way;
// it tires you while you hold it.
// Night Sight: you see by starlight as others do by dusk.
// Second Breath: wounds close unnaturally fast.

type rareGift struct {
	Key, Name, Blurb string
	NPC              string // the villager's own gift it answers to (life.go)
}

var rareGiftList = []rareGift{
	{"beastspeech", "Beastspeech", "Hold Insight near an animal to feel what it feels: fear, hunger, wariness, fondness.", ""},
	{"appraisal", "Appraisal", "You feel the magic in a thing: its thread, its strength, whether it's enchanted. Shown in your bag.", "Veilsight"},
	{"earthsense", "Earthsense", "Hold Insight to feel what's under the ground near you: turned earth, old digs, sinking mud.", "Stonevoice"},
	{"presence", "Presence", "Hold Insight to feel people and beasts behind walls and roofs close by. It tires you.", "Quietmind"},
	{"nightsight", "Night Sight", "You see by starlight as others do by dusk.", ""},
	{"secondbreath", "Second Breath", "Your wounds close unnaturally fast.", "Second Breath"},
}

func giftByKey(k string) *rareGift {
	for i := range rareGiftList {
		if rareGiftList[i].Key == k {
			return &rareGiftList[i]
		}
	}
	return nil
}

// hasGift: the player has this one.
func (p *PlayerData) hasGift(k string) bool { return p != nil && p.Gifts[k] > 0 }

// birthGift: one in forty is born with a rare gift.
func birthGift(seed uint64, name string) string {
	if hash01(fmt.Sprint(seed, "born-gift", name)) >= 0.025 {
		return ""
	}
	i := int(hash01(fmt.Sprint(seed, "which-gift", name)) * float64(len(rareGiftList)))
	return rareGiftList[i].Key
}

// npcGiftKey: the player-gift a villager's own rare gift answers to.
func npcGiftKey(a *Actor) string {
	if a.NPC == nil || a.NPC.Magic.Rare == "" {
		return ""
	}
	for _, g := range rareGiftList {
		if g.NPC != "" && strings.HasPrefix(a.NPC.Magic.Rare, g.NPC) {
			return g.Key
		}
	}
	return ""
}

// giftLesson: asked to teach their gift.
func (w *World) giftLesson(npc *Actor) string {
	p := w.Player
	k := npcGiftKey(npc)
	gname := strings.SplitN(npc.NPC.Magic.Rare, ":", 2)[0]
	switch {
	case npc.NPC.Magic.Rare == "":
		return "A gift? I've none worth the name."
	case k == "":
		return gname + "? It's not a thing that can be handed on. I've tried."
	case npc.NPC.R(p.ID).Aff < 75:
		return "Teach it? Ask me when we know each other a good deal better."
	case p.P.hasGift(k):
		return "You have it already. It grows with use."
	}
	key := "giftlesson:" + npc.Name
	if p.P.PostOnce == nil {
		p.P.PostOnce = map[string]int{}
	}
	if p.P.PostOnce[key] == w.today1() {
		return "One sitting a day. It doesn't come any faster for hurrying."
	}
	p.P.PostOnce[key] = w.today1()
	if p.P.GiftLessons == nil {
		p.P.GiftLessons = map[string]int{}
	}
	p.P.GiftLessons[k]++
	if p.P.GiftLessons[k] >= 3 {
		w.grantGift(p, k)
		return "There. You felt it then, didn't you? It's yours now. Be careful who you tell."
	}
	return fmt.Sprintf("Close your eyes and do as I do... no. Again. (%d of three sittings.)", p.P.GiftLessons[k])
}

// grantGift: a rare gift, now yours.
func (w *World) grantGift(p *Actor, k string) {
	g := giftByKey(k)
	if g == nil || p.P == nil {
		return
	}
	if p.P.Gifts == nil {
		p.P.Gifts = map[string]float64{}
	}
	p.P.Gifts[k] = math.Max(p.P.Gifts[k], 0.2)
	w.Toast("You have "+g.Name+": "+g.Blurb, 0xb890f0)
}

// beastFeeling: what Beastspeech tells you of an animal ("" if it's not one).
func (w *World) beastFeeling(a *Actor) string {
	today := w.dayIndex()
	switch {
	case a.Horse != nil:
		h := a.Horse
		switch {
		case h.FedDay < today:
			return "hungry"
		case h.Tire > 0.6:
			return "weary"
		case h.Bond > 60:
			return "trusts you"
		case h.Bond < 15:
			return "unsure of you"
		}
		return "patient"
	case a.Pet != nil:
		pt := a.Pet
		switch {
		case pt.FedDay < today-1:
			return "hungry"
		case pt.Trust < 20:
			return "nervous of you"
		case pt.Affection > 60:
			return "fond of you"
		}
		return "content"
	case a.Wild != nil:
		wd := a.Wild
		switch {
		case wd.fleeT > 0 || wd.from != nil:
			return "frightened"
		case wd.Led || wd.Kept != 0:
			return "uneasy, penned"
		case wd.Wary > 0.6:
			return "wary of people"
		case wd.graze:
			return "grazing, calm"
		}
		return "watchful"
	case a.Mon != nil:
		switch {
		case a.HP < a.MaxHP*0.4:
			return "hurt, wants to run"
		case a.Mon.Target != nil:
			return "hunting"
		}
		return "hungry, wary"
	}
	return ""
}

// appraise: what Appraisal tells you of an item ("" without the gift).
func (w *World) appraise(p *PlayerData, id ItemID) string {
	if !p.hasGift("appraisal") {
		return ""
	}
	type ap struct {
		thread string
		power  string
	}
	table := map[ItemID]ap{
		IRelicEmber: {"Ember", "immensely strong, and old"}, IRelicLantern: {"Radiance", "immensely strong, and old"},
		IRelicHarp: {"Gale", "immensely strong, and old"}, IRelicCrown: {"Stone", "immensely strong, and old"},
		IRelicEye: {"no single thread: it sees", "immensely strong, and old"}, IRelicVeil: {"Frost", "immensely strong, and old"},
		IRelicLoom: {"all of them, unravelling", "immensely strong, and it pulls at you"}, IRelicShard: {"a broken relic's", "faint, a splinter of something great"},
		IStarmetal: {"none of the Seven: from the sky", "strong, and strange"}, IStarBlade: {"none of the Seven: from the sky", "strong, worked into the blade"},
		IWand: {"Gale, lightly", "weak: a focus, not a power"}, IStaff: {"no thread, but it gathers yours", "modest: it steadies a casting"},
		ICirclet: {"Radiance", "modest: an enchantment for clear thought"}, ISilverRing: {"Frost", "modest: an enchantment to hold mana"},
		IAmulet: {"Stone", "faint: a ward, cut by hand"}, IEmberTreatise: {"Ember", "faint: the ink remembers who wrote it"},
		ICrystal: {"raw, unthreaded", "faint, humming"},
	}
	if v, ok := table[id]; ok {
		return "Appraisal: " + v.thread + "; " + v.power + "."
	}
	return "Appraisal: no magic in it."
}

// presenceDrain: holding Presence open costs mana.
func (w *World) presenceDrain(a *Actor, dt float64) bool {
	if a.P == nil || !a.P.hasGift("presence") || !a.P.Insight {
		return false
	}
	if a.MP < 1 {
		return false
	}
	a.MP = math.Max(0, a.MP-dt*3)
	return true
}

// earthsenseMarks: what's under the ground near you.
func (w *World) earthsenseMarks(a *Actor) [][3]float64 {
	if a.P == nil || !a.P.hasGift("earthsense") || !a.P.Insight || a.Map == nil {
		return nil
	}
	var out [][3]float64 // x, y, kind (0 dig or turned earth, 1 mud)
	for _, o := range a.Map.Objects {
		if (o.Kind == OTreasure || o.Kind == ODig) && dist(o.X, o.Y, a.X, a.Y) < 14*TS {
			out = append(out, [3]float64{o.X, o.Y, 0})
		}
	}
	if a.Map == w.Over {
		for _, p := range a.Map.mireSpots() {
			for _, c := range p {
				x, y := tileCenter(c[0], c[1])
				if dist(x, y, a.X, a.Y) < 10*TS {
					out = append(out, [3]float64{x, y, 1})
				}
			}
		}
	}
	return out
}

// nightSight: how much the dark lifts for you.
func (w *World) nightSight() bool {
	p := w.Player
	return p != nil && p.P != nil && p.P.hasGift("nightsight")
}

// giftsRows: for the character sheet.
func giftsRows(p *PlayerData) []string {
	var out []string
	for _, g := range rareGiftList {
		if p.hasGift(g.Key) {
			out = append(out, g.Name)
		}
	}
	return out
}
