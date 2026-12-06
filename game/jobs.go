package game

import (
	"fmt"
	"math"
)

// Odd jobs. Most of the village's trades could use another pair of hands
// for an afternoon: wait tables at the Kettle, knead dough at the bakery,
// help in the fields, split logs, work the forge bellows, mend nets. Ask
// whoever runs the place while they're at work; a shift is three hours,
// paid from their own purse at the end, once a day each. It's honest
// coin, a little practice at the trade, and the people you work beside
// get to know you. Nobody hires you drunk, half-dead on your feet, or
// dripping with someone else's blood.

type oddJob struct {
	Label    string // what you'd do
	From, To int    // hours they'll take you on
	Pay      int
	Skill    string
	Start    string // what they say
	Done     string // and at the end
	Season   int    // -1 any; otherwise a season it's not offered in
	Gift     ItemID // something thrown in with the pay
	Shear    bool   // the shift is the shearing
}

// shearingJob: in shearing time Gil wants hands for the flock instead.
var shearingJob = oddJob{"Help with the shearing", 8, 13, 10, "farming", "Grab her by the scruff, sit her on her rump and she'll go quiet. Mostly.",
	"Every fleece rolled and bagged. Take one for yourself, you've earned it.", -1, IFleece, true}

// flockToShear: Gil's sheep still in their fleece.
func (w *World) flockToShear() int {
	n := 0
	for _, s := range w.flock() {
		if !s.Pet.Shorn && s.Pet.Owner == 0 {
			n++
		}
	}
	return n
}

// haymakingJob: on mowing day Gil wants scythes, not hoes.
var haymakingJob = oddJob{"Help with the haymaking", 8, 15, 10, "farming", "Here's a scythe. Long easy sweeps, keep the blade low, and mind your toes.",
	"The meadow's down and turned to dry. It'll be in cocks by supper.", -1, INone, false}

var oddJobs = map[Role]oddJob{
	RoleInnkeeper:  {"Wait tables at the Kettle", 11, 20, 10, "", "Apron's on the hook. Mind the step by the hearth.", "You've carried more mugs than you can count.", -1, INone, false},
	RoleBaker:      {"Knead dough for the morning bake", 5, 11, 9, "cooking", "Wash your hands, sleeves up, and put your back into it.", "Your arms ache and you smell gloriously of bread.", -1, INone, false},
	RoleFarmer:     {"Help in the fields", 7, 16, 8, "farming", "There's a row wants hoeing with your name on it.", "Muddy to the knees, sun on your neck, a field turned.", 3, INone, false},
	RoleWoodcutter: {"Split logs", 8, 15, 9, "woodcraft", "Feet apart, let the axe do the work.", "The woodpile's a good deal taller than it was.", -1, INone, false},
	RoleSmith:      {"Work the forge bellows", 8, 16, 11, "smithing", "Steady strokes. When I say harder, harder.", "Soot to the elbows and your ears ringing.", -1, INone, false},
	RoleFisher:     {"Mend nets", 9, 16, 7, "", "Over, under, pull it tight. No, tighter.", "Your fingers are sore, but the nets are whole.", -1, INone, false},
}

// jobFor: the shift this villager could offer you now, if any, and why not.
func (w *World) jobFor(npc *Actor) (*oddJob, string) {
	n := npc.NPC
	j, ok := oddJobs[n.Role]
	if !ok || n.Act == nil || n.Act.Kind != ActWork {
		return nil, ""
	}
	if n.Role == RoleFarmer && w.shearingTime() && w.flockToShear() > 0 {
		j = shearingJob
	} else if n.Role == RoleFarmer && w.mowingOn() && !w.hayMownThisYear() && n.Act.Label == "mowing the hay" {
		j = haymakingJob
	} else if j.Season == w.Season() {
		return nil, ""
	}
	h := int(w.Hour())
	if h < j.From || h >= j.To {
		return nil, ""
	}
	p := w.Player
	pd := p.P
	if pd.Shifts != nil && pd.Shifts[npc.ID] == w.today1() {
		return &j, "You've done a shift for me today. Come back tomorrow."
	}
	r := n.R(p.ID)
	switch {
	case r.Aff < -20:
		return &j, "I'd not have you near my work."
	case drunkLevel(pd.Drink) >= 2:
		return &j, "You're in no state. Sleep it off."
	case pd.bloodied():
		return &j, "Not looking like that. Get washed first."
	case w.Survival > 0 && pd.Needs.Energy < 25:
		return &j, "You're dead on your feet. Rest first; I need you useful."
	case w.Survival > 0 && pd.Needs.Hunger < 15:
		return &j, "Eat something first, you'll fall over."
	case npc.Coins < j.Pay/2:
		return &j, "I can't pay you today, I'm sorry. Business is slow."
	}
	return &j, ""
}

// WorkShift: three hours' work, paid at the end.
func (g *Game) WorkShift(npc *Actor) string {
	w := g.W
	p := w.Player
	j, why := w.jobFor(npc)
	if j == nil {
		return "Not now."
	}
	if why != "" {
		return why
	}
	pd := p.P
	if pd.Shifts == nil {
		pd.Shifts = map[int]int{}
	}
	pd.Shifts[npc.ID] = w.today1()
	g.SkipTime(w.Clock+3*60, "You work through the shift...", func() {
		got := w.payShift(npc, j)
		w.Sound("coin", nil)
		g.UI.Say(npc, npc.Name, fmt.Sprintf("%s Here's your %d gold. Good work.", j.Done, got))
	})
	return j.Start + "#close"
}

// payShift: the end of a shift: paid from their purse, practice at the
// trade, the work done, and the two of you better acquainted.
func (w *World) payShift(npc *Actor, j *oddJob) int {
	p := w.Player
	pd := p.P
	n := npc.NPC
	pay := float64(j.Pay)
	if j.Skill != "" {
		pay *= 1 + pd.Skill(j.Skill)/100
		pd.GrowSkill(j.Skill, 2)
	}
	got := min(int(math.Round(pay)), npc.Coins)
	npc.Coins -= got
	p.Coins += got
	r := n.R(p.ID)
	r.Aff = math.Min(100, r.Aff+2)
	r.Fam = math.Min(100, r.Fam+4)
	r.Respect = math.Min(100, r.Respect+1)
	if w.Survival > 0 {
		pd.Needs.Energy = math.Max(0, pd.Needs.Energy-12)
		pd.Needs.Hygiene = math.Max(0, pd.Needs.Hygiene-15)
	}
	pd.ShiftsDone++
	if j.Shear {
		w.shearAll(npc)
	}
	if j.Label == haymakingJob.Label {
		w.finishMowing(npc)
	}
	if j.Gift != INone {
		p.Inv.Add(j.Gift, 1)
	}
	return got
}

// employerNow: someone who'd take you on for a shift right now, the one
// you know best first.
func (w *World) employerNow() (*Actor, *oddJob) {
	var best *Actor
	var bj *oddJob
	bf := -1.0
	for _, a := range w.Actors {
		if a.NPC == nil || a.Removed || a.NPC.Dead {
			continue
		}
		j, why := w.jobFor(a)
		if j == nil || why != "" {
			continue
		}
		if f := a.NPC.R(w.Player.ID).Fam; f > bf {
			best, bj, bf = a, j, f
		}
	}
	return best, bj
}
