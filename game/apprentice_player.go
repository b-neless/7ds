package game

import (
	"fmt"
	"math"
)

// Your own apprenticeship (BIRTH §128). A few years before coming of age,
// a child may ask a master of a trade to take them on: a smith, a baker,
// a herb-wife, a fisher, a woodcutter, a scholar... (their own parent, or
// another). The master agrees if they think well of them, and a parent who
// wanted something else for them says so but lets them; it's an agreement,
// kept: working mornings at the master's side, where the master works,
// learning the trade by doing it (the skill grows with the hours, from
// nothing: nobody's a master because their father is), with the master's
// own errands to run. Coming of age, a child who stuck at it is a
// journeyman of the trade.

// apprenticeSkill: the skill a trade teaches.
var apprenticeSkill = map[Role]string{
	RoleSmith: "smithing", RoleBaker: "cooking", RoleCook: "cooking", RoleHerbalist: "healing", RoleFisher: "fishing",
	RoleWoodcutter: "woodcraft", RoleFarmer: "farming", RoleMerchant: "trading", RoleInnkeeper: "cooking", RoleScholar: "lore",
	RolePriest: "lore", RoleBard: "music",
}

// canAskApprenticeship: whether a child may ask this person to take them on.
func (w *World) canAskApprenticeship(npc *Actor) bool {
	p := w.Player
	if p == nil || p.P == nil || !bornInWorld(p) || !w.isMinor(p) || p.P.Master != 0 || npc.NPC == nil {
		return false
	}
	if w.ageYears(p)/growScale(p) < 12 || apprenticeSkill[npc.NPC.Role] == "" || npc.NPC.Work == nil {
		return false
	}
	return true
}

// AskApprenticeship: asking to be taken on.
func (w *World) AskApprenticeship(npc *Actor) string {
	p := w.Player
	if !w.canAskApprenticeship(npc) {
		return ""
	}
	r := npc.NPC.R(p.ID)
	if r.Aff < 20 && !w.isParentOf(npc, p) {
		return fmt.Sprintf("%s looks you up and down. \"I don't know you well enough to take you on. Come and help out a while first.\"", firstName(npc.Name))
	}
	pd := p.P
	pd.Master, pd.MasterSince = npc.ID, w.dayIndex()+1
	pd.Trade = npc.NPC.Role
	r.Aff = math.Min(100, r.Aff+5)
	npc.NPC.Remember(w, MemQuestDone, p.ID, 0.5, "took "+firstName(p.Name)+" on as an apprentice")
	w.rememberChildhood(p, npc.ID, "was taken on as an apprentice by")
	w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s was apprenticed to %s, the %s.", p.Name, npc.Name, lower(RoleTitles[npc.NPC.Role])), p.ID, npc.ID)
	out := fmt.Sprintf("%s nods. \"Working mornings, then, from eight. You'll start with the sweeping, and we'll see.\"", firstName(npc.Name))
	// a parent who wanted something else says so, and lets them
	for _, par := range w.playerParents() {
		if par == npc {
			continue
		}
		if hope := w.hopesOf(par); hope != "" && hope != "happy" {
			fits := false
			for _, rr := range hopeTrade[hope] {
				fits = fits || rr == npc.NPC.Role
			}
			if !fits {
				out += fmt.Sprintf(" (%s had hoped you'd be %s, but says: \"If it's what you want.\")", firstName(par.Name), hopeWords[hope])
				break
			}
		}
	}
	return out
}

// apprenticeTick: each minute, an apprentice at their master's side in
// working hours learns the trade, and is sent on errands now and then.
func (w *World) apprenticeTick() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Master == 0 || w.IsRestDay() || p.Sleeping {
		return
	}
	h := w.Hour()
	if h < 8 || h >= 13 {
		return
	}
	m := w.actorByID(p.P.Master)
	if m == nil || m.NPC == nil || m.NPC.Dead || m.Sleeping || m.NPC.Work == nil {
		return
	}
	at := w.BuildingAt(p.Map, p.X, p.Y) == m.NPC.Work || p.Map == m.Map && dist(p.X, p.Y, m.X, m.Y) < 3*TS
	if !at {
		return
	}
	pd := p.P
	pd.ApprenticeMins++
	pd.GrowSkill(apprenticeSkill[pd.Trade], 0.02)
	if int(pd.ApprenticeMins)%60 == 30 && m.BubbleT <= 0 {
		m.Say(pickAmb(w, "Watch how I do this. No, closer.", "Again. Slower this time.", "Fetch me the "+pickAmb(w, "water", "rags", "small tongs", "basket")+", would you?", "Good. That's better than yesterday."), 3)
		w.hearLine(p, m, m.Bubble, 2)
	}
}

// apprenticeComesOfAge: coming of age, an apprentice who stuck at it (a
// good many mornings) is a journeyman of their trade.
func (w *World) apprenticeComesOfAge(p *Actor) string {
	pd := p.P
	if pd.Master == 0 {
		return ""
	}
	m := w.actorByID(pd.Master)
	if pd.ApprenticeMins < 60*60 { // (sixty mornings' worth of hours)
		return "You never stuck at the apprenticeship long enough to call yourself a journeyman."
	}
	pd.Journeyman = RoleTitles[pd.Trade]
	who := "your master"
	if m != nil && m.NPC != nil {
		m.NPC.Remember(w, MemQuestDone, p.ID, 0.6, "saw "+firstName(p.Name)+" through their apprenticeship")
		who = firstName(m.Name)
	}
	return fmt.Sprintf("Your years at %s's side are done: you're a journeyman %s now.", who, lower(RoleTitles[pd.Trade]))
}
