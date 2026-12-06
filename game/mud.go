package game

import (
	"math"
)

// Mud. After rain the paths and fields turn to mud, and whoever walks
// them carries it on their boots: it scuffs off slowly on grass, and comes
// off on whatever floor they walk in on next. A floor tracked with mud
// stays that way until someone sweeps it, and people who keep a clean
// house notice: walk in muddy and they'll tell you to wipe your feet. A
// dirty home is less comfortable to live in, and the house-proud get the
// broom out. Make a broom by hand and sweep a floor yourself: at home, or
// at a friend's, who'll thank you for it. Walking in the mud leaves you
// grubbier, too.

func init() {
	Items[IBroom] = &ItemDef{Name: "Basic broom", Cat: CatTool, Price: 3, Desc: "Dry grass bound to a branch. Use it indoors to sweep a muddy floor clean; at a friend's, they'll be grateful.", Held: HBroom}
	finishItems(IBroom)
	Recipes = append(Recipes, Recipe{IBroom, 1, StHand, map[ItemID]int{IStraightBranch: 1, IDryGrass: 4, ICord: 1}, 1})
	handCat[IBroom] = "Survival"
}

// muddyStep: a stride, and what it does to boots and floors.
func (w *World) muddyStep(a *Actor, g printGround, ok bool) {
	m := a.Map
	tx, ty := int(a.X)/TS, int(a.Y-2)/TS
	onFloor := m.BldAt(tx, ty) >= 0
	switch {
	case ok && g == inMud && onFloor:
		if b := w.BuildingAt(m, a.X, a.Y); b != nil {
			b.Dirt = math.Min(1, b.Dirt+0.015*a.mudBoots)
			if a == w.Player {
				w.muddyIn(a, b)
			}
		}
		a.mudBoots = math.Max(0, a.mudBoots-0.06)
	case ok && g == inMud:
		a.mudBoots = math.Min(1, a.mudBoots+0.08)
		if a.P != nil {
			a.P.Needs.Hygiene = math.Max(0, a.P.Needs.Hygiene-0.25)
		}
	default:
		a.mudBoots = math.Max(0, a.mudBoots-0.01)
	}
}

// muddyIn: tracking mud into someone's home, with them there.
func (w *World) muddyIn(p *Actor, b *Building) {
	if b.Owner == p || w.homeOfSpouse(p) == b || b.Public || w.Clock-b.mudScold < 120 || p.mudBoots < 0.3 {
		return
	}
	for _, r := range b.Residents {
		if r.Sleeping || r.KO || r.NPC == nil || w.BuildingAt(r.Map, r.X, r.Y) != b {
			continue
		}
		b.mudScold = w.Clock
		rel := r.NPC.R(p.ID)
		loss := 1.0
		if r.NPC.Tr.Temper > 0.6 || r.NPC.Tr.Diligent > 0.7 {
			loss = 3
		}
		rel.Aff = math.Max(-100, rel.Aff-loss)
		r.FaceToward(p.X, p.Y)
		r.Say(pickAmb(w, "Wipe your feet! Look at my floor.", "Mud! All over my clean floor!", "Boots! Off, or wiped, please."), 3)
		return
	}
}

// Sweep: a broom over the floor where you stand.
func (w *World) Sweep(a *Actor) string {
	b := w.BuildingAt(a.Map, a.X, a.Y)
	if b == nil {
		return "Nothing to sweep out here."
	}
	if b.Dirt < 0.05 {
		return "The floor's clean already."
	}
	a.PlayAnim(AnSweep, HBroom, 2)
	b.Dirt = 0
	if a == w.Player && b == w.homeOfParents(a) {
		w.choreDone("sweep")
	}
	w.clearFloorPrints(b)
	for _, r := range b.Residents {
		if r == a || r.NPC == nil || r.Sleeping || w.BuildingAt(r.Map, r.X, r.Y) != b {
			continue
		}
		rel := r.NPC.R(a.ID)
		if rel.Aff >= 10 {
			rel.Aff = math.Min(100, rel.Aff+2)
			r.Say("Oh! You needn't have. Thank you.", 3)
		} else {
			r.Say("...Well. Thank you, I suppose.", 3)
		}
		break
	}
	return "You sweep the mud out of the door. The floor's clean."
}

// clearFloorPrints: muddy prints inside a building, swept away.
func (w *World) clearFloorPrints(b *Building) {
	keep := w.Prints[:0]
	for _, f := range w.Prints {
		tx, ty := int(f.X)/TS, int(f.Y)/TS
		if f.Map == b.Map && tx >= b.X && tx < b.X+b.W && ty >= b.Y && ty < b.Y+b.H {
			continue
		}
		keep = append(keep, f)
	}
	w.Prints = keep
}

// planSweep: someone sweeping out their own home.
func (w *World) planSweep(a *Actor, home *Building) *Activity {
	x, y := w.insidePoint(home)
	return newAct(ActGoHome, "sweeping the floor", goTo(home.Map, x, y), use(AnSweep, HBroom, 25, func(w *World, a *Actor) bool {
		home.Dirt = 0
		w.clearFloorPrints(home)
		return true
	}))
}
