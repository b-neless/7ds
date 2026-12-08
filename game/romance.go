package game

import (
	"fmt"
	"math"
	"strings"
)

// Romance for the player, between adults only. Interest grows the way it
// does between villagers: time, kindness, gifts, compliments. You can ask
// someone to walk out with you, propose with a ring, marry at the chapel on
// Restday, share their home and bed, inherit what's theirs, and raise
// children who grow up in the village. Neglect, or courting someone else,
// has consequences. Nobody is obliged to say yes.

const (
	RomNone     = 0
	RomCrush    = 1
	RomCourting = 2
	RomEngaged  = 3
	RomMarried  = 4
	RomFormer   = 5
)

// canRomance: both adults, not kin, and they're free (or already yours).
func (w *World) canRomance(npc *Actor) (bool, string) {
	p := w.Player
	n := npc.NPC
	if n == nil || n.Dead {
		return false, ""
	}
	if n.Role == RoleChild || (npc.Sheet != nil && npc.Sheet.Look.Child) || w.AgeOf(npc) < math.Max(18, adultAge(raceOf(npc))) {
		return false, "child"
	}
	if p.P != nil && p.P.Age < 18 {
		return false, "you are too young"
	}
	for _, c := range p.P.Children {
		if c == npc.ID {
			return false, "family"
		}
	}
	if n.Parents[0] == p.ID || n.Parents[1] == p.ID {
		return false, "family"
	}
	if n.Spouse != 0 && n.Spouse != p.ID {
		return false, "married"
	}
	return true, ""
}

func (w *World) partner() *Actor {
	p := w.Player
	if p == nil || p.P == nil {
		return nil
	}
	if p.P.Spouse != 0 {
		return w.actorByID(p.P.Spouse)
	}
	if p.P.Courting != 0 {
		return w.actorByID(p.P.Courting)
	}
	return nil
}

// AskCourt asks someone to walk out together.
func (w *World) AskCourt(npc *Actor) string {
	p := w.Player
	n := npc.NPC
	r := n.R(p.ID)
	if ok, why := w.canRomance(npc); !ok {
		switch why {
		case "child":
			return "Huh? You're weird."
		case "married":
			return "I'm married. You know that."
		case "family":
			return "We're family. No."
		}
		return "No."
	}
	if r.Romance >= RomCourting && r.Romance <= RomMarried {
		return "We already are, you daft thing."
	}
	if r.Romance == RomFormer && r.Resent > 10 {
		return "We tried that. It didn't end well."
	}
	if pt := w.partner(); pt != nil && pt != npc {
		w.jealousy(pt, npc)
		return "Aren't you already with " + firstName(pt.Name) + "? I'm not that sort."
	}
	if r.Aff < 45 || r.Attract < 25 || r.Fam < 20 {
		r.Aff -= 2
		n.Emo.Embarrass = 0.6
		return pickStr(w, "I... no. I'm sorry. I don't think of you that way.", "That's sweet, but no.", "I hardly know you!")
	}
	r.Romance = RomCourting
	n.Courting = p.ID
	p.P.Courting = npc.ID
	r.Aff = math.Min(100, r.Aff+5)
	n.Emo.Happy = math.Min(1, n.Emo.Happy+0.4)
	n.Remember(w, MemCourted, p.ID, 0.8, "started walking out with me")
	ev := w.NewEvent(EvCourt, p, npc, w.placeName(npc.X, npc.Y), 0.45, false)
	n.Knows[ev.ID] = true
	w.ChronicleKind(HMarriage, 1, p.Name+" and "+npc.Name+" began walking out together.", p.ID, npc.ID)
	return pickStr(w, "Yes. Yes, I'd like that.", "I was hoping you'd ask.", "...Alright. Don't make me regret it.")
}

