package game

import (
	"math"
	"strings"
)

// Moods that last. A feeling at the moment comes and goes in hours; a
// mood lasts days. Losing someone close, losing a livelihood, being left:
// these bring a low that lingers, lifting a little each day and faster
// with company. While it's heavy someone keeps more to home, goes out
// less to the tavern and the festivals, gets less out of their pastimes,
// eats and sleeps differently, and says so if you ask how they are;
// their friends notice and call on them, and sitting with them helps.
// They still work. They come through it. Good things (a birth, a
// wedding) bring a brightness that lasts a while too. Neither is handed
// out at random: only what happens to people brings them on.
//
// People have their limits, too. Low, worn out, or busy at their work,
// someone may ask you to leave them be. Respect it and come back later,
// and they'll thank you; keep on at them and they'll like you less, and
// finally walk away from you.

// moodFromMemory: what a new memory does to someone's mood. A death
// weighs as heavily as the person was close.
func (n *NPC) moodFromMemory(k MemKind, who int, sev float64, note string) {
	switch {
	case k == MemGrief:
		w := 0.5 + 0.4*sev
		if r := n.Rel[who]; who != 0 && !(r != nil && r.Family) && n.Spouse != who && n.Parents[0] != who && n.Parents[1] != who && !hasInt(n.Children, who) {
			aff := 30.0
			if r != nil {
				aff = r.Aff
			}
			w = 0.3 + 0.4*math.Max(0, math.Min(1, (aff-30)/70)) // a friend, not kin
		}
		if w > n.Low {
			n.Low, n.LowWhy = w, note
		}
	case k == MemBrokenPromise && note == "left me":
		n.Low = math.Max(n.Low, 0.6)
		n.LowWhy = "you left me"
	case k == MemChild, k == MemMarried, k == MemQuestDone && sev >= 0.8:
		if n.Bright < 0.7 {
			n.Bright, n.BrightWhy = 0.7, brightWhy(k, note)
		}
	case (k == MemWolves || k == MemFire || k == MemAssault) && sev >= 0.6:
		n.Uneasy = math.Max(n.Uneasy, 0.6)
		n.UneasyWhy = map[MemKind]string{MemWolves: "the wolves", MemFire: "the fire", MemAssault: "I was set on"}[k]
	}
}

func brightWhy(k MemKind, note string) string {
	switch k {
	case MemChild:
		return "We've a little one. I can't stop smiling."
	case MemMarried:
		return "I'm married! Still can't quite believe it."
	}
	if what, ok := strings.CutPrefix(note, "achieved: "); ok {
		if rest, ok := strings.CutPrefix(what, "is "); ok {
			return "I'm " + rest + "!"
		}
		return "I'm proud of myself, I don't mind saying. I " + strings.TrimPrefix(what, "has ") + "."
	}
	return ""
}

// reunited: friends of someone who's come home are glad of it for days.
func (w *World) reunited(a *Actor) {
	for _, b := range w.Actors {
		if b == a || b.NPC == nil || b.Removed || b.NPC.Dead || b.NPC.R(a.ID).Aff < 40 {
			continue
		}
		if b.NPC.Bright < 0.45 {
			b.NPC.Bright, b.NPC.BrightWhy = 0.45, firstName(a.Name)+"'s home again. It's good to have them back."
		}
	}
}

func hasInt(xs []int, v int) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

// comfortedBy: a friendly conversation eases a low a little.
func (w *World) comfortedBy(x, by *Actor) {
	if x.NPC == nil || x.NPC.Low <= 0 || x.NPC.R(by.ID).Aff < 30 {
		return
	}
	x.NPC.Low = math.Max(0, x.NPC.Low-0.04)
}

// moodDay: the low lifts a little each day, faster for company kept.
func (w *World) moodDay() {
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead {
			continue
		}
		if n.Low > 0 {
			k := 0.93
			if n.Needs[NSocial] > 60 {
				k = 0.88 // company helps
			}
			n.Low *= k
			if n.Low < 0.05 {
				n.Low, n.LowWhy = 0, ""
			}
		}
		if n.Bright > 0 {
			n.Bright *= 0.85
			if n.Bright < 0.05 {
				n.Bright, n.BrightWhy = 0, ""
			}
		}
		if n.Uneasy > 0 {
			n.Uneasy *= 0.9
			if n.Uneasy < 0.05 {
				n.Uneasy, n.UneasyWhy = 0, ""
			}
		}
	}
}

