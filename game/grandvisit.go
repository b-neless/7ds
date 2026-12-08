package game

import (
	"fmt"
	"math"
)

// A grandparent comes to visit (BIRTH §239). A grandparent who lives in
// the same place but not in the household comes round now and then of a
// rest day afternoon to see the little one: walks over, spends an hour with
// them (a little one is fussed over, an older one is told things and
// slipped a sweet), and goes home. The child comes to know them, and keeps
// it; so do they.

// grandparentsVisit: of a rest day afternoon, maybe a grandparent comes.
func (w *World) grandparentsVisit() {
	p := w.Player
	if p == nil || p.P == nil || !bornInWorld(p) || !w.isMinor(p) || !w.IsRestDay() {
		return
	}
	home := w.homeOfParents(p)
	if home == nil {
		return
	}
	for _, par := range w.playerParents() {
		for _, gid := range par.NPC.Parents {
			gp := w.actorByID(gid)
			if gid == 0 || gp == nil || gp.NPC == nil || gp.NPC.Dead || gp.Removed || gp.Sleeping || gp.NPC.Home == home || gp.Map != home.Map && w.livePlaceOf(gp.Map) != w.livePlaceOf(home.Map) {
				continue
			}
			if act := gp.NPC.Act; act != nil && !act.Interruptible {
				continue
			}
			if hash01(fmt.Sprintf("grandvisit:%d:%d", gp.ID, w.dayIndex())) > 0.5 {
				continue // (not every rest day)
			}
			x, y := w.insidePoint(home)
			act := newAct(ActSocial, "visiting the grandchild", goTo(home.Map, x, y), use(AnTalk, HNone, 60, func(w *World, a *Actor) bool {
				w.grandparentWithChild(a)
				return true
			}))
			w.SetActivity(gp, act)
			return
		}
	}
}

// grandparentWithChild: the hour with the grandchild.
func (w *World) grandparentWithChild(gp *Actor) {
	p := w.Player
	if p == nil || p.Map != gp.Map || dist(p.X, p.Y, gp.X, gp.Y) > 8*TS {
		return // (the child's out: they'll catch them next time)
	}
	gran := "Grandad"
	if gp.NPC.Pron == "she" {
		gran = "Grandma"
	}
	if w.stageOf(p) <= StageToddler {
		gp.Say(pickAmb(w, "Look at you! You've grown since last time.", "Come to your "+gran+". Oh, the weight of you!"), 4)
	} else {
		gp.Say(pickAmb(w, "Here, I brought you something sweet. Don't tell your mother.", "When I was your age, the river froze right over...", "Come and tell your "+gran+" everything."), 4)
	}
	w.hearLine(p, gp, gp.Bubble, 2)
	w.grewFamiliar(p, gp, 0.08)
	r := gp.NPC.R(p.ID)
	r.Aff = math.Min(100, r.Aff+3)
	r.Fam = math.Min(100, r.Fam+3)
	gp.NPC.Remember(w, MemChild, p.ID, 0.4, "went round to see "+firstName(p.Name))
	w.rememberChildhood(p, gp.ID, gran+" came to visit:")
}