// Propose offers a ring.
func (w *World) Propose(npc *Actor) string {
	p := w.Player
	n := npc.NPC
	r := n.R(p.ID)
	if r.Romance != RomCourting || p.P.Courting != npc.ID {
		return "Propose? We're not even walking out together."
	}
	ring := INone
	for _, id := range []ItemID{ISilverRing, IRing} {
		if p.Inv.Count(id) > 0 {
			ring = id
			break
		}
	}
	if ring == INone {
		return "(You'd want a ring before you ask.)"
	}
	if r.Aff < 70 || r.Attract < 50 {
		r.Aff -= 3
		return pickStr(w, "It's too soon. Ask me again when we know each other better.", "I... not yet. I'm not ready.")
	}
	p.Inv.Take(ring, 1)
	npc.Inv.Add(ring, 1)
	r.Romance = RomEngaged
	r.Aff = math.Min(100, r.Aff+10)
	n.Emo.Happy = 1
	n.Remember(w, MemCourted, p.ID, 1, "asked me to marry them")
	w.ChronicleKind(HMarriage, 2, p.Name+" and "+npc.Name+" are engaged.", p.ID, npc.ID)
	ev := w.NewEvent(EvCourt, p, npc, "the chapel", 0.7, false)
	ev.Text = "engaged"
	for _, o := range w.Actors {
		if o.NPC != nil && (o == npc || o.NPC.R(npc.ID).Aff > 40) {
			o.NPC.Knows[ev.ID] = true
		}
	}
	days := (6 - w.WeekDay() + 7) % 7
	if days == 0 {
		days = 7
	}
	when := fmt.Sprintf("in %d days", days)
	if days == 1 {
		when = "tomorrow"
	}
	w.schedulePlayerWedding(npc, 0)
	return fmt.Sprintf("Yes! Oh, yes. Restday at the chapel, then, %s! %s.", when, pickStr(w, "I'll tell everyone", "Brother Aldo will be thrilled", "I can't believe it"))
}

// playerWeddings runs each day: an engaged couple's wedding is set for the
// next restday (see schedulePlayerWedding); be at the chapel for it.
func (w *World) playerWeddings() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Courting == 0 {
		return
	}
	npc := w.actorByID(p.P.Courting)
	if npc == nil || npc.NPC == nil || npc.NPC.Dead {
		p.P.Courting = 0
		return
	}
	if npc.NPC.R(p.ID).Romance != RomEngaged {
		return
	}
	// the wedding is a ceremony now: set the day if it isn't set yet
	for _, c := range w.Ceremonies {
		if c.Player && !c.Told && len(c.Who) > 0 && c.Who[0] == npc.ID {
			return
		}
	}
	w.schedulePlayerWedding(npc, 0)
}

// MarryPlayer weds the player and a villager.
func (w *World) MarryPlayer(npc *Actor) {
	p := w.Player
	n := npc.NPC
	n.Spouse, n.Courting = p.ID, 0
	p.P.Spouse, p.P.Courting = npc.ID, 0
	r := n.R(p.ID)
	r.Romance, r.Family, r.Kin, r.Tag = RomMarried, true, "spouse", "spouse"
	r.Aff = math.Min(100, r.Aff+15)
	p.P.LastTogether = w.dayIndex()
	n.Remember(w, MemMarried, p.ID, 1, "married "+firstName(p.Name))
	ev := w.NewEvent(EvMarriage, p, npc, "the chapel", 0.8, false)
	for _, o := range w.Actors {
		if o.NPC != nil {
			o.NPC.Knows[ev.ID] = true
		}
	}
	w.ChronicleKind(HMarriage, 3, p.Name+" and "+npc.Name+" were married "+w.weddingAt(regionOf(npc))+".", p.ID, npc.ID)
	w.AddFame(4)
	w.Toast("You and "+firstName(npc.Name)+" are married. Their home is yours now.", 0xffd0e0)
}

// SpendTime: an evening together, once a day.
func (w *World) SpendTime(npc *Actor) string {
	p := w.Player
	n := npc.NPC
	r := n.R(p.ID)
	if p.P.LastTogether == w.dayIndex() {
		return "We've had our time today, love. Go on, I'll see you later."
	}
	p.P.LastTogether = w.dayIndex()
	r.Aff = math.Min(100, r.Aff+3)
	n.Emo.Happy = math.Min(1, n.Emo.Happy+0.3)
	n.Emo.Sad *= 0.5
	n.Needs[NSocial] = 100
	w.Grow(p, "resolve", 0.6, 0)
	w.Emit(npc.Map, PHeart, npc.X, npc.Y-34, 0, 3, 0)
	return pickStr(w, "We talk about everything and nothing until the light goes. (+Resolve)",
		"You sit together a while. It's enough. (+Resolve)",
		firstName(npc.Name)+" tells you about their day and laughs at yours. (+Resolve)")
}