// lowFriend: a friend of someone's who is low, to call on.
func (w *World) lowFriend(a *Actor) *Actor {
	n := a.NPC
	for _, b := range w.Actors {
		if b == a || b.NPC == nil || b.Removed || b.Sleeping || b.NPC.Dead || b.NPC.Low < 0.5 {
			continue
		}
		if n.R(b.ID).Aff >= 40 && (n.Home == nil || n.Home != b.NPC.Home) && b.Map == a.Map && b.NPC.Away == "" {
			return b
		}
	}
	return nil
}

// moodTalkLine: what someone low says when asked how they are.
func (w *World) lowLine(npc *Actor) string {
	n := npc.NPC
	if n.Low < 0.4 {
		return ""
	}
	why := n.LowWhy
	if why == "" {
		return "I've not been myself lately. I'll come right."
	}
	if strings.HasPrefix(why, "lost ") {
		why = "I " + why
	}
	return "Not so good, if I'm honest. Not since " + why + ". It's a little easier each day."
}

// practical: things a person will deal with even when they'd rather not
// talk: trade, directions, business.
func practical(in Intent) bool {
	switch in {
	case ITrade, IQuest, IBank, IHouse, IHorseBuy, IWherePlace, IWherePerson, ITime, IDonate, IGreet, IBye, ISorry, IThanks, IGift, IMeet:
		return true
	}
	return false
}

// personalTopic: what a stranger may not want to talk about.
func personalTopic(in Intent) bool {
	switch in {
	case IRomance, ISickness:
		return true
	}
	return false
}

// wantsSpace: why someone would rather not talk just now, or "".
func (w *World) wantsSpace(npc *Actor, in Intent) string {
	n := npc.NPC
	r := n.R(w.Player.ID)
	if practical(in) {
		return ""
	}
	switch {
	case n.Low > 0.6 && r.Aff < 60:
		return "I'd rather be on my own just now, if you don't mind."
	case n.Needs[NEnergy] < 12 && !npc.Sleeping:
		return "I'm dead on my feet. I want my bed and a bit of quiet. Another time?"
	case n.Act != nil && n.Act.Kind == ActWork && n.Tr.Diligent > 0.65 && r.Aff < 50 && in != IJob && in != IDoing && w.idleAtWork(n) > 3:
		return "I'm working. Can it wait?"
	case personalTopic(in) && r.Fam < 8 && n.Tr.Social < 0.55 && n.Role != RoleChild:
		return "That's my own business. We've hardly met."
	}
	return ""
}

// idleAtWork: a question or two at work is fine; a string of them isn't.
func (w *World) idleAtWork(n *NPC) int {
	if w.Clock-n.workAskT > 30 {
		n.workAsk, n.workAskT = 0, w.Clock
	}
	n.workAsk++
	return n.workAsk
}

// spaceThanks: they asked to be left be, you did, and now they're glad
// of it.
func (w *World) spaceThanks(npc *Actor, in Intent) string {
	n := npc.NPC
	if n.spaceT == 0 || w.Clock-n.spaceT < 60 || w.wantsSpace(npc, in) != "" {
		return ""
	}
	pushed := n.spacePush
	n.spaceT, n.spacePush = 0, 0
	if pushed > 0 {
		return ""
	}
	r := n.R(w.Player.ID)
	r.Aff = math.Min(100, r.Aff+2)
	return "Thank you for leaving me be, earlier. I needed it."
}

// boundary: someone asking to be left alone, or "" if they're happy to
// talk. The second result ends the conversation.
func (w *World) boundary(npc *Actor, in Intent) (string, bool) {
	n := npc.NPC
	why := w.wantsSpace(npc, in)
	if why == "" {
		return "", false
	}
	r := n.R(w.Player.ID)
	if n.spaceT > 0 && w.Clock-n.spaceT < 60 {
		// kept on at them
		n.spacePush++
		r.Aff = math.Max(-100, r.Aff-2)
		if n.spacePush >= 3 {
			n.Remember(w, MemInsult, w.Player.ID, 0.3, "wouldn't leave me be")
			return "Enough. I asked you to leave me be.", true
		}
		return pickAmb(w, "I said I'd rather not. Please.", "Not now. I mean it."), false
	}
	n.spaceT, n.spacePush = w.Clock, 0
	return why, false
}

