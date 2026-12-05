package game

import (
	"fmt"
	"math"
)

// Sneaking and pickpocketing. Toggle sneaking (Ctrl or T): you move at half
// pace and are much harder to notice: anything you do is heard from half as
// far, and someone with their back to you notices only what happens right
// beside them. Creep up behind someone and you can try their purse. The
// odds favour the patient: better if they're asleep, seated or busy, worse
// if they're already suspicious; the thieves' guild teaches a trick or two.
// Get caught and it's theft, seen by the person you robbed.

// behind: whether p is at a's back.
func behind(a, p *Actor) bool {
	fx, fy := dirVec(a.Dir)
	dx, dy := p.X-a.X, p.Y-a.Y
	d := math.Hypot(dx, dy)
	if d < 1 {
		return false
	}
	return (fx*dx+fy*dy)/d < -0.2
}

// sneakFactor: how much a sneaking player's noise carries to a.
func (w *World) sneakFactor(a, p *Actor) float64 {
	if p == nil || p.P == nil || !p.P.Sneaking {
		return 1
	}
	smell := 1.0
	if p.P.hygieneLevel() == 0 {
		smell = 1.5 // they smell you coming
	}
	if behind(a, p) && !a.Sleeping {
		return 0.3 * smell
	}
	return 0.5 * smell
}

func (w *World) ToggleSneak(p *Actor) {
	p.P.Sneaking = !p.P.Sneaking
	if p.P.Sneaking {
		w.Toast("You move quietly.", 0xb0b8d0)
	} else {
		w.Toast("You stop sneaking.", 0xb0b8d0)
	}
}

// pickpocketTarget: a villager at arm's length with their back to you.
func (w *World) pickpocketTarget(p *Actor, b *Actor) bool {
	if p.P == nil || !p.P.Sneaking || b.NPC == nil || b.KO || b.Removed || b.NPC.Role == RoleChild {
		return false
	}
	if dist(p.X, p.Y, b.X, b.Y) > 26 {
		return false
	}
	return b.Sleeping || behind(b, p)
}

// pickChance: the odds of getting away with it.
func (w *World) pickChance(p, b *Actor) float64 {
	c := 0.5
	switch {
	case b.Sleeping:
		c += 0.3
	case b.Seat != nil || b.NPC.Conv != nil:
		c += 0.15 // sitting, or deep in talk
	}
	c -= b.NPC.Emo.Suspicion * 0.35
	if p.P.Guild != nil && p.P.Guild.Kind == "thieves" {
		c += 0.15
	}
	if b.NPC.Role == RoleWarden {
		c -= 0.2
	}
	return math.Max(0.05, math.Min(0.92, c))
}

// Pickpocket tries a villager's purse.
func (w *World) Pickpocket(p, b *Actor) string {
	n := b.NPC
	if n.PickedDay == w.Day() {
		return firstName(b.Name) + "'s purse is empty of anything worth the risk today."
	}
	n.PickedDay = w.Day()
	if w.amb().Chance(w.pickChance(p, b)) {
		take := min(b.Coins, 3+w.amb().Intn(10))
		if take <= 0 {
			// nothing in the purse: a little something from the pocket
			for _, id := range sortedItems(b.Inv.Items) {
				if c := b.Inv.Items[id]; c > 0 && Items[id] != nil && Items[id].Cat != CatQuest {
					b.Inv.Take(id, 1)
					p.Inv.Add(id, 1)
					w.markStolen(id, 1)
					return "You lift " + aOrAn(lower(Items[id].Name)) + " from " + firstName(b.Name) + "'s pocket. Nobody notices."
				}
			}
			return firstName(b.Name) + "'s pockets are empty."
		}
		b.Coins -= take
		p.Coins += take
		return fmt.Sprintf("You lift %d coins from %s's purse. Nobody notices.", take, firstName(b.Name))
	}
	// caught in the act
	if b.Sleeping {
		w.StandUp(b)
		b.Sleeping = false
	}
	b.FaceToward(p.X, p.Y)
	n.Emo.Suspicion = 1
	r := n.R(p.ID)
	r.Aff = math.Max(-100, r.Aff-20)
	p.P.Sneaking = false // the game's up: the theft is seen plainly
	w.CrimeEvent(p, CrimeTheft, nil, b)
	return firstName(b.Name) + " catches your hand in their purse!"
}