// EndRomance: breaking off a courtship or a marriage.
func (w *World) EndRomance(npc *Actor) string {
	p := w.Player
	n := npc.NPC
	r := n.R(p.ID)
	married := r.Romance == RomMarried
	r.Romance = RomFormer
	r.Aff -= 30
	r.Resent += 30
	r.Family, r.Kin = false, ""
	n.Emo.Sad = 1
	n.Courting = 0
	if n.Spouse == p.ID {
		n.Spouse = 0
	}
	p.P.Spouse, p.P.Courting = 0, 0
	n.Remember(w, MemBrokenPromise, p.ID, 1, "left me")
	if married {
		w.ChronicleKind(HMarriage, 2, p.Name+" and "+npc.Name+" parted ways.", p.ID, npc.ID)
		return "...Then go. Get out of my house."
	}
	return pickStr(w, "Fine. If that's what you want.", "I see. ...I see.")
}

// jealousy: your partner learns you've been courting someone else.
func (w *World) jealousy(partner, rival *Actor) {
	n := partner.NPC
	p := w.Player
	r := n.R(p.ID)
	r.Aff -= 25
	r.Trust -= 30
	r.Resent += 20
	n.Emo.Anger = math.Min(1, n.Emo.Anger+0.6)
	n.Remember(w, MemBrokenPromise, p.ID, 0.9, "made eyes at "+firstName(rival.Name))
}

// romanceDay runs daily: absence makes the heart grow... cooler; children
// may come to married couples.
func (w *World) romanceDay() {
	p := w.Player
	if p == nil || p.P == nil {
		return
	}
	w.playerWeddings()
	sp := w.actorByID(p.P.Spouse)
	if p.P.Spouse == 0 || sp == nil || sp.NPC == nil {
		return
	}
	if sp.NPC.Dead {
		p.P.Spouse = 0
		return
	}
	n := sp.NPC
	r := n.R(p.ID)
	if gap := w.dayIndex() - p.P.LastTogether; gap > 10 {
		r.Aff -= 1
		n.Emo.Sad = math.Min(1, n.Emo.Sad+0.05)
		if r.Aff < -10 {
			w.EndRomance(sp)
			w.Toast(firstName(sp.Name)+" has left you. You were never home.", 0xffb0b0)
			return
		}
	}
	// a child, sometimes, for a happy home
	if n.Expecting > 0 {
		return // births() counts the days down
	}
	frac := w.AgeOf(sp) / lifespan(raceOf(sp))
	if frac < 0.55 && r.Aff > 60 && len(p.P.Children) < 4 && w.Rng.Chance(0.009) {
		n.Expecting = 8 * 1440
		if hash01(fmt.Sprintf("pgsick:%d:%d", sp.ID, w.dayIndex())) < 0.5 {
			w.Sicken(sp, IllPregnancy, "carrying a child")
		}
		w.Toast(firstName(sp.Name)+" has news: you're going to be a parent!", 0xffe0f0)
		w.ChronicleKind(HBirth, 1, sp.Name+" and "+p.Name+" are expecting a child.", sp.ID, p.ID)
	}
}

// playerMagic gives the player's side of a child's inheritance.
func (w *World) playerMagic(a *Actor) MagicProfile {
	pd := a.P
	return MagicProfile{Potential: math.Min(1, 0.3+pd.Arcana/120), Capacity: 40 + pd.Arcana, Control: math.Min(1, pd.Mastery/100), Affinity: int(pd.Aff)}
}

func (w *World) playerSurname() string {
	f := strings.Fields(w.Player.Name)
	if len(f) > 1 {
		return f[len(f)-1]
	}
	return ""
}

// homeOfSpouse is the house the player shares by marriage.
func (w *World) homeOfSpouse(a *Actor) *Building {
	if a.P == nil || a.P.Spouse == 0 {
		return nil
	}
	if sp := w.actorByID(a.P.Spouse); sp != nil && sp.NPC != nil && !sp.NPC.Dead {
		return sp.NPC.Home
	}
	return nil
}

// mayUseBed: the bed you share with your spouse, or one in a house you own.
func (w *World) mayUseBed(a *Actor, o *Object) bool {
	if a.P == nil || o.Kind != OBed || o.Name != "" {
		return false
	}
	if sp := w.actorByID(a.P.Spouse); sp != nil && sp.NPC != nil && sp.NPC.Bed == o {
		return true
	}
	if o.Bld >= 0 && o.Bld < len(w.Buildings) {
		b := w.Buildings[o.Bld]
		return b.Owner == a
	}
	return false
}