// SitWith: keep someone company who's been low. Once a day.
func (w *World) SitWith(npc *Actor) string {
	n := npc.NPC
	p := w.Player
	r := n.R(p.ID)
	if n.SatDay == w.Day()+1 {
		return "You've been good to me today. I'll be alright for now."
	}
	n.SatDay = w.Day() + 1
	n.Low = math.Max(0, n.Low-0.1)
	n.Needs[NSocial] = math.Min(100, n.Needs[NSocial]+30)
	r.Aff = math.Min(100, r.Aff+3)
	n.spaceT, n.spacePush = 0, 0
	if n.Low < 0.15 {
		return "*you sit together a while* ...Thank you. I think I'm coming through it."
	}
	return pickAmb(w, "*you sit together a while, saying little* ...It helps, having someone here.", "*you sit with them a while* Thank you. I didn't want to talk. I didn't want to be alone, either.")
}

// OfferHug: a hug, if they want one. Some don't; asking again and again
// after a no does you no favours.
func (w *World) OfferHug(npc *Actor) string {
	n := npc.NPC
	p := w.Player
	r := n.R(p.ID)
	if n.HugDay == w.Day()+1 && n.HugNo > 0 {
		n.HugNo++
		r.Aff = math.Max(-100, r.Aff-3)
		if n.HugNo >= 3 {
			n.Remember(w, MemInsult, p.ID, 0.3, "kept pawing at me")
		}
		return "I said no. Please don't."
	}
	n.HugDay = w.Day() + 1
	close := r.Family || (r.Romance >= RomCourting && r.Romance <= RomMarried)
	want := r.Aff >= 55 || close || (n.Low > 0.4 && r.Aff >= 35)
	if r.Aff < 0 {
		want = false
	}
	if n.Tr.Social < 0.3 && !close {
		want = want && r.Aff >= 75 // not one for hugs
	}
	if !want {
		n.HugNo = 1
		return pickAmb(w, "Oh. No, I'd rather not, thank you.", "I'm not one for hugs. But thank you.")
	}
	n.HugNo = 0
	r.Aff = math.Min(100, r.Aff+1)
	w.Emit(npc.Map, PHeart, npc.X, npc.Y-34, 0, 2, 0)
	if n.Low > 0 {
		n.Low = math.Max(0, n.Low-0.04)
		return "*holds on a moment longer than usual* ...Thank you."
	}
	return pickAmb(w, "*a warm hug* Ha! What's that for?", "*hugs you back*")
}

// lateGuest: a friend's welcome runs out at bedtime. They'll say so; stay
// on and they think less of you for it.
func (w *World) lateGuest(b *Building, dt float64) {
	c := w.Crime
	h := w.Hour()
	if h < 22 && h >= 5 {
		c.lateT = 0
		return
	}
	var host *Actor
	for _, r := range b.Residents {
		if !r.Sleeping && !r.KO && w.BuildingAt(r.Map, r.X, r.Y) == b && r.NPC.R(w.Player.ID).Aff >= 40 {
			host = r
		}
	}
	if host == nil {
		return
	}
	c.lateT += dt
	r := host.NPC.R(w.Player.ID)
	switch {
	case c.lateT > 1 && c.lateT-dt <= 1:
		host.Say(pickAmb(w, "It's getting late. I'm for my bed. See you tomorrow?", "Well, it's late. Goodnight, then."), 3)
		host.FaceToward(w.Player.X, w.Player.Y)
	case c.lateT > 25 && c.lateT-dt <= 25:
		host.Say("Really, I need my sleep. Off you go.", 3)
		r.Aff = math.Max(-100, r.Aff-2)
	case c.lateT > 50 && c.lateT-dt <= 50:
		host.Say("I asked you to go. Please leave.", 3)
		r.Aff = math.Max(-100, r.Aff-4)
		host.NPC.Remember(w, MemInsult, w.Player.ID, 0.2, "wouldn't go home")
	}
}
